package mockapp

import (
	"database/sql"
	"fmt"
	"log"
)

func Run() {
	// TODO: NO hard coded stuff here please
	db, err := sql.Open("mysql", "root:root@tcp(localhost:3306)/mysqldb")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	queries := []string{
		"SELECT department, MAX(salary) AS highest_salary FROM employees GROUP BY department",
		"SELECT department, AVG(salary) AS average_salary FROM employees GROUP BY department",
		"SELECT e.name, e.department, e.salary FROM employees e JOIN (SELECT department, AVG(salary) AS avg_salary FROM employees GROUP BY department) AS dept_avg ON e.department = dept_avg.department WHERE e.salary > dept_avg.avg_salary",
		"SELECT department, COUNT(*) AS num_employees FROM employees GROUP BY department",
		"SELECT name, department, salary FROM employees ORDER BY salary DESC",
		"SELECT e.name, e.department, e.salary FROM employees e WHERE (SELECT COUNT(*) FROM employees WHERE department = e.department AND salary > e.salary) < (SELECT COUNT(*) * 0.1 FROM employees WHERE department = e.department)",
		"SELECT MIN(salary) AS lowest_salary_in_highest_paying_dept FROM employees WHERE department = (SELECT department FROM employees GROUP BY department ORDER BY AVG(salary) DESC LIMIT 1)",
		"UPDATE employees SET department = 'Marketing' WHERE name = 'John Doe'",
		"UPDATE employees SET salary = salary * 1.10 WHERE department = 'IT'",
		"UPDATE employees SET name = CONCAT(name, '_updated') WHERE department = 'Legal'",
		"UPDATE employees SET access_count = access_count + 1 WHERE id = 5",

		"DELETE FROM employees WHERE department = 'ObsoleteDept' AND salary < 50000",
		"INSERT INTO employees (name, department, salary) VALUES ('New Employee', 'Development', 65000)",
		"SELECT MAX(salary), MIN(salary), AVG(salary) FROM employees WHERE department = 'Sales'",
		"UPDATE employees SET salary = salary * 1.15 WHERE department IN ('Sales', 'Marketing')",
		"SELECT e.name, e.salary FROM employees e ORDER BY e.salary DESC LIMIT 5",
		"SELECT department, SUM(salary) AS total_salaries FROM employees GROUP BY department",
		"UPDATE employees SET salary = salary + 5000 WHERE name LIKE '%Smith%'",
		"SELECT COUNT(*) FROM employees WHERE salary > (SELECT AVG(salary) FROM employees)",
		"UPDATE employees SET department = 'Operations' WHERE department = 'Admin' AND salary > 70000",
		"SELECT e.name, e.department, AVG(e.salary) OVER (PARTITION BY e.department) as avg_dept_salary FROM employees e",
		"INSERT INTO employees (name, department, salary) SELECT CONCAT('Clone of ', name), department, salary FROM employees WHERE department = 'R&D'",
		"DELETE FROM employees WHERE id NOT IN (SELECT id FROM employees ORDER BY salary DESC LIMIT 100)",

		"SELECT department, MAX(salary) AS highest_salary FROM employees GROUP BY department",
		"SELECT department, AVG(salary) AS average_salary FROM employees GROUP BY department",
		"SELECT e.name, e.department, e.salary FROM employees e JOIN (SELECT department, AVG(salary) AS avg_salary FROM employees GROUP BY department) AS dept_avg ON e.department = dept_avg.department WHERE e.salary > dept_avg.avg_salary",
		"SELECT department, COUNT(*) AS num_employees FROM employees GROUP BY department",
		"SELECT name, department, salary FROM employees ORDER BY salary DESC",
		"SELECT e.name, e.department, e.salary FROM employees e WHERE (SELECT COUNT(*) FROM employees WHERE department = e.department AND salary > e.salary) < (SELECT COUNT(*) * 0.1 FROM employees WHERE department = e.department)",
		"SELECT MIN(salary) AS lowest_salary_in_highest_paying_dept FROM employees WHERE department = (SELECT department FROM employees GROUP BY department ORDER BY AVG(salary) DESC LIMIT 1)",
		"UPDATE employees SET department = 'Marketing' WHERE name = 'John Doe'",
		"UPDATE employees SET salary = salary * 1.10 WHERE department = 'IT'",
		"UPDATE employees SET name = CONCAT(name, '_updated') WHERE department = 'Legal'",
		"UPDATE employees SET access_count = access_count + 1 WHERE id = 5",

		"DELETE FROM employees WHERE department = 'ObsoleteDept' AND salary < 50000",
		"INSERT INTO employees (name, department, salary) VALUES ('New Employee', 'Development', 65000)",
		"SELECT MAX(salary), MIN(salary), AVG(salary) FROM employees WHERE department = 'Sales'",
		"UPDATE employees SET salary = salary * 1.15 WHERE department IN ('Sales', 'Marketing')",
		"SELECT e.name, e.salary FROM employees e ORDER BY e.salary DESC LIMIT 5",
		"SELECT department, SUM(salary) AS total_salaries FROM employees GROUP BY department",
		"UPDATE employees SET salary = salary + 5000 WHERE name LIKE '%Smith%'",
		"SELECT COUNT(*) FROM employees WHERE salary > (SELECT AVG(salary) FROM employees)",
		"UPDATE employees SET department = 'Operations' WHERE department = 'Admin' AND salary > 70000",
		"SELECT e.name, e.department, AVG(e.salary) OVER (PARTITION BY e.department) as avg_dept_salary FROM employees e",
		"INSERT INTO employees (name, department, salary) SELECT CONCAT('Clone of ', name), department, salary FROM employees WHERE department = 'R&D'",
		"DELETE FROM employees WHERE id NOT IN (SELECT id FROM employees ORDER BY salary DESC LIMIT 100)",
	}

	for i := 0; i < len(queries); i++ {
		query := queries[i]
		fmt.Println("Executing query:", query)

		// Using db.Query just to execute and check output, normally you'd use db.Exec for non-SELECTs
		rows, err := db.Query(query)
		if err != nil {
			log.Printf("Failed to execute query: %v", err)
			continue
		}

		fmt.Println("Query executed successfully")
		rows.Close() // Close the rows if they were opened

	}
}
