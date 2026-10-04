// Package vendorer provides functionality for downloading and managing
// external protocol buffer dependencies into a local vendorpb directory.
package vendorer

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type File struct {
	URL string
	Out string
}

var deps = []File{
	{
		URL: "https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/annotations.proto",
		Out: "vendorpb/google/api/annotations.proto",
	},
	{
		URL: "https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/http.proto",
		Out: "vendorpb/google/api/http.proto",
	},
	{
		URL: "https://raw.githubusercontent.com/bufbuild/protovalidate/main/proto/protovalidate/buf/validate/validate.proto",
		Out: "vendorpb/buf/validate/validate.proto",
	},
}

func VendorAll() error {
	for _, dep := range deps {
		dir := filepath.Dir(dep.Out)
		if err := ensureDir(dir); err != nil {
			return err
		}
		if err := vendor(dep.URL, dep.Out); err != nil {
			return err
		}
	}
	return nil
}

func vendor(url, out string) error {
	file, err := os.Create(out)
	if err != nil {
		return err
	}
	defer file.Close()

	response, err := http.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	_, err = io.Copy(file, response.Body)
	if err != nil {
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
