// Package generator
package generator

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/paintmeyellow/terra/internal/descriptor"
	"github.com/stretchr/testify/assert"
)

type memoryFileWriter struct {
	files map[string]string
}

func (w *memoryFileWriter) WriteFile(path string, data []byte) error {
	w.files[path] = string(data)
	return nil
}

func TestNew(t *testing.T) {
	opts := []Option{
		ServiceName("test-service"),
		ProtoFiles([]string{"proto1", "proto2"}),
		ProtoServices([]descriptor.Service{
			{Name: "svc1", Path: "", Fullpath: ""},
			{Name: "svc2", Path: "", Fullpath: ""},
		}),
		Namespace("test-namespace"),
		WithPostgres(true),
	}
	o := Options{}
	for _, opt := range opts {
		opt(&o)
	}
	g := New(opts...)

	assert.Equal(t, o, g.opts)
	assert.Equal(t, templatesFS, g.src)
	assert.Equal(t, &realFileWriter{}, g.dest)
}

func TestGenerator_Generate(t *testing.T) {
	type fields struct {
		opts Options
		src  fs.FS
	}
	type result struct {
		destPath    string
		fileExists  bool
		fileContent string
	}
	tests := []struct {
		name    string
		fields  fields
		wantErr error
		res     result
	}{
		{
			name: "replace-service-name",
			fields: fields{
				opts: Options{ServiceName: "demo"},
				src: fstest.MapFS{
					"templates/cmd/__SERVICE_NAME__/main.go.tmpl": &fstest.MapFile{
						Data: []byte("package main\nconst Name = \"{{ .ServiceName }}\""),
					},
				},
			},
			res: result{
				destPath:    "cmd/demo/main.go",
				fileExists:  true,
				fileContent: "package main\nconst Name = \"demo\"",
			},
			wantErr: nil,
		},
		{
			name: "with-postgres",
			fields: fields{
				opts: Options{WithPostgres: true},
				src: fstest.MapFS{
					"templates/internal/repository/health.go.tmpl": &fstest.MapFile{
						Data: []byte("package repository\n"),
					},
				},
			},
			res: result{
				destPath:    "internal/repository/health.go",
				fileExists:  true,
				fileContent: "package repository\n",
			},
			wantErr: nil,
		},
		{
			name: "without-postgres",
			fields: fields{
				opts: Options{WithPostgres: false},
				src: fstest.MapFS{
					"templates/internal/repository/health.go.tmpl": &fstest.MapFile{
						Data: []byte("package repository\n"),
					},
				},
			},
			res: result{
				destPath:   "internal/repository/health.go",
				fileExists: false,
			},
			wantErr: nil,
		},
		{
			name: "with-custom-go-delims",
			fields: fields{
				opts: Options{ServiceName: "demo"},
				src: fstest.MapFS{
					"templates/ops/deployment.yaml.tmpl": &fstest.MapFile{
						Data: []byte("---\ngo_delims: [\"[[\", \"]]\"]\n---\nname: [[ .ServiceName ]]\nreplicas: {{ .Values.replicas }}\n"),
					},
				},
			},
			res: result{
				destPath:    "ops/deployment.yaml",
				fileExists:  true,
				fileContent: "name: demo\nreplicas: {{ .Values.replicas }}\n",
			},
			wantErr: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memDisk := memoryFileWriter{files: make(map[string]string)}
			g := &Generator{
				opts: tt.fields.opts,
				src:  tt.fields.src,
				dest: &memDisk,
			}
			err := g.Generate("templates")
			if tt.wantErr != nil {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr.Error())
			} else {
				assert.NoError(t, err)
				fileContent, ok := memDisk.files[tt.res.destPath]
				assert.Equal(t, tt.res.fileExists, ok)
				assert.Equal(t, tt.res.fileContent, fileContent)
			}
		})
	}
}
