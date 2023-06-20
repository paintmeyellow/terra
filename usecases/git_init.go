package usecases

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type GitInitUcase struct {
}

func NewGitInitUcase() *GitInitUcase {
	return &GitInitUcase{}
}

func (ucase *GitInitUcase) Handle(ctx context.Context, path string) error {
	command := []string{
		"git init " + path,
	}

	output, err := exec.Command("/bin/sh", "-c", strings.Join(command, " ")).Output()
	if err != nil {
		return err
	}
	fmt.Println(string(output))
	return nil
}
