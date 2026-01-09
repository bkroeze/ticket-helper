---
id: th-e39a
status: closed
deps: [th-9384, th-c96b]
links: []
created: 2026-01-08T23:58:51Z
type: task
priority: 2
assignee: 0xBigBee
---
# Implement tkh dep command

Usage: tkh dep <id>. Shows picklist of non-closed tickets (excluding id itself). Calls tk dep <id> <selected-dep-id>.


## Notes

**2026-01-09T00:05:04Z**

Created cmd/dep.go. Shows picklist of non-closed tickets (excluding self). Uses tk.Dep().
