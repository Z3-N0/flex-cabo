package web

import "embed"

// files holds the templates and translations, compiled into the binary.
//
//go:embed ui/templates resources/i18n
var files embed.FS
