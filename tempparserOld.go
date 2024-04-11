package main

import (
	"errors"
	"fmt"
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
	errs         map[string][]error //Metric Name and error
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

func (parser *InnodbStatusParser) recordAMetricWithValue(
	nameOfMetric string,
	value int64,
) {
	parser.metrics[nameOfMetric] = value
}

func (parser *InnodbStatusParser) recordACummalativeMetricByIncrement(
	nameOfMetric string,
	metricIncrement int,
) {
	if _, exists := parser.metrics[nameOfMetric]; !exists {
		parser.metrics[nameOfMetric] = int64(metricIncrement)
	} else {
		parser.metrics[nameOfMetric] += int64(metricIncrement)
	}
}

func (parser *InnodbStatusParser) recordACummalativeMetric(
	nameOfMetric string,
	metricIncrementPosition int,
	rowToParse string,
) {
	if len(rowToParse) < int(metricIncrementPosition) {
		err := fmt.Errorf("cant find %s metric in the row", nameOfMetric)
		parser.recordError(nameOfMetric, err)
	} else {
		metricIncrement, err := strconv.Atoi(string(rowToParse[metricIncrementPosition]))
		if err != nil {
			fmt.Println(err.Error())
			parser.recordError(nameOfMetric, err)
		} else {
			if _, exists := parser.metrics[nameOfMetric]; !exists {
				parser.metrics[nameOfMetric] = int64(metricIncrement)
			} else {
				parser.metrics[nameOfMetric] += int64(metricIncrement)
			}
		}
	}

}

func (parser *InnodbStatusParser) recordAMetric(
	nameOfMetric string,
	metricPosition int,
	rowToParse []string,
) {
	if len(rowToParse) < metricPosition {
		err := errors.New("can't find %s metric in the row")
		parser.recordError(nameOfMetric, err)
	} else {
		new_metric_value, err := strconv.Atoi(string(rowToParse[metricPosition]))
		if err != nil {
			fmt.Println(err.Error())
			parser.recordError(nameOfMetric, err)
		} else {
			parser.metrics[nameOfMetric] = int64(new_metric_value)
		}
	}
}

func NewInnodbStatusParserOld(status string) (*InnodbStatusParser, error) {
	return &InnodbStatusParser{
		innoDBstatus: status,
		metrics:      make(map[string]int64),
	}, nil
}

func (parser *InnodbStatusParser) ParseStatus() (map[string]int64, error) {

	spaceRegexp := regexp.MustCompile(`\s+`)

	// Split the input text into lines.
	lines := strings.Split(parser.innoDBstatus, "\n")
	var txn_seen bool = false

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
				if err != nil { // for scanner.Scan() {
					// 	fmt.Println(scanner.Text())
					// }

					// if err := scanner.Err(); err != nil {
					// 	fmt.Printf("error occurred: %v\n", err)
					// }
					// return metricsMap, nil
					// Compile a regular expression to match one or more spaces.
					// This will be used to split each line into parts.
					log.Fatalf("Could not convert buffID to int. Got %s", row[2])
				} else {
					bufferID = int64(buffID)
				}
			}
		}

		// Initing some of the cummulative metrics
		// parser.recordAMetricWithValue("Innodb_semaphore_waits", 0)
		// parser.recordAMetricWithValue("Innodb_current_transactions", 0)
		// parser.recordAMetricWithValue("Innodb_active_transactions", 0)
		// parser.recordAMetricWithValue("Innodb_tables_in_use", 0)
		// parser.recordAMetricWithValue("Innodb_locked_tables", 0)

		if strings.Index(line, "Mutex spin waits") == 0 { //Semaphores ---------------------------------------------------------------------------
			// Mutex spin waits 79626940, rounds 157459864, OS waits 698719
			// Mutex spin waits 0, rounds 247280272495, OS waits 316513438
			parser.recordAMetric("Innodb_mutex_spin_waits", 3, row)
			parser.recordAMetric("Innodb_mutex_spin_rounds", 5, row)
			parser.recordAMetric("Innodb_mutex_os_waits", 8, row)

		} else if strings.Index(line, "RW-shared spins") == 0 && strings.Index(line, ";") > 0 {
			//     # RW-shared spins 3859028, OS waits 2100750; RW-excl spins
			//     # 4641946, OS waits 1530310
			parser.recordAMetric("Innodb_s_lock_spin_waits", 2, row)
			parser.recordAMetric("Innodb_x_lock_spin_waits", 8, row)
			parser.recordAMetric("Innodb_s_lock_os_waits", 5, row)
			parser.recordAMetric("Innodb_x_lock_os_waits", 11, row)

		} else if strings.Index(line, "RW-shared spins") == 0 && !strings.Contains(line, "; RW-excl spins") {
			// Post 5.5.17 SHOW ENGINE INNODB STATUS syntax
			// RW-shared spins 0, rounds 0, OS waits 0
			// results['Innodb_s_lock_spin_rounds'] = long(row[4])
			parser.recordAMetric("Innodb_s_lock_spin_waits", 2, row)
			parser.recordAMetric("Innodb_s_lock_spin_rounds", 4, row)
			parser.recordAMetric("Innodb_s_lock_os_waits", 7, row)

		} else if strings.Index(line, "RW-excl spins") == 0 {
			// Post 5.5.17 SHOW ENGINE INNODB STATUS syntax
			// RW-excl spins 0, rounds 0, OS waits 0
			parser.recordAMetric("Innodb_x_lock_spin_waits", 2, row)
			parser.recordAMetric("Innodb_x_lock_spin_rounds", 4, row)
			parser.recordAMetric("Innodb_x_lock_os_waits", 7, row)
		} else if strings.Index(line, "seconds the semaphore:") > 0 {
			// --Thread 907205 has waited at handler/ha_innodb.cc line 7156 for 1.00 seconds the semaphore:
			parser.recordACummalativeMetricByIncrement("Innodb_semaphore_waits", 1)
			parser.recordACummalativeMetric()
			// if len(row) < 9 {
			// 	err := errors.New("can't find metric in the row")
			// 	parser.recordError("Innodb_semaphore_wait_time", err)
			// } else {
			// 	new_metric_value, err := strconv.ParseFloat(string(row[9]), 64)
			// 	if err != nil {
			// 		parser.recordError("Innodb_semaphore_wait_time", err)
			// 	} else {
			// 		parser.metrics["Innodb_semaphore_wait_time"] = int64(new_metric_value) * 1000
			// 	}
			// }
		} else if strings.Index(line, "Trx id counter") == 0 { // Transactions ----------------------------------------------------------
			//  The beginning of the TRANSACTIONS section: start counting
			//  transactions
			//  Trx id counter 0 1170664159
			//  Trx id counter 861B144C
			txn_seen = true
		} else if strings.Index(line, "History list length") == 0 {
			// History list length 132
			parser.recordAMetric("Innodb_history_list_length", 3, row)
		} else if txn_seen && strings.Index(line, "---TRANSACTION") == 0 {
			// ---TRANSACTION 0, not started, process no 13510, OS thread id 1170446656
			parser.metrics["Innodb_current_transactions"] += 1
			if strings.Index(line, "ACTIVE") > 0 {
				parser.metrics["Innodb_active_transactions"] += 1
			}
		} else if strings.Index(line, "read views open inside InnoDB") > 0 {
			// 1 read views open inside InnoDB
			parser.recordAMetric("Innodb_read_views", 0, row)
		} else if strings.Index(line, "mysql tables in use") == 0 { // TODO: Write a way to record a cummulative metric
			// mysql tables in use 2, locked 2
			if len(row) < 4 {
				err := errors.New("can't find metric {Innodb_tables_in_use in the row}")
				parser.recordError("Innodb_tables_in_use", err)
			} else if len(row) < 6 {
				err := errors.New("can't find metric {Innodb_locked_tables} in the row")
				parser.recordError("Innodb_tables_in_use", err)
			} else {

			}

		}
		_ = bufferID
	}
	return parser.metrics, nil
}
