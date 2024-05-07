package queryperf

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/k0kubun/pp"
)

type QueryInfo struct {
	queryDigestText      string
	cummulativeTimerWait int64
}

type QueryPerfInfo struct {
	prevQueries map[string]QueryInfo
	queries     map[string]QueryInfo
	delta       map[string]int64
}

func (qp *QueryPerfInfo) Update() error {
	if qp.queries == nil {
		qp.queries = make(map[string]QueryInfo)
	}
	if qp.delta == nil {
		qp.delta = make(map[string]int64)
	}

	qp.prevQueries = qp.queries
	qp.queries = make(map[string]QueryInfo)
	qp.delta = make(map[string]int64)

	s := "SELECT digest, digest_text, sum_timer_wait FROM performance_schema.events_statements_summary_by_digest WHERE digest_text NOT LIKE 'EXPLAIN %' OR digest_text IS NULL ORDER BY count_star DESC LIMIT 10000"
	db, err := sql.Open("mysql", "root:root@tcp(localhost:3306)/mysqldb")
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}
	defer db.Close()

	result, err := db.Query(s)
	if err != nil {
		return fmt.Errorf("could not run the query: %s, error: %v", s, err)
	}
	defer result.Close()
	for result.Next() {
		var (
			digest       string
			sumTimerWait int64
			digestText   sql.NullString
		)

		if err := result.Scan(&digest, &digestText, &sumTimerWait); err != nil {
			return fmt.Errorf("error in reading row: %v", err)
		}

		qp.queries[digest] = QueryInfo{
			queryDigestText:      digestText.String,
			cummulativeTimerWait: sumTimerWait,
		}
	}

	// pp.Println(qp)
	// pp.Println(len(qp.queries))
	for k, _ := range qp.queries {
		// pp.Printf("\nCurrent Query: %s, ", qp.queries[k].queryDigestText)
		// pp.Printf("\nCurrent time: %d", qp.queries[k].cummulativeTimerWait)

		qp.delta[k] = qp.queries[k].cummulativeTimerWait - qp.prevQueries[k].cummulativeTimerWait

		// pp.Printf("\nPrevious Query: %s, ", qp.queries[k].queryDigestText)
		// pp.Printf("\nPrevios time: %d", qp.queries[k].cummulativeTimerWait)
	}
	return nil
}

func (qp QueryPerfInfo) GetInfo() {
	for k, v := range qp.delta {
		pp.Printf("\n\n%s :\n%d\n%s", qp.queries[k].queryDigestText, v, k)
	}
}

func (qp QueryPerfInfo) GetInfoQuery(digest string) int64 {
	pp.Printf("\nCurrent Query: %s, ", qp.queries[digest].queryDigestText)
	pp.Printf("\nCurrent time: %d", qp.queries[digest].cummulativeTimerWait)

	pp.Printf("\nPrevious Query: %s, ", qp.prevQueries[digest].queryDigestText)
	pp.Printf("\nPrevios time: %d", qp.prevQueries[digest].cummulativeTimerWait)

	return qp.delta[digest]
}
