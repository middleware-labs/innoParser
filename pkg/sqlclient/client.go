package sqlclient

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/go-sql-driver/mysql"
)

type Client interface {
	Connect() error
	GetInnodbStatus() (string, error)
	getVersion() (string, error)
}

// TODO: Would this be a singleton? Refactor if YES
type MySQLClient struct {
	connStr                        string
	client                         *sql.DB
	statementEventsDigestTextLimit int
	statementEventsLimit           int
	statementEventsTimeLimit       time.Duration
}

var _ Client = (*MySQLClient)(nil)

// TODO: Have a config file to create this client
func NewMySQLClient() Client {
	driverConf := mysql.Config{
		User:                 "root",
		Passwd:               "root",
		Net:                  "tcp",
		Addr:                 "localhost:3306",
		DBName:               "mysqldb",
		AllowNativePasswords: true,
	}
	connStr := driverConf.FormatDSN()

	return &MySQLClient{
		connStr:                        connStr,
		statementEventsDigestTextLimit: 1024, // Example limit, adjust as needed
		statementEventsLimit:           100,  // Example limit, adjust as needed
		statementEventsTimeLimit:       60,   // Example limit, adjust in seconds as needed
	}
}

func Query(c MySQLClient, query string) (map[string]string, error) {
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

func (c *MySQLClient) Connect() error {
	clientDB, err := sql.Open("mysql", c.connStr)
	if err != nil {
		return fmt.Errorf("unable to connect to database: %w", err)
	}
	c.client = clientDB
	return nil
}

// getVersion queries the db for the version.
func (c *MySQLClient) getVersion() (string, error) {
	query := "SELECT VERSION();"
	var version string
	err := c.client.QueryRow(query).Scan(&version)
	if err != nil {
		return "", err
	}

	return version, nil
}

func (c *MySQLClient) GetInnodbStatus() (string, error) {
	var (
		typeVar string
		name    string
		status  string
	)
	query := "SHOW /*!50000 ENGINE*/ INNODB STATUS;"

	if err := c.Connect(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	fmt.Println("Connected to the database successfully")

	row := c.client.QueryRow(query)
	err := row.Scan(&typeVar, &name, &status)
	if err != nil {
		return "", err
	}
	return status, nil
}
