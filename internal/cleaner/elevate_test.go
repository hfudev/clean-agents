package cleaner

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestNewSudoElevatorNonInteractiveReturnsNil(t *testing.T) {
	if got := NewSudoElevator(false); got != nil {
		t.Fatalf("expected nil elevator when non-interactive, got %T", got)
	}
}

func TestSudoElevatorCachesAuthAndRunsChown(t *testing.T) {
	var out bytes.Buffer
	authCalls := 0
	var cmds []string

	e := &SudoElevator{
		Out: &out,
		checkCachedFn: func(context.Context) error {
			return errors.New("not cached")
		},
		authFn: func(context.Context) error {
			authCalls++
			return nil
		},
		runFn: func(_ context.Context, name string, args ...string) error {
			cmds = append(cmds, name+" "+strings.Join(args, " "))
			return nil
		},
	}

	if err := e.MoveToTrash(context.Background(), "/usr/local/bin/trae", "/tmp/Trash/trae"); err != nil {
		t.Fatalf("first MoveToTrash failed: %v", err)
	}
	if err := e.RemoveAll(context.Background(), "/usr/local/bin/other"); err != nil {
		t.Fatalf("RemoveAll failed: %v", err)
	}

	if authCalls != 1 {
		t.Fatalf("expected sudo auth once, got %d", authCalls)
	}
	if !strings.Contains(out.String(), "requesting administrator privileges via sudo") {
		t.Fatalf("expected notice in output, got %q", out.String())
	}
	joined := strings.Join(cmds, "\n")
	for _, want := range []string{
		"sudo mv -- /usr/local/bin/trae /tmp/Trash/trae",
		"sudo chown -hR -- ",
		"sudo rm -rf -- /usr/local/bin/other",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected %q in commands:\n%s", want, joined)
		}
	}
}

func TestSudoElevatorAuthFailureDoesNotReprompt(t *testing.T) {
	var out bytes.Buffer
	authCalls := 0

	e := &SudoElevator{
		Out: &out,
		checkCachedFn: func(context.Context) error {
			return errors.New("not cached")
		},
		authFn: func(context.Context) error {
			authCalls++
			return errors.New("cancelled")
		},
		runFn: func(_ context.Context, _ string, _ ...string) error {
			t.Fatal("runFn should not be called when auth fails")
			return nil
		},
	}

	if err := e.RemoveAll(context.Background(), "/usr/local/bin/a"); err == nil {
		t.Fatal("expected first call to fail")
	}
	if err := e.RemoveAll(context.Background(), "/usr/local/bin/b"); err == nil {
		t.Fatal("expected second call to fail")
	}
	if authCalls != 1 {
		t.Fatalf("expected authFn to be called once after failure, got %d", authCalls)
	}
}
