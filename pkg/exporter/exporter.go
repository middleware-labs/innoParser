package exporter

import (
	"fmt"
	"innoParser/pkg/parser"
)

type Exporter struct {
	metricRecoder      parser.MetricRecorder
	Errs               map[string][]error
	AllRateMetricInfo  []RateMetricInfo
	AllGaugeMetricInfo []GaugeMetricInfo
}

func NewExporter(
	metricRecorder parser.MetricRecorder,
) *Exporter {
	return &Exporter{
		metricRecoder:      metricRecorder,
		Errs:               make(map[string][]error),
		AllRateMetricInfo:  make([]RateMetricInfo, 0),
		AllGaugeMetricInfo: make([]GaugeMetricInfo, 0),
	}
}

func (ex *Exporter) recordError(metricName string, err error) error {
	if _, exists := ex.Errs[metricName]; !exists {
		ex.Errs[metricName] = []error{}
	}
	ex.Errs[metricName] = append(ex.Errs[metricName], err)
	return nil
}

func (ex *Exporter) Export() {
	for metricName, _ := range ex.metricRecoder.Metrics {
		metricDetail, ok := INNODB_VARS[metricName]
		if !ok {
			err := fmt.Errorf("exportor error: no info about the recorded metric: %s", metricName)
			ex.recordError(metricName, err)
		}

		if metricDetail.MetricType == RATE {
			newRateMetricInfo, err := NewRateMetricInfo(metricDetail.NewName, metricDetail.Description, false)

			if err != nil {
				// err := fmt.Errorf("cannot create metric info for RATE metric: %s", metricName)
				ex.recordError(metricName, err)
				continue
			}
			ex.AllRateMetricInfo = append(ex.AllRateMetricInfo, *newRateMetricInfo)
			// pp.Print(rateMetricInfo)
		} else if metricDetail.MetricType == MONOTONIC {
			newRateMetricInfo, err := NewRateMetricInfo(metricDetail.NewName, metricDetail.Description, true)
			if err != nil {
				// err := fmt.Errorf("cannot create metric info for GAUGE metric: %s", metricName)
				ex.recordError(metricName, err)
				continue
			}
			ex.AllRateMetricInfo = append(ex.AllRateMetricInfo, *newRateMetricInfo)
			// pp.Print(rateMetricInfo)
		} else if metricDetail.MetricType == GAUGE {
			newGaugeMetricInfo, err := NewGaugeMetricInfo(metricDetail.NewName, metricDetail.Description)
			if err != nil {
				// err := fmt.Errorf("cannot create metric info for GAUGE metric: %s", metricName)
				ex.recordError(metricName, err)
				continue
			}
			ex.AllGaugeMetricInfo = append(ex.AllGaugeMetricInfo, *newGaugeMetricInfo)
			// pp.Print(gaugeMetricInfo)
		}
	}
}
