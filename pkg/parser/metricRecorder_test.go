package parser

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TODO add failing tests
func TestNewMetricRecorder(t *testing.T) {
	mr := newMetricRecorder()
	assert.NotNil(t, mr)
	assert.NotNil(t, mr.Metrics)
	assert.NotNil(t, mr.Errs)
}

func TestRecordMetric(t *testing.T) {
	mr := newMetricRecorder()
	mr.recordMetric("testMetric", 123, nil)
	assert.Equal(t, int64(123), mr.Metrics["testMetric"], "Metric value should be recorded correctly")
}

func TestRecordACummalativeIntMetric(t *testing.T) {
	mr := newMetricRecorder()
	mr.recordACummalativeIntMetric("testMetric", 10, nil)
	assert.Equal(t, int64(10), mr.Metrics["testMetric"], "Initial metric value should be set")

	// Increment the metric
	mr.recordACummalativeIntMetric("testMetric", 5, nil)
	assert.Equal(t, int64(15), mr.Metrics["testMetric"], "Metric value should increment correctly")
}

func TestRecordACummalativeFloatMetric(t *testing.T) {
	mr := newMetricRecorder()
	mr.recordACummalativeFloatMetric("testMetric", 2.5, nil)
	assert.Equal(t, int64(2), mr.Metrics["testMetric"], "Float to Int conversion should drop the decimal")

	// Increment the metric
	mr.recordACummalativeFloatMetric("testMetric", 3.1, nil)
	assert.Equal(t, int64(5), mr.Metrics["testMetric"], "Metric value should increment and drop decimal")
}

func TestRecordError(t *testing.T) {
	mr := newMetricRecorder()
	err1 := errors.New("first error")
	mr.recordError("testMetric", err1)

	assert.Contains(t, mr.Errs["testMetric"], err1, "Error should be recorded in the slice")

	// Record another error
	err2 := errors.New("second error")
	mr.recordError("testMetric", err2)
	assert.Contains(t, mr.Errs["testMetric"], err2, "Second error should also be recorded")
	assert.Len(t, mr.Errs["testMetric"], 2, "There should be two errors recorded")
}
