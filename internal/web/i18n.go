package web

import (
	"encoding/json"
	"io/fs"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

// newBundle loads every embedded message file.
func newBundle() (*i18n.Bundle, error) {
	const op = "web.newBundle"

	b := i18n.NewBundle(language.English)
	b.RegisterUnmarshalFunc("json", json.Unmarshal)

	paths, err := fs.Glob(files, "resources/i18n/active.*.json")
	if err != nil {
		return nil, apperr.New(op, errcode.EWebInitFailed, "list message files", err)
	}
	for _, p := range paths {
		if _, err := b.LoadMessageFileFS(files, p); err != nil {
			return nil, apperr.New(op, errcode.EWebInitFailed, "load "+p, err)
		}
	}
	return b, nil
}
