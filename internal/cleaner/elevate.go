package cleaner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Elevator performs privileged filesystem operations on demand when a normal
// operation fails with a permission error.
type Elevator interface {
	MoveToTrash(ctx context.Context, src, dest string) error
	RemoveAll(ctx context.Context, target string) error
}

// SudoElevator escalates permission-denied filesystem removals via sudo on Unix systems.
type SudoElevator struct {
	Out io.Writer

	authed     bool
	authFailed bool

	// test hooks
	checkCachedFn func(ctx context.Context) error
	authFn        func(ctx context.Context) error
	runFn         func(ctx context.Context, name string, args ...string) error
}

// NewSudoElevator returns a SudoElevator when running interactively on a Unix
// system as a non-root user with sudo available; otherwise it returns nil.
func NewSudoElevator(interactive bool) Elevator {
	if !interactive || runtime.GOOS == "windows" || os.Geteuid() == 0 {
		return nil
	}
	if _, err := exec.LookPath("sudo"); err != nil {
		return nil
	}
	return &SudoElevator{Out: os.Stderr}
}

func (e *SudoElevator) out() io.Writer {
	if e.Out != nil {
		return e.Out
	}
	return os.Stderr
}

func (e *SudoElevator) ensureAuth(ctx context.Context, target string) error {
	if e.authed {
		return nil
	}
	if e.authFailed {
		return errors.New("sudo authentication was cancelled or failed")
	}

	check := e.checkCachedFn
	if check == nil {
		check = func(ctx context.Context) error {
			return exec.CommandContext(ctx, "sudo", "-n", "true").Run()
		}
	}
	if err := check(ctx); err == nil {
		e.authed = true
		return nil
	}

	fmt.Fprintf(e.out(), "Permission denied for %s; requesting administrator privileges via sudo...\n", target)

	auth := e.authFn
	if auth == nil {
		auth = func(ctx context.Context) error {
			cmd := exec.CommandContext(ctx, "sudo", "-v")
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			return cmd.Run()
		}
	}
	if err := auth(ctx); err != nil {
		e.authFailed = true
		return fmt.Errorf("sudo authentication failed: %w", err)
	}
	e.authed = true
	return nil
}

func (e *SudoElevator) run(ctx context.Context, name string, args ...string) error {
	if e.runFn != nil {
		return e.runFn(ctx, name, args...)
	}
	var errBuf bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = io.MultiWriter(os.Stderr, &errBuf)
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(errBuf.String()); msg != "" {
			return fmt.Errorf("%s: %s", err, msg)
		}
		return err
	}
	return nil
}

func (e *SudoElevator) MoveToTrash(ctx context.Context, src, dest string) error {
	if err := e.ensureAuth(ctx, src); err != nil {
		return err
	}
	if err := e.run(ctx, "sudo", "mv", "--", src, dest); err != nil {
		return fmt.Errorf("sudo mv: %w", err)
	}
	// Restore ownership to the current user so emptying Trash later does not hit permission errors.
	if uid, gid := os.Getuid(), os.Getgid(); uid >= 0 && gid >= 0 {
		_ = e.run(ctx, "sudo", "chown", "-hR", "--", fmt.Sprintf("%d:%d", uid, gid), dest)
	}
	return nil
}

func (e *SudoElevator) RemoveAll(ctx context.Context, target string) error {
	if err := e.ensureAuth(ctx, target); err != nil {
		return err
	}
	if err := e.run(ctx, "sudo", "rm", "-rf", "--", target); err != nil {
		return fmt.Errorf("sudo rm: %w", err)
	}
	return nil
}
