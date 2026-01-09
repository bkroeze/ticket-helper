# Ticker Helpers

Scripts to enhance the  [ticket](https://github.com/wedow/ticket) cli ticketing system.

## Scripts

Entrypoint:

"tkh"

### Commands

- `tkh create`
  - as `tk create`, but prompts for missing elements
- `tkh dep <id>`
  - as `tk dep <id> <dep-id>` but prompts for <dep-id> using a picklist of non-closed tickets with titles
- `tkh link <id>`
  - as `tk link <id> <id> [id...]` but prompts for one or more ids to link using a picklist as with thk dep
- `tkh unlink <id>` presents a picklist of ids with titles that are currently linked and thus targets for unlinking
- `tkh undep <id>` presents a picklist of ids currently listed as dependencies, and removes the selected dependency
- `tkh pri <id> <pri>` change priority to pri, prompts for pri if not given
- `tkh type <id> <type>` change type to type, prompts for type if not given

## Language

Golang, using promptui for picklists, and cobra for the command management.

## Usage notes

If the command is complete, e.g. `tkh pri tk-123 1`, then no interactive prompt is needed.

## TK Reference

tk - minimal ticket system with dependency tracking

Usage: tk <command> [args]

Commands:
  create [title] [options] Create ticket, prints ID
    -d, --description      Description text
    --design               Design notes
    --acceptance           Acceptance criteria
    -t, --type             Type (bug|feature|task|epic|chore) [default: task]
    -p, --priority         Priority 0-4, 0=highest [default: 2]
    -a, --assignee         Assignee
    --external-ref         External reference (e.g., gh-123, JIRA-456)
    --parent               Parent ticket ID
  start <id>               Set status to in_progress
  close <id>               Set status to closed
  reopen <id>              Set status to open
  status <id> <status>     Update status (open|in_progress|closed)
  dep <id> <dep-id>        Add dependency (id depends on dep-id)
  dep tree [--full] <id>   Show dependency tree (--full disables dedup)
  undep <id> <dep-id>      Remove dependency
  link <id> <id> [id...]   Link tickets together (symmetric)
  unlink <id> <target-id>  Remove link between tickets
  ls [--status=X]          List tickets
  ready                    List open/in-progress tickets with deps resolved
  blocked                  List open/in-progress tickets with unresolved deps
  closed [--limit=N]       List recently closed tickets (default 20, by mtime)
  show <id>                Display ticket
  edit <id>                Open ticket in $EDITOR
  add-note <id> [text]     Append timestamped note (or pipe via stdin)
  query [jq-filter]        Output tickets as JSON, optionally filtered
  migrate-beads            Import tickets from .beads/issues.jsonl

Tickets stored as markdown files in .tickets/
Supports partial ID matching (e.g., 'tk show 5c4' matches 'nw-5c46')