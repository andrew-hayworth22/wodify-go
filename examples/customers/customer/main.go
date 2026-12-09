// Command customers/customer demonstrates fetching the customer's
// business information using the Wodify Go SDK.
//
// Usage:
//
//	cp .env.example .env  # then set WODIFY_API_KEY
//	make customers-customer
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

	// Find the customer ID from one of the customer's locations
	locations, err := wc.Customers.ListLocations(ctx, customers.NewLocationListRequest(
		wodify.NewPaginationRequest(1, 1),
	))
	if err != nil {
		log.Fatalf("failed to fetch locations: %v", err)
	}

	if len(locations.Locations) == 0 {
		fmt.Println("no locations found")
		return
	}

	customer, err := wc.Customers.GetCustomer(ctx, locations.Locations[0].CustomerID)
	if err != nil {
		log.Fatalf("failed to fetch customer: %v", err)
	}

	fmt.Printf("customer: %d %s (%s)\n", customer.CustomerID, customer.Name, customer.WodifySubdomain)
	fmt.Printf("custom dictionary terms: %+v\n", customer.CustomDictionaryTerms)
}
