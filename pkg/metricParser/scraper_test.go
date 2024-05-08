package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type TestLineMetricScrapper interface {
	TestReadIntMetric(t *testing.T, funcToTest func() (int64, error))
	TestReadFloatMetric(t *testing.T, fucnToTest func() (float64, error))
}

type TestIntLineMetricScraper struct {
	scraper       LineMetricScraper
	want          int64
	shouldSucceed bool
}

func newTestIntLineMetricScraper(
	scraper LineMetricScraper,
	want int64,
	shouldSucceed bool,
) *TestIntLineMetricScraper {
	return &TestIntLineMetricScraper{
		scraper:       scraper,
		want:          want,
		shouldSucceed: shouldSucceed,
	}
}

func (ts TestIntLineMetricScraper) TestReadIntMetric(t *testing.T, funcToTest func() (int64, error)) {
	assert := assert.New(t)
	// got, err := ts.scraper.readIntMetric()
	got, err := funcToTest()

	if ts.shouldSucceed {
		assert.Nilf(err, "unexpected error")
		assert.Equalf(got, ts.want, "unexpected value, got %d wanted %d", got, ts.want)
	} else {
		assert.NotNil(err, "should have thrown error")
		assert.NotEqual(err, "scraped metric %d and expected value %d should not be equal", got, ts.want)
	}
}

type TestFloatLineMetricScraper struct {
	scraper       LineMetricScraper
	want          float64
	shouldSucceed bool
}

func newTestFloatLineMetricScraper(
	scraper LineMetricScraper,
	want float64,
	shouldSucceed bool,
) *TestFloatLineMetricScraper {
	return &TestFloatLineMetricScraper{
		scraper:       scraper,
		want:          want,
		shouldSucceed: shouldSucceed,
	}
}

func (ts TestFloatLineMetricScraper) TestReadFloatMetric(t *testing.T, funcToTest func() (float64, error)) {
	assert := assert.New(t)
	// got, err := ts.scraper.readIntMetric()
	got, err := funcToTest()

	if ts.shouldSucceed {
		assert.Nilf(err, "unexpected error")
		assert.Equalf(got, ts.want, "unexpected value, got %f wanted %f", got, ts.want)
	} else {
		assert.NotNil(err, "should have thrown error")
		assert.NotEqual(err, "scraped metric %f and expected value %f should not be equal", got, ts.want)
	}
}

func TestScrape(t *testing.T) {
	t.Run("Sucessful Scrape Int Metric", func(t *testing.T) {
		scraper := &LineMetricScraper{
			RowToScrape: []string{
				"3",
				"lock",
				"struct(s)",
				"heap",
				"size",
				"34321",
				"5",
				"row",
				"lock(s)",
			},
			MetricPosition: 5,
			MetricName:     "testMetric",
		}
		ts := newTestIntLineMetricScraper(
			*scraper, 34321, true,
		)
		ts.TestReadIntMetric(t, ts.scraper.readIntMetric)
	})

	t.Run("Unsucessful Scrape Int Metric: Out of range", func(t *testing.T) {
		scraper := &LineMetricScraper{
			RowToScrape: []string{
				"3",
				"lock",
				"struct(s)",
				"heap",
				"size",
				"34321",
				"5",
				"row",
				"lock(s)",
			},
			MetricPosition: 999,
			MetricName:     "testMetric",
		}
		ts := newTestIntLineMetricScraper(
			*scraper, -1, false,
		)
		ts.TestReadIntMetric(t, ts.scraper.readIntMetric)
	})

	t.Run("Unsucessful Scrape Int Metric: Invalid Value(string)", func(t *testing.T) {
		scraper := &LineMetricScraper{
			RowToScrape: []string{
				"3",
				"lock",
				"struct(s)",
				"heap",
				"size",
				"lolsChaman",
				"5",
				"row",
				"lock(s)",
			},
			MetricPosition: 5,
			MetricName:     "testMetric",
		}
		ts := newTestIntLineMetricScraper(
			*scraper, -1, false,
		)
		ts.TestReadIntMetric(t, ts.scraper.readIntMetric)
	})

	t.Run("Unsucessful Scrape Int Metric: Invalid Value(integer)", func(t *testing.T) {
		scraper := &LineMetricScraper{
			RowToScrape: []string{
				"3",
				"lock",
				"struct(s)",
				"heap",
				"size",
				"-1231241323580928",
				"5",
				"row",
				"lock(s)",
			},
			MetricPosition: 5,
			MetricName:     "testMetric",
		}
		ts := newTestIntLineMetricScraper(
			*scraper, -1, false,
		)
		ts.TestReadIntMetric(t, ts.scraper.readIntMetric)
	})

	t.Run("Successful Scrape Int Sum Metric:", func(t *testing.T) {
		scrapper := &LineMetricScraper{
			RowToScrape: []string{
				"Pending",
				"normal",
				"aio",
				"reads:",
				"1",
				"1",
				"1",
				"1",
				"aio",
				"writes:",
				"0",
				"0",
				"0",
				"0",
			},
			MetricPositions: []int{4, 5, 6, 7},
			MetricName:      "testMetric",
		}
		ts := newTestIntLineMetricScraper(
			*scrapper, 4, true,
		)
		ts.TestReadIntMetric(t, ts.scraper.readSumIntMetrics)

	})

	t.Run("Unsuccessful scrape int sum metrics: Invalid read ", func(t *testing.T) {
		scrapper := &LineMetricScraper{
			RowToScrape: []string{
				"Pending",
				"normal",
				"aio",
				"reads:",
				"1",
				"1",
				"1",
				"1",
				"aio",
				"writes:",
				"0",
				"0",
				"0",
				"0",
			},
			MetricPositions: []int{4, 5, 6, 8}, // should fail 8
			MetricName:      "testMetric",
		}
		ts := newTestIntLineMetricScraper(
			*scrapper, 4, false,
		)
		ts.TestReadIntMetric(t, ts.scraper.readSumIntMetrics)

	})

	t.Run("Unsuccessful scrape int sum metrics: wrong sum ", func(t *testing.T) {
		scrapper := &LineMetricScraper{
			RowToScrape: []string{
				"Pending",
				"normal",
				"aio",
				"reads:",
				"1",
				"1",
				"1",
				"1",
				"aio",
				"writes:",
				"0",
				"0",
				"0",
				"0",
			},
			MetricPositions: []int{4, 5, 6, 8}, // should fail 8
			MetricName:      "testMetric",
		}
		ts := newTestIntLineMetricScraper(
			*scrapper, 5, false,
		)
		ts.TestReadIntMetric(t, ts.scraper.readSumIntMetrics)
	})

	t.Run("Unsuccessful scrape int sum metrics: out of index", func(t *testing.T) {
		scrapper := &LineMetricScraper{
			RowToScrape: []string{
				"Pending",
				"normal",
				"aio",
				"reads:",
				"1",
				"1",
				"1",
				"1",
				"aio",
				"writes:",
				"0",
				"0",
				"0",
				"0",
			},
			MetricPositions: []int{4, 5, 6, 99}, // should fail 8
			MetricName:      "testMetric",
		}
		ts := newTestIntLineMetricScraper(
			*scrapper, 5, false,
		)
		ts.TestReadIntMetric(t, ts.scraper.readSumIntMetrics)
	})

	t.Run("Successful scrape int metric", func(t *testing.T) {
		scrapper := &LineMetricScraper{
			RowToScrape: []string{
				"--Thread",
				"907205",
				"has",
				"waited",
				"at",
				"handle/ha_innod.cc",
				"line",
				"7156",
				"for",
				"1.00",
				"seconds",
				"the",
				"semaphore:",
			},
			MetricPosition: 9,
			MetricName:     "testMetric",
		}
		ts := newTestFloatLineMetricScraper(
			*scrapper, 1.00, true,
		)

		ts.TestReadFloatMetric(t, ts.scraper.readFloatMetric)
	})

	t.Run("Unsuccessful scrape float metric: invalid", func(t *testing.T) {
		scrapper := &LineMetricScraper{
			RowToScrape: []string{
				"--Thread",
				"907205",
				"has",
				"waited",
				"at",
				"handle/ha_innod.cc",
				"line",
				"7156",
				"for",
				"chaman",
				"seconds",
				"the",
				"semaphore:",
			},
			MetricPosition: 9,
			MetricName:     "testMetric",
		}
		ts := newTestFloatLineMetricScraper(
			*scrapper, 1.00, false,
		)

		ts.TestReadFloatMetric(t, ts.scraper.readFloatMetric)
	})

	t.Run("Unsuccessful scrape float metric: out of bound", func(t *testing.T) {
		scrapper := &LineMetricScraper{
			RowToScrape: []string{
				"--Thread",
				"907205",
				"has",
				"waited",
				"at",
				"handle/ha_innod.cc",
				"line",
				"7156",
				"for",
				"1.00",
				"seconds",
				"the",
				"semaphore:",
			},
			MetricPosition: 99,
			MetricName:     "testMetric",
		}
		ts := newTestFloatLineMetricScraper(
			*scrapper, 1.00, false,
		)

		ts.TestReadFloatMetric(t, ts.scraper.readFloatMetric)
	})

}
