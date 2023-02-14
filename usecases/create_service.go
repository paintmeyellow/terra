package usecases

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

const shell = "/bin/sh"

type CreateServiceUcase struct {
}

func NewCreateServiceUcase() *CreateServiceUcase {
	return &CreateServiceUcase{}
}

func (ucase *CreateServiceUcase) Handle(ctx context.Context) error {
	command := []string{
		"git init",
	}

	output, err := exec.Command(shell, "-c", strings.Join(command, " ")).Output()
	if err != nil {
		return err
	}
	fmt.Println(string(output))
	return nil
}
