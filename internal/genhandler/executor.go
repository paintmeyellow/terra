package genhandler

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const (
	green = "\033[32m"
	red   = "\033[31m"
	reset = "\033[0m"
)

type command struct {
	cmd  string
	args []string
}

func execCommands(commands []command) error {
	for i, cmd := range commands {
		success(fmt.Sprintf("%d. ", i+1))
		if err := execCommand(cmd.cmd, cmd.args...); err != nil {
			return err
		}
	}
	return nil
}

func execCommand(command string, args ...string) error {
	cmd := exec.Command(command, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	success(fmt.Sprintf("Running `%s %s`\n", command, strings.Join(args, " ")))

	defer fmt.Fprintln(cmd.Stdout)

	if err := cmd.Run(); err != nil {
		errorR(fmt.Sprintf("Error occured %s\n", err))
		return err
	}
	return nil
}

func success(cmd string) {
	fmt.Fprint(os.Stdout, green)
	fmt.Fprint(os.Stdout, cmd)
	fmt.Fprint(os.Stdout, reset)
}

func errorR(cmd string) {
	fmt.Fprint(os.Stdout, red)
	fmt.Fprint(os.Stdout, cmd)
	fmt.Fprint(os.Stdout, reset)
}
