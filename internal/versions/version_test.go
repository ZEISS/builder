package versions_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zeiss/builder/internal/versions"
)

func TestString(t *testing.T) {
	v := versions.String

	require.Equal(t, "dev (none unknown)", v)
}

func TestUserAgent(t *testing.T) {
	agent := versions.UserAgent

	require.Equal(t, "sparkles/dev+none", agent)
}
