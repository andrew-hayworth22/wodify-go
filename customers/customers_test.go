package customers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/andrew-hayworth22/wodify-go"
	"github.com/andrew-hayworth22/wodify-go/customers"
	"github.com/andrew-hayworth22/wodify-go/internal/testutil"
)

func TestClient(t *testing.T) {
	t.Parallel()

	pagination := wodify.NewPaginationRequest(1, 10)

	locationListFixture := testutil.MustReadJSONFixture(t, "testdata/location_list.json")

	testCases := []struct {
		name     string
		endpoint *testutil.Endpoint
		run      func(*testing.T, *customers.Client)
	}{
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
