---
id: th-d06b
status: closed
deps: [th-9384, th-c96b]
links: []
created: 2026-01-08T23:58:53Z
type: task
priority: 2
assignee: 0xBigBee
---
# Implement tkh undep command

Usage: tkh undep <id>. Shows picklist of current dependencies (from tk show). Calls tk undep <id> <selected-dep-id>.


## Notes

**2026-01-09T00:06:36Z**

Created cmd/undep.go. Shows picklist of current deps (fetched via tk.Show). Uses tk.Undep().
