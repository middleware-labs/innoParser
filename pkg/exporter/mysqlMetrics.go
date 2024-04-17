package exporter

import "fmt"

/*
TODO : All these strings type in these structs should be enums.
*/
type Rate struct {
	valuetype              string
	monotonic              bool
	aggregationTemporality string
}

func newRate(isMonotonic bool) Rate {
	return Rate{
		valuetype:              "int",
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

type RateMetric struct {
	metricName  string
	description string
	unit        Unit
	sum         Rate
}

func NewRateMetric(metricName string, description string, isMonotonic bool) (*RateMetric, error) {
	unit, err := findUnit(metricName)
	if err != nil {
		return nil, err
	}
	return &RateMetric{
		metricName:  metricName,
		description: description,
		unit:        unit,
		sum:         newRate(isMonotonic),
	}, nil
}

type GaugeMetric struct {
	metricName  string
	description string
	unit        Unit
	gauge       Gauge
}

func NewGaugeMetric(metricName string, description string) (*GaugeMetric, error) {
	unit, err := findUnit(metricName)
	if err != nil {
		return nil, err
	}

	return &GaugeMetric{
		metricName:  metricName,
		description: description,
		unit:        unit,
		gauge:       newGauge(),
	}, nil
}

func findUnit(metricName string) (Unit, error) {
	unit, err := AllMetricInfo.getUnitFromName(metricName)
	if err != nil {
		err := fmt.Errorf("can't find unit for metric: %s", metricName)
		return "", err
	}
	return unit, nil
}
