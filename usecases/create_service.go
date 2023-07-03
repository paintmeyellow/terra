package usecases

import (
	"context"
	_ "embed"
	"fmt"
	"io/ioutil"
	"os/exec"
	"path/filepath"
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
var terraMkTpl string

//go:embed templates/Makefile.tpl
var makefileTpl string

//go:embed templates/protoc.tpl
var protocCommand string

func (ucase *CreateServiceUcase) Handle(ctx context.Context, dto *CreateServiceDTO) error {
	var protoc string
	for _, pf := range dto.Protofiles {
		cleanPf := filepath.Clean(pf)
		// same as filename
		pkg := strings.TrimSuffix(filepath.Base(cleanPf), filepath.Ext(cleanPf))

		cmd := strings.ReplaceAll(protocCommand, "##PKGNAME##", pkg)
		cmd = strings.ReplaceAll(cmd, "##PROTOFILE##", cleanPf)

		protoc = fmt.Sprintf("%s%s", protoc, cmd)
	}

	terraMkTpl = strings.ReplaceAll(terraMkTpl, "##PROTOC##", protoc)
	terraMkTpl = strings.ReplaceAll(terraMkTpl, "##SERVICE_NAME##", dto.ServiceName)

	if err := ioutil.WriteFile("./terra.mk", []byte(terraMkTpl), 0644); err != nil {
		return err
	}
	if err := ioutil.WriteFile("./Makefile", []byte(makefileTpl), 0644); err != nil {
		return err
	}

	commands := []string{
		"make init",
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
