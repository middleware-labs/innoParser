package exporter

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

type MetricsInfoFromCSV struct {
	Info map[string]map[string]string
	Err  error
}

func NewMetricsInfo() *MetricsInfoFromCSV {
	info, err := ParseCSV()
	return &MetricsInfoFromCSV{
		Info: info,
		Err:  err,
	}

}

func (info MetricsInfoFromCSV) getUnitFromName(metricName string) (Unit, error) {
	metricInfo, ok := info.Info[metricName]
	if !ok {
		err := fmt.Errorf("cannot find information about %s in metrics info", metricName)
		return "", err
	}
	unit, ok := metricInfo["unit_name"]

	if !ok {
		err := fmt.Errorf("cannot find unit of %s metric", metricName)
		return "", err
	}

	perUnit, perUnitOK := metricInfo["per_unit_name"]

	if unit == "transaction" {
		if perUnitOK {
			return TransactionPerSecondUnit, nil
		}
		return TransactionUnit, nil
	} else if unit == "byte" {
		if perUnitOK {
			return BytePerSecondUnit, nil
		}
		return ByteUnit, nil
	} else if unit == "node" {
		return NodeUnit, nil
	} else if unit == "fraction" {
		if perUnitOK {
			return FractionPerSecondUnit, nil
		}
		return FractionUnit, nil
	} else if unit == "nanosecond" {
		return NanosecondUnit, nil
	} else if unit == "mebibyte" {
		return MebibyteUnit, nil
	} else if unit == "row" {
		if perUnitOK {
			return RowPerSecondUnit, nil
		}
		return RowUnit, nil
	} else if unit == "operation" {
		if perUnitOK {
			return OperationPerSecondUnit, nil
		}
		return OperationUnit, nil
	} else if unit == "page" {
		if perUnitOK {
			return PagePerSecondUnit, nil
		}
		return PageUnit, nil
	} else if unit == "read" {
		if perUnitOK {
			return ReadPerSecondUnit, nil
		}
		return ReadUnit, nil
	} else if unit == "write" {
		if perUnitOK {
			return WritePerSecondUnit, nil
		}
		return WriteUnit, nil
	} else if unit == "wait" {
		if perUnitOK {
			return WaitPerSecondUnit, nil
		}
		return WaitUnit, nil
	} else if unit == "ms" {
		return MicrosecondUnit, nil
	} else if unit == "lock" {
		return LockUnit, nil
	} else if unit == "query" {
		if perUnitOK {
			return QueryPerSecondUnit, nil
		}
		return QueryUnit, nil
	} else if unit == "percent" {
		return PercentUnit, nil
	} else if unit == "hit" {
		if perUnitOK {
			return HitPerSecondUnit, nil
		}
		return "", nil // As there is only hit/s unit
	} else if unit == "miss" {
		if perUnitOK {
			return MissPerSecondUnit, nil
		}
		return "", nil // As there is only miss/s unit
	} else if unit == "flush" {
		return FlushUnit, nil
	} else if unit == "thread" {
		return ThreadUnit, nil
	} else if unit == "connection" {
		return ConnectionUnit, nil
	} else if unit == "error" {
		return ErrorUnit, nil
	} else if unit == "block" {
		return BlockUnit, nil
	} else if unit == "event" {
		if perUnitOK {
			return EventPerSecondUnit, nil
		}
		return EventUnit, nil
	} else if unit == "" {
		return IntUnit, nil
	} else {
		fmt.Println("Unit found in the INFO: ", unit)
		fmt.Println("Per unit found in the INFO: ", perUnit)
		fmt.Println("For the metric:", metricName)
		return "UNKNOWN", fmt.Errorf("unknown unit type for %s metric: %s", metricName, unit)
	}
}

func ParseCSV() (map[string]map[string]string, error) {
	// Open the CSV file
	f, err := os.Open("metadata.csv")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return nil, err
	}
	defer f.Close()

	// Create a CSV reader
	r := csv.NewReader(f)

	// Read the first line to get headers
	headers, err := r.Read()
	if err != nil {
		fmt.Println("Error reading headers:", err)
		return nil, err
	}

	// Map to hold the metrics
	metrics := make(map[string]map[string]string)

	// Read each record
	for {
		record, err := r.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			fmt.Println("Error reading record:", err)
			continue
		}

		metricName := record[0]
		metricData := make(map[string]string)
		for i, header := range headers {
			if i >= len(record) {
				break
			}
			metricData[strings.TrimSpace(header)] = strings.TrimSpace(record[i])
		}
		metrics[metricName] = metricData
	}

	// Output the parsed data
	return metrics, nil
}
