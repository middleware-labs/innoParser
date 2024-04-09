package sqlclient

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/go-sql-driver/mysql"
)

type client interface {
	Connect() error
	getVersion() (string, error)
}

// TODO: Would this be a singleton? Refactor if YES
type mySQLClient struct {
	connStr                        string
	client                         *sql.DB
	statementEventsDigestTextLimit int
	statementEventsLimit           int
	statementEventsTimeLimit       time.Duration
}

var _ client = (*mySQLClient)(nil)

// TODO: Have a config file to create this client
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

// func ExtractInnodbTotalLargeMemoryAllocated(statusText string) (int64, error) {
// 	// fmt.Println(statusText)
// 	re := regexp.MustCompile(`Total large memory allocated (-?\d+)`)
// 	matches := re.FindStringSubmatch(statusText)
// 	fmt.Println("matches: ", matches)
// 	if len(matches) < 2 {
// 		return -1, fmt.Errorf("could not find 'Total large memory allocated' in the status output")
// 	}
// 	totalLargeMemoryAllocated, err := strconv.Atoi(matches[1])
// 	if err != nil {
// 		return -1, fmt.Errorf("failed to convert 'Total large memory allocated' value to int: %v", err)
// 	}
// 	const systemTotalMemory int64 = 1 << 40 // 1 TB of memory.

// 	if int64(totalLargeMemoryAllocated) < 0 {
// 		return -1, errors.New("invalid memory allocation: 'Total Large Memory Allocated' value is negative, which is not possible")
// 	} else if int64(totalLargeMemoryAllocated) > systemTotalMemory {
// 		return -1, fmt.Errorf("invalid memory allocation: 'Total Large Memory Allocated' value exceeds the system's total memory capacity of %d bytes", systemTotalMemory)
// 	}

// 	return int64(totalLargeMemoryAllocated), nil
// }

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
	query := "SHOW /*!50000 ENGINE*/ INNODB STATUS;"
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
