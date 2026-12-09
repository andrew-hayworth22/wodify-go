package customers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/andrew-hayworth22/wodify-go"
	"github.com/andrew-hayworth22/wodify-go/customers"
	"github.com/andrew-hayworth22/wodify-go/internal/testutil"
)

func TestClient(t *testing.T) {
	t.Parallel()

	pagination := wodify.NewPaginationRequest(1, 10)

	customerFixture := testutil.MustReadJSONFixture(t, "testdata/customer.json")
	locationListFixture := testutil.MustReadJSONFixture(t, "testdata/location_list.json")
	employeeFixture := testutil.MustReadJSONFixture(t, "testdata/employee.json")
	employeeListFixture := testutil.MustReadJSONFixture(t, "testdata/employee_list.json")
	employeeSort := wodify.SortDescending(customers.EmployeeFieldLastName)
	employeeQuery := customers.NewEmployeeQuery().Eq(customers.EmployeeFieldLocationID, 20)
	employeeErrorQuery := customers.NewEmployeeQuery().Eq(customers.EmployeeFieldLastName, "bad|value")

	testCases := []struct {
		name     string
		endpoint *testutil.Endpoint
		run      func(*testing.T, *customers.Client)
	}{
		{
			name: "get customer",
			endpoint: testutil.NewEndpoint(t, http.MethodGet, "/customers/4821", http.StatusOK,
				testutil.WithResponseBody(customerFixture),
			),
			run: func(t *testing.T, svc *customers.Client) {
				resp, err := svc.GetCustomer(context.Background(), 4821)
				if err != nil {
					t.Fatalf("getting customer: %v", err)
				}
				respJSON, _ := json.Marshal(resp)
				testutil.AssertJSONEqual(t, customerFixture, respJSON)
			},
		},
		{
			name:     "get customer - error",
			endpoint: testutil.NewEndpoint(t, http.MethodGet, "/customers/4821", http.StatusNotFound),
			run: func(t *testing.T, svc *customers.Client) {
				resp, err := svc.GetCustomer(context.Background(), 4821)
				if err == nil {
					t.Fatalf("getting customer: expected error")
				}
				if resp != nil {
					t.Fatalf("getting customer: expected nil response")
				}
			},
		},
		{
			name: "list locations",
			endpoint: testutil.NewEndpoint(t, http.MethodGet, "/customers/locations", http.StatusOK,
				testutil.WithResponseBody(locationListFixture),
				testutil.WithExpectedRequestPagination(pagination),
			),
			run: func(t *testing.T, svc *customers.Client) {
				resp, err := svc.ListLocations(context.Background(), customers.NewLocationListRequest(pagination))
				if err != nil {
					t.Fatalf("listing locations: %v", err)
				}
				respJSON, _ := json.Marshal(resp)
				testutil.AssertJSONEqual(t, locationListFixture, respJSON)
			},
		},
		{
			name:     "list locations - error",
			endpoint: testutil.NewEndpoint(t, http.MethodGet, "/customers/locations", http.StatusBadRequest),
			run: func(t *testing.T, svc *customers.Client) {
				resp, err := svc.ListLocations(context.Background(), customers.NewLocationListRequest(pagination))
				if err == nil {
					t.Fatalf("listing locations: expected error")
				}
				if resp != nil {
					t.Fatalf("listing locations: expected nil response")
				}
			},
		},
		{
			name: "get employee",
			endpoint: testutil.NewEndpoint(t, http.MethodGet, "/customers/employees/12345", http.StatusOK,
				testutil.WithResponseBody(employeeFixture),
			),
			run: func(t *testing.T, svc *customers.Client) {
				resp, err := svc.GetEmployee(context.Background(), 12345)
				if err != nil {
					t.Fatalf("getting employee: %v", err)
				}
				respJSON, _ := json.Marshal(resp)
				testutil.AssertJSONEqual(t, employeeFixture, respJSON)
			},
		},
		{
			name:     "get employee - error",
			endpoint: testutil.NewEndpoint(t, http.MethodGet, "/customers/employees/12345", http.StatusNotFound),
			run: func(t *testing.T, svc *customers.Client) {
				resp, err := svc.GetEmployee(context.Background(), 12345)
				if err == nil {
					t.Fatalf("getting employee: expected error")
				}
				if resp != nil {
					t.Fatalf("getting employee: expected nil response")
				}
			},
		},
		{
			name: "list employees",
			endpoint: testutil.NewEndpoint(t, http.MethodGet, "/customers/employees", http.StatusOK,
				testutil.WithResponseBody(employeeListFixture),
				testutil.WithExpectedRequestPagination(pagination),
				testutil.WithExpectedRequestSort(employeeSort),
			),
			run: func(t *testing.T, svc *customers.Client) {
				resp, err := svc.ListEmployees(context.Background(), customers.NewEmployeeListRequest(pagination, employeeSort))
				if err != nil {
					t.Fatalf("listing employees: %v", err)
				}
				respJSON, _ := json.Marshal(resp)
				testutil.AssertJSONEqual(t, employeeListFixture, respJSON)
			},
		},
		{
			name:     "list employees - error",
			endpoint: testutil.NewEndpoint(t, http.MethodGet, "/customers/employees", http.StatusBadRequest),
			run: func(t *testing.T, svc *customers.Client) {
				resp, err := svc.ListEmployees(context.Background(), customers.NewEmployeeListRequest(pagination, employeeSort))
				if err == nil {
					t.Fatalf("listing employees: expected error")
				}
				if resp != nil {
					t.Fatalf("listing employees: expected nil response")
				}
			},
		},
		{
			name: "search employees",
			endpoint: testutil.NewEndpoint(t, http.MethodGet, "/customers/employees/search", http.StatusOK,
				testutil.WithResponseBody(employeeListFixture),
				testutil.WithExpectedRequestPagination(pagination),
				testutil.WithExpectedRequestSort(employeeSort),
				testutil.WithExpectedRequestQuery(employeeQuery),
			),
			run: func(t *testing.T, svc *customers.Client) {
				resp, err := svc.SearchEmployees(context.Background(), customers.NewEmployeeSearchRequest(pagination, employeeSort, employeeQuery))
				if err != nil {
					t.Fatalf("searching employees: %v", err)
				}
				respJSON, _ := json.Marshal(resp)
				testutil.AssertJSONEqual(t, employeeListFixture, respJSON)
			},
		},
		{
			name:     "search employees - error",
			endpoint: testutil.NewEndpoint(t, http.MethodGet, "/customers/employees/search", http.StatusBadRequest),
			run: func(t *testing.T, svc *customers.Client) {
				resp, err := svc.SearchEmployees(context.Background(), customers.NewEmployeeSearchRequest(pagination, employeeSort, employeeQuery))
				if err == nil {
					t.Fatalf("searching employees: expected error")
				}
				if resp != nil {
					t.Fatalf("searching employees: expected nil response")
				}
			},
		},
		{
			name:     "search employees - query error",
			endpoint: testutil.NewEndpoint(t, http.MethodGet, "/customers/employees/search", http.StatusBadRequest),
			run: func(t *testing.T, svc *customers.Client) {
				resp, err := svc.SearchEmployees(context.Background(), customers.NewEmployeeSearchRequest(pagination, employeeSort, employeeErrorQuery))
				if !errors.Is(err, wodify.ErrInvalidQuery) {
					t.Fatalf("expected error: %v; got: %v", wodify.ErrInvalidQuery, err)
				}
				if resp != nil {
					t.Fatalf("expected nil response")
				}
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if testCase.endpoint == nil {
				t.Fatal("no endpoint provided", testCase.name)
			}
			svr := testutil.NewWodifyClient(t, "test-key", 0, testCase.endpoint)
			svc := customers.New(svr)
			testCase.run(t, svc)
		})
	}
}
