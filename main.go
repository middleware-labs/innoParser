package main

import (
	"fmt"
	"innoParser/pkg/parser"
	"innoParser/pkg/sqlclient"
	"log"
)

func main() {
	status, err := sqlclient.GetInnodbStatus()
	if err != nil {
		log.Fatal("Failed to get the status")
	}
	innodbparser, err := parser.NewInnodbStatusParser(status)
	if err != nil {
		log.Fatal("Cannot create a new parser")
	}

	metrics, err := innodbparser.ParseStatus()
	if err != nil {
		log.Fatal("Failed to parser the status")
	}
	// fmt.Println(status)
	fmt.Println(metrics)

}
