package rtk

import (
	"context"
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v7/sdk/cliproxy"
)

// ShellCommandHook wraps shell commands with RTK compression.
type ShellCommandHook struct {
	enabled bool
}

// NewShellCommandHook creates a hook that compresses shell output.
func NewShellCommandHook(enabled bool) *ShellCommandHook {
	return &ShellCommandHook{enabled: enabled}
}

// RewriteCommand checks if command should be routed through RTK.
// Returns modified command args if RTK is enabled and command is in the filter list.
func (h *ShellCommandHook) RewriteCommand(ctx context.Context, originalCmd string, args []string) ([]string, bool) {
	if !h.enabled || ctx == nil {
		return args, false
	}

	cmdLower := strings.ToLower(strings.TrimSpace(originalCmd))
	switch cmdLower {
	case "git", "cargo", "npm", "yarn", "pnpm", "pytest", "go", "dotnet":
		return args, true
	default:
		return args, false
	}
}

// CompressOutput wraps the base CompressOutput with context.
func (h *ShellCommandHook) CompressOutput(cmd string, args ...string) (string, error) {
	if !h.enabled {
		return "", nil
	}
	return CompressOutput(cmd, args...)
}

// RegisterHooks registers RTK compression hooks with the CLIProxyAPI service.
func RegisterHooks(enabled bool) {
	hook := NewShellCommandHook(enabled)
	cliproxy.RegisterShellHook(hook)
}