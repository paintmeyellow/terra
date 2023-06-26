package usecases

import (
	"context"
	_ "embed"
	"fmt"
	"io/ioutil"
	"os/exec"
	"strings"
)

type CreateServiceUcase struct {
	gitInitUcase    *GitInitUcase
	genMetricsUcase *GenMetricsUcase
}

type CreateServiceDTO struct {
	ServiceName string
	Protofiles  []string
}

func NewCreateServiceUcase(gitInitUcase *GitInitUcase, genMetricsUcase *GenMetricsUcase,
) *CreateServiceUcase {
	return &CreateServiceUcase{
		gitInitUcase:    gitInitUcase,
		genMetricsUcase: genMetricsUcase,
	}
}

//go:embed templates/terra.mk.tpl
var terraMakefileTpl string

//go:embed templates/Makefile.tpl
var makefileTpl string

func (ucase *CreateServiceUcase) Handle(ctx context.Context, dto *CreateServiceDTO) error {
	terraMakefileTpl = strings.ReplaceAll(terraMakefileTpl, "##PROTOFILES##", strings.Join(dto.Protofiles, " \\\n\t\t"))

	if err := ioutil.WriteFile("./terra.mk", []byte(terraMakefileTpl), 0644); err != nil {
		return err
	}
	if err := ioutil.WriteFile("./Makefile", []byte(makefileTpl), 0644); err != nil {
		return err
	}

	commands := []string{
		"make deps",
		"make gen",
	}
	output, err := exec.Command("/bin/sh", "-c", strings.Join(commands, "; ")).Output()
	if err != nil {
		return err
	}
	fmt.Println(string(output))
	return nil
}
