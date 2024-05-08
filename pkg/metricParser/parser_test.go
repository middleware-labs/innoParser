package parser

import (
	"fmt"

	"testing"

	"github.com/k0kubun/pp"
	"github.com/middleware-labs/innoParser/pkg/sqlclient"
	"github.com/stretchr/testify/assert"
)

type TestParser struct {
	inputLines  []string
	metricNames []string
}

func newTestParser(
	inputLines []string,
	metricNames []string,
) (*TestParser, error) {

	return &TestParser{
		inputLines:  inputLines,
		metricNames: metricNames,
	}, nil
}

func (tp *TestParser) TestMetricParse(
	t *testing.T,
	testSlice []string,
	want map[string]int64,
	metricNames []string,
	shouldSucceed bool,
) error {
	parser, err := NewInnodbStatusParser()
	// pp.Println("------------------------------------------------------------------------", err)
	if err != nil {
		err := fmt.Errorf("could not create a new parser for testing %s", err.Error())
		// log.Error("could not create new parser for testing")
		return err
	}
	// Set up parser with the input data
	parser.SetInnodbStatusFromSlice(testSlice)
	metrics, errs := parser.ParseStatus()
	pp.Println(metrics)
	pp.Println(errs)
	if shouldSucceed {

		// First, ensure the number of metrics to test matches expectations
		assert.Len(t, metricNames, len(want), "The number of metric names does not match the number of expected values")
		// Expect metrics to match wanted values if the test should succeed
		for key, expectedValue := range want {
			if metricValue, exists := metrics[key]; exists {
				assert.Equal(t, expectedValue, metricValue, "Mismatch for metric %s: expected %d, got %d", key, expectedValue, metricValue)
			} else {
				assert.Fail(t, "Metric %s does not exist in parsed results", key)
			}
		}

		// Expect no errors in the error map
		for key, errors := range errs {
			for _, err := range errors {
				assert.Nil(t, err, "Expected no error but got an error for key "+key)
			}
		}

		assert.Greater(t, len(metrics), 0, "No metrics were parsed when some were expected")
	} else {
		// For a failing test, expect either no metrics or incorrect values
		var failed bool
		for key, expectedValue := range want {
			metricValue, exists := metrics[key]
			if !exists || metricValue != expectedValue {
				failed = true
				break
			}
		}

		// Ensure that there are either errors present or metrics do not match expectations
		if len(errs) > 0 {
			for key, errors := range errs {
				for _, err := range errors {
					pp.Println(err)
					assert.NotNil(t, err, "Expected an error for key "+key)
				}
			}
		} else {
			// Assert failure if no errors and metrics values are incorrect if metrics are present.
			if len(metrics) > 0 {
				assert.True(t, failed, "Test expected to fail but passed")
			}
		}
	}
	return nil
}

func TestFullParse(t *testing.T) {
	t.Run("Constructor test", func(t *testing.T) {
		// Assume no error on client setup
		parser, err := NewInnodbStatusParser()
		assert.NoError(t, err)
		assert.NotNil(t, parser.Recorder)
	})

	t.Run("Successful SetInnodbStatus ParseStatus", func(t *testing.T) {
		client := sqlclient.NewMockMySQLClient("example_output_populated")

		parser, err := NewInnodbStatusParser()
		assert.NoError(t, err)

		err = parser.SetInnodbStatusFromSQLClient(client)
		assert.NoError(t, err)

		metrics, errs := parser.ParseStatus()
		pp.Println(metrics)
		pp.Println(errs)
		for key, errors := range errs {
			for _, err := range errors {
				assert.Nil(t, err, fmt.Sprintf("Expected no error for key %s, but got an error", key))
			}
		}

		assert.Greater(t, len(metrics), 0) // Check that some metrics were parsed
	})

}

func TestSemaphoreParse(t *testing.T) {
	t.Run("Successful Mutex spin waits", func(t *testing.T) {
		testSlice := []string{
			"Mutex spin waits 79626940, rounds 157459864, OS waits 698719\n",
		}
		pp.Println("For test: Successful Mutex spin waits-------------------------------------------------- ")
		want := map[string]int64{
			"Innodb_mutex_spin_waits":  79626940,
			"Innodb_mutex_spin_rounds": 157459864,
			"Innodb_mutex_os_waits":    698719,
		}

		metricNames := []string{
			"Innodb_mutex_spin_waits",
			"Innodb_mutex_spin_rounds",
			"Innodb_mutex_os_waits",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})
	t.Run("Unsuccessful Mutex spin waits: incorrect string", func(t *testing.T) {
		testSlice := []string{
			"Mutex spin waits alkdjfas 79626940, rounds 157459864, OS waits 698719\n",
		}
		pp.Println("For test: Unsuccessful Mutex spin waits: incorrect string-----------------------------")
		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mutex_spin_waits",
			"Innodb_mutex_spin_rounds",
			"Innodb_mutex_os_waits",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Successful RW-shared and RW-excl spins", func(t *testing.T) {
		pp.Println("For test: Successful RW-shared and RW-excl spins-------------------------------------")

		testSlice := []string{
			"RW-shared spins 3859028, OS waits 2100750; RW-excl spins 4641946, OS waits 1530310\n",
		}

		want := map[string]int64{
			"Innodb_s_lock_spin_waits": 3859028,
			"Innodb_x_lock_spin_waits": 4641946,
			"Innodb_s_lock_os_waits":   2100750,
			"Innodb_x_lock_os_waits":   1530310,
		}

		metricNames := []string{
			"Innodb_s_lock_spin_waits",
			"Innodb_x_lock_spin_waits",
			"Innodb_s_lock_os_waits",
			"Innodb_x_lock_os_waits",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful RW-shared spins with invalid string", func(t *testing.T) {
		pp.Println("For test: Unsuccessful RW-shared spins with invalid string")
		testSlice := []string{
			"# Incorrect starts chaman, OS waits shameless plug 2100750; RW-excl spins 4641946, OS waits 1530310\n",
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_s_lock_spin_waits",
			"Innodb_x_lock_spin_waits",
			"Innodb_s_lock_os_waits",
			"Innodb_x_lock_os_waits",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful RW-shared spins invalid metric value", func(t *testing.T) {
		testSlice := []string{
			"RW-shared spins chaman, OS waits 2100750; RW-excl spins 4641946, OS waits 1530310\n",
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_s_lock_spin_waits",
			"Innodb_x_lock_spin_waits",
			"Innodb_s_lock_os_waits",
			"Innodb_x_lock_os_waits",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Successful RW-shared spins only", func(t *testing.T) {
		testSlice := []string{
			"RW-shared spins 123456, rounds 78910, OS waits 111213\n",
		}

		want := map[string]int64{
			"Innodb_s_lock_spin_waits":  123456,
			"Innodb_s_lock_spin_rounds": 78910,
			"Innodb_s_lock_os_waits":    111213,
		}

		metricNames := []string{
			"Innodb_s_lock_spin_waits",
			"Innodb_s_lock_spin_rounds",
			"Innodb_s_lock_os_waits",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful RW-shared spins with invalid string format", func(t *testing.T) {
		testSlice := []string{
			"Invalid text spins 123456, rounds 78910, OS waits 111213\n",
		}

		want := map[string]int64{} // Expecting no metrics to be parsed

		metricNames := []string{
			"Innodb_s_lock_spin_waits",
			"Innodb_s_lock_spin_rounds",
			"Innodb_s_lock_os_waits",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful RW-shared spins with invalid metric values", func(t *testing.T) {
		testSlice := []string{
			"RW-shared spins text, rounds text, OS waits text\n",
		}

		want := map[string]int64{} // Expecting no metrics to be parsed

		metricNames := []string{
			"Innodb_s_lock_spin_waits",
			"Innodb_s_lock_spin_rounds",
			"Innodb_s_lock_os_waits",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Successful RW-excl spins only", func(t *testing.T) {
		testSlice := []string{
			"RW-excl spins 654321, rounds 98765, OS waits 131211\n",
		}

		want := map[string]int64{
			"Innodb_x_lock_spin_waits":  654321,
			"Innodb_x_lock_spin_rounds": 98765,
			"Innodb_x_lock_os_waits":    131211,
		}

		metricNames := []string{
			"Innodb_x_lock_spin_waits",
			"Innodb_x_lock_spin_rounds",
			"Innodb_x_lock_os_waits",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful RW-excl spins with incorrect string format", func(t *testing.T) {
		testSlice := []string{
			"Random text spins 654321, rounds 98765, OS waits 131211\n",
		}

		want := map[string]int64{} // Expecting no metrics to be parsed

		metricNames := []string{
			"Innodb_x_lock_spin_waits",
			"Innodb_x_lock_spin_rounds",
			"Innodb_x_lock_os_waits",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful RW-excl spins with invalid metric values", func(t *testing.T) {
		testSlice := []string{
			"RW-excl spins text, rounds text, OS waits text\n",
		}

		want := map[string]int64{} // Expecting no metrics to be parsed

		metricNames := []string{
			"Innodb_x_lock_spin_waits",
			"Innodb_x_lock_spin_rounds",
			"Innodb_x_lock_os_waits",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	///////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
	t.Run("Successful semaphore wait count and time recording", func(t *testing.T) {
		testSlice := []string{
			"--Thread 907205 has waited at handler/ha_innodb.cc line 7156 for 1.00 seconds the semaphore:\n",
			"--Thread 907206 has waited at handler/ha_innodb.cc line 7157 for 2.50 seconds the semaphore:\n",
		}

		metricNames := []string{
			"Innodb_semaphore_waits",
			"Innodb_semaphore_wait_time",
		}

		want := map[string]int64{
			"Innodb_semaphore_waits":     2,
			"Innodb_semaphore_wait_time": 3500,
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Partial Successful semaphore wait count and time recording.", func(t *testing.T) {
		testSlice := []string{
			"--Thread 907205 has waited at handler/ha_innodb.cc line 7156 for 1.00 seconds the semaphore:\n",
			"--Thread 907206 has waited at handler/ha_innodb.cc line 7157 for randkjaflh seconds the semaphore:\n",
		}

		metricNames := []string{
			"Innodb_semaphore_waits",
			"Innodb_semaphore_wait_time",
		}

		want := map[string]int64{
			"Innodb_semaphore_waits":     2,
			"Innodb_semaphore_wait_time": 1000,
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)

	})
	t.Run("Unsuccessful semaphore wait count and time recording: invalid time.", func(t *testing.T) {
		testSlice := []string{
			"--Thread 907205 has waited at handler/ha_innodb.cc line 7156 random stuff for 1.00 seconds the semaphore:\n",
		}

		metricNames := []string{
			"Innodb_semaphore_waits",
			"Innodb_semaphore_wait_time",
		}

		want := map[string]int64{
			"Innodb_semaphore_waits": 1,
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)

	})

	t.Run("Unsuccessful semaphore wait count and time recording: seconds not preset.", func(t *testing.T) {
		testSlice := []string{
			"--Thread 907205 has waited at handler seconds the semaphore:\n",
		}

		metricNames := []string{
			"Innodb_semaphore_waits",
			"Innodb_semaphore_wait_time",
		}

		want := map[string]int64{
			"Innodb_semaphore_waits": 1,
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)

	})
}

func TestInsertBufferAndAdaptiveHashRate(t *testing.T) {
	t.Run("Successful Ibuf metrics recording", func(t *testing.T) {
		pp.Println("For test: Successful Ibuf metrics recording-------------------------------------")

		testSlice := []string{
			"Ibuf for space 0: size 1, free list len 887, seg size 889, is not empty\n",
		}

		want := map[string]int64{
			"Innodb_ibuf_size":         1,
			"Innodb_ibuf_free_list":    887,
			"Innodb_ibuf_segment_size": 889,
		}

		metricNames := []string{
			"Innodb_ibuf_size",
			"Innodb_ibuf_free_list",
			"Innodb_ibuf_segment_size",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful Ibuf metrics with missing segments", func(t *testing.T) {
		pp.Println("For test: Unsuccessful Ibuf metrics with missing segments")
		testSlice := []string{
			"Ibuf for space 0: size 1, free list len 887,\n",
		}

		want := map[string]int64{
			"Innodb_ibuf_size":      1,
			"Innodb_ibuf_free_list": 887,
			// "Innodb_ibuf_segment_size" is not recorded because the segment size is missing
		}

		metricNames := []string{
			"Innodb_ibuf_size",
			"Innodb_ibuf_free_list",
			"Innodb_ibuf_segment_size",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful Ibuf metrics with incorrect format", func(t *testing.T) {
		pp.Println("For test: Unsuccessful Ibuf metrics with incorrect format")
		testSlice := []string{
			"Ibuf for something else: size 1, free list len 887, seg size 889, is not empty\n",
		}

		want := map[string]int64{} // No metrics should be recorded because the line does not match the expected pattern

		metricNames := []string{
			"Innodb_ibuf_size",
			"Innodb_ibuf_free_list",
			"Innodb_ibuf_segment_size",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	//This is failing. TOMMORROW
	t.Run("Successful Ibuf metrics recording with merges", func(t *testing.T) {
		pp.Println("For test: Successful Ibuf metrics recording with merges-------------------------------------")

		testSlice := []string{
			"Ibuf: size 1, free list len 4634, seg size 4636, 10 merges",
		}

		want := map[string]int64{
			"Innodb_ibuf_size":         1,
			"Innodb_ibuf_free_list":    4634,
			"Innodb_ibuf_segment_size": 4636,
			"Innodb_ibuf_merges":       10,
		}

		metricNames := []string{
			"Innodb_ibuf_size",
			"Innodb_ibuf_free_list",
			"Innodb_ibuf_segment_size",
			"Innodb_ibuf_merges",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Successful Ibuf metrics recording without merges", func(t *testing.T) {
		pp.Println("For test: Successful Ibuf metrics recording without merges-------------------------------------")

		testSlice := []string{
			"Ibuf: size 1, free list len 4634, seg size 4636",
		}

		want := map[string]int64{
			"Innodb_ibuf_size":         1,
			"Innodb_ibuf_free_list":    4634,
			"Innodb_ibuf_segment_size": 4636,
			// "Innodb_ibuf_merges" is not recorded because the 'merges' field is absent
		}

		metricNames := []string{
			"Innodb_ibuf_size",
			"Innodb_ibuf_free_list",
			"Innodb_ibuf_segment_size",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful Ibuf metrics recording with incorrect format", func(t *testing.T) {
		pp.Println("For test: Unsuccessful Ibuf metrics recording with incorrect format")
		testSlice := []string{
			"Ibuf wrong format data\n",
		}

		want := map[string]int64{} // No metrics should be recorded because the line does not match the expected pattern

		metricNames := []string{
			"Innodb_ibuf_size",
			"Innodb_ibuf_free_list",
			"Innodb_ibuf_segment_size",
			"Innodb_ibuf_merges",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Successful merged operations metric recording", func(t *testing.T) {
		pp.Println("For test: Successful merged operations metric recording-------------------------------------")

		testSlice := []string{
			"merged operations:\n",
			"insert 593983, delete mark 387006, delete 73092",
		}

		want := map[string]int64{
			"Innodb_ibuf_merged_inserts":      593983,
			"Innodb_ibuf_merged_delete_marks": 387006,
			"Innodb_ibuf_merged_deletes":      73092,
			"Innodb_ibuf_merged":              1054081, // Sum of all operations
		}

		metricNames := []string{
			"Innodb_ibuf_merged_inserts",
			"Innodb_ibuf_merged_delete_marks",
			"Innodb_ibuf_merged_deletes",
			"Innodb_ibuf_merged",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful merged operations metric recording with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful merged operations metric recording with incomplete data")
		testSlice := []string{
			"merged operations:\n",
			"insert 593983, delete mark, delete 73092 \n", // 'delete mark' value missing
		}

		want := map[string]int64{
			"Innodb_ibuf_merged_inserts": 593983,
			// "Innodb_ibuf_merged_delete_marks" not recorded because value is missing
			"Innodb_ibuf_merged_deletes": 73092,
			// "Innodb_ibuf_merged" should not be calculated because not all metrics are available
		}

		metricNames := []string{
			"Innodb_ibuf_merged_inserts",
			"Innodb_ibuf_merged_delete_marks",
			"Innodb_ibuf_merged_deletes",
			"Innodb_ibuf_merged",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful merged operations metric recording with incorrect format", func(t *testing.T) {
		pp.Println("For test: Unsuccessful merged operations metric recording with incorrect format")
		testSlice := []string{
			"merged operations: \n", // Followed by an incorrectly formatted data string
			"delete mark 387006 incorrect format \n",
		}

		want := map[string]int64{} // No metrics should be recorded because the line does not match the expected pattern

		metricNames := []string{
			"Innodb_ibuf_merged_inserts",
			"Innodb_ibuf_merged_delete_marks",
			"Innodb_ibuf_merged_deletes",
			"Innodb_ibuf_merged",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful merged recs metrics recording", func(t *testing.T) {
		pp.Println("For test: Successful merged recs metrics recording-------------------------------------")

		testSlice := []string{
			"19817685 inserts, 19817684 merged recs, 3552620 merges",
		}

		want := map[string]int64{
			"Innodb_ibuf_merged_inserts": 19817685,
			"Innodb_ibuf_merged":         19817684,
			"Innodb_ibuf_merges":         3552620,
		}

		metricNames := []string{
			"Innodb_ibuf_merged_inserts",
			"Innodb_ibuf_merged",
			"Innodb_ibuf_merges",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful merged recs metrics recording with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful merged recs metrics recording with incomplete data")
		testSlice := []string{
			"19817685 inserts, 3552620 merges", // missing 'merged recs'
		}

		want := map[string]int64{
			"Innodb_ibuf_merged_inserts": 19817685,
			// "Innodb_ibuf_merged" is not recorded because the 'merged recs' count is missing
			"Innodb_ibuf_merges": 3552620,
		}

		metricNames := []string{
			"Innodb_ibuf_merged_inserts",
			"Innodb_ibuf_merged",
			"Innodb_ibuf_merges",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful merged recs metrics recording with incorrect format", func(t *testing.T) {
		pp.Println("For test: Unsuccessful merged recs metrics recording with incorrect format")
		testSlice := []string{
			"inserts 19817685, recs merged 19817684, merges 3552620", // incorrect keyword order and labels
		}

		want := map[string]int64{} // No metrics should be recorded due to incorrect formatting

		metricNames := []string{
			"Innodb_ibuf_merged_inserts",
			"Innodb_ibuf_merged",
			"Innodb_ibuf_merges",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful hash table metrics recording with used cells", func(t *testing.T) {
		pp.Println("For test: Successful hash table metrics recording with used cells-------------------------------------")

		testSlice := []string{
			"Hash table size 4425293, used cells 4229064, ...",
		}

		want := map[string]int64{
			"Innodb_hash_index_cells_total": 4425293,
			"Innodb_hash_index_cells_used":  4229064,
		}

		metricNames := []string{
			"Innodb_hash_index_cells_total",
			"Innodb_hash_index_cells_used",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Successful hash table metrics recording without used cells", func(t *testing.T) {
		pp.Println("For test: Successful hash table metrics recording without used cells-------------------------------------")

		testSlice := []string{
			"Hash table size 57374437, node heap has 72964 buffer(s)", // no used cells
		}

		want := map[string]int64{
			"Innodb_hash_index_cells_total": 57374437,
			"Innodb_hash_index_cells_used":  0, // Explicitly recorded as zero
		}

		metricNames := []string{
			"Innodb_hash_index_cells_total",
			"Innodb_hash_index_cells_used",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful hash table metrics recording with incorrect format", func(t *testing.T) {
		pp.Println("For test: Unsuccessful hash table metrics recording with incorrect format")
		testSlice := []string{
			"Table size hash, used cells not listed properly", // Incorrectly formatted string
		}

		want := map[string]int64{} // No metrics should be recorded because the line does not match the expected pattern

		metricNames := []string{
			"Innodb_hash_index_cells_total",
			"Innodb_hash_index_cells_used",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
}

// //TODO thinking about testing strats for transactions. It would require some more thought.
func TestTransactions(t *testing.T) {
	t.Run("Successful scrape for the number of transactions", func(t *testing.T) {
		pp.Println("For test: Successful scrape for the number of transactions------------------------------------")
		testSlice := []string{
			"Trx id counter 45356 \n",
			"Purge done for trx's n:o < 45352 undo n:o < 5 state: running but idle \n",
			"History list length 5 \n",
			"LIST OF TRANSACTIONS FOR EACH SESSION: \n",
			"---TRANSACTION 413502271553536, active 32 sec \n",
			"4 lock struct(s), heap size 3764, 2 row lock(s) \n",
			"---TRANSACTION 413502271552728, active 18 sec \n",
			"2 lock struct(s), heap size 2952, 1 row lock(s) \n",
			"---TRANSACTION 413502271551920, not started \n",
			"0 lock struct(s), heap size 1128, 0 row lock(s) \n",
			"---TRANSACTION 413502271551112, active 5 sec \n",
			"3 lock struct(s), heap size 3432, 5 row lock(s) \n",
		}

		want := map[string]int64{
			"Innodb_history_list_length":  5,
			"Innodb_current_transactions": 4,
			"Innodb_active_transactions":  3,
		}

		metricNames := []string{
			"Innodb_history_list_length",
			"Innodb_current_transactions",
			"Innodb_active_transactions",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)

	})

	t.Run("Unsuccessful scrape with incorrect format", func(t *testing.T) {
		pp.Println("For test: Unsuccessful scrape with incorrect format------------------------------------")
		testSlice := []string{
			"Transaction id counter 45356 \n",                                    // Incorrect keyword 'Transaction'
			"Purge done for trx's n:o < undo n:o < 5 state: running but idle \n", // Missing transaction number
			"History list length \n",                                             // Missing length value
			"LIST OF TRANSACTIONS FOR EACH SESSION: \n",
			"---TRANSACTION 413502271553536, active \n", // Missing active time
			"4 lock struct(s), heap size 3764, 2 row lock(s) \n",
		}

		want := map[string]int64{} // No metrics should be recorded due to incorrect formatting

		metricNames := []string{
			"Innodb_history_list_length",
			"Innodb_current_transactions",
			"Innodb_active_transactions",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expecting false because of incorrect format
	})

	t.Run("Unsuccessful scrape with scrambled data fields", func(t *testing.T) {
		pp.Println("For test: Unsuccessful scrape with scrambled data fields------------------------------------")
		testSlice := []string{
			"Trx id counter 45356 \n",
			"Purge done for trax's no < 45352 undo no < 5 state: running but idle \n", // "trx's" misspelled as "trax's"
			"History list length five \n", // "5" misspelled as "five"
			"LIST OF TRANSACTIONS FOR EACH SESSION: \n",
			"---TRANSACTION 413502271553536, active thirty-two sec \n", // "32" written as "thirty-two"
			"four lock struct(s), heap size 3764, two row lock(s) \n",  // Numerals written out as words
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_history_list_length",
			"Innodb_current_transactions",
			"Innodb_active_transactions",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expecting false because data fields are not in the expected numeric format
	})

	t.Run("Successful read views open inside InnoDB", func(t *testing.T) {
		pp.Println("For test: Successful read views open inside InnoDB-------------------------------------")

		testSlice := []string{
			"1 read views open inside InnoDB\n",
		}

		want := map[string]int64{
			"Innodb_read_views": 1,
		}

		metricNames := []string{
			"Innodb_read_views",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful read views with invalid string", func(t *testing.T) {
		pp.Println("For test: Unsuccessful read views with invalid string")
		testSlice := []string{
			"No read views open inside InnoDB\n",
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_read_views",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful read views invalid numeric value", func(t *testing.T) {
		testSlice := []string{
			"Many read views open inside InnoDB\n",
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_read_views",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Successful mysql tables in use and locked", func(t *testing.T) {
		pp.Println("For test: Successful mysql tables in use and locked-------------------------------------")

		testSlice := []string{
			"mysql tables in use 2, locked 2\n",
		}

		want := map[string]int64{
			"Innodb_tables_in_use": 2,
			"Innodb_locked_tables": 2,
		}

		metricNames := []string{
			"Innodb_tables_in_use",
			"Innodb_locked_tables",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful mysql tables in use with invalid format", func(t *testing.T) {
		pp.Println("For test: Unsuccessful mysql tables in use with invalid format")
		testSlice := []string{
			"mysql tables in use two, locked two\n",
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_tables_in_use",
			"Innodb_locked_tables",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful mysql tables in use missing data", func(t *testing.T) {
		testSlice := []string{
			"mysql tables in use, locked\n",
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_tables_in_use",
			"Innodb_locked_tables",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful lock struct(s) recording", func(t *testing.T) {
		pp.Println("For test: Successful waiting lock struct(s) recording-------------------------------------")

		testSlice := []string{
			"Trx id counter 45356 \n",
			"......... \n",
			"23 lock struct(s), heap size 3024, undo log entries 27 \n",

			"LOCK WAIT 12 lock struct(s), heap size 3024, undo log entries 5 \n",

			"LOCK WAIT 12 lock struct(s), heap size 3024, undo log entries 5 \n",
		}

		want := map[string]int64{
			"Innodb_lock_structs":        12,
			"Innodb_locked_transactions": 2,
		}

		metricNames := []string{
			"Innodb_lock_structs",
			"Innodb_lock_transactions",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})
	t.Run("Unsuccessful lock struct(s) recording with malformed inputs", func(t *testing.T) {
		pp.Println("For test: Unsuccessful lock struct(s) recording with malformed inputs-------------------------------------")

		// Including various malformed lines to check robustness
		testSlice := []string{
			"Trx id counter 45356 \n", // Irrelevant line for lock struct recording
			"......... \n",            // Irrelevant line for lock struct recording
			"23 lock struct(s), heap size random, undo log entries unknown \n",       // Malformed lock struct entry
			"LOCK WAIT twelve lock struct(s), heap size 3024, undo log entries 5 \n", // Non-numeric lock struct count
		}

		want := map[string]int64{
			"Innodb_lock_structs":        0, // Expecting no correct entries to be recorded
			"Innodb_locked_transactions": 0, // Expecting no increments due to incorrect LOCK WAIT format
		}

		metricNames := []string{
			"Innodb_lock_structs",
			"Innodb_locked_transactions",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})

	t.Run("Successful lock struct(s) while rolling back", func(t *testing.T) {
		pp.Println("For test: Successful parse of lock struct(s) while rolling back")
		testSlice := []string{
			"Trx id counter 45356 \n",
			"........... \n",
			"ROLLING BACK 127539 lock struct(s), heap size 15201832 \n",
		}

		want := map[string]int64{
			"Innodb_lock_structs": 127539,
		}

		metricNames := []string{
			"Innodb_lock_structs",
		}
		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})
	t.Run("Unsuccessful lock struct(s) while rolling back with incorrect format", func(t *testing.T) {
		pp.Println("For test: Unsuccessful parse of lock struct(s) while rolling back with incorrect format")
		testSlice := []string{
			"Trx id counter 45356 \n",
			"........... \n",
			"ROLLING BACK twelve lock struct(s), heap size 15201832 \n", // Non-numeric lock struct count
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_lock_structs",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})

	t.Run("Unsuccessful lock struct(s) recording with missing data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful lock struct(s) recording with missing data")
		testSlice := []string{
			"Trx id counter 45356 \n",
			"........... \n",
			"lock struct(s), heap size 3024, undo log entries 27\n", // Missing count before 'lock struct(s)'
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_lock_structs",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})

	t.Run("Successful lock struct(s) while rolling back", func(t *testing.T) {
		pp.Println("For test: Successful parse of lock struct(s) while rolling back")
		testSlice := []string{
			"Trx id counter 45356 \n",
			"........... \n",

			"23 lock struct(s), heap size 3024, undo log entries 27\n",
		}

		want := map[string]int64{
			"Innodb_lock_structs": 23,
		}

		metricNames := []string{
			"Innodb_lock_structs",
		}
		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful lock struct(s) recording with missing data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful lock struct(s) recording with missing data")
		testSlice := []string{
			"Trx id counter 45356 \n",
			"........... \n",
			"lock struct(s), heap size 3024, undo log entries 27\n", // Missing count before 'lock struct(s)'
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_lock_structs",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})

}

func TestFileIO(t *testing.T) {
	t.Run("Successful parse for OS file reads", func(t *testing.T) {
		pp.Println("For test: Successful parse for OS file reads ------------------------------------")
		testSlice := []string{
			"8782182 OS file reads, 15635445 OS file writes, 947800 OS fsyncs",
		}

		want := map[string]int64{
			"Innodb_os_file_reads":  8782182,
			"Innodb_os_file_writes": 15635445,
			"Innodb_os_file_fsyncs": 947800,
		}

		metricNames := []string{
			"Innodb_os_file_reads",
			"Innodb_os_file_writes",
			"Innodb_os_file_fsyncs",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test PArser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})
	t.Run("Unsuccessful parse for OS file reads with incorrect format", func(t *testing.T) {
		pp.Println("For test: Unsuccessful parse for OS file reads with incorrect format ------------------------------------")
		testSlice := []string{
			"OS file reads many, 15635445 OS file writes, 947800 OS fsyncs", // Non-numeric value for reads
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_os_file_reads",
			"Innodb_os_file_writes",
			"Innodb_os_file_fsyncs",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})

	t.Run("Unsuccessful parse for OS file writes missing data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful parse for OS file writes missing data ------------------------------------")
		testSlice := []string{
			"8782182 OS file reads, OS file writes 15635445, OS fsyncs", // Misplaced count for writes
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_os_file_reads",
			"Innodb_os_file_writes",
			"Innodb_os_file_fsyncs",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})

	// TODO: Pending normal aio reads: [0, 0, 0, 0, 0, 0] , aio writes: [0, 0, 0, 0] ,

	t.Run("Successful parse for pending normal aio reads and writes", func(t *testing.T) {
		pp.Println("For test: Successful parse for pending normal aio reads and writes ------------------------------------")
		testSlice := []string{
			"Pending normal aio reads: 0, aio writes: 0 \n",
		}

		want := map[string]int64{
			"Innodb_pending_normal_aio_reads":  0,
			"Innodb_pending_normal_aio_writes": 0,
		}

		metricNames := []string{
			"Innodb_pending_normal_aio_reads",
			"Innodb_pending_normal_aio_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})
	t.Run("Unsuccessful parse with incorrect formatting", func(t *testing.T) {
		pp.Println("For test: Unsuccessful parse with incorrect formatting ------------------------------------")
		testSlice := []string{
			"Pending normal aio reads: none, aio writes: zero \n", // Non-numeric values for reads and writes
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_pending_normal_aio_reads",
			"Innodb_pending_normal_aio_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})

	t.Run("Unsuccessful parse with missing data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful parse with missing data ------------------------------------")
		testSlice := []string{
			"Pending normal aio reads: , aio writes: \n", // Missing numeric values
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_pending_normal_aio_reads",
			"Innodb_pending_normal_aio_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})
	t.Run("Successful parse for pending normal aio reads and writes with detailed structure", func(t *testing.T) {
		pp.Println("For test: Successful parse for pending normal aio reads and writes with detailed structure ------------------------------------")
		// row := []string{"data", "Pending", "normal", "aio", "reads:", "0", "[0,", "0]", ",", "aio", "writes:", "0", "[0,", "0]"} // Correctly structured row with 14 elements
		testSlice := []string{
			"Pending normal aio reads: 0 [0, 0] , aio writes: 0 [0, 0] ,",
		}

		want := map[string]int64{
			"Innodb_pending_normal_aio_reads":  0,
			"Innodb_pending_normal_aio_writes": 0,
		}

		metricNames := []string{
			"Innodb_pending_normal_aio_reads",
			"Innodb_pending_normal_aio_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})
	t.Run("Unsuccessful parse with incorrect number format", func(t *testing.T) {
		pp.Println("For test: Unsuccessful parse with incorrect number format ------------------------------------")
		testSlice := []string{
			"Pending normal aio reads: zero [0, 0] , aio writes: none [0, 0] ,", // Non-numeric values for reads and writes
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_pending_normal_aio_reads",
			"Innodb_pending_normal_aio_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})

	t.Run("Unsuccessful parse with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful parse with incomplete data ------------------------------------")
		testSlice := []string{
			"Pending normal aio reads:  [0, 0] , aio writes:  [0, 0] ,", // Missing numeric values for reads and writes
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_pending_normal_aio_reads",
			"Innodb_pending_normal_aio_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})

	t.Run("Successful parse for pending normal aio reads and writes with 4 elements", func(t *testing.T) {
		pp.Println("For test: Successful parse for pending normal aio reads and writes with 4 elements------------------------------------")
		testSlice := []string{
			"Pending normal aio reads: [1, 1, 1, 1] , aio writes: [1, 1, 1, 1] ,", // TODO: what if we provide -1,
		}

		want := map[string]int64{
			"Innodb_pending_normal_aio_reads":  4,
			"Innodb_pending_normal_aio_writes": 4,
		}

		metricNames := []string{
			"Innodb_pending_normal_aio_reads",
			"Innodb_pending_normal_aio_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})
	t.Run("Successful parse for pending normal aio reads and writes with 4 elements", func(t *testing.T) {
		pp.Println("For test: Successful parse for pending normal aio reads and writes with 4 elements------------------------------------")
		testSlice := []string{
			"Pending normal aio reads: [0, 0, 0, 0, 0, 0] , aio writes: [0, 0, 0, 0] ,",
		}

		want := map[string]int64{
			"Innodb_pending_normal_aio_reads":  0,
			"Innodb_pending_normal_aio_writes": 0,
		}

		metricNames := []string{
			"Innodb_pending_normal_aio_reads",
			"Innodb_pending_normal_aio_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful parse with invalid values in the array", func(t *testing.T) {
		pp.Println("For test: Unsuccessful parse with invalid values in the array------------------------------------")
		testSlice := []string{
			"Pending normal aio reads: [-1, -1, -1, -1] , aio writes: [-1, -1, -1, -1] ,", // Invalid negative values
		}
		lol := true
		_ = lol
		want := map[string]int64{} // No valid data expected to be parsed

		metricNames := []string{
			"Innodb_pending_normal_aio_reads",
			"Innodb_pending_normal_aio_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})

	t.Run("Successful ibuf aio reads", func(t *testing.T) {
		pp.Println("For test: Successful parse for pending normal aio reads and writes with 4 elements------------------------------------")
		testSlice := []string{
			"ibuf aio reads: 1, log i/o's: 1, sync i/o's: 1",
		}
		testSliceEmpty := []string{
			"ibuf aio reads:, log i/o's:, sync i/o's:",
		}

		want := map[string]int64{
			"Innodb_pending_ibuf_aio_reads": 1,
			"Innodb_pending_aio_log_ios":    1,
			"Innodb_pending_aio_sync_ios":   1,
		}

		wantEmpty := map[string]int64{
			"Innodb_pending_ibuf_aio_reads": 0,
			"Innodb_pending_aio_log_ios":    0,
			"Innodb_pending_aio_sync_ios":   0,
		}

		metricNames := []string{
			"Innodb_pending_normal_aio_reads",
			"Innodb_pending_aio_log_ios",
			"Innodb_pending_aio_sync_ios",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
		tp.TestMetricParse(t, testSliceEmpty, wantEmpty, metricNames, true)
	})

	t.Run("Unsuccessful parse due to incorrect formatting", func(t *testing.T) {
		pp.Println("For test: Unsuccessful parse due to incorrect formatting------------------------------------")
		testSlice := []string{
			"ibuf aio reads: chama, log i/o's: 1, sync i/o's: 1 \n", // Missing colon after 'reads'
		}

		want := map[string]int64{} // No valid data expected to be parsed

		metricNames := []string{
			"Innodb_pending_ibuf_aio_reads",
			"Innodb_pending_aio_log_ios",
			"Innodb_pending_aio_sync_ios",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})
	t.Run("Unsuccessful parse with invalid numeric values", func(t *testing.T) {
		pp.Println("For test: Unsuccessful parse with invalid numeric values------------------------------------")
		testSlice := []string{
			"ibuf aio reads: one, log i/o's: one, sync i/o's: one", // Non-numeric values
		}

		want := map[string]int64{} // No valid data expected to be parsed

		metricNames := []string{
			"Innodb_pending_ibuf_aio_reads",
			"Innodb_pending_aio_log_ios",
			"Innodb_pending_aio_sync_ios",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})
	t.Run("Successful Pending flushes (fsync)", func(t *testing.T) {
		pp.Println("For test: Successful parse Pending flushes------------------------------------")
		testSlice := []string{
			"Pending flushes (fsync): 69420 \n",
		}

		testSlice1 := []string{
			"Pending flushes (fsync) log: 69; buffer pool: 420 \n",
		}

		want := map[string]int64{
			"Innodb_pending_buffer_pool_flushes": 69420,
		}

		want1 := map[string]int64{
			"Innodb_pending_log_flushes":         69,
			"Innodb_pending_buffer_pool_flushes": 420,
		}

		metricNames := []string{
			"Innodb_pending_buffer_pool_flushes",
		}

		metricNames1 := []string{
			"Innodb_pending_log_flushes",
			"Innodb_pending_buffer_pool_flushes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
		tp.TestMetricParse(t, testSlice1, want1, metricNames1, true)
	})

	t.Run("Unsuccessful parse due to incorrect formatting", func(t *testing.T) {
		pp.Println("For test: Unsuccessful parse due to incorrect formatting------------------------------------")
		testSlice := []string{
			"Pending flushes (fsync):", // Missing numeric value
		}

		want := map[string]int64{} // No valid data expected to be parsed

		metricNames := []string{
			"Innodb_pending_buffer_pool_flushes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})

	t.Run("Unsuccessful parse with invalid numeric values", func(t *testing.T) {
		pp.Println("For test: Unsuccessful parse with invalid numeric values------------------------------------")
		testSlice := []string{
			"Pending flushes (fsync): not_a_number \n", // Non-numeric value
		}

		want := map[string]int64{} // No valid data expected to be parsed

		metricNames := []string{
			"Innodb_pending_buffer_pool_flushes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expect this to be false indicating failure to parse correctly
	})
}

func TestBufferPoolAndMemory(t *testing.T) {
	t.Run("Successful log I/Os recording", func(t *testing.T) {
		pp.Println("For test: Successful log I/Os recording-------------------------------------")

		testSlice := []string{
			"3430041 log i/o's done, 17.44 log i/o's/second\n",
			"520835887 log i/o's done, 17.28 log i/o's/second, 518724686 syncs, 2980893 checkpoints\n",
		}

		want := map[string]int64{
			"Innodb_log_writes": 520835887, // We use the larger value for this example
		}

		metricNames := []string{
			"Innodb_log_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful log I/Os recording with malformed log entry", func(t *testing.T) {
		pp.Println("For test: Unsuccessful log I/Os recording with malformed log entry")
		testSlice := []string{
			"log i/o's done, no number given, 17.44 log i/o's/second\n",
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_log_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful log I/Os recording with missing metric", func(t *testing.T) {
		pp.Println("For test: Unsuccessful log I/Os recording with missing metric")
		testSlice := []string{
			"17.44 log i/o's/second, no log i/o's done reported\n",
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_log_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Successful pending log and checkpoint writes recording", func(t *testing.T) {
		pp.Println("For test: Successful pending log and checkpoint writes recording-------------------------------------")

		testSlice := []string{
			"0 pending log writes, 0 pending chkp writes\n",
			"15 pending log writes, 20 pending chkp writes\n",
		}

		want := map[string]int64{
			"Innodb_pending_log_writes":        15,
			"Innodb_pending_checkpoint_writes": 20,
		}

		metricNames := []string{
			"Innodb_pending_log_writes",
			"Innodb_pending_checkpoint_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful pending log writes recording with non-numeric values", func(t *testing.T) {
		pp.Println("For test: Unsuccessful pending log writes recording with non-numeric values")
		testSlice := []string{
			"ten pending log writes, twenty pending chkp writes\n",
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_pending_log_writes",
			"Innodb_pending_checkpoint_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful pending log writes with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful pending log writes with incomplete data")
		testSlice := []string{
			"15 pending log writes\n", // Missing checkpoint writes
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_pending_log_writes",
			"Innodb_pending_checkpoint_writes",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful log sequence number recording", func(t *testing.T) {
		pp.Println("For test: Successful log sequence number recording-------------------------------------")

		testSlice := []string{
			"Log sequence number 272588624\n",
			"Log sequence number 999999999\n",
		}

		want := map[string]int64{
			"Innodb_lsn_current": 999999999,
		}

		metricNames := []string{
			"Innodb_lsn_current",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful log sequence number recording with no number", func(t *testing.T) {
		pp.Println("For test: Unsuccessful log sequence number recording with no number")
		testSlice := []string{
			"Log sequence number \n", // No number provided
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_lsn_current",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful log sequence number recording with invalid format", func(t *testing.T) {
		pp.Println("For test: Unsuccessful log sequence number recording with invalid format")
		testSlice := []string{
			"Log sequence number abcdefghijk\n", // Non-numeric value
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_lsn_current",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful log flushed recording", func(t *testing.T) {
		pp.Println("For test: Successful log flushed recording-------------------------------------")

		testSlice := []string{
			"Log flushed up to   272588624\n",
			"Log flushed up to   999999999\n",
		}

		want := map[string]int64{
			"Innodb_lsn_flushed": 999999999, // We use the higher value for this example
		}

		metricNames := []string{
			"Innodb_lsn_flushed",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful log flushed recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful log flushed recording with non-numeric value")
		testSlice := []string{
			"Log flushed up to   abcde\n", // Invalid non-numeric value
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_lsn_flushed",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful log flushed recording with incomplete log entry", func(t *testing.T) {
		pp.Println("For test: Unsuccessful log flushed recording with incomplete log entry")
		testSlice := []string{
			"Log flushed up to   \n", // Missing number
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_lsn_flushed",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Successful last checkpoint recording", func(t *testing.T) {
		pp.Println("For test: Successful last checkpoint recording-------------------------------------")

		testSlice := []string{
			"Last checkpoint at  272588624\n",
			"Last checkpoint at  888888888\n",
		}

		want := map[string]int64{
			"Innodb_lsn_last_checkpoint": 888888888, // We use the higher value for this example
		}

		metricNames := []string{
			"Innodb_lsn_last_checkpoint",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful last checkpoint recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful last checkpoint recording with non-numeric value")
		testSlice := []string{
			"Last checkpoint at  abcdef\n", // Invalid non-numeric value
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_lsn_last_checkpoint",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful last checkpoint recording with missing value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful last checkpoint recording with missing value")
		testSlice := []string{
			"Last checkpoint at  \n", // Missing number
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_lsn_last_checkpoint",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful total and additional pool memory allocation recording", func(t *testing.T) {
		pp.Println("For test: Successful total and additional pool memory allocation recording-------------------------------------")

		testSlice := []string{
			"Total memory allocated 29642194944; in additional pool allocated 0\n",
			"Total memory allocated 50000000000; in additional pool allocated 1500000\n",
		}

		want := map[string]int64{
			"Innodb_mem_total":           50000000000,
			"Innodb_mem_additional_pool": 1500000,
		}

		metricNames := []string{
			"Innodb_mem_total",
			"Innodb_mem_additional_pool",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful memory allocation recording with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful memory allocation recording with incomplete data")
		testSlice := []string{
			"Total memory allocated 29642194944; in additional pool allocated\n", // Missing value after allocated
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_total",
			"Innodb_mem_additional_pool",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful memory allocation recording with non-numeric values", func(t *testing.T) {
		pp.Println("For test: Unsuccessful memory allocation recording with non-numeric values")
		testSlice := []string{
			"Total memory allocated abc; in additional pool allocated xyz\n", // Non-numeric values
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_total",
			"Innodb_mem_additional_pool",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Successful adaptive hash index memory recording", func(t *testing.T) {
		pp.Println("For test: Successful adaptive hash index memory recording-------------------------------------")

		testSlice := []string{
			"Adaptive hash index 1538240664     (186998824 + 1351241840)\n",
			"Adaptive hash index 2048000000     (50000000 + 1998000000)\n",
		}

		want := map[string]int64{
			"Innodb_mem_adaptive_hash": 2048000000, // We use the higher value for this example
		}

		metricNames := []string{
			"Innodb_mem_adaptive_hash",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful adaptive hash index memory recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful adaptive hash index memory recording with non-numeric value")
		testSlice := []string{
			"Adaptive hash index abcdef     (ghijklm + nopqrst)\n", // Non-numeric total value and breakdown
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_adaptive_hash",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful adaptive hash index memory recording with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful adaptive hash index memory recording with incomplete data")
		testSlice := []string{
			"Adaptive hash index \n", // Missing values entirely
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_adaptive_hash",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful page hash memory recording", func(t *testing.T) {
		pp.Println("For test: Successful page hash memory recording-------------------------------------")

		testSlice := []string{
			"Page hash           11688584\n",
			"Page hash           22000000\n",
		}

		want := map[string]int64{
			"Innodb_mem_page_hash": 22000000, // We use the higher value for this example
		}

		metricNames := []string{
			"Innodb_mem_page_hash",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful page hash memory recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful page hash memory recording with non-numeric value")
		testSlice := []string{
			"Page hash           abcdef\n", // Non-numeric value
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_page_hash",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful page hash memory recording with missing value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful page hash memory recording with missing value")
		testSlice := []string{
			"Page hash           \n", // Missing numeric value
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_page_hash",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful dictionary cache memory recording", func(t *testing.T) {
		pp.Println("For test: Successful dictionary cache memory recording-------------------------------------")

		testSlice := []string{
			"Dictionary cache    145525560      (140250984 + 5274576)\n",
			"Dictionary cache    200000000      (195000000 + 5000000)\n",
		}

		want := map[string]int64{
			"Innodb_mem_dictionary": 200000000, // We use the higher value for this example
		}

		metricNames := []string{
			"Innodb_mem_dictionary",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful dictionary cache memory recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful dictionary cache memory recording with non-numeric value")
		testSlice := []string{
			"Dictionary cache    abcdefgh      (ijklmnop + qrstuvwx)\n", // Non-numeric value and breakdown
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_dictionary",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful dictionary cache memory recording with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful dictionary cache memory recording with incomplete data")
		testSlice := []string{
			"Dictionary cache    \n", // Missing numeric value entirely
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_dictionary",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful file system memory recording", func(t *testing.T) {
		pp.Println("For test: Successful file system memory recording-------------------------------------")

		testSlice := []string{
			"File system         313848         (82672 + 231176)\n",
			"File system         500000         (100000 + 400000)\n",
		}

		want := map[string]int64{
			"Innodb_mem_file_system": 500000, // We use the higher value for this example
		}

		metricNames := []string{
			"Innodb_mem_file_system",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful file system memory recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful file system memory recording with non-numeric value")
		testSlice := []string{
			"File system         abcdef         (ghijkl + mnopqr)\n", // Non-numeric total value and components
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_file_system",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful file system memory recording with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful file system memory recording with incomplete data")
		testSlice := []string{
			"File system         \n", // Missing numeric value
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_file_system",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful lock system memory recording", func(t *testing.T) {
		pp.Println("For test: Successful lock system memory recording-------------------------------------")

		testSlice := []string{
			"Lock system         29232616       (29219368 + 13248)\n",
			"Lock system         40000000       (39986752 + 13248)\n",
		}

		want := map[string]int64{
			"Innodb_mem_lock_system": 40000000, // We use the higher value for this example
		}

		metricNames := []string{
			"Innodb_mem_lock_system",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful lock system memory recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful lock system memory recording with non-numeric value")
		testSlice := []string{
			"Lock system         abcdefgh       (ijklmnop + qrstuv)\n", // Non-numeric total value and breakdown
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_lock_system",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful lock system memory recording with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful lock system memory recording with incomplete data")
		testSlice := []string{
			"Lock system         \n", // Missing numeric value
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_lock_system",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful recovery system memory recording", func(t *testing.T) {
		pp.Println("For test: Successful recovery system memory recording-------------------------------------")

		testSlice := []string{
			"Recovery system     0      (0 + 0)\n",
			"Recovery system     50000  (25000 + 25000)\n",
		}

		want := map[string]int64{
			"Innodb_mem_recovery_system": 50000, // We use the higher value for this example
		}

		metricNames := []string{
			"Innodb_mem_recovery_system",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful recovery system memory recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful recovery system memory recording with non-numeric value")
		testSlice := []string{
			"Recovery system     abcdef  (ghijkl + mnopqr)\n", // Non-numeric total value and breakdown
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_recovery_system",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful recovery system memory recording with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful recovery system memory recording with incomplete data")
		testSlice := []string{
			"Recovery system     \n", // Missing numeric value entirely
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_recovery_system",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Successful threads memory recording", func(t *testing.T) {
		pp.Println("For test: Successful threads memory recording-------------------------------------")

		testSlice := []string{
			"Threads             409336         (406936 + 2400)\n",
			"Threads             500000         (497600 + 2400)\n",
		}

		want := map[string]int64{
			"Innodb_mem_thread_hash": 500000, // We use the higher value for this example
		}

		metricNames := []string{
			"Innodb_mem_thread_hash",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful threads memory recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful threads memory recording with non-numeric value")
		testSlice := []string{
			"Threads             abcdef         (uvwxyz + qrst)\n", // Non-numeric total value and breakdown
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_thread_hash",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful threads memory recording with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful threads memory recording with incomplete data")
		testSlice := []string{
			"Threads             \n", // Missing numeric value entirely
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_mem_thread_hash",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Successful buffer pool size recording", func(t *testing.T) {
		pp.Println("For test: Successful buffer pool size recording-------------------------------------")

		// Setup test environment assuming bufferID is -1
		// bufferID := -1
		testSlice := []string{
			"Buffer pool size        1769471\n", // Expected simple pool size
			"Buffer pool size        2000000\n", // Another pool size
		}

		want := map[string]int64{
			"Innodb_buffer_pool_pages_total": 2000000, // We use the highest value as per test setup
		}

		metricNames := []string{
			"Innodb_buffer_pool_pages_total",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Buffer pool size recording with no size", func(t *testing.T) {
		pp.Println("For test: Buffer pool size recording ignored due to bufferID condition")
		// Setup test environment assuming bufferID is not -1
		testSlice := []string{
			"Buffer pool size        \n",
		}

		want := map[string]int64{} // No metrics should be recorded

		metricNames := []string{
			"Innodb_buffer_pool_pages_total",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false) // Expected to pass as true because recording should not happen
	})

	t.Run("Unsuccessful buffer pool size recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful buffer pool size recording with non-numeric value")
		testSlice := []string{
			"Buffer pool size        abcde\n", // Non-numeric value
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_buffer_pool_pages_total",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Successful free buffers recording", func(t *testing.T) {
		pp.Println("For test: Successful free buffers recording-------------------------------------")

		testSlice := []string{
			"Free buffers            0\n",
			"Free buffers            3200\n", // Testing with a different, valid number
		}

		want := map[string]int64{
			"Innodb_buffer_pool_pages_free": 3200, // We use the highest value as per test setup
		}

		metricNames := []string{
			"Innodb_buffer_pool_pages_free",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful free buffers recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful free buffers recording with non-numeric value")
		testSlice := []string{
			"Free buffers            abcde\n", // Non-numeric value
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_buffer_pool_pages_free",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful free buffers recording with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful free buffers recording with incomplete data")
		testSlice := []string{
			"Free buffers            \n", // Missing numeric value entirely
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_buffer_pool_pages_free",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Successful database pages recording", func(t *testing.T) {
		pp.Println("For test: Successful database pages recording-------------------------------------")

		testSlice := []string{
			"Database pages          1696503\n",
			"Database pages          2000000\n", // Testing with another valid number
		}

		want := map[string]int64{
			"Innodb_buffer_pool_pages_data": 2000000, // We use the highest value as per test setup
		}

		metricNames := []string{
			"Innodb_buffer_pool_pages_data",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful database pages recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful database pages recording with non-numeric value")
		testSlice := []string{
			"Database pages          abcdef\n", // Non-numeric value
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_buffer_pool_pages_data",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful database pages recording with missing value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful database pages recording with missing value")
		testSlice := []string{
			"Database pages          \n", // Missing numeric value entirely
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_buffer_pool_pages_data",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful modified db pages recording", func(t *testing.T) {
		pp.Println("For test: Successful modified db pages recording-------------------------------------")

		testSlice := []string{
			"Modified db pages       160602\n",
			"Modified db pages       180000\n", // Testing with a different, valid number
		}

		want := map[string]int64{
			"Innodb_buffer_pool_pages_dirty": 180000, // We use the higher value as per test setup
		}

		metricNames := []string{
			"Innodb_buffer_pool_pages_dirty",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful modified db pages recording with non-numeric value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful modified db pages recording with non-numeric value")
		testSlice := []string{
			"Modified db pages       abcdef\n", // Non-numeric value
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_buffer_pool_pages_dirty",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful modified db pages recording with missing value", func(t *testing.T) {
		pp.Println("For test: Unsuccessful modified db pages recording with missing value")
		testSlice := []string{
			"Modified db pages       \n", // Missing numeric value entirely
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_buffer_pool_pages_dirty",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful pages metrics recording", func(t *testing.T) {
		pp.Println("For test: Successful pages metrics recording-------------------------------------")

		testSlice := []string{
			"Pages read 15240822, created 1770238, written 21705836\n",
			"Pages read 16000000, created 1800000, written 22000000\n", // Testing with another set of valid numbers
		}

		want := map[string]int64{
			"Innodb_pages_read":    16000000,
			"Innodb_pages_created": 1800000,
			"Innodb_pages_written": 22000000,
		}

		metricNames := []string{
			"Innodb_pages_read",
			"Innodb_pages_created",
			"Innodb_pages_written",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful pages metrics recording with non-numeric values", func(t *testing.T) {
		pp.Println("For test: Unsuccessful pages metrics recording with non-numeric values")
		testSlice := []string{
			"Pages read abc, created xyz, written def\n", // Non-numeric values
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_pages_read",
			"Innodb_pages_created",
			"Innodb_pages_written",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful pages metrics recording with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful pages metrics recording with incomplete data")
		testSlice := []string{
			"Pages read 15240822, created , written \n", // Missing numbers for created and written
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_pages_read",
			"Innodb_pages_created",
			"Innodb_pages_written",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
}

func TestRowIO(t *testing.T) {
	t.Run("Successful row operations metrics recording", func(t *testing.T) {
		pp.Println("For test: Successful row operations metrics recording-------------------------------------")

		testSlice := []string{
			"Number of rows inserted 50678311, updated 66425915, deleted 20605903, read 454561562\n",
			"Number of rows inserted 60000000, updated 70000000, deleted 20000000, read 500000000\n", // Testing with another set of valid numbers
		}

		want := map[string]int64{
			"Innodb_rows_inserted": 60000000,
			"Innodb_rows_updated":  70000000,
			"Innodb_rows_deleted":  20000000,
			"Innodb_rows_read":     500000000,
		}

		metricNames := []string{
			"Innodb_rows_inserted",
			"Innodb_rows_updated",
			"Innodb_rows_deleted",
			"Innodb_rows_read",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful row operations metrics recording with non-numeric values", func(t *testing.T) {
		pp.Println("For test: Unsuccessful row operations metrics recording with non-numeric values")
		testSlice := []string{
			"Number of rows inserted abc, updated xyz, deleted def, read ghi\n", // Non-numeric values
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_rows_inserted",
			"Innodb_rows_updated",
			"Innodb_rows_deleted",
			"Innodb_rows_read",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful row operations metrics recording with incomplete data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful row operations metrics recording with incomplete data")
		testSlice := []string{
			"Number of rows inserted 50678311, updated , deleted , read \n", // Missing numbers for updated, deleted, and read
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_rows_inserted",
			"Innodb_rows_updated",
			"Innodb_rows_deleted",
			"Innodb_rows_read",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})
	t.Run("Successful InnoDB queries metrics recording", func(t *testing.T) {
		pp.Println("For test: Successful InnoDB queries metrics recording-------------------------------------")

		testSlice := []string{
			"10 queries inside InnoDB, 5 queries queued\n",
			"15 queries inside InnoDB, 8 queries queued\n", // Testing with another set of valid numbers
		}

		want := map[string]int64{
			"Innodb_queries_inside": 15,
			"Innodb_queries_queued": 8,
		}

		metricNames := []string{
			"Innodb_queries_inside",
			"Innodb_queries_queued",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, true)
	})

	t.Run("Unsuccessful InnoDB queries metrics recording with non-numeric values", func(t *testing.T) {
		pp.Println("For test: Unsuccessful InnoDB queries metrics recording with non-numeric values")
		testSlice := []string{
			"abc queries inside InnoDB, xyz queries queued\n", // Non-numeric values
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_queries_inside",
			"Innodb_queries_queued",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

	t.Run("Unsuccessful InnoDB queries metrics recording with missing data", func(t *testing.T) {
		pp.Println("For test: Unsuccessful InnoDB queries metrics recording with missing data")
		testSlice := []string{
			" queries inside InnoDB,  queries queued\n", // Missing numeric values entirely
		}

		want := map[string]int64{}

		metricNames := []string{
			"Innodb_queries_inside",
			"Innodb_queries_queued",
		}

		tp, err := newTestParser(testSlice, metricNames)
		assert.Nil(t, err, "Should be able to create a Test Parser")
		tp.TestMetricParse(t, testSlice, want, metricNames, false)
	})

}
