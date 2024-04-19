package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type TestLineMetricScraper struct {
	scraper       LineMetricScraper
	want          int64
	shouldSucceed bool
}

func newTestLineMetricScrapper(
	scraper LineMetricScraper,
	want int64,
	shouldSucceed bool,
) *TestLineMetricScraper {
	return &TestLineMetricScraper{
		scraper:       scraper,
		want:          want,
		shouldSucceed: shouldSucceed,
	}
}

func (ts TestLineMetricScraper) TestReadMetric(t *testing.T) {
	assert := assert.New(t)
	got, err := ts.scraper.readIntMetric()

	if ts.shouldSucceed {
		assert.Nilf(err, "unexpected error")
		assert.Equalf(got, ts.want, "unexpected value, got %d wanted %d", got, ts.want)
	} else {
		assert.NotNil(err, "should have thrown error")
		assert.NotEqual(err, "scraped metric %d and expected value %d should not be equal", got, ts.want)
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
		ts := newTestLineMetricScrapper(
			*scraper, 34321, true,
		)
		ts.TestReadMetric(t)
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
		ts := newTestLineMetricScrapper(
			*scraper, -1, false,
		)
		ts.TestReadMetric(t)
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
		ts := newTestLineMetricScrapper(
			*scraper, -1, false,
		)
		ts.TestReadMetric(t)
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
		ts := newTestLineMetricScrapper(
			*scraper, -1, false,
		)
		ts.TestReadMetric(t)
	})
}
