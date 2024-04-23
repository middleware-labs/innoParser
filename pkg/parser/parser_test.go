package parser

import (
	"fmt"
	"innoParser/pkg/sqlclient"
	"testing"

	"github.com/k0kubun/pp"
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
	client := sqlclient.NewMockMySQLClient("example_output_populated")
	parser, err := NewInnodbStatusParser(client)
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
		client := sqlclient.NewMockMySQLClient("example_output_populated")
		// Assume no error on client setup
		parser, err := NewInnodbStatusParser(client)
		assert.NoError(t, err)
		assert.NotNil(t, parser.Recorder)
		assert.Equal(t, client, parser.mySQLClient)
	})

	t.Run("Successful SetInnodbStatus ParseStatus", func(t *testing.T) {
		client := sqlclient.NewMockMySQLClient("example_output_populated")

		parser, err := NewInnodbStatusParser(client)
		assert.NoError(t, err)

		err = parser.SetInnodbStatus()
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
