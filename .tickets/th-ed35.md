---
id: th-ed35
status: closed
deps: [th-0223]
links: []
created: 2026-01-08T23:58:56Z
type: task
priority: 2
assignee: 0xBigBee
---
# Implement tkh type command

Usage: tkh type <id> [type]. If type not given, prompt with picklist (bug|feature|task|epic|chore). Update ticket type via tk edit or direct file manipulation.


## Notes

**2026-01-09T00:04:08Z**

Created cmd/type.go. Reuses updateTicketField from pri.go. Prompts for type (bug|feature|task|epic|chore) if not given.
