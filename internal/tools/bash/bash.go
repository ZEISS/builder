package bash

import (
	"sync"
	"time"
)

const rmRFSlash = "rm -rf /"

// safeModeBlocklist contains substring patterns that are blocked when safe mode is enabled.
var safeModeBlocklist = []string{
	rmRFSlash,
	"rm -fr /",
	"dd if=",
	"mkfs",
	":(){ :|:",
	"> /dev/sd",
	"> /dev/hd",
	"> /dev/nvme",
	"chmod 777 /",
	"| bash",
	"| sh",
}

// Input represents the input for the bash_tool.
type Input struct {
	// Command is the bash command to execute.
	Command string `json:"command" jsonschema:"description=The command to execute."`
	// Description is a clear, concise command description (5-10 words).
	Description string `json:"description,omitempty" jsonschema:"description=Clear, concise command description (5-10 words)."`
	// Timeout is the optional timeout in milliseconds (max 600000 for a foreground command).
	Timeout int `json:"timeout,omitempty" jsonschema:"description=Optional timeout in milliseconds (max 600000 for a foreground command)."`
	// RunInBackground indicates whether to run the command in the background.
	RunInBackground bool `json:"run_in_background,omitempty" jsonschema:"description=Set true to run the command in background."`
}

// Output represents the output from bash_tool.
type Output struct {
	// Output holds the combined stdout + stderr output from the command.
	Output string `json:"output"`
	// BashID is the unique identifier for the bash session.
	BashID string `json:"bash_id,omitempty"`
	// Running indicates whether the command is still running.
	Running bool `json:"running"`
	// Truncated indicates whether the output was truncated due to length limits.
	Truncated bool `json:"truncated"`
	// TimedOut reports that the command was killed when its timeout expired;
	// Output holds what it printed until then.
	TimedOut bool `json:"timed_out,omitempty"`
}

// Tool is a tool that runs bash commands.
type Tool struct {
	timeout    time.Duration
	closedOnce sync.Once
}

// New creates a new Tool.
func New() *Tool {
	return &Tool{}
}
