# Docker Setup

## Voraussetzungen
- Docker und Docker Compose installiert
- Ollama lokal auf dem Host unter `http://localhost:11434` (Container greifen via `host.docker.internal` darauf zu)

## Stack starten
```sh
docker compose up --build
```

## Healthcheck testen
```sh
curl http://localhost:8081/healthz
```

## n8n öffnen
- Browser: http://localhost:5678
- Login laut `docker-compose.yml` (Basic Auth) setzen/ändern wie benötigt

## Hinweise
- Die SQLite-Dateien liegen außerhalb der Container in `./data/memory` (API) bzw. `./data/n8n` (n8n).
- Ollama sollte aus Performance-Gründen auf dem Host laufen. Die API nutzt `host.docker.internal`, damit der Container darauf zugreifen kann.
