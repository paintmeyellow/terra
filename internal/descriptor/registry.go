// Package descriptor
package descriptor

import (
	"fmt"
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

const (
	descDir    = "pkg"
	descSuffix = "_desc"
)

type Registry struct {
	protofiles []string
	files      *protoregistry.Files
}

func NewRegistry(protofiles []string) *Registry {
	return &Registry{
		protofiles: protofiles,
	}
}

func (reg *Registry) GenerateDescriptors() error {
	cmd := "protoc"
	if err := ensureDir(descDir); err != nil {
		return fmt.Errorf("ensure dir (dir=%s): %w", descDir, err)
	}
	for _, protofile := range reg.protofiles {
		base := filepath.Base(protofile)
		ext := filepath.Ext(protofile)
		filename := fmt.Sprintf("%s%s.pb", strings.TrimSuffix(base, ext), descSuffix)
		fullpath := filepath.Join(descDir, filename)
		args := []string{
			"-I.:./vendorpb",
			fmt.Sprintf("--descriptor_set_out=%s", fullpath),
			protofile,
		}
		if err := execCommand(cmd, args...); err != nil {
			return fmt.Errorf(
				"generate descriptor for %s: exec '%s %s': %w",
				protofile, cmd, strings.Join(args, " "), err,
			)
		}
	}
	return nil
}

func (reg *Registry) Populate() error {
	if reg.files == nil {
		reg.files = &protoregistry.Files{}
	}
	return filepath.Walk(descDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || !isFileDescriptor(info) {
			return err
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read file %s: %w", path, err)
		}

		fds := &descriptorpb.FileDescriptorSet{}
		if err := proto.Unmarshal(content, fds); err != nil {
			return fmt.Errorf("unmarshal %s: %w", path, err)
		}

		return reg.registerDescriptors(fds)
	})
}

func (reg *Registry) CleanDescriptors() {
	for _, protofile := range reg.protofiles {
		base := filepath.Base(protofile)
		ext := filepath.Ext(protofile)
		filename := fmt.Sprintf("%s%s.pb", strings.TrimSuffix(base, ext), descSuffix)
		fullpath := filepath.Join(descDir, filename)
		_ = os.Remove(fullpath)
	}
}

type Service struct {
	Name     string
	Path     string
	Fullpath string
}

func (reg *Registry) Services() []Service {
	var services []Service
	reg.files.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		for i := 0; i < fd.Services().Len(); i++ {
			services = append(services, Service{
				Name:     string(fd.Services().Get(i).Name()),
				Path:     filepath.Dir(fd.Path()),
				Fullpath: fd.Path(),
			})
		}
		return true
	})
	return services
}

func isFileDescriptor(info os.FileInfo) bool {
	return !info.IsDir() && strings.HasSuffix(info.Name(), descSuffix+".pb")
}

func (reg *Registry) registerDescriptors(fds *descriptorpb.FileDescriptorSet) error {
	opts := protodesc.FileOptions{
		AllowUnresolvable: true,
	}
	for _, fdProto := range fds.File {
		if _, err := reg.files.FindFileByPath(fdProto.GetName()); err == nil {
			continue
		}
		fileDesc, err := opts.New(fdProto, reg.files)
		if err != nil {
			return fmt.Errorf("build descriptor for %s: %w", fdProto.GetName(), err)
		}

		if err := reg.files.RegisterFile(fileDesc); err != nil {
			return fmt.Errorf("register %s: %w", fileDesc.Path(), err)
		}
	}
	return nil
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
