package web

import "embed"

// files holds templates, translations and static assets, compiled into the
// binary. app.css is named explicitly so a missing CSS build is a compile
// error instead of a release without styles (run `go tool mage css`).
//
//go:embed ui/templates resources/i18n ui/assets/fonts ui/assets/js ui/assets/css/app.css
var files embed.FS
