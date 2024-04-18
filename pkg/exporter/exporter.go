package exporter

import (
	"fmt"
	"innoParser/pkg/parser"
	"log"
	"os"

	"gopkg.in/yaml.v2"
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

	for _, rateMetricInfo := range ex.AllRateMetricInfo {
		metricYaml := map[string]RateMetricInfoYaml{
			rateMetricInfo.metricName: *NewRateMetricInfoYaml(
				rateMetricInfo.description, rateMetricInfo.unit, rateMetricInfo.sum.monotonic,
			),
		}
		_ = metricYaml
		err := exportRateMetricsToYAML(metricYaml, "metrics.yaml")
		if err != nil {
			log.Fatalf("Failed to write metrics to YAML: %v", err)
		}
	}

	for _, gaugeMetricInfo := range ex.AllGaugeMetricInfo {
		metricYaml := map[string]GaugeMetricInfoYaml{
			gaugeMetricInfo.metricName: *NewGaugeMetricInfoYaml(
				gaugeMetricInfo.description, gaugeMetricInfo.unit,
			),
		}
		_ = metricYaml
		err := exportGaugeMetricsToYAML(metricYaml, "metrics.yaml")
		if err != nil {
			log.Fatalf("Failed to write metrics to YAML: %v", err)
		}
	}
}
func exportRateMetricsToYAML(metrics map[string]RateMetricInfoYaml, filename string) error {
	data, err := yaml.Marshal(&metrics)
	if err != nil {
		return err
	}

	// Open the file in append mode, create it if it doesn't exist
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	// Write the YAML data to the file, appending it
	if _, err = file.Write(data); err != nil {
		return err
	}
	return nil
}

func exportGaugeMetricsToYAML(metrics map[string]GaugeMetricInfoYaml, filename string) error {
	data, err := yaml.Marshal(&metrics)
	if err != nil {
		return err
	}

	// Open the file in append mode, create it if it doesn't exist
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	// Write the YAML data to the file, appending it
	if _, err = file.Write(data); err != nil {
		return err
	}
	return nil
}

// func exportRateMetricsToYAML(metrics map[string]RateMetricInfoYaml, filename string) error {
// 	data, err := yaml.Marshal(&metrics)
// 	if err != nil {
// 		return err
// 	}

// 	return os.WriteFile(filename, data, 0644)
// }

// func exportGagueMetricsToYAML(metrics map[string]GaugeMetricInfoYaml, filename string) error {
// 	data, err := yaml.Marshal(&metrics)
// 	if err != nil {
// 		return err
// 	}

// 	return os.WriteFile(filename, data, 0644)
// }
