package genhandler

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/fatih/color"
)

type command struct {
	cmd  string
	args []string
}

func execCommands(commands []command) error {
	for i, c := range commands {
		cmd := exec.Command(c.cmd, c.args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		color.Output = os.Stdout

		out := fmt.Sprintf("%d. Running `%s %s`\n", i+1, c.cmd, strings.Join(c.args, " "))
		color.Green(out)

		if err := cmd.Run(); err != nil {
			fmt.Fprintln(cmd.Stdout)
			return err
		}
		fmt.Fprintln(cmd.Stdout)
	}
	return nil
}
