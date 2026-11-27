package migrations

import _ "embed"

// SQL is the initial schema applied automatically when the service starts.
//
//go:embed 001_init.sql
var SQL string
