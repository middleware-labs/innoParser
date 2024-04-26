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
	// mockClient := sqlclient.NewMockMySQLClient("example_output_populated")

	_ = client
	innodbparser, err := parser.NewInnodbStatusParser(client)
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
	parsedMetricNames := make([]string, 0)
	for metricName, _ := range innodbparser.Recorder.Metrics {
		parsedMetricNames = append(parsedMetricNames, metricName)
	}

	pp.Println("Metrics parsed: ", parsedMetricNames)
	allMetricsNames := make([]string, 0)
	for metricName, _ := range exporter.INNODB_VARS {
		allMetricsNames = append(allMetricsNames, metricName)
	}

	pp.Println(allMetricsNames)
	pp.Println(total_errs)
	exporter := exporter.NewExporter(*innodbparser.Recorder)

	// exporter.Export(parsedMetricNames)
	exporter.Export(allMetricsNames)
	pp.Print(exporter.AllGaugeMetricInfo)
	pp.Print(exporter.AllRateMetricInfo)
	pp.Print(exporter.Errs)
}
