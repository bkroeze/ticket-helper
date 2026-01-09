---
id: th-69bc
status: closed
deps: [th-0223]
links: []
created: 2026-01-08T23:58:55Z
type: task
priority: 2
assignee: 0xBigBee
---
# Implement tkh pri command

Usage: tkh pri <id> [pri]. If pri not given, prompt with picklist 0-4. Update ticket priority via tk edit or direct file manipulation.


## Notes

**2026-01-09T00:03:38Z**

Created cmd/pri.go. Uses direct file manipulation to update priority in frontmatter. Includes prompt for priority 0-4 if not given.
