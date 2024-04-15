package parser

type MetricRecorder struct {
	Metrics map[string]int64
	Errs    map[string][]error
}

func newMetricRecorder() *MetricRecorder {
	return &MetricRecorder{
		Metrics: make(map[string]int64),
		Errs:    make(map[string][]error),
	}
}

func (m *MetricRecorder) recordMetric(metricName string, metricValue int64) {
	m.Metrics[metricName] = metricValue
}

func (m *MetricRecorder) recordACummalativeIntMetric(metricName string, metricIncrement int64) {
	if _, exists := m.Metrics[metricName]; !exists {
		m.Metrics[metricName] = int64(metricIncrement)
	} else {
		m.Metrics[metricName] += int64(metricIncrement)
	}
}

func (m *MetricRecorder) recordACummalativeFloatMetric(metricName string, metricIncrement float64) {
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
