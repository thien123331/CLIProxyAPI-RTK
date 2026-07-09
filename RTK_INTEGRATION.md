# RTK Integration for CLIProxyAPI

## Overview
Integrates rtk.exe binary for automatic CLI output compression (60-90% token reduction).

## Files Added
- `internal/rtk/rtk.go` - Embedded RTK binary execution
- `internal/rtk/hooks.go` - Shell command hook interface
- `internal/rtk/rtk.exe` - RTK binary (8.9MB)

## Changes
- `cmd/server/main.go` - Initialize RTK shell hook on startup
- `sdk/cliproxy/types.go` - Added ShellHook interface and global registration

## Usage
RTK hooks are automatically registered. Commands `git`, `npm`, `cargo`, `go`, `dotnet` will be compressed.

## Tested Commands
```bash
rtk git status
rtk npm ls
rtk cargo build
```

## Upload Instructions
Apply patch:
```bash
git apply rtk-integration.patch
```

Or copy files manually from `internal/rtk/` directory.