package main

import (
	"fmt"
	"innoParser/pkg/sqlclient"
	"log"
)

func main() {
	status, err := sqlclient.GetInnodbStatus()
	if err != nil {
		log.Fatal("Failed to get the status")
	}

	fmt.Println(status)
}
