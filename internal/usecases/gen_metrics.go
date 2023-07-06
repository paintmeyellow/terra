package usecases

import (
	"context"
	_ "embed"
	"io/ioutil"
	"os"
)

//go:embed templates/metrics.go.tpl
var metricsTpl string

type GenMetricsUcase struct {
}

func NewGetMetricsUcase() *GenMetricsUcase {
	return &GenMetricsUcase{}
}

func (ucase *GenMetricsUcase) Handle(ctx context.Context, path string) error {
	dest := path + "/metrics"

	if err := os.MkdirAll(dest, os.ModePerm); err != nil {
		return err
	}

	if err := ioutil.WriteFile(dest+"/metrics.go", []byte(metricsTpl), 0644); err != nil {
		return err
	}
	return nil
}
