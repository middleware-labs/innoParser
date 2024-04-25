package exporter

import (
	"fmt"
)

/*
TODO : All these strings type in these structs should be enums. I.E. All the metric names or SHOULD IT?
*/
type Rate struct {
	value_type             string
	input_type             string
	monotonic              bool
	aggregationTemporality string
}

func newRate(isMonotonic bool) Rate {
	return Rate{
		value_type:             "int",
		input_type:             "string",
		monotonic:              isMonotonic,
		aggregationTemporality: "cummulative",
	}
}

type Gauge struct {
	value_type string
}

func newGauge() Gauge {
	return Gauge{
		value_type: "int",
	}
}

type RateMetricInfo struct {
	metricName  string
	description string
	unit        Unit
	sum         Rate
}

func NewRateMetricInfo(metricName string, description string, isMonotonic bool) (
	*RateMetricInfo, error,
) {
	unit, err := findUnit(metricName)
	if err != nil {
		return nil, err
	}
	return &RateMetricInfo{
		metricName:  metricName,
		description: description,
		unit:        unit,
		sum:         newRate(isMonotonic),
	}, nil
}

type GaugeMetricInfo struct {
	metricName  string
	description string
	unit        Unit
	gauge       Gauge
}

func NewGaugeMetricInfo(metricName string, description string) (*GaugeMetricInfo, error) {
	unit, err := findUnit(metricName)
	if err != nil {
		return nil, err
	}

	return &GaugeMetricInfo{
		metricName:  metricName,
		description: description,
		unit:        unit,
		gauge:       newGauge(),
	}, nil
}

func findUnit(metricName string) (Unit, error) {
	info := AllMetricInfo
	unit, err := info.getUnitFromName(metricName)
	if err != nil {
		// fmt.Println("Cant find unit for metric", metricName)
		// fmt.Print(err)
		err := fmt.Errorf("can't find unit for metric: %s", metricName)
		return "", err
	}
	return unit, nil
}
