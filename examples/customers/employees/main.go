// Command customers/employees demonstrates listing and searching the
// customer's employees and fetching one by ID using the Wodify Go SDK.
//
// Usage:
//
//	cp .env.example .env  # then set WODIFY_API_KEY
//	make customers-employees
package main

import (
	"context"
	"fmt"
	"log"

	wodify "github.com/andrew-hayworth22/wodify-go"
	"github.com/andrew-hayworth22/wodify-go/customers"
)

func main() {
	ctx := context.Background()

	wc, err := wodify.New()
	if err != nil {
		log.Fatalf("failed to create wodify client: %v", err)
	}

	employees, err := wc.Customers.ListEmployees(ctx, customers.NewEmployeeListRequest(
		wodify.NewPaginationRequest(1, 10),
		wodify.SortAscending(customers.EmployeeFieldLastName),
	))
	if err != nil {
		log.Fatalf("failed to fetch employees: %v", err)
	}

	fmt.Println("employee list:")
	for _, employee := range employees.Employees {
		fmt.Printf("employee: %d %s %s (%s)\n", employee.ID, employee.FirstName, employee.LastName, employee.Email)
	}

	if len(employees.Employees) == 0 {
		fmt.Println("no employees found")
		return
	}

	// Get the first employee by ID
	employee, err := wc.Customers.GetEmployee(ctx, employees.Employees[0].ID)
	if err != nil {
		log.Fatalf("failed to fetch employee: %v", err)
	}

	fmt.Printf("employee %d roles: %+v\n", employee.ID, employee.Roles)

	// Search employees whose last name starts with 'S'
	employees, err = wc.Customers.SearchEmployees(ctx, customers.NewEmployeeSearchRequest(
		wodify.NewPaginationRequest(1, 10),
		wodify.SortAscending(customers.EmployeeFieldLastName),
		customers.NewEmployeeQuery().StartsWith(customers.EmployeeFieldLastName, "S"),
	))
	if err != nil {
		log.Fatalf("failed to search employees: %v", err)
	}

	fmt.Println("employees whose last name starts with 'S':")
	for _, employee := range employees.Employees {
		fmt.Printf("employee: %d %s %s (%s)\n", employee.ID, employee.FirstName, employee.LastName, employee.Email)
	}
}
