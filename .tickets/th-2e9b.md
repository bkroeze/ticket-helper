---
id: th-2e9b
status: closed
deps: [th-0223]
links: []
created: 2026-01-08T23:58:48Z
type: task
priority: 2
assignee: 0xBigBee
---
# Implement tkh create command

Interactive create command. Prompts for: title (required), description, type (picklist), priority (picklist 0-4), assignee. Calls tk create with collected values.


## Notes

**2026-01-09T00:04:38Z**

Created cmd/create.go. Interactive prompts for title (required), description, type, priority, assignee. Uses tk.Create().
