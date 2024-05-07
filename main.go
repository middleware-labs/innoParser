package main

import (
	"innoParser/pkg/mockapp"
	"innoParser/pkg/queryperf"

	_ "github.com/go-sql-driver/mysql"
	"github.com/k0kubun/pp"
)

func main() {
	qp := queryperf.QueryPerfInfo{}
	for {
		mockapp.Run()
		qp.Update()
		// qp.GetInfo()
		pp.Println(qp.GetInfoQuery("fa8afb322cc9d36d6161af8c44c3fa4c6fe7638ccdfe2872dab003d324e3bf01")/1000000, "microseconds")
	}
}

/*
"SELECT COUNT ( * ) FROM `employees` WHERE `salary` > ( SELECT AVG ( `salary` ) FROM `employees` )" :
%!d(string=293065763000)
"fa8afb322cc9d36d6161af8c44c3fa4c6fe7638ccdfe2872dab003d324e3bf01"
*/
