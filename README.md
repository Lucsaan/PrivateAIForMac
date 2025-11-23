# Private KI – Installations- und Projekt-Dokumentation

Diese Datei dient als zentrale Dokumentation für das Private-KI-Projekt (VS Code + Ollama + Memory + Orchestrator). Sie wird laufend erweitert, während wir im Chat am System arbeiten.

---

## 1. Ziel des Projekts

Dieses Projekt soll ein vollständig lokales, datenschutzkonformes KI-System für VS Code bereitstellen. Es soll ähnlich wie GitHub Copilot/Codex funktionieren, jedoch ohne Cloud und mit optionalen Langzeiterinnerungen.

---

## 2. Architekturüberblick

### 2.1 High-Level Übersicht

```text
+-----------------------------+         +---------------------------+
|         VS Code             |         |        (optional)         |
|  - Continue Extension       |  HTTP   |    n8n Orchestrator       |
|  - lokale Plugins / Tools   +-------> +---------------------------+
|                             |         | - Workflows / Automatis. |
+--------------+--------------+         | - Routing zwischen KI     |
               |                        |   & Tools                 |
               |                        +---------------------------+
               |                                   ^
               v                                   |
+-----------------------------+         +---------+-----------------+
|           API-Layer         |  HTTP   |  SQLite Memory Engine    |
|  (Node oder Go Service)     +-------> |  (lokale DB + API)       |
|                             |         |                           |
+--------------+--------------+         +---------------------------+
               |
               | HTTP / gRPC
               v
+-----------------------------+
|           Ollama            |
|  - Coding-Modelle           |
|  - evtl. Spezialisten       |
+-----------------------------+
```

### 2.2 Komponentenrollen

* **VS Code + Continue**

  * Bietet die IDE-Integration (Inline-Suggestions, Chat, Refactoring).
  * Spricht bevorzugt direkt mit dem lokalen **API-Layer**, nicht mit der Cloud.
  * Gibt Workspace-Kontext (Dateien, Auszüge, Struktur) an die KI weiter.

* **API-Layer (Node/Go)**

  * Zentrale „Eintrittsstelle“ für alle KI-Anfragen.
  * Übernimmt:

    * Routing zu Ollama (z. B. `/completion`, `/chat`).
    * Zugriff auf die **SQLite-Memory-Engine** (Lesen/Schreiben von Projektwissen).
    * Optional Kommunikation mit **n8n** (Workflows, Tools, Spezialisten).
  * Vorteil: VS Code muss nur einen lokalen Endpoint kennen (`http://localhost:<port>`).

* **Ollama**

  * Hält die lokalen LLMs bereit (z. B. `deepseek-coder`, `qwen-coder`, `llama-3-*`).
  * Der API-Layer übersetzt Anfragen von VS Code in Ollama-Requests.
  * Später möglich: mehrere Modelle, Auswahl je nach Use-Case (MoE-ähnlich).

* **SQLite-Memory-Engine**

  * Persistente Speicherung von:

    * Projektwissen (z. B. „Dieses Repo nutzt Next.js + Go-Backend“).
    * Modul-Beziehungen (z. B. „Datei X hängt von Y ab“).
    * TODOs, Entscheidungen, Learnings.
  * Zugriff nur lokal, z. B. via REST (`/memory/query`, `/memory/add`, `/memory/context`).
  * Kann sowohl vom API-Layer als auch von n8n genutzt werden.

* **n8n (optional)**

  * Orchestriert komplexere Workflows:

    * z. B. „Wenn Datei geändert und Commit erfolgt, erstelle automatisch Summary im Memory“.
    * Modell-Routing: „Nutze Modell A für Refactoring, Modell B für Tests“.
  * Kann als zusätzlicher „Agenten-Layer“ dienen.

### 2.3 Deployment-Varianten

* **Variante A: Reines macOS-Setup (Dev-Phase)**

  * Ollama: nativ auf macOS (wegen GPU/Performance).
  * API-Layer: lokal (Node/Go Binary oder `npm run dev`).
  * SQLite: lokale Datei (z. B. `~/.private-ki/memory.db`).
  * n8n: optional als Docker-Container oder lokal.

* **Variante B: Docker-Compose-Stack (später)**

  * `api`-Service (Node/Go) im Container.
  * `memory`-Service + SQLite (entweder im gleichen Container wie API oder separater Service).
  * `n8n` als eigener Service.
  * Ollama: entweder weiterhin nativ oder eigener Container, je nach GPU-Unterstützung.

---

## 3. Setup-Schritte – Lokales Dev-Setup (macOS)

### 3.1 Voraussetzungen

* macOS (Intel oder Apple Silicon)
* Homebrew installiert (optional, aber empfohlen)
* VS Code installiert

### 3.2 Ollama installieren

**Variante A – Offizielle App**

1. Website öffnen: [https://ollama.com](https://ollama.com)
2. "Download for macOS" → DMG in `Programme` ziehen.
3. Ollama einmal starten.
4. Test im Terminal:

   ```bash
   ollama --version
   ollama list
   ```

**Variante B – Homebrew**

```bash
brew install ollama
ollama serve   # falls der Dienst nicht automatisch startet
ollama list
```

Wenn kein Fehler kommt, läuft Ollama.

### 3.3 Arbeiten mit 4‑Bit‑Modellen (q4_K_M)

Im Video werden 4‑Bit‑Modelle mit Profil **„4 K_M“** als Sweet-Spot erklärt:

* gute Qualität
* relativ wenig VRAM-/RAM-Verbrauch
* ideal für Coding auf normalen Rechnern.

In Ollama entspricht das im Prinzip den **q4_*****-Quantisierungen**. Viele offiziellen Modelle sind bereits in einem ähnlichen 4‑Bit-Profil quantisiert.

Empfohlene Startmodelle für Coding:

* Allgemeiner Coding-/Chat-Assistent (8B):

  ```bash
  ollama pull llama3.1:8b
  ```
* Coder-Modell (7B, stärker Code-fokussiert – Name kann leicht variieren):

  ```bash
  # Beispiel – wird später ggf. konkretisiert/an dein Setup angepasst
  ollama pull qwen2.5-coder:7b
  ```
* Kleines, schnelles Helfer-Modell (3B):

  ```bash
  ollama pull llama3.2:3b
  ```

> Hinweis: Wenn ein Modell explizite Varianten wie `:q4_K_M` anbietet, kannst du genau diese Tags verwenden, z. B. `llama3.1:8b-instruct-q4_K_M`. Das ist dann direkt das im Video empfohlene Profil.

Testlauf eines Modells:

```bash
ollama run llama3.1:8b
```

Dann im REPL z. B. eingeben:

```text
Schreibe eine kleine Go-Funktion, die eine Datei Zeile für Zeile einliest.
```

---

## 3.4 Installierte Ollama-Modelle (aktueller Stand)

Derzeit lokal installiert und einsatzbereit:

* **qwen2.5-coder:7b** (≈4.7 GB)

  * Hauptmodell für Programmierung (Refactoring, Codeanalyse, Vervollständigung)
  * Schnell, effizient, sehr gute Ergebnisse für Coding

* **llama3.1:8b** (≈4.9 GB)

  * Generalist für Architektur, Erklärungen, technische Diskussionen
  * Gute Qualität bei Reasoning und allgemeinsprachlichen Aufgaben

* **nomic-embed-text****:latest** (≈274 MB)

  * Embedding-Modell für spätere Memory-/RAG-Funktionen
  * Wird von der geplanten SQLite Memory Engine genutzt

Diese drei Modelle bilden das Basis-Setup für das Private-KI-Projekt. Weitere Modelle (z. B. Text-/Language-Agent) können später ergänzt werden.

---

## 3.5 Agenten-Setup (logische Rollen)

Für den späteren Orchestrator (n8n) und/oder die Memory-API werden folgende Agentenrollen vorgesehen:

* **Coding-Agent**

  * Primärmodell: `qwen2.5-coder:7b`
  * Aufgabe: Code-Vervollständigung, Refactoring, Tests generieren, Erklärungen zu Code

* **Analyse-/Architektur-Agent**

  * Modell: `llama3.1:8b`
  * Aufgabe: Architekturentscheidungen, technische Konzepte erklären, Design-Diskussionen

* **Language-/Text-Agent**

  * Modell: `phi-4-multilingual:14b`
  * Aufgabe: Dokumentationen, Marketingtexte, Umformulierungen, stilistisch saubere deutsche Texte

* **Mini-/Utility-Agent**

  * Modell: `llama3.2:3b`
  * Aufgabe: schnelle Kurzantworten, Routing-Entscheidungen (z. B. „Welcher Agent ist zuständig?“), kleine Hilfsaufgaben

* **(Später) Memory-/RAG-Agent**

  * Modelle: `nomic-embed-text` + eines der Chatmodelle
  * Aufgabe: Projektwissen in SQLite + Vektorindex, Kontextabruf für Codebasen und Doku.

Diese Rollen sind konzeptionell und werden später in n8n-Workflows bzw. in der Memory-API umgesetzt.

---

## 3.6 Continue-Setup (VS Code)

### 3.6.0 Tastenkombination für "Add to Chat" (markierten Code als Kontext hinzufügen)

Für das Hinzufügen des markierten Codes in den Continue-Chat wird folgende Tastenkombination eingerichtet:

In `keybindings.json` eintragen:

```json
{
  "key": "cmd+shift+l",
  "command": "continue.addToChat",
  "when": "editorTextFocus"
}
```

Damit kann durch Markieren eines Codeblocks und Drücken von **Cmd + Shift + L** der ausgewählte Code automatisch in den Continue-Chat übernommen werden.

---

## 3.6 Continue-Setup (VS Code)

### 3.6.1 Installation

* VS Code Extension „Continue“ aus dem VS Code Marketplace installieren.
* Nach der Installation: Seitliches Continue-Panel in VS Code öffnen.
* Option „Or, configure your own models“ wählen, um eine lokale Konfiguration zu nutzen (kein Continue Hub nötig).

### 3.6.2 Konfiguration (`~/.continue/config.yaml`)

Aktueller Stand der lokalen Konfiguration:

```yaml
name: Local Config
version: 1.0.0
schema: v1

models:
  - name: Qwen2.5 Coder 7B
    provider: ollama
    model: qwen2.5-coder:7b
    roles:
      - autocomplete
      - chat
      - edit
      - apply
    extra:
      temperature: 0.1

  - name: Llama 3.1 8B (General)
    provider: ollama
    model: llama3.1:8b
    roles:
      - chat
      - edit

  - name: Mini Embed Model
    provider: ollama
    model: nomic-embed-text:latest
    roles:
      - embed

systemMessage: >
  Du antwortest standardmäßig auf Deutsch.
  Du bist ein privater, lokaler KI-Coding-Assistent.
  Verwende klare, präzise Sprache.
```

### 3.6.3 Erste Nutzung / Test

1. In VS Code das Continue-Panel öffnen.
2. Oben das Modell **„Qwen2.5 Coder 7B“** auswählen.
3. Testprompt im Chat eingeben, z. B.:

   * „Schreibe eine kleine Go-Funktion, die eine Datei Zeile für Zeile einliest.“
4. Wenn eine Antwort kommt, ist die Verbindung zu Ollama korrekt.
5. Optional: In einer Code-Datei Cursor positionieren und einen Refactor-/Erklär-Prompt benutzen (z. B. „Erkläre diesen Code auf Deutsch“).

---

## 3.7 Continue Slash-Commands (Custom Commands)

Folgende benutzerdefinierte Commands können in der Continue-Konfiguration (`config.yaml`) hinterlegt werden, um typische Entwicklungsaufgaben schnell auszuführen. Die Commands nutzen automatisch den markierten Code (über **Cmd + Shift + L** in den Chat übernommen).

### 3.7.1 Beispiel-Commands für Refactoring, Dokumentation, Tests & Analyse

```yaml
commands:
  - name: refactor
    description: "Refaktoriere den markierten Code"
    prompt: |
      Refaktoriere den folgenden Code. Verbessere Lesbarkeit, Struktur und Effizienz.
      Erkläre kurz die Änderungen. Gib nur den verbesserten Code zurück.

  - name: fix
    description: "Behebe Fehler im markierten Code"
    prompt: |
      Identifiziere Probleme oder Fehler im folgenden Code und behebe sie.
      Erkläre kurz deine Änderungen. Gib danach nur den korrigierten Code aus.

  - name: doc
    description: "Schreibe Dokumentation für den markierten Code"
    prompt: |
      Schreibe eine ausführliche technische Dokumentation auf Deutsch für den folgenden Code.
      Erkläre Zweck, Parameter, Rückgabewerte und mögliche Randfälle.

  - name: test
    description: "Erstelle Unit Tests für markierten Code"
    prompt: |
      Schreibe passende Unit Tests für den folgenden Code.
      Verwende Best Practices des jeweiligen Frameworks.

  - name: explain
    description: "Erkläre den markierten Code"
    prompt: |
      Erkläre diesen Code Schritt für Schritt auf Deutsch.
      Beschreibe, was jede Funktion und jeder Abschnitt macht.

  - name: review
    description: "Code Review für markierten Code"
    prompt: |
      Führe ein strukturiertes Code Review durch.
      Erkenne Risiken, Anti-Patterns und Verbesserungsmöglichkeiten.
      Gib Vorschläge und optional Beispielcode.

  - name: summarize
    description: "Fasse Code oder Text kurz zusammen"
    prompt: |
      Fasse den folgenden Inhalt prägnant zusammen. Gib die wichtigsten Punkte in Stichpunkten wieder.
```

### 3.7.2 Verwendung in Continue

1. Code markieren.
2. **Cmd + Shift + L** drücken (markierten Code ins Chatfenster übernehmen).
3. Im Continue-Chat einen der Commands eingeben, z. B.:

   ```
   /refactor
   ```
4. Enter → Continue führt das passende Modell + Prompt aus.

---

## 4. Offene Aufgaben

* Architekturdiagramm erstellen
* docker-compose Grundstruktur
* API-Design Memory Engine
* Modell-Empfehlungen für Coding

---

## 5. Notizen & Learnings

Hier werden spätere Erkenntnisse, Workarounds oder Probleme dokumentiert.

*(Wird fortlaufend ergänzt.)*
