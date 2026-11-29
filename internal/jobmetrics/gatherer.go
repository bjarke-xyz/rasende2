package jobmetrics

import (
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
)

// Gatherer hands the job metrics to client_golang, for an app that already
// serves /metrics through it: promhttp.HandlerFor(prometheus.Gatherers{...,
// jobmetrics.Gatherer()}, ...). Only these apps carry this file; jobmetrics.go
// itself is the same, dependency-free, in every app.
func Gatherer() prometheus.Gatherer {
	return prometheus.GathererFunc(func() ([]*dto.MetricFamily, error) {
		parser := expfmt.NewTextParser(model.UTF8Validation)
		byName, err := parser.TextToMetricFamilies(strings.NewReader(Text()))
		if err != nil {
			return nil, err
		}
		families := make([]*dto.MetricFamily, 0, len(byName))
		for _, f := range byName {
			families = append(families, f)
		}
		return families, nil
	})
}
