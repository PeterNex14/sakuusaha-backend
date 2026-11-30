package migrations

import "embed"

// Files bundles all SQL migration files directly into the compiled Go binary
// so migrations can run from any working directory or minimal container image.
//
//go:embed *.sql
var Files embed.FS
