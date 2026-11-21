# Project context for llm-reviewer

## Data Safety (CRITICAL)
- Docker: DB at `/data/models.db` in volume `llm-reviewer_model-data` (pinned name)
- Native binary: DB in the OS user data dir (`~/.local/share/llm-deckbuilder/` on Linux; auto-migrated from the old `llm-model-deck/` name); `DB_DIR` overrides
- **NEVER change the storage path** without writing a migration that copies old data first
- Always test: `docker compose down → up → verify data still there` before declaring changes done
- See DATA-SAFETY.md for full rules

## Quick commands
```bash
docker compose up --build    # Start
docker compose restart       # Restart (data persists)
curl -X POST http://localhost:9876/api/models ...  # Add model via API
```
