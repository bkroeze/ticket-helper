# Ticket Helper

Copyright 2026 Bruce Kroeze, [MIT license](./LICENSE).

A script to enhance the  [ticket](https://github.com/wedow/ticket) cli ticketing system.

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

## Installation

### Prerequisites

- Go 1.21 or later
- The [ticket](https://github.com/wedow/ticket) CLI system installed and configured

### Install via Go

```bash
go install github.com/0xbeedao/ticket-helper@latest
```

This will install the `tkh` binary to your `$GOPATH/bin` directory (or `$HOME/go/bin` by default). Make sure this directory is in your `PATH`.

### Build from Source

1. Clone the repository:
```bash
git clone https://github.com/0xbeedao/ticket-helper.git
cd ticket-helper
```

2. Build the binary:
```bash
go build -o tkh .
```

Or using [just](https://github.com/casey/just) (if installed):
```bash
just build
```

3. Move the `tkh` binary to a directory in your `PATH`, for example:
```bash
sudo mv tkh /usr/local/bin/
```
