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

	if perUnitOK && perUnit == "second" {
		unit += "/s" // Append "/s" for per-second units
	}

	switch unit {
	case "transaction":
		if perUnitOK {
			return TransactionPerSecondUnit, nil
		}
		return TransactionUnit, nil
	case "byte":
		if perUnitOK {
			return BytePerSecondUnit, nil
		}
		return ByteUnit, nil
	case "node":
		return NodeUnit, nil
	case "fraction":
		if perUnitOK {
			return FractionPerSecondUnit, nil
		}
		return FractionUnit, nil
	case "nanosecond":
		return NanosecondUnit, nil
	case "mebibyte":
		return MebibyteUnit, nil
	case "row":
		if perUnitOK {
			return RowPerSecondUnit, nil
		}
		return RowUnit, nil
	case "operation":
		if perUnitOK {
			return OperationPerSecondUnit, nil
		}
		return OperationUnit, nil
	case "page":
		if perUnitOK {
			return PagePerSecondUnit, nil
		}
		return PageUnit, nil
	case "read":
		if perUnitOK {
			return ReadPerSecondUnit, nil
		}
		return ReadUnit, nil
	case "write":
		if perUnitOK {
			return WritePerSecondUnit, nil
		}
		return WriteUnit, nil
	case "ms":
		return MicrosecondUnit, nil
	case "lock":
		return LockUnit, nil
	case "query":
		if perUnitOK {
			return QueryPerSecondUnit, nil
		}
		return QueryUnit, nil
	case "percent":
		return PercentUnit, nil

	case "hit":
		if perUnitOK {
			return HitPerSecondUnit, nil
		}
		return "", nil // As there is only hit/s unit
	case "miss":
		if perUnitOK {
			return MissPerSecondUnit, nil
		}
		return "", nil // As there is only miss/s unit
	case "thread":
		return ThreadUnit, nil
	case "connection":
		return ConnectionUnit, nil
	case "error":
		return ErrorUnit, nil
	case "block":
		return BlockUnit, nil

	default:
		return "", fmt.Errorf("unknown unit type for %s metric: %s", metricName, unit)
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
