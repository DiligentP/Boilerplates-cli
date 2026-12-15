package golang

import (
	"bytes"
	"os/exec"
)

// Swapped out in tests.
var (
	lookPath = exec.LookPath
	run      = runCommand
)

func runCommand(dir, name string, args ...string) (stdout, stderr string, err error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	err = cmd.Run()
	return so.String(), se.String(), err
}
