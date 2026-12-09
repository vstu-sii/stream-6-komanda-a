package migrations

import _ "embed"

//go:embed 001_create_events.sql
var CreateEvents string
