package exporter

type MetricType int

const (
	GAUGE MetricType = iota
	RATE
	MONOTONIC
)

type Unit string

const (
	TransactionUnit          Unit = "{transaction}"   //
	ByteUnit                 Unit = "By"              //
	NodeUnit                 Unit = "{node}"          //
	FractionUnit             Unit = "{fraction}"      //
	NanosecondUnit           Unit = "ns"              //
	MebibyteUnit             Unit = "{mebibyte}"      //
	RowUnit                  Unit = "{row}"           //
	OperationUnit            Unit = "{operation}"     //
	PageUnit                 Unit = "{page}"          //
	PagePerSecondUnit        Unit = "{page}/s"        //
	ReadUnit                 Unit = "{read}"          //
	ReadPerSecondUnit        Unit = "{read}/s"        //
	WriteUnit                Unit = "{write}"         //
	WritePerSecondUnit       Unit = "{write}/s"       //
	BytePerSecondUnit        Unit = "By/s"            //
	FractionPerSecondUnit    Unit = "{fraction}/s"    //
	LockUnit                 Unit = "{lock}"          //
	TransactionPerSecondUnit Unit = "{transaction}/s" //
	OperationPerSecondUnit   Unit = "{operation}/s"   //
	FlushUnit                Unit = "{flush}"
	QueryUnit                Unit = "{query}"   //
	QueryPerSecondUnit       Unit = "{query}/s" //
	PercentUnit              Unit = "{percent}" //
	TablePerSecondUnit       Unit = "{table}/s"
	FilePerSecondUnit        Unit = "{file}/s"
	MicrosecondUnit          Unit = "ms" //
	EventPerSecondUnit       Unit = "{event}/s"
	RowPerSecondUnit         Unit = "{row}/s"      //
	HitPerSecondUnit         Unit = "{hit}/s"      //
	MissPerSecondUnit        Unit = "{miss}/s"     //
	ThreadUnit               Unit = "{thread}"     //
	ConnectionUnit           Unit = "{connection}" //
	ErrorUnit                Unit = "{error}"      //
	BlockUnit                Unit = "{block}"      //
	WaitUnit                 Unit = "{wait}"
	WaitPerSecondUnit        Unit = "{wait}/s"
	IntUnit                  Unit = "1"
)

// MetricDetail holds the detailed information about each metric
type MetricDetail struct {
	NewName     string
	MetricType  MetricType
	Description string
}

// INNODB_VARS maps the metric names to their new names, types, and descriptions
var INNODB_VARS = map[string]MetricDetail{
	"Innodb_data_reads":                    {"mysql.innodb.data_reads", RATE, "Rate of data read operations performed by InnoDB."},
	"Innodb_data_writes":                   {"mysql.innodb.data_writes", RATE, "Rate of data write operations performed by InnoDB."},
	"Innodb_os_log_fsyncs":                 {"mysql.innodb.os_log_fsyncs", RATE, "Rate at which fsync() operations are issued to the InnoDB log file."},
	"Innodb_mutex_spin_waits":              {"mysql.innodb.mutex_spin_waits", RATE, "Rate of mutex spin waits in InnoDB, indicating contention within internal data structures."},
	"Innodb_mutex_spin_rounds":             {"mysql.innodb.mutex_spin_rounds", RATE, "Rate of spin rounds per mutex spin in InnoDB, showing the effort needed to acquire a mutex."},
	"Innodb_mutex_os_waits":                {"mysql.innodb.mutex_os_waits", RATE, "Rate at which InnoDB operations need to wait for operating system level mutexes."},
	"Innodb_row_lock_waits":                {"mysql.innodb.row_lock_waits", RATE, "Rate at which operations wait for row locks, indicative of contention on row-level data."},
	"Innodb_row_lock_time":                 {"mysql.innodb.row_lock_time", RATE, "Total time spent waiting for row locks by operations in InnoDB."},
	"Innodb_row_lock_current_waits":        {"mysql.innodb.row_lock_current_waits", GAUGE, "Current number of operations waiting for row locks in InnoDB."},
	"Innodb_current_row_locks":             {"mysql.innodb.current_row_locks", GAUGE, "Current number of row locks held by operations in InnoDB."},
	"Innodb_buffer_pool_bytes_dirty":       {"mysql.innodb.buffer_pool_dirty", GAUGE, "Current number of bytes held in dirty pages in the InnoDB buffer pool."},
	"Innodb_buffer_pool_bytes_free":        {"mysql.innodb.buffer_pool_free", GAUGE, "Number of bytes currently free within the InnoDB buffer pool."},
	"Innodb_buffer_pool_bytes_used":        {"mysql.innodb.buffer_pool_used", GAUGE, "Number of bytes currently used within the InnoDB buffer pool."},
	"Innodb_buffer_pool_bytes_total":       {"mysql.innodb.buffer_pool_total", GAUGE, "Total number of bytes within the InnoDB buffer pool."},
	"Innodb_buffer_pool_read_requests":     {"mysql.innodb.buffer_pool_read_requests", RATE, "Rate of read requests made to the InnoDB buffer pool."},
	"Innodb_buffer_pool_reads":             {"mysql.innodb.buffer_pool_reads", RATE, "Rate of read operations that required actual disk I/O in the InnoDB buffer pool."},
	"Innodb_buffer_pool_pages_utilization": {"mysql.innodb.buffer_pool_utilization", GAUGE, "Percentage of the InnoDB buffer pool currently being utilized."},
	//Optional
	"Innodb_active_transactions":            {"mysql.innodb.active_transactions", GAUGE, "Current number of active transactions in InnoDB."},
	"Innodb_buffer_pool_bytes_data":         {"mysql.innodb.buffer_pool_data", GAUGE, "Total number of bytes of data in the InnoDB buffer pool."},
	"Innodb_buffer_pool_pages_data":         {"mysql.innodb.buffer_pool_pages_data", GAUGE, "Number of data pages in the InnoDB buffer pool."},
	"Innodb_buffer_pool_pages_dirty":        {"mysql.innodb.buffer_pool_pages_dirty", GAUGE, "Number of dirty pages in the InnoDB buffer pool."},
	"Innodb_buffer_pool_pages_flushed":      {"mysql.innodb.buffer_pool_pages_flushed", RATE, "Rate of pages being flushed from the InnoDB buffer pool."},
	"Innodb_buffer_pool_pages_free":         {"mysql.innodb.buffer_pool_pages_free", GAUGE, "Number of free pages in the InnoDB buffer pool."},
	"Innodb_buffer_pool_pages_total":        {"mysql.innodb.buffer_pool_pages_total", GAUGE, "Total number of pages in the InnoDB buffer pool."},
	"Innodb_buffer_pool_read_ahead":         {"mysql.innodb.buffer_pool_read_ahead", RATE, "Rate of pages read into the buffer pool by read-ahead."},
	"Innodb_buffer_pool_read_ahead_evicted": {"mysql.innodb.buffer_pool_read_ahead_evicted", RATE, "Rate of pages read by read-ahead and then evicted without being accessed."},
	"Innodb_buffer_pool_read_ahead_rnd":     {"mysql.innodb.buffer_pool_read_ahead_rnd", GAUGE, "Number of random read-aheads in the InnoDB buffer pool."},
	"Innodb_buffer_pool_wait_free":          {"mysql.innodb.buffer_pool_wait_free", MONOTONIC, "Number of waits for a free page in the buffer pool."},
	"Innodb_buffer_pool_write_requests":     {"mysql.innodb.buffer_pool_write_requests", RATE, "Rate of write requests to the InnoDB buffer pool."},
	"Innodb_checkpoint_age":                 {"mysql.innodb.checkpoint_age", GAUGE, "Age of the last checkpoint in InnoDB."},
	"Innodb_current_transactions":           {"mysql.innodb.current_transactions", GAUGE, "Current number of transactions happening in InnoDB."},
	"Innodb_data_fsyncs":                    {"mysql.innodb.data_fsyncs", RATE, "Rate of fsync operations by InnoDB to disk."},
	"Innodb_data_pending_fsyncs":            {"mysql.innodb.data_pending_fsyncs", GAUGE, "Current number of pending fsync operations in InnoDB."},
	"Innodb_data_pending_reads":             {"mysql.innodb.data_pending_reads", GAUGE, "Current number of pending read operations in InnoDB."},
	"Innodb_data_pending_writes":            {"mysql.innodb.data_pending_writes", GAUGE, "Current number of pending write operations in InnoDB."},
	"Innodb_data_read":                      {"mysql.innodb.data_read", RATE, "Rate at which data is read from disk by InnoDB."},
	"Innodb_data_written":                   {"mysql.innodb.data_written", RATE, "Rate at which data is written to disk by InnoDB."},
	"Innodb_dblwr_pages_written":            {"mysql.innodb.dblwr_pages_written", RATE, "Rate of pages written to the doublewrite buffer to prevent partial page writes."},
	"Innodb_dblwr_writes":                   {"mysql.innodb.dblwr_writes", RATE, "Rate of operations writing to the doublewrite buffer."},
	"Innodb_hash_index_cells_total":         {"mysql.innodb.hash_index_cells_total", GAUGE, "Total number of cells in the adaptive hash index."},
	"Innodb_hash_index_cells_used":          {"mysql.innodb.hash_index_cells_used", GAUGE, "Number of used cells in the adaptive hash index."},
	"Innodb_history_list_length":            {"mysql.innodb.history_list_length", GAUGE, "Length of the history list, indicating the number of pages consumed by transactions not yet flushed."},
	"Innodb_ibuf_free_list":                 {"mysql.innodb.ibuf_free_list", GAUGE, "Number of pages in the insert buffer free list."},
	"Innodb_ibuf_merged":                    {"mysql.innodb.ibuf_merged", RATE, "Rate at which records are merged from the insert buffer."},
	"Innodb_ibuf_merged_delete_marks":       {"mysql.innodb.ibuf_merged_delete_marks", RATE, "Rate of delete marks merged from the insert buffer to the buffer pool."},
	"Innodb_ibuf_merged_deletes":            {"mysql.innodb.ibuf_merged_deletes", RATE, "Rate of delete operations merged from the insert buffer."},
	"Innodb_ibuf_merged_inserts":            {"mysql.innodb.ibuf_merged_inserts", RATE, "Rate of insert operations merged from the insert buffer."},
	"Innodb_ibuf_merges":                    {"mysql.innodb.ibuf_merges", RATE, "Rate of operations merging data from the insert buffer to the buffer pool."},
	"Innodb_ibuf_segment_size":              {"mysql.innodb.ibuf_segment_size", GAUGE, "Size of the segment available for the insert buffer."},
	"Innodb_ibuf_size":                      {"mysql.innodb.ibuf_size", GAUGE, "Total size of the insert buffer."},
	"Innodb_lock_structs":                   {"mysql.innodb.lock_structs", RATE, "Rate at which lock structures are being used or created."},
	"Innodb_locked_tables":                  {"mysql.innodb.locked_tables", GAUGE, "Number of tables currently locked by InnoDB."},
	"Innodb_locked_transactions":            {"mysql.innodb.locked_transactions", GAUGE, "Number of transactions that have acquired locks."},
	"Innodb_log_waits":                      {"mysql.innodb.log_waits", RATE, "Number of waits due to log buffer being too small."},
	"Innodb_log_write_requests":             {"mysql.innodb.log_write_requests", RATE, "Number of write requests made to the log."},
	"Innodb_log_writes":                     {"mysql.innodb.log_writes", RATE, "Rate of actual log writes."},
	"Innodb_lsn_current":                    {"mysql.innodb.lsn_current", RATE, "Current log sequence number."},
	"Innodb_lsn_flushed":                    {"mysql.innodb.lsn_flushed", RATE, "Log sequence number of the last flushed log."},
	"Innodb_lsn_last_checkpoint":            {"mysql.innodb.lsn_last_checkpoint", RATE, "Log sequence number of the last checkpoint."},
	"Innodb_mem_adaptive_hash":              {"mysql.innodb.mem_adaptive_hash", GAUGE, "Memory used by InnoDB for the adaptive hash index."},
	"Innodb_mem_additional_pool":            {"mysql.innodb.mem_additional_pool", GAUGE, "Memory allocated to InnoDB's additional pool."},
	"Innodb_mem_dictionary":                 {"mysql.innodb.mem_dictionary", GAUGE, "Memory used by InnoDB for dictionary information."},
	"Innodb_mem_file_system":                {"mysql.innodb.mem_file_system", GAUGE, "Memory used by InnoDB for file system data structures."},
	"Innodb_mem_lock_system":                {"mysql.innodb.mem_lock_system", GAUGE, "Memory used by InnoDB for lock system data structures."},
	"Innodb_mem_page_hash":                  {"mysql.innodb.mem_page_hash", GAUGE, "Memory used by InnoDB for page hash."},
	"Innodb_mem_recovery_system":            {"mysql.innodb.mem_recovery_system", GAUGE, "Memory used by InnoDB for transaction recovery."},
	"Innodb_mem_thread_hash":                {"mysql.innodb.mem_thread_hash", GAUGE, "Memory used by InnoDB for thread hash."},
	"Innodb_mem_total":                      {"mysql.innodb.mem_total", GAUGE, "Total memory allocated to InnoDB."},
	"Innodb_os_file_fsyncs":                 {"mysql.innodb.os_file_fsyncs", RATE, "Rate at which InnoDB performs fsync() operations on files."},
	"Innodb_os_file_reads":                  {"mysql.innodb.os_file_reads", RATE, "Rate at which files are read by InnoDB."},
	"Innodb_os_file_writes":                 {"mysql.innodb.os_file_writes", RATE, "Rate at which files are written by InnoDB."},
	"Innodb_os_log_pending_fsyncs":          {"mysql.innodb.os_log_pending_fsyncs", GAUGE, "Number of pending fsyncs for logs."},
	"Innodb_os_log_pending_writes":          {"mysql.innodb.os_log_pending_writes", GAUGE, "Number of pending log writes."},
	"Innodb_os_log_written":                 {"mysql.innodb.os_log_written", RATE, "Total bytes written to the log by InnoDB."},
	"Innodb_pages_created":                  {"mysql.innodb.pages_created", RATE, "Rate at which pages are created by InnoDB."},
	"Innodb_pages_read":                     {"mysql.innodb.pages_read", RATE, "Rate at which pages are read by InnoDB."},
	"Innodb_pages_written":                  {"mysql.innodb.pages_written", RATE, "Rate at which pages are written by InnoDB."},
	"Innodb_pending_aio_log_ios":            {"mysql.innodb.pending_aio_log_ios", GAUGE, "Number of pending asynchronous I/O operations on the log."},
	"Innodb_pending_aio_sync_ios":           {"mysql.innodb.pending_aio_sync_ios", GAUGE, "Number of pending asynchronous I/O operations that need synchronization."},
	"Innodb_pending_buffer_pool_flushes":    {"mysql.innodb.pending_buffer_pool_flushes", GAUGE, "Number of pending buffer pool flush operations."},
	"Innodb_pending_checkpoint_writes":      {"mysql.innodb.pending_checkpoint_writes", GAUGE, "Number of pending writes to establish a new checkpoint."},
	"Innodb_pending_ibuf_aio_reads":         {"mysql.innodb.pending_ibuf_aio_reads", GAUGE, "Number of pending insert buffer asynchronous I/O reads."},
	"Innodb_pending_log_flushes":            {"mysql.innodb.pending_log_flushes", GAUGE, "Number of pending flush operations for the log buffer."},
	"Innodb_pending_log_writes":             {"mysql.innodb.pending_log_writes", GAUGE, "Number of pending writes to the log file."},
	"Innodb_pending_normal_aio_reads":       {"mysql.innodb.pending_normal_aio_reads", GAUGE, "Number of pending normal asynchronous I/O read operations."},
	"Innodb_pending_normal_aio_writes":      {"mysql.innodb.pending_normal_aio_writes", GAUGE, "Number of pending normal asynchronous I/O write operations."},
	"Innodb_queries_inside":                 {"mysql.innodb.queries_inside", GAUGE, "Number of queries currently being processed inside InnoDB."},
	"Innodb_queries_queued":                 {"mysql.innodb.queries_queued", GAUGE, "Number of queries waiting to be processed by InnoDB."},
	"Innodb_read_views":                     {"mysql.innodb.read_views", GAUGE, "Number of 'read view' structures currently active; these are used to manage consistent read views."},
	"Innodb_rows_deleted":                   {"mysql.innodb.rows_deleted", RATE, "Rate at which rows are being deleted in InnoDB."},
	"Innodb_rows_inserted":                  {"mysql.innodb.rows_inserted", RATE, "Rate at which rows are being inserted in InnoDB."},
	"Innodb_rows_read":                      {"mysql.innodb.rows_read", RATE, "Rate at which rows are being read in InnoDB."},
	"Innodb_rows_updated":                   {"mysql.innodb.rows_updated", RATE, "Rate at which rows are being updated in InnoDB."},
	"Innodb_s_lock_os_waits":                {"mysql.innodb.s_lock_os_waits", RATE, "Rate at which OS waits for shared locks occur."},
	"Innodb_s_lock_spin_rounds":             {"mysql.innodb.s_lock_spin_rounds", RATE, "Rate at which spin rounds for shared locks occur."},
	"Innodb_s_lock_spin_waits":              {"mysql.innodb.s_lock_spin_waits", RATE, "Rate at which spin waits for shared locks occur."},
	"Innodb_semaphore_wait_time":            {"mysql.innodb.semaphore_wait_time", GAUGE, "Total wait time for semaphores."},
	"Innodb_semaphore_waits":                {"mysql.innodb.semaphore_waits", GAUGE, "Number of semaphore waits."},
	"Innodb_tables_in_use":                  {"mysql.innodb.tables_in_use", GAUGE, "Number of tables currently in use by InnoDB."},
	"Innodb_x_lock_os_waits":                {"mysql.innodb.x_lock_os_waits", RATE, "Rate at which OS waits for exclusive locks occur."},
	"Innodb_x_lock_spin_rounds":             {"mysql.innodb.x_lock_spin_rounds", RATE, "Rate at which spin rounds for exclusive locks occur."},
	"Innodb_x_lock_spin_waits":              {"mysql.innodb.x_lock_spin_waits", RATE, "Rate at which spin waits for exclusive locks occur."},
}

var AllMetricInfo MetricsInfoFromCSV = *NewMetricsInfo()
