// Package migrations holds the SQL schema. Files are applied in name order.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
