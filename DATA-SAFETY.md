# ⚠️ Data Safety Rules

## NEVER change storage paths without migrating data first

**Lesson learned 2025-11-20:** Changed DB path from `./models.db` → `/data/models.db` during Docker development. The old data lived at a path hidden by the new volume mount and was permanently lost.

### Rules going forward:
1. **Pick a storage path once, document it, never change it** — if you must change it, write a migration step that copies old data to the new location before the first startup
2. **Always test data persistence across rebuilds** — `docker compose down → docker compose up → verify data still there` before declaring something "done"
3. **Volume mounts hide existing files** — if you change a volume mount point, any data at the old path is invisible and effectively lost unless you back it up first
4. **Use absolute paths for persistent storage** — relative paths (`./models.db`) break when working directories or volume mounts change

### Migration pattern (if you MUST change a path):
```go
// At startup: check old location, copy to new if exists
oldPath := "./models.db"
newPath := "/data/models.db"
if _, err := os.Stat(oldPath); err == nil {
    data, _ := os.ReadFile(oldPath)
    os.WriteFile(newPath, data, 0644)
    os.Rename(oldPath, oldPath+".migrated") // mark as migrated
}
```
