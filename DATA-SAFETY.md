# Data safety rules

## Never change a storage path without migrating the data

On 2025-11-20 the database moved from `./models.db` to `/data/models.db` during Docker work. The new volume mount hid the old file, and that data was lost.

1. **Choose a storage path once and keep it.** If it must change, add a startup step that copies the old data to the new place first.
2. **Test that data survives a rebuild.** Run `docker compose down`, then `up`, and check the deck is still there before calling a change done.
3. **A volume mount hides whatever was at that path.** Back up before changing one.
4. **Use absolute paths for stored data.** Relative paths break when the working directory or mounts change.

## Docker volume renames

On 2026-11-27 the Docker volume was renamed from `llm-reviewer_model-data` to `shuffllm_model-data` for the ShuffLLM rename. The app can't reach another volume, so the move is by hand, with the old container stopped:

```bash
docker compose stop                       # in the old folder
docker run --rm -v llm-reviewer_model-data:/from:ro -v shuffllm_model-data:/to alpine cp -a /from/. /to/
docker compose up -d                      # in the new folder
```

The old volume stays until the new deck has been checked. The data folder outside Docker moves by itself on first start (`legacyDirNames` in main.go).

Migration pattern:

```go
// At startup: if the old file exists, copy it to the new path once
oldPath := "./models.db"
newPath := "/data/models.db"
if _, err := os.Stat(oldPath); err == nil {
    data, _ := os.ReadFile(oldPath)
    os.WriteFile(newPath, data, 0600)
    os.Rename(oldPath, oldPath+".migrated")
}
```
