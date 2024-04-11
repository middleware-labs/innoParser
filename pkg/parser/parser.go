package parser

import (
	"fmt"
	"innoParser/pkg/sqlclient"
	"log"
	"regexp"
	"strings"
)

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

func (metrics *MetricRecorder) recordError(metricName string, err error) error {
	if _, exists := metrics.Errs[metricName]; !exists {
		metrics.Errs[metricName] = []error{}
	}
	metrics.Errs[metricName] = append(metrics.Errs[metricName], err)
	return nil
}

type InnodbStatusParser struct {
	innodbStatus string
	recorder     *MetricRecorder
	ms           GaugeIntMetricScraper
}

func NewInnodbStatusParser() (*InnodbStatusParser, error) {
	r := &InnodbStatusParser{
		recorder: newMetricRecorder(), //error here
		ms:       &LineMetricScraper{},
	}
	return r, nil
}

func (sp *InnodbStatusParser) SetInnodbStatus() error {
	innodbStatus, err := sqlclient.GetInnodbStatus()
	sp.innodbStatus = innodbStatus
	if err != nil {
		log.Fatal("Failed to get Innodb status")
		return err
	}
	return nil
}

func (sp *InnodbStatusParser) recordALineMetric(
	metricName string,
	metricPosition int,
	rowToScrape []string,
	scrapper *LineMetricScraper,
) {
	scrapper.MetricName = metricName
	scrapper.MetricPosition = metricPosition
	scrapper.RowToScrape = rowToScrape
	metricValue, err := scrapper.readGaugeIntMetric()
	sp.recorder.recordMetric(metricName, metricValue)
	sp.recorder.recordError(metricName, err)
}

func (sp *InnodbStatusParser) ParseStatus() (map[string]int64, map[string][]error) {
	spaceRegexp := regexp.MustCompile((`\s+`))
	lines := strings.Split(sp.innodbStatus, "\n")

	lineMertricScraper, ok := sp.ms.(*LineMetricScraper)
	if !ok {
		log.Panic("Interface problem")
	}
	var txn_seen bool = false
	_ = txn_seen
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

		if strings.HasPrefix("---BUFFER POOL", line) && len(row) > 2 {

			metricName := "Innodb_Buff_ID"
			if len(row) < 3 {
				err := fmt.Errorf("error: Expected at least 3 elements in row, got: %d", len(row))
				sp.recorder.recordError(metricName, err)
			} else {
				lineMertricScraper.MetricName = metricName
				lineMertricScraper.MetricPosition = 2
				lineMertricScraper.RowToScrape = row
				metricValue, err := lineMertricScraper.readGaugeIntMetric()
				if err != nil {
					sp.recorder.recordError(metricName, err)
				}
				sp.recorder.recordMetric(metricName, metricValue)
			}

		}

		if strings.Index(line, "Mutex spin waits") == 0 { //---------------------------------------Semaphores --------------------------
			// Mutex spin waits 79626940, rounds 157459864, OS waits 698719
			// Mutex spin waits 0, rounds 247280272495, OS waits 316513438
			sp.recordALineMetric("Innodb_mutex_spin_waits", 3, row, lineMertricScraper)
			sp.recordALineMetric("Innodb_mutex_spin_rounds", 5, row, lineMertricScraper)
			sp.recordALineMetric("Innodb_mutex_os_waits", 8, row, lineMertricScraper)

		} else if strings.Index(line, "RW-shared spins") == 0 && strings.Index(line, ";") > 0 {
			//     # RW-shared spins 3859028, OS waits 2100750; RW-excl spins
			//     # 4641946, OS waits 1530310
			sp.recordALineMetric("Innodb_s_lock_spin_waits", 2, row, lineMertricScraper)
			sp.recordALineMetric("Innodb_x_lock_spin_waits", 8, row, lineMertricScraper)
			sp.recordALineMetric("Innodb_s_lock_os_waits", 5, row, lineMertricScraper)
			sp.recordALineMetric("Innodb_x_lock_os_waits", 11, row, lineMertricScraper)

		} else if strings.Index(line, "RW-shared spins") == 0 && !strings.Contains(line, "; RW-excl spins") {
			// Post 5.5.17 SHOW ENGINE INNODB STATUS syntax
			// RW-shared spins 0, rounds 0, OS waits 0
			sp.recordALineMetric("Innodb_s_lock_spin_waits", 2, row, lineMertricScraper)
			sp.recordALineMetric("Innodb_s_lock_spin_rounds", 4, row, lineMertricScraper)
			sp.recordALineMetric("Innodb_s_lock_os_waits", 7, row, lineMertricScraper)
		} else if strings.Index(line, "RW-excl spins") == 0 {
			// Post 5.5.17 SHOW ENGINE INNODB STATUS syntax
			// RW-excl spins 0, rounds 0, OS waits 0
			sp.recordALineMetric("Innodb_x_lock_spin_waits", 2, row, lineMertricScraper)
			sp.recordALineMetric("Innodb_x_lock_spin_rounds", 4, row, lineMertricScraper)
			sp.recordALineMetric("Innodb_x_lock_os_waits", 7, row, lineMertricScraper)
		}
	}
	return sp.recorder.Metrics, nil
}
