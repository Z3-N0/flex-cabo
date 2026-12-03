//go:build mage

// Build tasks for flex-cabo. Run from the repo root: `go tool mage <target>`,
// or `go tool mage -l` to list targets.
package main

import (
	"fmt"
	"strings"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

const (
	binary          = "flex-cabo"
	golangciVersion = "v2.15.0" // keep in sync with .github/workflows/ci.yml
)

// Default target when running `mage` with no arguments.
var Default = Check

// Check runs everything CI runs: fmt, vet, lint, test.
func Check() {
	mg.SerialDeps(Fmt, Vet, Lint, Test)
}

// Fmt fails if any Go file is not gofmt-formatted.
func Fmt() error {
	out, err := sh.Output("gofmt", "-l", ".")
	if err != nil {
		return err
	}
	if out != "" {
		return fmt.Errorf("files not gofmt-formatted (run gofmt -w .):\n%s", out)
	}
	return nil
}

// Vet runs go vet.
func Vet() error {
	return sh.RunV("go", "vet", "./...")
}

// Lint runs golangci-lint at the same version as CI.
func Lint() error {
	return sh.RunV("go", "run", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@"+golangciVersion, "run", "./...")
}

// Test runs all tests with the race detector.
func Test() error {
	return sh.RunV("go", "test", "-race", "./...")
}

// Generate runs go generate (stringer for error codes).
func Generate() error {
	return sh.RunV("go", "generate", "./...")
}

// Build compiles a CGO-free binary with the version from git.
func Build() error {
	version, err := sh.Output("git", "describe", "--tags", "--always", "--dirty")
	if err != nil {
		return err
	}
	env := map[string]string{"CGO_ENABLED": "0"}
	ldflags := "-s -w -X main.version=" + strings.TrimSpace(version)
	return sh.RunWithV(env, "go", "build", "-ldflags", ldflags, "-o", binary, ".")
}

// Run starts the app with go run.
func Run() error {
	return sh.RunV("go", "run", ".")
}

// Clean removes the binary and GoReleaser's dist/ folder.
func Clean() error {
	if err := sh.Rm(binary); err != nil {
		return err
	}
	return sh.Rm("dist")
}
