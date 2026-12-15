package versions

import "fmt"

const (
	versionFmt   = "%s (%s %s)"
	userAgentFmt = "sparkles/%s+%s"
)

var (
	// Version is the version of the builder.
	Version = "dev"
	// Commit is the commit hash of the builder.
	Commit = "none"
	// Date is the date of the builder.
	Date = "unknown"
)

// String is the version string of the builder.
var String = fmt.Sprintf(versionFmt, Version, Commit, Date)

// UserAgent is the user agent string for the builder.
var UserAgent = fmt.Sprintf(userAgentFmt, Version, Commit)
