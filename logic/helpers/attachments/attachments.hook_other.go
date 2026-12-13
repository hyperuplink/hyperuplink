//go:build !unix

package attachments

import "os/exec"

func isolateProcessGroup(cmd *exec.Cmd) {}
