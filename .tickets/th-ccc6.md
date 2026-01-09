---
id: th-ccc6
status: closed
deps: [th-9384, th-c96b]
links: []
created: 2026-01-08T23:58:51Z
type: task
priority: 2
assignee: 0xBigBee
---
# Implement tkh link command

Usage: tkh link <id>. Shows multi-select picklist of non-closed tickets. Calls tk link <id> <selected-ids...>.


## Notes

**2026-01-09T00:05:33Z**

Created cmd/link.go. Multi-select picklist. Uses tk.Link().
