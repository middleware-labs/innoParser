package parser

import "fmt"

type MetricRecorder struct {
	Metrics map[string]int64
	/*
		TODO: Ideally, if there are no errors for a metric,
		its corresponding key should not exist in the map or the slice should be empty.
		Storing slices full of nil values might be unnecessary.
	*/
	Errs map[string][]error
}

func newMetricRecorder() *MetricRecorder {
	return &MetricRecorder{
		Metrics: make(map[string]int64),
		Errs:    make(map[string][]error),
	}
}

func (m *MetricRecorder) recordMetric(metricName string, metricValue int64, scraperErr error) {
	if scraperErr != nil {
		m.recordError(metricName, fmt.Errorf("scrapper error: %s", scraperErr.Error()))
		return
	}
	m.Metrics[metricName] = metricValue
}

func (m *MetricRecorder) recordACummalativeIntMetric(metricName string, metricIncrement int64, scraperErr error) {
	if scraperErr != nil {
		m.recordError(metricName, fmt.Errorf("scrapper error: %s", scraperErr.Error()))
		return
	}
	if _, exists := m.Metrics[metricName]; !exists {
		m.Metrics[metricName] = int64(metricIncrement)
	} else {
		m.Metrics[metricName] += int64(metricIncrement)
	}
}

func (m *MetricRecorder) recordACummalativeFloatMetric(metricName string, metricIncrement float64, scraperErr error) {
	if scraperErr != nil {
		m.recordError(metricName, fmt.Errorf("scrapper error: %s", scraperErr.Error()))
		return
	}
	if _, exists := m.Metrics[metricName]; !exists {
		m.Metrics[metricName] = int64(metricIncrement)
	} else {
		m.Metrics[metricName] += int64(metricIncrement)
	}
}

func (metrics *MetricRecorder) recordError(metricName string, err error) error {
	if _, exists := metrics.Errs[metricName]; !exists {
		metrics.Errs[metricName] = []error{}
	}
	metrics.Errs[metricName] = append(metrics.Errs[metricName], err)
	return nil
}
