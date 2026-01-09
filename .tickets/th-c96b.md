---
id: th-c96b
status: closed
deps: [th-0223]
links: []
created: 2026-01-08T23:58:41Z
type: task
priority: 1
assignee: 0xBigBee
---
# Create promptui picklist helper

Reusable function to display ticket picklist using promptui. Input: list of tickets (id + title). Output: selected ticket ID(s). Support single and multi-select modes.


## Notes

**2026-01-09T00:02:48Z**

Created internal/prompt package with: SelectTicket() (single-select), SelectMultipleTickets() (multi-select with toggle), SelectFromStrings(), PromptString(), PromptStringOptional(). All use promptui with search support.
