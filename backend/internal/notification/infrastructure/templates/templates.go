package templates

import "embed"

//go:embed embedded/*.html
var embeddedFS embed.FS
