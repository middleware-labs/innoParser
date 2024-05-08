package parser

import (
	"fmt"

	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/k0kubun/pp"
	"github.com/middleware-labs/innoParser/pkg/sqlclient"
)

/*
TODO: Should we create this as an Interface, so that we can create a mockparser
more easily. And also add room for parsing for other integrations as well.
*/
type InnodbStatusParser struct {
	InnodbStatus string
	Recorder     *MetricRecorder
	mySQLClient  sqlclient.Client
	ms           IntMetricScraper
}

func NewInnodbStatusParser() (*InnodbStatusParser, error) {
	r := &InnodbStatusParser{
		Recorder: newMetricRecorder(),
		ms:       &LineMetricScraper{},
	}
	return r, nil
}

func (sp *InnodbStatusParser) SetInnodbStatusFromString(inputString string) {
	sp.InnodbStatus = inputString
}

// TODO: This method should be of another sibiling struct
func (sp *InnodbStatusParser) SetInnodbStatusFromSlice(inputLines []string) error {
	status := ""
	for _, line := range inputLines {
		pp.Println(line)
		status += line
	}
	sp.InnodbStatus = status
	return nil
}

func (sp *InnodbStatusParser) SetInnodbStatusFromSQLClient(client sqlclient.Client) error {

	sp.mySQLClient = client
	InnodbStatus, err := sp.mySQLClient.GetInnodbStatus()
	sp.InnodbStatus = InnodbStatus
	// fmt.Println(sp.InnodbStatus)
	if err != nil {
		err := fmt.Errorf("failed to get Innodb status: %s", err.Error())
		return err
	}
	return nil
}

func (sp *InnodbStatusParser) recordACummalativeLineMetric(
	metricName string,
	metricPosition int,
	rowToScrape []string,
	scrapper *LineMetricScraper,
) {
	scrapper.MetricName = metricName
	scrapper.MetricPosition = metricPosition
	scrapper.RowToScrape = rowToScrape
	metricValue, err := scrapper.readIntMetric()
	sp.Recorder.recordACummalativeIntMetric(metricName, metricValue, err)
	// sp.Recorder.recordError(metricName, err)
}

func (sp *InnodbStatusParser) recordACummalativeLineMetricFunc(
	metricName string,
	metricPosition int,
	rowToScrape []string,
	timesfunc func(val int64) int64,
	scrapper *LineMetricScraper,
) {
	scrapper.MetricName = metricName
	scrapper.MetricPosition = metricPosition
	scrapper.RowToScrape = rowToScrape
	metricValue, err := scrapper.readIntMetric()
	metricValue = timesfunc(metricValue)
	sp.Recorder.recordACummalativeIntMetric(metricName, metricValue, err)
	// sp.Recorder.recordError(metricName, err)
}

func (sp *InnodbStatusParser) updatecumulativeFloatMetricByConstantFunc(
	metricName string,
	metricPosition int,
	rowToScrape []string,
	f func(val float64) int64,
	scraper *LineMetricScraper,
) {
	scraper.MetricName = metricName
	scraper.MetricPosition = metricPosition
	scraper.RowToScrape = rowToScrape
	metricvalue, err := scraper.readFloatMetric()
	intMetricvalue := f(metricvalue)
	sp.Recorder.recordACummalativeFloatMetric(metricName, float64(intMetricvalue), err)
	// sp.Recorder.recordError(metricName, err)
}

func (sp *InnodbStatusParser) updatecumulativeIntMetricByConstant(
	metricName string,
	increment int64,
) {
	sp.Recorder.recordACummalativeIntMetric(metricName, increment, nil)
}

func (sp *InnodbStatusParser) recordASumMetric(
	metricName string,
	metricPositions []int,
	rowToScrape []string,
	scrapper *LineMetricScraper,
) {
	scrapper.MetricName = metricName
	scrapper.MetricPositions = metricPositions
	scrapper.RowToScrape = rowToScrape
	metricValue, err := scrapper.readSumIntMetrics()
	sp.Recorder.recordMetric(metricName, metricValue, err)
	// sp.Recorder.recordError(metricName, err)
}

func (sp *InnodbStatusParser) recordAGaugeLineMetric(
	metricName string,
	metricPosition int,
	rowToScrape []string,
	scrapper *LineMetricScraper,
) {
	scrapper.MetricName = metricName
	scrapper.MetricPosition = metricPosition
	scrapper.RowToScrape = rowToScrape
	metricValue, err := scrapper.readIntMetric()
	sp.Recorder.recordMetric(metricName, metricValue, err)
	// sp.Recorder.recordError(metricName, err)
}

func (sp *InnodbStatusParser) ParseStatus() (map[string]int64, map[string][]error) {
	spaceRegexp := regexp.MustCompile((`\s+`))
	lines := strings.Split(sp.InnodbStatus, "\n")
	lineMetricScraper, ok := sp.ms.(*LineMetricScraper)
	if !ok {
		log.Panic("Interface problem")
	}
	var txn_seen bool = false
	_ = txn_seen

	var prevLine string
	prevLine = ""
	for _, line := range lines {
		line = strings.TrimSpace(line)
		row := spaceRegexp.Split(line, -1)

		for i, item := range row {
			item = strings.Trim(item, ",;")
			item = strings.Trim(item, "[]")
			row[i] = item
		}
		var bufferID int64 = -1
		_ = bufferID
		// pp.Println("----------------------------------------------------------")
		// pp.Println(row)
		if strings.HasPrefix("---BUFFER POOL", line) && len(row) > 2 {

			metricName := "Innodb_Buff_ID"
			if len(row) < 3 {
				err := fmt.Errorf("error: Expected at least 3 elements in row, got: %d", len(row))
				sp.Recorder.recordError(metricName, err)
			} else {
				lineMetricScraper.MetricName = metricName
				lineMetricScraper.MetricPosition = 2
				lineMetricScraper.RowToScrape = row
				metricValue, err := lineMetricScraper.readIntMetric()
				if err != nil {
					sp.Recorder.recordError(metricName, err)
				}
				sp.Recorder.recordMetric(metricName, metricValue, err)
			}

		}

		if strings.Index(line, "Mutex spin waits") == 0 { //---------------------------------------Semaphores --------------------------
			// Mutex spin waits 79626940, rounds 157459864, OS waits 698719
			// Mutex spin waits 0, rounds 247280272495, OS waits 316513438
			sp.recordAGaugeLineMetric("Innodb_mutex_spin_waits", 3, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_mutex_spin_rounds", 5, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_mutex_os_waits", 8, row, lineMetricScraper)

		} else if strings.Index(line, "RW-shared spins") == 0 && strings.Index(line, ";") > 0 {
			// RW-shared spins 3859028, OS waits 2100750; RW-excl spins
			// 4641946, OS waits 1530310
			sp.recordAGaugeLineMetric("Innodb_s_lock_spin_waits", 2, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_x_lock_spin_waits", 8, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_s_lock_os_waits", 5, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_x_lock_os_waits", 11, row, lineMetricScraper)

		} else if strings.Index(line, "RW-shared spins") == 0 && !strings.Contains(line, "; RW-excl spins") {
			// Post 5.5.17 SHOW ENGINE INNODB STATUS syntax
			// RW-shared spins 0, rounds 0, OS waits 0
			sp.recordAGaugeLineMetric("Innodb_s_lock_spin_waits", 2, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_s_lock_spin_rounds", 4, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_s_lock_os_waits", 7, row, lineMetricScraper)
		} else if strings.Index(line, "RW-excl spins") == 0 {
			// Post 5.5.17 SHOW ENGINE INNODB STATUS syntax
			// RW-excl spins 0, rounds 0, OS waits 0
			sp.recordAGaugeLineMetric("Innodb_x_lock_spin_waits", 2, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_x_lock_spin_rounds", 4, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_x_lock_os_waits", 7, row, lineMetricScraper)
		} else if strings.Index(line, "seconds the semaphore:") > 0 {
			/*
				TODO:
				Think about this scenario:
					During an iteration the following line comes:
					<--Thread 907205 has waited at handler/ha_innodb.cc line 7156 for 1.00 seconds the semaphore:>
					Cool line, no error.
					As tis the first time encountering the line we set:
						Innodb_semaphore_waits : 1
						Innodb_semaphore_wait_time: 1000

					Now as the above metrics are of cumulative Type, we gon increment them the next time we see the line. Right?
					The line is like:
					<--Thread 907205 has waited at handler/ha_innodb.cc line 7156 for <random-stuff-here> seconds the semaphore:>
					As we cannot figure out the time we don't increment it.

					Then the question is: DO WE INCREMENT THE INNODB_SEMAPHORE_WAITS?

					Currently we are incrementing, but this might be wrong.
			*/
			// --Thread 907205 has waited at handler/ha_innodb.cc line 7156 for 1.00 seconds the semaphore:
			sp.updatecumulativeIntMetricByConstant("Innodb_semaphore_waits", 1)
			// sp.recordACummalativeLineMetric("Innodb_semaphore_wait_time")
			f := func(val float64) int64 { return int64(val * 1000) } // TODO
			sp.updatecumulativeFloatMetricByConstantFunc("Innodb_semaphore_wait_time", 9, row, f, lineMetricScraper)
		} else if strings.Index(line, "Trx id counter") == 0 { // -------------------------------------Transactions--------------------------------------
			//  The beginning of the TRANSACTIONS section: start counting
			//  transactions
			//  Trx id counter 0 1170664159
			//  Trx id counter 861B144C
			txn_seen = true
		} else if strings.Index(line, "History list length") == 0 {
			// History list length 132
			sp.recordAGaugeLineMetric("Innodb_history_list_length", 3, row, lineMetricScraper)
		} else if txn_seen && strings.Index(line, "---TRANSACTION") == 0 {
			// ---TRANSACTION 0, not started, process no 13510, OS thread id 1170446656
			sp.updatecumulativeIntMetricByConstant("Innodb_current_transactions", 1)
			//NEED Review
			//"---TRANSACTION 413502271553536, active 32 sec":  do we count this as an active transaction
			// My query answers like above
			if strings.Index(line, "ACTIVE") > 0 || strings.Index(line, "active") > 0 { //Datadog has only check of "ACTIVE"
				sp.updatecumulativeIntMetricByConstant("Innodb_active_transactions", 1)
			}
		} else if strings.Index(line, "read views open inside InnoDB") > 0 {
			// 1 read views open inside InnoDB
			sp.recordAGaugeLineMetric("Innodb_read_views", 0, row, lineMetricScraper)
		} else if strings.Index(line, "mysql tables in use") == 0 {
			// mysql tables in use 2, locked 2
			sp.recordACummalativeLineMetric("Innodb_tables_in_use", 4, row, lineMetricScraper)
			sp.recordACummalativeLineMetric("Innodb_locked_tables", 6, row, lineMetricScraper)
		} else if txn_seen && strings.Index(line, "lock struct(s)") > 0 {
			// 23 lock struct(s), heap size 3024, undo log entries 27
			// LOCK WAIT 12 lock struct(s), heap size 3024, undo log entries 5
			// LOCK WAIT 2 lock struct(s), heap size 368
			if strings.Index(line, "LOCK WAIT") == 0 {
				sp.recordAGaugeLineMetric("Innodb_lock_structs", 2, row, lineMetricScraper)
				sp.updatecumulativeIntMetricByConstant("Innodb_locked_transactions", 1)
			} else if strings.Index(line, "ROLLING BACK") == 0 {
				// ROLLING BACK 127539 lock struct(s), heap size 15201832,
				// 4411492 row lock(s), undo log entries 1042488
				sp.recordAGaugeLineMetric("Innodb_lock_structs", 2, row, lineMetricScraper)
			} else {
				sp.recordAGaugeLineMetric("Innodb_lock_structs", 0, row, lineMetricScraper)
			}
		} else if strings.Index(line, " OS file reads, ") > 0 { // -----------------------------------------File I/O --------------------------------
			// 8782182 OS file reads, 15635445 OS file writes, 947800 OS
			// fsyncs
			sp.recordAGaugeLineMetric("Innodb_os_file_reads", 0, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_os_file_writes", 4, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_os_file_fsyncs", 8, row, lineMetricScraper)
		} else if strings.Index(line, "Pending normal aio reads:") == 0 {
			if len(row) == 8 {
				// (len(row) == 8)  Pending normal aio reads: 0, aio writes: 0
				sp.recordAGaugeLineMetric("Innodb_pending_normal_aio_reads", 4, row, lineMetricScraper)
				sp.recordAGaugeLineMetric("Innodb_pending_normal_aio_writes", 7, row, lineMetricScraper)
			} else if len(row) == 14 {
				// (len(row) == 14) Pending normal aio reads: 0 [0, 0] , aio writes: 0 [0, 0] ,
				sp.recordAGaugeLineMetric("Innodb_pending_normal_aio_reads", 4, row, lineMetricScraper)
				sp.recordAGaugeLineMetric("Innodb_pending_normal_aio_writes", 10, row, lineMetricScraper)
			} else if len(row) == 16 {
				// (len(row) == 16) Pending normal aio reads: [0, 0, 0, 0] , aio writes: [0, 0, 0, 0] ,
				if areValuesNumeric(row[4:8]) && areValuesNumeric(row[11:15]) {
					// lineMetricScraper.MetricPositions = []int{4,5,6,7}
					sp.recordASumMetric("Innodb_pending_normal_aio_reads", []int{4, 5, 6, 7}, row, lineMetricScraper)
					sp.recordASumMetric("Innodb_pending_normal_aio_writes", []int{11, 12, 14, 14}, row, lineMetricScraper)
				} else if areValuesNumeric(row[4:9]) && areValuesNumeric(row[12:15]) {
					sp.recordAGaugeLineMetric("Innodb_pending_normal_aio_reads", 4, row, lineMetricScraper)
					sp.recordAGaugeLineMetric("Innodb_pending_normal_aio_writes", 12, row, lineMetricScraper)
				} else {
					err := fmt.Errorf("cannot parse <Pending normal aio reads>")
					sp.Recorder.recordError("Pending_normal_aio_reads", err)
				}
			} else if len(row) == 18 {
				// (len(row) == 18) Pending normal aio reads: 0 [0, 0, 0, 0] , aio writes: 0 [0, 0, 0, 0] ,

				/* TODO: Pending normal aio reads: [0, 0, 0, 0, 0, 0] , aio writes: [0, 0, 0, 0] ,
				Make this fix not this hacky. There can be cases where the reads and writes array would be arbitary lenght.
				*/
				_, err := strconv.Atoi(row[12])

				if err != nil {
					var totalReads, totalWrites int

					// Loop through the relevant slices of row to sum up "reads" and "writes"
					// Assuming the indices for reads are 4 to 9 and for writes are 13 to 18
					for i := 4; i <= 9; i++ {
						if readValue, err := strconv.Atoi(row[i]); err == nil {
							totalReads += readValue
						}
					}
					for i := 13; i <= 17; i++ {
						if writeValue, err := strconv.Atoi(row[i]); err == nil {
							totalWrites += writeValue
						}
					}

					sp.updatecumulativeIntMetricByConstant("Innodb_pending_normal_aio_reads", int64(totalReads))
					sp.updatecumulativeIntMetricByConstant("Innodb_pending_normal_aio_writes", int64(totalWrites))

				} else {
					sp.recordAGaugeLineMetric("Innodb_pending_normal_aio_reads", 4, row, lineMetricScraper)
					sp.recordAGaugeLineMetric("Innodb_pending_normal_aio_writes", 12, row, lineMetricScraper)

				}

			} else if len(row) == 22 {
				// (len(row) == 22)
				// Pending normal aio reads: 0 [0, 0, 0, 0, 0, 0, 0, 0] , aio writes: 0 [0, 0, 0, 0] ,
				sp.recordAGaugeLineMetric("Innodb_pending_normal_aio_reads", 4, row, lineMetricScraper)
				sp.recordAGaugeLineMetric("Innodb_pending_normal_aio_writes", 16, row, lineMetricScraper)
			}
		} else if strings.Index(line, "ibuf aio reads") == 0 {
			//  ibuf aio reads: 0, log i/o's: 0, sync i/o's: 0
			//  or ibuf aio reads:, log i/o's:, sync i/o's:
			if len(row) == 10 {
				sp.recordAGaugeLineMetric("Innodb_pending_ibuf_aio_reads", 3, row, lineMetricScraper)
				sp.recordAGaugeLineMetric("Innodb_pending_aio_log_ios", 6, row, lineMetricScraper)
				sp.recordAGaugeLineMetric("Innodb_pending_aio_sync_ios", 9, row, lineMetricScraper)
			} else if len(row) == 7 {
				sp.Recorder.recordMetric("Innodb_pending_ibuf_aio_reads", 0, nil)
				sp.Recorder.recordMetric("Innodb_pending_aio_log_ios", 0, nil)
				sp.Recorder.recordMetric("Innodb_pending_aio_sync_ios", 0, nil)
			}
		} else if strings.Index(line, "Pending flushes (fsync)") == 0 {
			if len(row) == 4 {
				// Pending flushes (fsync): 0
				sp.recordAGaugeLineMetric("Innodb_pending_buffer_pool_flushes", 3, row, lineMetricScraper)
			} else {
				// Pending flushes (fsync) log: 0; buffer pool: 0
				sp.recordAGaugeLineMetric("Innodb_pending_log_flushes", 4, row, lineMetricScraper)
				sp.recordAGaugeLineMetric("Innodb_pending_buffer_pool_flushes", 7, row, lineMetricScraper)
			}
		} else if strings.Index(line, "Ibuf for space 0: size ") == 0 { // -----------------------------------------------INSERT BUFFER AND ADAPTIVE HASH INDEX--------------------------------------------
			// Older InnoDB code seemed to be ready for an ibuf per tablespace.  It
			// had two lines in the output.  Newer has just one line, see below.
			// Ibuf for space 0: size 1, free list len 887, seg size 889, is not empty
			// Ibuf for space 0: size 1, free list len 887, seg size 889,
			sp.recordAGaugeLineMetric("Innodb_ibuf_size", 5, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_ibuf_free_list", 9, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_ibuf_segment_size", 12, row, lineMetricScraper)
		} else if strings.Index(line, "Ibuf: size ") == 0 {
			// Ibuf: size 1, free list len 4634, seg size 4636,
			sp.recordAGaugeLineMetric("Innodb_ibuf_size", 2, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_ibuf_free_list", 6, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_ibuf_segment_size", 9, row, lineMetricScraper)
			if strings.Contains(line, "merges") {
				sp.recordAGaugeLineMetric("Innodb_ibuf_merges", 10, row, lineMetricScraper)
			}
		} else if strings.Index(line, ", delete mark ") > 0 && strings.Index(prevLine, "merged operations:") == 0 {
			// Output of show engine innodb status has changed in 5.5
			// merged operations:
			// insert 593983, delete mark 387006, delete 73092
			sp.recordAGaugeLineMetric("Innodb_ibuf_merged_inserts", 1, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_ibuf_merged_delete_marks", 4, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_ibuf_merged_deletes", 6, row, lineMetricScraper)
			// TODO: sp.Recorder should have a safer way to access metrics and not accessing it this row
			Innodb_ibuf_merged := sp.Recorder.Metrics["Innodb_ibuf_merged_inserts"] + sp.Recorder.Metrics["Innodb_ibuf_merged_delete_marks"] + sp.Recorder.Metrics["Innodb_ibuf_merged_deletes"]
			sp.Recorder.recordMetric("Innodb_ibuf_merged", Innodb_ibuf_merged, nil)
		} else if strings.Index(line, " merged recs, ") > 0 {
			// 19817685 inserts, 19817684 merged recs, 3552620 merges

			sp.recordAGaugeLineMetric("Innodb_ibuf_merged_inserts", 0, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_ibuf_merged", 2, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_ibuf_merges", 5, row, lineMetricScraper)
		} else if strings.Index(line, "Hash table size ") == 0 {
			// In some versions of InnoDB, the used cells is omitted.
			// Hash table size 4425293, used cells 4229064, ....
			// Hash table size 57374437, node heap has 72964 buffer(s) <--
			// no used cells

			sp.recordAGaugeLineMetric("Innodb_hash_index_cells_total", 3, row, lineMetricScraper)
			if strings.Index(line, "used cells") > 0 {
				sp.recordAGaugeLineMetric("Innodb_hash_index_cells_used", 6, row, lineMetricScraper)
			} else {
				sp.Recorder.recordMetric("Innodb_hash_index_cells_used", 0, nil)
			}
		} else if strings.Index(line, " log i/o's done, ") > 0 { // ---------------------------------------------------------LOGS--------------------------------------------------------------------------
			// 3430041 log i/o's done, 17.44 log i/o's/second
			// 520835887 log i/o's done, 17.28 log i/o's/second, 518724686 syncs, 2980893 checkpoints
			sp.recordAGaugeLineMetric("Innodb_log_writes", 0, row, lineMetricScraper)
		} else if strings.Index(line, " pending log writes, ") > 0 {
			// 0 pending log writes, 0 pending chkp writes
			sp.recordAGaugeLineMetric("Innodb_pending_log_writes", 0, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_pending_checkpoint_writes", 4, row, lineMetricScraper)
		} else if strings.Index(line, "Log sequence number") == 0 {
			// This number is NOT printed in hex in InnoDB plugin.
			// Log sequence number 272588624
			sp.recordAGaugeLineMetric("Innodb_lsn_current", 3, row, lineMetricScraper)
		} else if strings.Index(line, "Log flushed up to") == 0 {
			// This number is NOT printed in hex in InnoDB plugin.
			// Log flushed up to   272588624
			sp.recordAGaugeLineMetric("Innodb_lsn_flushed", 4, row, lineMetricScraper)
		} else if strings.Index(line, "Last checkpoint at") == 0 {
			// Last checkpoint at  272588624
			sp.recordAGaugeLineMetric("Innodb_lsn_last_checkpoint", 3, row, lineMetricScraper)
		} else if strings.Index(line, "Total memory allocated") == 0 && strings.Index(line, "in additional pool allocated") > 0 { // ------------------BUFFER POOL AND MEMORY -----------------------------------------
			// Total memory allocated 29642194944; in additional pool allocated 0
			// Total memory allocated by read views 96
			sp.recordAGaugeLineMetric("Innodb_mem_total", 3, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_mem_additional_pool", 8, row, lineMetricScraper)
		} else if strings.Index(line, "Adaptive hash index ") == 0 {
			// Adaptive hash index 1538240664     (186998824 + 1351241840)
			sp.recordAGaugeLineMetric("Innodb_mem_adaptive_hash", 3, row, lineMetricScraper)
		} else if strings.Index(line, "Page hash           ") == 0 {
			// Page hash           11688584
			sp.recordAGaugeLineMetric("Innodb_mem_page_hash", 2, row, lineMetricScraper)
		} else if strings.Index(line, "Dictionary cache    ") == 0 {
			// Dictionary cache    145525560      (140250984 + 5274576)
			sp.recordAGaugeLineMetric("Innodb_mem_dictionary", 2, row, lineMetricScraper)
		} else if strings.Index(line, "File system         ") == 0 {
			// File system         313848         (82672 + 231176)
			sp.recordAGaugeLineMetric("Innodb_mem_file_system", 2, row, lineMetricScraper)
		} else if strings.Index(line, "Lock system         ") == 0 {
			// Lock system         29232616       (29219368 + 13248)
			sp.recordAGaugeLineMetric("Innodb_mem_lock_system", 2, row, lineMetricScraper)
		} else if strings.Index(line, "Recovery system     ") == 0 {
			// Recovery system     0      (0 + 0)
			sp.recordAGaugeLineMetric("Innodb_mem_recovery_system", 2, row, lineMetricScraper)
		} else if strings.Index(line, "Threads             ") == 0 {
			//   Threads             409336         (406936 + 2400)
			sp.recordAGaugeLineMetric("Innodb_mem_thread_hash", 1, row, lineMetricScraper)
		} else if strings.Index(line, "Buffer pool size ") == 0 {
			// The " " after size is necessary to avoid matching the wrong line:
			// Buffer pool size        1769471
			// Buffer pool size, bytes 28991012864
			if bufferID == -1 {
				sp.recordAGaugeLineMetric("Innodb_buffer_pool_pages_total", 3, row, lineMetricScraper)
			}
		} else if strings.Index(line, "Free buffers") == 0 {
			if bufferID == -1 {
				// Free buffers            0
				sp.recordAGaugeLineMetric("Innodb_buffer_pool_pages_free", 2, row, lineMetricScraper)
			}
		} else if strings.Index(line, "Database pages") == 0 {
			if bufferID == -1 {
				//  Database pages          1696503
				sp.recordAGaugeLineMetric("Innodb_buffer_pool_pages_data", 2, row, lineMetricScraper)
			}
		} else if strings.Index(line, "Modified db pages") == 0 {
			// Modified db pages       160602
			if bufferID == -1 {
				sp.recordAGaugeLineMetric("Innodb_buffer_pool_pages_dirty", 3, row, lineMetricScraper)
			}
		} else if strings.Index(line, "Pages read ahead") == 0 {
			// Must do this BEFORE the next test, otherwise it'll get fooled by this
			// line from the new plugin:
			// Pages read ahead 0.00/s, evicted without access 0.06/s
			_ = true
		} else if strings.Index(line, "Pages read") == 0 {
			if bufferID == -1 {
				// Pages read 15240822, created 1770238, written 21705836
				sp.recordAGaugeLineMetric("Innodb_pages_read", 2, row, lineMetricScraper)
				sp.recordAGaugeLineMetric("Innodb_pages_created", 4, row, lineMetricScraper)
				sp.recordAGaugeLineMetric("Innodb_pages_written", 6, row, lineMetricScraper)
			}
		} else if strings.Index(line, "Number of rows inserted") == 0 { // ------------------------------------------------------ROW OPERATIONS-------------------------------------------------------------------
			// Number of rows inserted 50678311, updated 66425915, deleted
			// 20605903, read 454561562
			sp.recordAGaugeLineMetric("Innodb_rows_inserted", 4, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_rows_updated", 6, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_rows_deleted", 8, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_rows_read", 10, row, lineMetricScraper)
		} else if strings.Index(line, " queries inside InnoDB, ") > 0 {
			// Number of rows inserted 50678311, updated 66425915, deleted
			// 20605903, read 454561562
			sp.recordAGaugeLineMetric("Innodb_queries_inside", 0, row, lineMetricScraper)
			sp.recordAGaugeLineMetric("Innodb_queries_queued", 4, row, lineMetricScraper)
		}
		prevLine = line
	}
	//TODO Add Innodb_checkpoint_age
	fmt.Println(len(sp.Recorder.Metrics))
	fmt.Println(len(sp.Recorder.Errs))
	return sp.Recorder.Metrics, sp.Recorder.Errs
}

func areValuesNumeric(array []string) bool {
	for _, v := range array {
		if val, err := strconv.ParseFloat(v, 64); err != nil || val < 0 {
			return false
		}
	}
	return true
}
