//go:build mage

// Build tasks for flex-cabo. Run from the repo root: `go tool mage <target>`,
// or `go tool mage -l` to list targets.
package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

const (
	binary          = "flex-cabo"
	golangciVersion = "v2.15.0" // keep in sync with .github/workflows/ci.yml
	tailwindVersion = "v4.3.5"  // only pinned here; CI runs `mage css` too

	cssInput  = "internal/web/ui/styles/input.css"
	cssOutput = "internal/web/ui/assets/css/app.css"
	cacheDir  = ".cache"
)

// Default target when running `mage` with no arguments.
var Default = Check

// Check runs everything CI runs: fmt, vet, lint, test.
func Check() {
	mg.SerialDeps(Css, Fmt, Vet, Lint, Test)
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
	mg.Deps(Css)
	return sh.RunV("go", "vet", "./...")
}

// Lint runs golangci-lint at the same version as CI.
func Lint() error {
	mg.Deps(Css)
	return sh.RunV("go", "run", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@"+golangciVersion, "run", "./...")
}

// Test runs all tests with the race detector.
func Test() error {
	mg.Deps(Css)
	return sh.RunV("go", "test", "-race", "./...")
}

// Generate runs go generate (stringer for error codes).
func Generate() error {
	return sh.RunV("go", "generate", "./...")
}

// Build compiles a CGO-free binary with the version from git.
func Build() error {
	mg.Deps(Css)
	version, err := sh.Output("git", "describe", "--tags", "--always", "--dirty")
	if err != nil {
		return err
	}
	env := map[string]string{"CGO_ENABLED": "0"}
	ldflags := "-s -w -X main.version=" + strings.TrimSpace(version)
	return sh.RunWithV(env, "go", "build", "-ldflags", ldflags, "-o", binary, ".")
}

// Css builds the stylesheet with the pinned Tailwind CLI. The app embeds the
// output, so every target that compiles Go code runs this first.
func Css() error {
	bin, err := tailwindBin()
	if err != nil {
		return err
	}
	return sh.RunV(bin, "-i", cssInput, "-o", cssOutput, "--minify")
}

// tailwindBin returns the pinned Tailwind binary, downloading it into .cache/
// on first use. The version is in the file name, so a version bump downloads
// the new one.
func tailwindBin() (string, error) {
	osName := map[string]string{"linux": "linux", "darwin": "macos", "windows": "windows"}[runtime.GOOS]
	arch := map[string]string{"amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	if osName == "" || arch == "" || (osName == "windows" && arch == "arm64") {
		return "", fmt.Errorf("no Tailwind binary for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	ext := ""
	if osName == "windows" {
		ext = ".exe"
	}
	asset := "tailwindcss-" + osName + "-" + arch + ext

	path := filepath.Join(cacheDir, "tailwindcss-"+tailwindVersion+ext)
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}

	fmt.Printf("downloading Tailwind %s (%s)...\n", tailwindVersion, asset)
	base := "https://github.com/tailwindlabs/tailwindcss/releases/download/" + tailwindVersion + "/"
	data, err := download(base + asset)
	if err != nil {
		return "", err
	}
	sums, err := download(base + "sha256sums.txt")
	if err != nil {
		return "", err
	}

	want, err := findSum(sums, asset)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != want {
		// Write nothing: a bad download must never end up in the cache.
		return "", fmt.Errorf("%s: sha256 %s, want %s", asset, got, want)
	}

	if err := os.MkdirAll(cacheDir, 0o750); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, data, 0o755); err != nil { // must be executable
		return "", err
	}
	return path, nil
}

// findSum returns the hex sha256 for name from a sha256sums.txt ("<hex>  <name>" lines).
func findSum(sums []byte, name string) (string, error) {
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "./") == name {
			return fields[0], nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("no checksum for %s", name)
}

// download GETs url (following GitHub's redirect to its CDN) and returns the body.
func download(url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	// Anything else is an error page, not the file.
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// Run starts the app with go run.
func Run() error {
	mg.Deps(Css)
	return sh.RunV("go", "run", ".")
}

// Clean removes the binary and GoReleaser's dist/ folder.
func Clean() error {
	if err := sh.Rm(binary); err != nil {
		return err
	}
	return sh.Rm("dist")
}
