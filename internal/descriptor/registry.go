package descriptor

import (
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

type Registry struct {
	protofiles []string
	files      protoregistry.Files
	tmpDir     string
	descSuffix string
}

func NewRegistry(protofiles []string) *Registry {
	return &Registry{
		protofiles: protofiles,
		tmpDir:     "pkg",
		descSuffix: "_desc",
	}
}

func (reg *Registry) GenerateDescriptors() error {
	cmd := "protoc"
	if err := ensureDir(reg.tmpDir); err != nil {
		return err
	}
	for _, protofile := range reg.protofiles {
		base := filepath.Base(protofile)
		ext := filepath.Ext(protofile)
		filename := fmt.Sprintf("%s%s.pb", strings.TrimSuffix(base, ext), reg.descSuffix)
		fullpath := filepath.Join(reg.tmpDir, filename)
		args := []string{
			"-I.:./vendorpb",
			fmt.Sprintf("--descriptor_set_out=%s", fullpath),
			protofile,
		}
		if err := execCommand(cmd, args...); err != nil {
			return err
		}
	}
	return nil
}

func (reg *Registry) Enrich() error {
	return filepath.Walk(reg.tmpDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.HasSuffix(info.Name(), fmt.Sprintf("%s.pb", reg.descSuffix)) {
			content, err := ioutil.ReadFile(path)
			if err != nil {
				return err
			}
			fds := &descriptorpb.FileDescriptorSet{}
			if err := proto.Unmarshal(content, fds); err != nil {
				return err
			}
			opts := protodesc.FileOptions{
				AllowUnresolvable: true,
			}
			ff, err := opts.NewFiles(fds)
			if err != nil {
				return err
			}
			ff.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
				reg.files.RegisterFile(fd)
				return true
			})
		}
		return nil
	})
}

func (reg *Registry) Sweep() {
	for _, protofile := range reg.protofiles {
		base := filepath.Base(protofile)
		ext := filepath.Ext(protofile)
		filename := fmt.Sprintf("%s%s.pb", strings.TrimSuffix(base, ext), reg.descSuffix)
		fullpath := filepath.Join(reg.tmpDir, filename)
		_ = os.Remove(fullpath)
	}
}

type Service struct {
	Name string
	Path string
}

func (reg *Registry) Services() []Service {
	var services []Service
	fmt.Println(reg.files)
	reg.files.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		for i := 0; i < fd.Services().Len(); i++ {
			services = append(services, Service{
				Name: fmt.Sprintf("%s", fd.Services().Get(i).Name()),
				Path: fd.Path(),
			})
		}
		return true
	})
	return services
}

func execCommand(command string, args ...string) error {
	cmd := exec.Command(command, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}

func ensureDir(dir string) error {
	err := os.MkdirAll(dir, os.ModePerm)
	if err != nil && !os.IsExist(err) {
		return err
	}
	return nil
}
