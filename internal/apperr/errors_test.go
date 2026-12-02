package apperr

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

func TestErrorString(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "without wrapped error",
			err:  New("config.Load", errcode.EConfigInvalid, "bad port", nil),
			want: "config.Load: [EConfigInvalid] bad port",
		},
		{
			name: "with wrapped error",
			err:  New("config.Load", errcode.EConfigLoadFailed, "open failed", errors.New("no such file")),
			want: "config.Load: [EConfigLoadFailed] open failed\n\t-> no such file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIsKind(t *testing.T) {
	base := New("op", errcode.EConfigInvalid, "msg", nil)

	tests := []struct {
		name string
		err  error
		kind Kind
		want bool
	}{
		{"direct match", base, errcode.EConfigInvalid, true},
		{"wrapped by fmt.Errorf", fmt.Errorf("context: %w", base), errcode.EConfigInvalid, true},
		{"different kind", base, errcode.EInternal, false},
		{"not an apperr", errors.New("plain"), errcode.EInternal, false},
		{"nil error", nil, errcode.EInternal, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsKind(tt.err, tt.kind); got != tt.want {
				t.Errorf("IsKind() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnwrap(t *testing.T) {
	cause := errors.New("cause")
	err := New("op", errcode.EInternal, "msg", cause)

	if !errors.Is(err, cause) {
		t.Errorf("errors.Is(err, cause) = false, want true")
	}
}

func TestNewPanicsWithoutOp(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Errorf("New with empty op did not panic")
		}
	}()
	_ = New("", errcode.EInternal, "msg", nil)
}

func TestPanicHandler(t *testing.T) {
	sentinel := errors.New("sentinel")

	tests := []struct {
		name      string
		panicVal  any
		wantCause string
	}{
		{"string panic", "boom", "boom"},
		{"error panic", sentinel, "sentinel"},
		{"other panic", 42, "unknown panic: 42"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got error
			func() {
				defer PanicHandler("test.op", func(err error) { got = err })
				panic(tt.panicVal)
			}()

			if !IsKind(got, errcode.EInternal) {
				t.Fatalf("got %v, want kind EInternal", got)
			}
			cause := errors.Unwrap(got)
			if cause == nil || cause.Error() != tt.wantCause {
				t.Errorf("cause = %v, want %q", cause, tt.wantCause)
			}
		})
	}
}

func TestPanicHandlerNoPanic(t *testing.T) {
	called := false
	func() {
		defer PanicHandler("test.op", func(error) { called = true })
	}()

	if called {
		t.Errorf("handler called without a panic")
	}
}
