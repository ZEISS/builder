package plugins

import (
	"context"

	"github.com/zeiss/builder/pkg/specs"
)

type NoopPlugin struct{}

// Name returns the name of the plugin.
func (u *NoopPlugin) Name() string {
	return Unknown
}

// Description returns a brief description of the plugin.
func (u *NoopPlugin) Description() string {
	return Unknown
}

// Version returns the version of the plugin.
func (u *NoopPlugin) Version() string {
	return Unknown
}

// Backup performs a backup of the application data.
func (u *NoopPlugin) Backup(_ context.Context, _ specs.Spec) error {
	return ErrUnimplemented
}

// Restore restores the application data from a backup.
func (u *NoopPlugin) Restore(_ context.Context, _ specs.Spec) error {
	return ErrUnimplemented
}

// Link applications with the plugin.
func (u *NoopPlugin) Link(_ context.Context, _ specs.Spec) error {
	return ErrUnimplemented
}

// Unlink removes the link with the plugin.
func (u *NoopPlugin) Unlink(_ context.Context, _ specs.Spec) error {
	return ErrUnimplemented
}
