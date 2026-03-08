package goerrs

import (
	"errors"
	"fmt"
	"testing"
)

func TestWrapNil(t *testing.T) {
	if got := Wrap("op", "x", nil); got != nil {
		t.Fatalf("Wrap returned %v, want nil", got)
	}
}

func TestWrapWithoutContextReturnsOriginal(t *testing.T) {
	root := errors.New("root")
	got := Wrap("", "", root)
	if got != root {
		t.Fatalf("Wrap returned new error, want original")
	}
}

func TestErrorsIsPassThrough(t *testing.T) {
	root := errors.New("root")
	err := Wrap("pkg.Func", "io", root)
	if !errors.Is(err, root) {
		t.Fatalf("errors.Is = false, want true")
	}
}

func TestErrorsAsExtractsWrapper(t *testing.T) {
	root := errors.New("root")
	err := Wrap("pkg.Func", "io", root)

	var wrapped *Error
	if !errors.As(err, &wrapped) {
		t.Fatalf("errors.As = false, want true")
	}
	if wrapped.Op != "pkg.Func" || wrapped.Code != "io" {
		t.Fatalf("unexpected wrapper: %+v", wrapped)
	}
}

func TestIsCodeAcrossChain(t *testing.T) {
	root := errors.New("root")
	err := Wrap("repo.Get", "not_found", root)
	err = Wrap("svc.Get", "internal", err)

	if !IsCode(err, "internal") {
		t.Fatalf("IsCode internal = false, want true")
	}
	if !IsCode(err, "not_found") {
		t.Fatalf("IsCode not_found = false, want true")
	}
	if IsCode(err, "timeout") {
		t.Fatalf("IsCode timeout = true, want false")
	}
}

func TestCodeOfReturnsNearestCode(t *testing.T) {
	root := errors.New("root")
	err := Wrap("repo.Get", "not_found", root)
	err = Wrap("svc.Get", "internal", err)

	got, ok := CodeOf(err)
	if !ok {
		t.Fatalf("CodeOf ok = false, want true")
	}
	if got != "internal" {
		t.Fatalf("CodeOf = %q, want %q", got, "internal")
	}
}

func TestCodeOfAbsent(t *testing.T) {
	_, ok := CodeOf(errors.New("root"))
	if ok {
		t.Fatalf("CodeOf ok = true, want false")
	}
}

func TestCodeOfNil(t *testing.T) {
	_, ok := CodeOf(nil)
	if ok {
		t.Fatalf("CodeOf ok = true, want false")
	}
}

func TestCodeOfSkipsEmptyCode(t *testing.T) {
	root := errors.New("root")
	err := Wrap("repo.Get", "not_found", root)
	err = Wrap("svc.Get", "", err)

	got, ok := CodeOf(err)
	if !ok {
		t.Fatalf("CodeOf ok = false, want true")
	}
	if got != "not_found" {
		t.Fatalf("CodeOf = %q, want %q", got, "not_found")
	}
}

func TestIsCodeNilAndEmptyCode(t *testing.T) {
	if IsCode(nil, "not_found") {
		t.Fatalf("IsCode(nil, code) = true, want false")
	}
	if IsCode(errors.New("root"), "") {
		t.Fatalf("IsCode(err, empty) = true, want false")
	}
}

func TestErrorFormatting(t *testing.T) {
	root := errors.New("sql: no rows in result set")
	err := Wrap("userstore.GetUser", "not_found", root)

	got := fmt.Sprintf("%v", err)
	want := "userstore.GetUser: [not_found]: sql: no rows in result set"
	if got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

func TestErrorFormattingVariants(t *testing.T) {
	tests := []struct {
		name string
		err  *Error
		want string
	}{
		{
			name: "op and code only",
			err:  &Error{Op: "orders.Get", Code: "not_found"},
			want: "orders.Get: [not_found]",
		},
		{
			name: "op and cause only",
			err:  &Error{Op: "orders.Get", Err: errors.New("boom")},
			want: "orders.Get: boom",
		},
		{
			name: "code and cause only",
			err:  &Error{Code: "internal", Err: errors.New("boom")},
			want: "[internal]: boom",
		},
		{
			name: "op only",
			err:  &Error{Op: "orders.Get"},
			want: "orders.Get",
		},
		{
			name: "code only",
			err:  &Error{Code: "internal"},
			want: "[internal]",
		},
		{
			name: "cause only",
			err:  &Error{Err: errors.New("boom")},
			want: "boom",
		},
		{
			name: "empty error",
			err:  &Error{},
			want: "error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.err.Error(); got != tc.want {
				t.Fatalf("Error() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNilErrorReceiver(t *testing.T) {
	var wrapped *Error
	if got := wrapped.Error(); got != "<nil>" {
		t.Fatalf("Error() = %q, want %q", got, "<nil>")
	}
	if got := wrapped.Unwrap(); got != nil {
		t.Fatalf("Unwrap() = %v, want nil", got)
	}
}
