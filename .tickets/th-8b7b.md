---
id: th-8b7b
status: closed
deps: []
links: []
created: 2026-01-09T00:33:03Z
type: task
priority: 1
assignee: 0xBigBee
---
# add version (1.0)

add a --version command which shows the current version (1.0), make this configurable


## Notes

**2026-01-09T00:35:14Z**

Added version command: cmd/version.go + Version var in cmd/root.go. Configurable via ldflags: -X github.com/ticket-helpers/tkh/cmd.Version=X.Y.Z
