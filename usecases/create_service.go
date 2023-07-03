package usecases

import (
	"context"
	_ "embed"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/iancoleman/strcase"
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

//go:embed templates/main.go.tpl
var mainTpl string

var repoPath = "repo.developzilla.com/adsterratech"

//go:embed templates/config.go.tpl
var configTpl string

//go:embed templates/config.json.tpl
var configExampleTpl string

func (ucase *CreateServiceUcase) Handle(ctx context.Context, dto *CreateServiceDTO) error {
	var protoc string
	// generate Makefiles
	for _, pf := range dto.Protofiles {
		cleanPf := filepath.Clean(pf)
		// same as filename
		pkg := strings.TrimSuffix(filepath.Base(cleanPf), filepath.Ext(cleanPf))

		cmd := strings.ReplaceAll(protocCommand, "##PKGNAME##", pkg)
		cmd = strings.ReplaceAll(cmd, "##PROTOFILE##", cleanPf)

		protoc = fmt.Sprintf("%s%s", protoc, cmd)
	}

	terraMkTpl = strings.ReplaceAll(terraMkTpl, "##PROTOC##", protoc)
	terraMkTpl = strings.ReplaceAll(terraMkTpl, "##MODULE##", fmt.Sprintf("%s/%s", repoPath, dto.ServiceName))

	if err := ioutil.WriteFile("./terra.mk", []byte(terraMkTpl), 0644); err != nil {
		return err
	}
	if err := ioutil.WriteFile("./Makefile", []byte(makefileTpl), 0644); err != nil {
		return err
	}

	var (
		imports      string
		registerSvcs string
	)
	imports += fmt.Sprintf("\n\t\"%s/%s/internal/config\"", repoPath, dto.ServiceName)

	for _, pf := range dto.Protofiles {
		cleanPf := filepath.Clean(pf)
		// same as filename
		pkg := strings.TrimSuffix(filepath.Base(cleanPf), filepath.Ext(cleanPf))

		implAlias := strcase.ToLowerCamel(pkg)
		imports += fmt.Sprintf(
			"\n\t%s \"%s/%s/internal/app/%s\"",
			implAlias,
			repoPath,
			dto.ServiceName,
			pkg,
		)
		pbAlias := fmt.Sprintf("%sPb", strcase.ToLowerCamel(pkg))
		imports += fmt.Sprintf(
			"\n\t%s \"%s/%s/pkg/%s\"",
			pbAlias,
			repoPath,
			dto.ServiceName,
			pkg,
		)
		implVar := fmt.Sprintf("%sImpl", strcase.ToLowerCamel(pkg))
		svcVar := fmt.Sprintf("%sSvc", strcase.ToLowerCamel(pkg))
		registerSvcs += fmt.Sprintf("\t%s := %s.New%s()\n", implVar, implAlias, strcase.ToCamel(pkg))
		registerSvcs += fmt.Sprintf("\t%s := %s.New%sServiceDesc(%s)\n", svcVar, pbAlias, strcase.ToCamel(pkg), implVar)
		registerSvcs += fmt.Sprintf("\t%s.RegisterGRPC(grpcServer)\n\n", svcVar)
	}
	mainTpl = strings.ReplaceAll(mainTpl, "##IMPORTS##", imports)
	mainTpl = strings.ReplaceAll(mainTpl, "##REGISTER_SERVICES##", registerSvcs)

	// generate main.go
	os.MkdirAll(fmt.Sprintf("./cmd/%s/", dto.ServiceName), os.ModePerm)
	if err := ioutil.WriteFile(fmt.Sprintf("./cmd/%s/main.go", dto.ServiceName), []byte(mainTpl), 0644); err != nil {
		return err
	}

	// generate config
	os.MkdirAll("./internal/config/", os.ModePerm)
	if err := ioutil.WriteFile("./internal/config/config.go", []byte(configTpl), 0644); err != nil {
		return err
	}
	os.MkdirAll("./resources/", os.ModePerm)
	if err := ioutil.WriteFile("./resources/config_example.json", []byte(configExampleTpl), 0644); err != nil {
		return err
	}
	if err := ioutil.WriteFile("./resources/config.json", []byte(configExampleTpl), 0644); err != nil {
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
