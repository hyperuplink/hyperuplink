//go:build unix

package attachments

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"
)

func writeScript(t *testing.T, body string) string {
	t.Helper()

	p := filepath.Join(t.TempDir(), "hook.sh")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o700); err != nil {
		t.Fatal(err)
	}

	return p
}

func TestHookGetsThePathAsOneArgumentAndNoEnvironment(t *testing.T) {
	t.Setenv("HYPERUPLINK_HOOK_SECRET", "leaked")
	script := writeScript(t, "echo \"$#:$1\"\nenv\n")

	out, err := runHook(context.Background(), script+" "+HookPlaceholder, "/tmp/a file", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, "1:/tmp/a file\n") {
		t.Errorf("the hook got %q, want the path as one argument", out)
	}
	if strings.Contains(out, "HYPERUPLINK_HOOK_SECRET") {
		t.Error("the hook inherited the board's environment")
	}
}

func TestHookTimeoutKillsTheWholeProcessGroup(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	script := writeScript(t, "sleep 30 &\necho $! > "+pidFile+"\nwait\n")

	start := time.Now()
	_, err := runHook(context.Background(), script, "", 300*time.Millisecond)
	if err == nil {
		t.Fatal("a hook that outlived its timeout succeeded")
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("the hook ran for %s after a 300ms timeout", time.Since(start))
	}

	raw, rerr := os.ReadFile(pidFile)
	if rerr != nil {
		t.Fatal(rerr)
	}
	pid, perr := strconv.Atoi(strings.TrimSpace(string(raw)))
	if perr != nil {
		t.Fatal(perr)
	}
	time.Sleep(100 * time.Millisecond)
	if syscall.Kill(pid, 0) == nil {
		syscall.Kill(pid, syscall.SIGKILL)
		t.Error("the hook's child survived the timeout")
	}
}

func TestHookOutputIsCut(t *testing.T) {
	script := writeScript(t, "head -c 10000 /dev/zero | tr '\\0' x\n")

	out, err := runHook(context.Background(), script, "", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != HookOutputLimit {
		t.Errorf("output length = %d, want %d", len(out), HookOutputLimit)
	}
}

func TestEmptyHookDoesNothing(t *testing.T) {
	if out, err := runHook(context.Background(), "  ", "/x", time.Second); err != nil || out != "" {
		t.Errorf("an empty hook = %q, %v", out, err)
	}
}

func TestHookOutputStaysValidUTF8(t *testing.T) {
	script := writeScript(t, "printf 'x%.0s' $(seq 1 4095)\nprintf '\\303\\251\\303\\251'\n")

	out, err := runHook(context.Background(), script, "", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !utf8.ValidString(out) {
		t.Error("the cut output isn't valid UTF-8")
	}
	if len(out) != HookOutputLimit-1 {
		t.Errorf("output length = %d, want %d without the split character", len(out), HookOutputLimit-1)
	}
}
