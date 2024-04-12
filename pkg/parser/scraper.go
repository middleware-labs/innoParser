package parser

import (
	"fmt"
	"strconv"
)

// type GaugeIntMetricScrapper interface {
// 	readIntMetric(rowToScrape []string, metricName string, metricPosition int) (int64, error)
// }

type IntMetricScraper interface {
	readIntMetric() (int64, error)
	readSumIntMetrics() (int64, error)
}

type FloatMetricScraper interface {
	readFloatMetric() (float64, error)
}

// TODO: Better name. It just parses from a line
type LineMetricScraper struct {
	RowToScrape     []string
	MetricName      string
	MetricPosition  int
	MetricPositions []int
	Errs            []error
}

func newLineMetricScraper() *LineMetricScraper {
	return &LineMetricScraper{
		RowToScrape: make([]string, 0),
		Errs:        make([]error, 0), //TODO: these errors are not yet appended to the MetricRecoder structs's err collection. Investigate the error handling
	}
}

func (mr *LineMetricScraper) readIntMetric() (int64, error) {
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

func (mr *LineMetricScraper) readSumIntMetrics() (int64, error) {
	newMetricValue := 0
	for _, metricPosition := range mr.MetricPositions {
		if len(mr.RowToScrape) <= metricPosition {
			err := fmt.Errorf("cannot find metric %s in the row", mr.MetricName)
			mr.Errs = append(mr.Errs, err)
			return -1, err
		} else {
			partialMetricValue, err := strconv.Atoi(mr.RowToScrape[metricPosition])
			if err != nil {
				mr.Errs = append(mr.Errs, err)
				return -1, err
			}
			newMetricValue += partialMetricValue
		}
	}
	return int64(newMetricValue), nil
}

func (mr *LineMetricScraper) readFloatMetric() (float64, error) {
	if len(mr.RowToScrape) <= mr.MetricPosition {
		err := fmt.Errorf("cannot find metric %s in the row", mr.MetricName)
		mr.Errs = append(mr.Errs, err)
		return -1.0, err
	} else {
		newMetricValue, err := strconv.ParseFloat(string(mr.RowToScrape[mr.MetricPosition]), 64)
		if err != nil {
			mr.Errs = append(mr.Errs, err)
			return -1.0, err
		}
		return newMetricValue, nil
	}

}

// func (mr *LineMetricScraper) updateCummulativeIntMetric() (int64, error) {
// 	if len(mr.RowToScrape) <= mr.MetricPosition {
// 		err := fmt.Errorf("cannot find metric %s in the", mr.MetricName)
// 		mr.Errs = append(mr.Errs, err)
// 	} else {
// 		newMetricIncrement, err := strconv.Atoi(string(mr.RowToScrape[mr.MetricPosition]))
// 		if err != nil {
// 			mr.Errs = append(mr.Errs, err)
// 			return -1, err
// 		} else {
// 			if _, ex
// 		}

// 	}

// }
