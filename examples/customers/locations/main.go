// Command customers/locations demonstrates listing
// the customer's locations using the Wodify Go SDK.
//
// Usage:
//
//	cp .env.example .env  # then set WODIFY_API_KEY
//	make customers-locations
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

	locations, err := wc.Customers.ListLocations(ctx, customers.NewLocationListRequest(
		wodify.NewPaginationRequest(1, 10),
	))
	if err != nil {
		log.Fatalf("failed to fetch locations: %v", err)
	}

	for _, location := range locations.Locations {
		fmt.Printf("location: %+v\n", location)
	}
}
