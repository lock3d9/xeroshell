# XeroShell

a lightweight shell for Windows and Linux.

## Features

- Built-in commands
- External command execution
- Command history with timestamps
- Dynamic TAB completion
- Custom error handling

## Requirements

- [Go](https://go.dev/dl/) (version specified in `go.mod`)
- [Git](https://git-scm.com/downloads) (optional, for cloning)

## Build

Download dependencies:

```bash
go mod download
```

### Windows

```powershell
go build -o xeroshell.exe .
.\xeroshell.exe
```

### Linux

```bash
go build -o xeroshell .
./xeroshell
```

## Dependencies

- [readline](https://github.com/chzyer/readline)

Dependencies are downloaded automatically by Go.

## Status

Early development (v0.0.1). May contain bugs.
Linux support is not yet tested.
