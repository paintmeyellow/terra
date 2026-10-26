package command

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"charm.land/huh/v2"
	"github.com/fatih/color"
	"github.com/paintmeyellow/terra/internal/descriptor"
	"github.com/paintmeyellow/terra/internal/generator"
	"github.com/paintmeyellow/terra/internal/vendorer"
)

const (
	namespace = "github.com/paintmeyellow"
	apiDir    = "api"
)

type serviceInitContext struct {
	apiDir           string
	serviceName      string
	protoFiles       []string
	selectedProtos   []string
	selectedStorages []string
}

func newServiceInitCtx() *serviceInitContext {
	return &serviceInitContext{
		apiDir: "api",
	}
}

func (s *serviceInitContext) Run() error {
	if err := s.ensureProtoFiles(); err != nil {
		return fmt.Errorf("ensure proto files: %w", err)
	}
	if err := s.promptUserInputs(); err != nil {
		return fmt.Errorf("prompt user inputs: %w", err)
	}
	if err := s.executeGeneration(); err != nil {
		return fmt.Errorf("execute generation: %w", err)
	}
	return nil
}

func (s *serviceInitContext) promptUserInputs() error {
	options := make([]huh.Option[string], len(s.protoFiles))
	for i, file := range s.protoFiles {
		options[i] = huh.NewOption(file, file).Selected(true)
	}
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Select .proto files").
				Options(options...).
				Height(5).
				Value(&s.selectedProtos),
			huh.NewInput().
				Title("Enter the name for your new service").
				Placeholder("demoservice").
				Value(&s.serviceName).
				Validate(func(val string) error {
					if val == "" {
						return fmt.Errorf("service name cannot be empty")
					}
					return nil
				}),
			huh.NewMultiSelect[string]().
				Title("Select storage infrastructure").
				Options(
					huh.NewOption("PostgreSQL", "postgres"),
					huh.NewOption("In-Memory", "memory"),
				).
				Height(5).
				Value(&s.selectedStorages),
		),
	)
	return form.Run()
}

func (s *serviceInitContext) executeGeneration() error {
	if err := vendorer.VendorAll(); err != nil {
		return fmt.Errorf("vendor all: %w", err)
	}

	reg := descriptor.NewRegistry(s.selectedProtos)
	if err := reg.GenerateDescriptors(); err != nil {
		return fmt.Errorf("generate descriptors: %w", err)
	}
	defer reg.CleanDescriptors()

	if err := reg.Populate(); err != nil {
		return fmt.Errorf("register populate: %w", err)
	}

	opts := []generator.Option{
		generator.ServiceName(s.serviceName),
		generator.ProtoFiles(s.selectedProtos),
		generator.ProtoServices(reg.Services()),
		generator.Namespace(namespace),
	}
	opts = append(opts, storageOptions(s.selectedStorages)...)

	g := generator.New(opts...)
	if err := g.Generate("templates"); err != nil {
		err = fmt.Errorf("generate: %w", err)
		return errors.New(color.RedString(err.Error()))
	}

	bootstrap := exec.Command("sh", "scripts/init.sh")
	bootstrap.Stdout = os.Stdout
	bootstrap.Stderr = os.Stderr
	return bootstrap.Run()
}

func (s *serviceInitContext) ensureProtoFiles() error {
	s.protoFiles = scanProtoFiles(s.apiDir)
	if len(s.protoFiles) > 0 {
		return nil
	}

	isGenExample := true
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewNote().Title(fmt.Sprintf("Directory '%s' is empty or does not exist.", s.apiDir)),
			huh.NewConfirm().Title("Would you like to generate an example.proto?").Value(&isGenExample),
		),
	)
	if err := form.Run(); err != nil {
		return fmt.Errorf("run form: %w", err)
	}
	if !isGenExample {
		return errors.New("no proto files available")
	}

	g := generator.New(generator.WithProtoExample(true))
	if err := g.Generate("templates/api"); err != nil {
		return errors.New(color.RedString(err.Error()))
	}
	fmt.Println("Successfully created example.proto!")

	s.protoFiles = scanProtoFiles(s.apiDir)
	return nil
}

func storageOptions(storages []string) []generator.Option {
	var opts []generator.Option
	for _, store := range storages {
		switch store {
		case "postgres":
			opts = append(opts, generator.WithPostgres(true))
		}
	}
	return opts
}

func scanProtoFiles(root string) []string {
	var files []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() && filepath.Ext(path) == ".proto" {
			if hasServiceDefinition(path) {
				files = append(files, path)
			}
		}
		return nil
	})
	return files
}

var serviceRegex = regexp.MustCompile(`(?m)^[ \t]*service[ \t]+[A-Za-z0-9_]+[ \t\r\n]*\{`)

func hasServiceDefinition(filename string) bool {
	data, err := os.ReadFile(filename)
	if err != nil {
		return false
	}
	return serviceRegex.Match(data)
}
