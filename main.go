package main

import (
	"fmt"
	"log"

	"github.com/middleware-labs/innoParser/pkg/exporter"
	"github.com/middleware-labs/innoParser/pkg/sqlclient"

	"github.com/middleware-labs/innoParser/pkg/parser"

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
	pp.Print(innodbparser.InnodbStatus)
	metrics, errs := innodbparser.ParseStatus()
	_ = metrics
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

	exporter := exporter.NewExporter(*innodbparser.Recorder)
	exporter.Export()
	pp.Print(exporter.AllGaugeMetricInfo)
	pp.Print(exporter.AllRateMetricInfo)
	pp.Print(exporter.Errs)
}
