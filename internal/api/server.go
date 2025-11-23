package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"memory-api/internal/db"
	"memory-api/internal/models"
	"memory-api/internal/rag"
)

// Server bundles the router and dependencies.
type Server struct {
	Router   *gin.Engine
	db       *db.Database
	embedded *rag.Client
}

// NewServer wires routes with the given dependencies.
func NewServer(database *db.Database, embedder *rag.Client) *Server {
	r := gin.Default()
	s := &Server{Router: r, db: database, embedded: embedder}

	r.GET("/healthz", s.handleHealth)
	r.POST("/v1/notes", s.handleCreateNote)
	r.GET("/v1/notes", s.handleSearchNotes)
	r.POST("/v1/rag/documents", s.handleCreateRAGDocument)
	r.POST("/v1/rag/search", s.handleRAGSearch)

	return s
}

func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (s *Server) handleCreateNote(c *gin.Context) {
	var req struct {
		Project string   `json:"project"`
		Title   string   `json:"title"`
		Content string   `json:"content"`
		Tags    []string `json:"tags"`
	}
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if req.Project == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project is required"})
		return
	}

	note := models.Note{Project: req.Project, Title: req.Title, Content: req.Content, Tags: req.Tags}
	id, err := s.db.InsertNote(c.Request.Context(), note)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	note.ID = id
	c.JSON(http.StatusCreated, note)
}

func (s *Server) handleSearchNotes(c *gin.Context) {
	project := c.Query("project")
	query := c.Query("query")
	if project == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project is required"})
		return
	}

	notes, err := s.db.SearchNotes(c.Request.Context(), project, query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": notes})
}

func (s *Server) handleCreateRAGDocument(c *gin.Context) {
	var req struct {
		Project string `json:"project"`
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if req.Project == "" || req.Content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project and content are required"})
		return
	}

	chunksText := rag.ChunkText(req.Content, 400)
	var chunks []models.RagChunk
	for idx, chunkText := range chunksText {
		vec, err := s.embedded.GetEmbedding(c.Request.Context(), chunkText)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		chunks = append(chunks, models.RagChunk{
			Project:   req.Project,
			Index:     idx,
			Content:   chunkText,
			Embedding: vec,
		})
	}

	doc := models.RagDocument{Project: req.Project, Title: req.Title, Content: req.Content}
	docID, err := s.db.InsertRAGDocument(c.Request.Context(), doc, chunks)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"document_id": docID, "chunks": len(chunks)})
}

func (s *Server) handleRAGSearch(c *gin.Context) {
	var req struct {
		Project string `json:"project"`
		Query   string `json:"query"`
		TopK    int    `json:"top_k"`
	}
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if req.Query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query is required"})
		return
	}

	queryVec, err := s.embedded.GetEmbedding(c.Request.Context(), req.Query)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	chunks, err := s.db.GetChunks(c.Request.Context(), req.Project)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	results := rag.RankBySimilarity(chunks, queryVec, req.TopK)
	c.JSON(http.StatusOK, gin.H{"results": results})
}
