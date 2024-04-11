package parser

import (
	"fmt"
	"strconv"
)

// type GaugeIntMetricScrapper interface {
// 	readGaugeIntMetric(rowToScrape []string, metricName string, metricPosition int) (int64, error)
// }

type GaugeIntMetricScraper interface {
	readGaugeIntMetric() (int64, error)
}

// TODO: Better name. It just parses from a line
type LineMetricScraper struct {
	RowToScrape    []string
	MetricName     string
	MetricPosition int
	Errs           []error
}

func newLineMetricScraper() *LineMetricScraper {
	return &LineMetricScraper{
		RowToScrape: make([]string, 0),
		Errs:        make([]error, 0),
	}
}

func (mr *LineMetricScraper) readGaugeIntMetric() (int64, error) {
	if len(mr.RowToScrape) <= mr.MetricPosition {
		err := fmt.Errorf("cannot find metric %s in the row", mr.MetricName)
		mr.Errs = append(mr.Errs, err)
		return -1, err
	} else {
		newMetricValue, err := strconv.Atoi(mr.RowToScrape[mr.MetricPosition])
		if err != nil {
			mr.Errs = append(mr.Errs, err)
			return -1, err
		}
		return int64(newMetricValue), nil
	}
}

// func (mr *LineMetricScpraper) readGaugeIntMetric(rowToScrape []string, metricName string, metricPosition int) (int64, error) {
// 	if len(rowToScrape) <= metricPosition {
// 		err := fmt.Errorf("cannot find metric %s in the row", metricName)
// 		mr.errs = append(mr.errs, err)
// 		return -1, err
// 	} else {
// 		newMetricValue, err := strconv.Atoi(rowToScrape[metricPosition])
// 		if err != nil {
// 			mr.errs = append(mr.errs, err)
// 			return -1, err
// 		}
// 		return int64(newMetricValue), nil
// 	}
// }
