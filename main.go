package main

import (
	"fmt"
	"innoParser/pkg/parser"
	"innoParser/pkg/sqlclient"
	"log"

	"github.com/k0kubun/pp"
)

func main() {
	client := sqlclient.NewMySQLClient()
	mockClient := sqlclient.NewMockMySQLClient("example_output_populated")

	_ = client
	innodbparser, err := parser.NewInnodbStatusParser(mockClient)
	if err != nil {
		log.Fatal("Cannot create a new parser")
	}

	innodbparser.SetInnodbStatus()

	metrics, errs := innodbparser.ParseStatus()

	// fmt.Println(metrics)
	pp.Print(metrics)
	pp.Print(errs)
	total_errs := 0
	for key, val := range errs {
		if errs[key][0] != nil {
			fmt.Println(val)
			total_errs += 1
		}
	}
	fmt.Println(total_errs)
}
