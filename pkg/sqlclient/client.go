package sqlclient

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/k0kubun/pp"
)

type client interface {
	Connect() error
	getVersion() (string, error)
}

type mySQLClient struct {
	connStr                        string
	client                         *sql.DB
	statementEventsDigestTextLimit int
	statementEventsLimit           int
	statementEventsTimeLimit       time.Duration
}

var _ client = (*mySQLClient)(nil)

func newMySQLClient() client {
	driverConf := mysql.Config{
		User:                 "root",
		Passwd:               "root",
		Net:                  "tcp",
		Addr:                 "localhost:3306",
		DBName:               "mysqldb",
		AllowNativePasswords: true,
	}
	connStr := driverConf.FormatDSN()

	return &mySQLClient{
		connStr:                        connStr,
		statementEventsDigestTextLimit: 1024, // Example limit, adjust as needed
		statementEventsLimit:           100,  // Example limit, adjust as needed
		statementEventsTimeLimit:       60,   // Example limit, adjust in seconds as needed
	}
}

func Query(c mySQLClient, query string) (map[string]string, error) {
	rows, err := c.client.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stats := map[string]string{}
	for rows.Next() {
		var key, val string
		if err := rows.Scan(&key, &val); err != nil {
			return nil, err
		}
		stats[key] = val
	}

	return stats, nil
}

func (c *mySQLClient) Connect() error {
	clientDB, err := sql.Open("mysql", c.connStr)
	if err != nil {
		return fmt.Errorf("unable to connect to database: %w", err)
	}
	c.client = clientDB
	return nil
}

// getVersion queries the db for the version.
func (c *mySQLClient) getVersion() (string, error) {
	query := "SELECT VERSION();"
	var version string
	err := c.client.QueryRow(query).Scan(&version)
	if err != nil {
		return "", err
	}

	return version, nil
}

func GetInnodbStatus() (string, error) {
	/*
		TODO: The query SHOW ENGINE INNODB STATS returns a huge block of text, eventually create a struct
		like InnodbStatus for this and have some ways to parse this
	*/
	var (
		typeVar string
		name    string
		status  string
	)
	query := "SHOW ENGINE INNODB STATUS;"
	client := newMySQLClient()

	mysqlClient, ok := client.(*mySQLClient)
	if !ok {
		log.Fatalf("Failed to assert the type of the client to *mySQLClient")
	}
	if err := mysqlClient.Connect(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	fmt.Println("Connected to database successfully")

	row := mysqlClient.client.QueryRow(query)
	err := row.Scan(&typeVar, &name, &status)
	// TODO: Suggest better value if there's an error for the metric.
	if err != nil {
		return "", err
	}

	return status, nil
}

func GetPerfSchemas() {
	queryStr := "SELECT schema_name, digest, digest_text, count_star, sum_timer_wait, sum_lock_time, sum_errors, sum_rows_affected, sum_rows_sent, sum_rows_examined, sum_select_scan, sum_select_full_join, sum_no_index_used, sum_no_good_index_used FROM performance_schema.events_statements_summary_by_digest WHERE digest_text NOT LIKE 'EXPLAIN %' OR digest_text IS NULL ORDER BY count_star DESC LIMIT 10000"

	client := newMySQLClient()

	// receiver := make([]*string, 14)

	mysqlClient, ok := client.(*mySQLClient)
	if !ok {
		log.Fatalf("Failed to assert the type of the client to *mySQLClient")
	}
	if err := mysqlClient.Connect(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	fmt.Println("Connected to database successfully")

	result, err := mysqlClient.client.Query(queryStr)
	if err != nil {
		pp.Println(err.Error())
		return
	}
	var rows []string
	for result.Next() {
		var (
			schemaName         sql.NullString
			digest             string
			digestText         sql.NullString // Handle NULL values
			countStar          int
			sumTimerWait       int64
			sumLockTime        int64
			sumErrors          int
			sumRowsAffected    int64
			sumRowsSent        int64
			sumRowsExamined    int64
			sumSelectScan      int
			sumSelectFullJoin  int
			sumNoIndexUsed     int
			sumNoGoodIndexUsed int
		)
		err := result.Scan(&schemaName, &digest, &digestText, &countStar, &sumTimerWait, &sumLockTime, &sumErrors, &sumRowsAffected, &sumRowsSent, &sumRowsExamined, &sumSelectScan, &sumSelectFullJoin, &sumNoIndexUsed, &sumNoGoodIndexUsed)
		if err != nil {
			log.Fatalf("Failed to read row: %v", err)
		}

		// pp.Printf("\n\n\nDigest Test: %s", digestText)
		// pp.Printf("\nTimer %d", sumTimerWait)

		row := fmt.Sprintf("Schema: %s, Digest: %s, Digest Text: %s, Count Star: %d, Timer Wait: %d, Lock Time: %d, Errors: %d, Rows Affected: %d, Rows Sent: %d, Rows Examined: %d, Select Scan: %d, Full Join: %d, No Index Used: %d, No Good Index Used: %d",
			schemaName, digest, digestText.String, countStar, sumTimerWait, sumLockTime, sumErrors, sumRowsAffected, sumRowsSent, sumRowsExamined, sumSelectScan, sumSelectFullJoin, sumNoIndexUsed, sumNoGoodIndexUsed)
		rows = append(rows, row)
	}
	// pp.Println(len(rows))
}
