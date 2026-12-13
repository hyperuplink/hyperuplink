package attachments

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	HookPlaceholder = "%ATTACHMENT%"
	HookTimeout     = 30 * time.Second
	HookOutputLimit = 4096
)

func RunOnUploadHook(ctx context.Context, hook string, attachmentPath string) (output string, err error) {
	return runHook(ctx, hook, attachmentPath, HookTimeout)
}

func runHook(ctx context.Context, hook string, attachmentPath string, timeout time.Duration) (output string, err error) {
	fields := strings.Fields(hook)
	if len(fields) == 0 {
		return "", nil
	}
	for i, field := range fields {
		fields[i] = strings.ReplaceAll(field, HookPlaceholder, attachmentPath)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, fields[0], fields[1:]...)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
	cmd.WaitDelay = time.Second
	isolateProcessGroup(cmd)

	out := &limitedBuffer{limit: HookOutputLimit}
	cmd.Stdout = out
	cmd.Stderr = out

	err = cmd.Run()
	if ctx.Err() != nil {
		err = ctx.Err()
	}

	return strings.ToValidUTF8(out.String(), ""), err
}

type limitedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := b.limit - b.buf.Len(); room > 0 {
		if len(p) > room {
			b.buf.Write(p[:room])
		} else {
			b.buf.Write(p)
		}
	}

	return len(p), nil
}

func (b *limitedBuffer) String() string {
	return b.buf.String()
}
