package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

const maxConfigSize = 4 << 10 // 4 KiB

// readJSON decodes the JSON file at path into v. Unknown fields, trailing
func readJSON(op, path string, v any) error {
	path = filepath.Clean(path)

	info, err := os.Stat(path)
	if err != nil {
		return apperr.New(op, errcode.EConfigLoadFailed, "stat config file", err)
	}
	if info.Size() > maxConfigSize {
		return apperr.New(op, errcode.EConfigLoadFailed,
			fmt.Sprintf("config file %s is %d bytes, max %d", path, info.Size(), maxConfigSize), nil)
	}

	b, err := os.ReadFile(path)
	if err != nil {
		return apperr.New(op, errcode.EConfigLoadFailed, "read config file", err)
	}

	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return apperr.New(op, errcode.EConfigLoadFailed, "decode config file "+path, err)
	}
	if dec.More() {
		return apperr.New(op, errcode.EConfigLoadFailed, "trailing data after JSON object in "+path, nil)
	}
	return nil
}
