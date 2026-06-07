// Package migrations embeds the SQL migration files so they ship inside the
// binary and can be applied via `api migrate up`.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
