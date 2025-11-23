package db

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"

	_ "github.com/mattn/go-sqlite3"

	"memory-api/internal/models"
)

// Database wraps a SQLite connection and schema helpers.
type Database struct {
	conn *sql.DB
}

// NewDatabase opens (or creates) the SQLite database and runs migrations.
func NewDatabase(path string) (*Database, error) {
	conn, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	conn.SetMaxOpenConns(1)

	db := &Database{conn: conn}
	if err := db.applyMigrations(context.Background()); err != nil {
		return nil, err
	}

	return db, nil
}

// Close closes the database connection.
func (d *Database) Close() error {
	return d.conn.Close()
}

func (d *Database) applyMigrations(ctx context.Context) error {
	stmts := []string{
		`PRAGMA foreign_keys = ON;`,
		`CREATE TABLE IF NOT EXISTS projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE
		);`,
		`CREATE TABLE IF NOT EXISTS notes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			title TEXT,
			content TEXT,
			tags TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (project_id) REFERENCES projects(id)
		);`,
		`CREATE TABLE IF NOT EXISTS rag_documents (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			title TEXT,
			content TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (project_id) REFERENCES projects(id)
		);`,
		`CREATE TABLE IF NOT EXISTS rag_chunks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			document_id INTEGER NOT NULL,
			project_id INTEGER NOT NULL,
			chunk_index INTEGER,
			content TEXT,
			embedding BLOB,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (document_id) REFERENCES rag_documents(id),
			FOREIGN KEY (project_id) REFERENCES projects(id)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_notes_project ON notes(project_id);`,
		`CREATE INDEX IF NOT EXISTS idx_chunks_project ON rag_chunks(project_id);`,
	}

	for _, stmt := range stmts {
		if _, err := d.conn.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}

	return nil
}

func (d *Database) ensureProject(ctx context.Context, name string) (int64, error) {
	if name == "" {
		return 0, errors.New("project name required")
	}

	if id, err := d.getProjectID(ctx, name); err == nil {
		return id, nil
	}

	res, err := d.conn.ExecContext(ctx, `INSERT INTO projects (name) VALUES (?)`, name)
	if err != nil {
		return 0, fmt.Errorf("insert project: %w", err)
	}
	return res.LastInsertId()
}

func (d *Database) getProjectID(ctx context.Context, name string) (int64, error) {
	var id int64
	err := d.conn.QueryRowContext(ctx, `SELECT id FROM projects WHERE name = ?`, name).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// InsertNote stores a note and returns its new ID.
func (d *Database) InsertNote(ctx context.Context, note models.Note) (int64, error) {
	projectID, err := d.ensureProject(ctx, note.Project)
	if err != nil {
		return 0, err
	}

	tagsJSON, err := json.Marshal(note.Tags)
	if err != nil {
		return 0, fmt.Errorf("marshal tags: %w", err)
	}

	res, err := d.conn.ExecContext(ctx, `
		INSERT INTO notes (project_id, title, content, tags) VALUES (?, ?, ?, ?)`,
		projectID, note.Title, note.Content, string(tagsJSON))
	if err != nil {
		return 0, fmt.Errorf("insert note: %w", err)
	}
	return res.LastInsertId()
}

// SearchNotes performs a LIKE search across title and content for a project.
func (d *Database) SearchNotes(ctx context.Context, project, query string) ([]models.Note, error) {
	projectID, err := d.getProjectID(ctx, project)
	if err == sql.ErrNoRows {
		return []models.Note{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("project lookup: %w", err)
	}

	pattern := "%" + query + "%"

	rows, err := d.conn.QueryContext(ctx, `
		SELECT n.id, p.name, n.title, n.content, n.tags, n.created_at
		FROM notes n
		JOIN projects p ON p.id = n.project_id
		WHERE n.project_id = ? AND (n.title LIKE ? OR n.content LIKE ? OR ? = '')
		ORDER BY n.created_at DESC`, projectID, pattern, pattern, query)
	if err != nil {
		return nil, fmt.Errorf("search notes: %w", err)
	}
	defer rows.Close()

	var results []models.Note
	for rows.Next() {
		var n models.Note
		var tagsRaw string
		if err := rows.Scan(&n.ID, &n.Project, &n.Title, &n.Content, &tagsRaw, &n.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan note: %w", err)
		}
		if tagsRaw != "" {
			_ = json.Unmarshal([]byte(tagsRaw), &n.Tags)
		}
		results = append(results, n)
	}

	return results, nil
}

// InsertRAGDocument stores a document and its chunks, returning the document ID.
func (d *Database) InsertRAGDocument(ctx context.Context, doc models.RagDocument, chunks []models.RagChunk) (int64, error) {
	projectID, err := d.ensureProject(ctx, doc.Project)
	if err != nil {
		return 0, err
	}

	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		INSERT INTO rag_documents (project_id, title, content) VALUES (?, ?, ?)`, projectID, doc.Title, doc.Content)
	if err != nil {
		return 0, fmt.Errorf("insert doc: %w", err)
	}
	docID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("doc id: %w", err)
	}

	for _, chunk := range chunks {
		blob, err := float32ToBytes(chunk.Embedding)
		if err != nil {
			return 0, fmt.Errorf("encode embedding: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO rag_chunks (document_id, project_id, chunk_index, content, embedding)
			VALUES (?, ?, ?, ?, ?)`, docID, projectID, chunk.Index, chunk.Content, blob); err != nil {
			return 0, fmt.Errorf("insert chunk: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}

	return docID, nil
}

// GetChunks returns all chunks for a project (or all if project empty).
func (d *Database) GetChunks(ctx context.Context, project string) ([]models.RagChunk, error) {
	var rows *sql.Rows
	var err error

	if project == "" {
		rows, err = d.conn.QueryContext(ctx, `
			SELECT c.id, c.document_id, p.name, c.chunk_index, c.content, c.embedding, c.created_at
			FROM rag_chunks c
			JOIN projects p ON p.id = c.project_id`)
	} else {
		projectID, perr := d.getProjectID(ctx, project)
		if perr == sql.ErrNoRows {
			return []models.RagChunk{}, nil
		}
		if perr != nil {
			return nil, fmt.Errorf("project lookup: %w", perr)
		}
		rows, err = d.conn.QueryContext(ctx, `
			SELECT c.id, c.document_id, p.name, c.chunk_index, c.content, c.embedding, c.created_at
			FROM rag_chunks c
			JOIN projects p ON p.id = c.project_id
			WHERE c.project_id = ?`, projectID)
	}

	if err != nil {
		return nil, fmt.Errorf("get chunks: %w", err)
	}
	defer rows.Close()

	var chunks []models.RagChunk
	for rows.Next() {
		var chunk models.RagChunk
		var blob []byte
		if err := rows.Scan(&chunk.ID, &chunk.DocumentID, &chunk.Project, &chunk.Index, &chunk.Content, &blob, &chunk.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan chunk: %w", err)
		}

		vec, err := bytesToFloat32(blob)
		if err != nil {
			return nil, fmt.Errorf("decode embedding: %w", err)
		}
		chunk.Embedding = vec
		chunks = append(chunks, chunk)
	}

	return chunks, nil
}

func float32ToBytes(vec []float32) ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := binary.Write(buf, binary.LittleEndian, vec); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func bytesToFloat32(data []byte) ([]float32, error) {
	if len(data)%4 != 0 {
		return nil, fmt.Errorf("invalid embedding length: %d", len(data))
	}
	vec := make([]float32, len(data)/4)
	if err := binary.Read(bytes.NewReader(data), binary.LittleEndian, &vec); err != nil {
		return nil, err
	}
	return vec, nil
}
