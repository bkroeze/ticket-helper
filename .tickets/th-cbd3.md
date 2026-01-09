---
id: th-cbd3
status: closed
deps: [th-9384, th-c96b]
links: []
created: 2026-01-08T23:58:52Z
type: task
priority: 2
assignee: 0xBigBee
---
# Implement tkh unlink command

Usage: tkh unlink <id>. Shows picklist of currently linked tickets (from tk show). Calls tk unlink <id> <selected-id>.


## Notes

**2026-01-09T00:06:04Z**

Created cmd/unlink.go. Shows picklist of currently linked tickets (fetched via tk.Show). Uses tk.Unlink().
