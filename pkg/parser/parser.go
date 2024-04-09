package parser

import (
	"errors"
	"innoParser/pkg/sqlclient"
	"log"
	"regexp"
	"strconv"
	"strings"
)

/*
TODO:

	Add types for various types of metrics
		- can have example strings there
*/
type InnodbStatusParser struct {
	innoDBstatus string
	metrics      map[string]int64
	errs         map[string][]error //Metric Name and erro
}

func (parser *InnodbStatusParser) recordError(metricName string, err error) error {
	if _, exists := parser.errs[metricName]; !exists {
		parser.errs[metricName] = []error{}
	}
	parser.errs[metricName] = append(parser.errs[metricName], err)
	return nil
}

func (parser *InnodbStatusParser) SetInnodbStatus() error {
	innoDBstatus, err := sqlclient.GetInnodbStatus()
	parser.innoDBstatus = innoDBstatus
	if err != nil {
		log.Fatal("Failed to get innodb status")
		return err
	}
	return nil
}

func (parser *InnodbStatusParser) recordAMetric(
	nameOfMetric string, // Innodb_mutex_spin_waits
	metricPosition int,
	rowToParse []string,
) {
	if len(rowToParse) < metricPosition {
		err := errors.New("can't find %s metric in the row")
		parser.recordError(nameOfMetric, err)
	} else {
		new_metric_value, err := strconv.Atoi(string(rowToParse[metricPosition]))
		if err != nil {
			parser.recordError(nameOfMetric, err)
		} else {
			parser.metrics[nameOfMetric] = int64(new_metric_value)
		}
	}
}

func NewInnodbStatusParser(status string) (*InnodbStatusParser, error) {
	return &InnodbStatusParser{
		innoDBstatus: status,
	}, nil
}

func (parser *InnodbStatusParser) ParseStatus() (map[string]int64, error) {
	metricsMap := make(map[string]int64)

	// for scanner.Scan() {
	// 	fmt.Println(scanner.Text())
	// }

	// if err := scanner.Err(); err != nil {
	// 	fmt.Printf("error occurred: %v\n", err)
	// }
	// return metricsMap, nil
	// Compile a regular expression to match one or more spaces.
	// This will be used to split each line into parts.
	spaceRegexp := regexp.MustCompile(`\s+`)

	// Split the input text into lines.
	lines := strings.Split(parser.innoDBstatus, "\n")

	for _, line := range lines {
		// Strip leading and trailing whitespace from the line.
		line = strings.TrimSpace(line)

		// Split the line into parts based on one or more spaces.
		row := spaceRegexp.Split(line, -1)

		// Strip specific characters from each part.
		for i, item := range row {
			item = strings.Trim(item, ",;")
			item = strings.Trim(item, "[]")
			row[i] = item
		}
		// At this point, 'row' is a slice of strings

		// TODO: This just looks bad
		var bufferID int64 = -1
		if strings.HasPrefix("---BUFFER POOL", line) && len(row) > 2 {
			if len(row) < 3 {
				log.Fatalf("Error: Expected at least 3 elements in 'row', got: %d", len(row))
			} else {
				buffID, err := strconv.Atoi(row[2])
				if err != nil {
					log.Fatalf("Could not convert buffID to int. Got %s", row[2])
				} else {
					bufferID = int64(buffID)
				}
			}
		}

		if strings.Index(line, "Mutex spin waits") == 0 {
			// Mutex spin waits 79626940, rounds 157459864, OS waits 698719
			// Mutex spin waits 0, rounds 247280272495, OS waits 316513438
			parser.recordAMetric(
				"Innodb_mutex_spin_waits", //Name of metric
				3,                         // Metric Position
				row,                       // Row to parse
			)
			parser.recordAMetric(
				"Innodb_mutex_spin_rounds",
				5,
				row,
			)
			parser.recordAMetric(
				"Innodb_mutex_os_waits",
				8,
				row,
			)
		}

		_ = bufferID
	}
	return metricsMap, nil
}
