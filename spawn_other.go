//go:build !windows

package proroots

import "os/exec"

func hideSubprocessWindow(_ *exec.Cmd) {}
