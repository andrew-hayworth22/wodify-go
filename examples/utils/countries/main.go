// Command utils/countries demonstrates listing and searching for countries
// using the Wodify Go SDK.
//
// Usage:
//
//	cp .env.example .env  # then set WODIFY_API_KEY
//	make utils-countries
package main

import (
	"context"
	"fmt"
	"log"

	wodify "github.com/andrew-hayworth22/wodify-go"
	"github.com/andrew-hayworth22/wodify-go/utils"
)

func main() {
	ctx := context.Background()

	// Instantiate the Wodify client.
	wc, err := wodify.New()
	if err != nil {
		log.Fatalf("creating wodify client: %v\n", err)
	}

	// Fetch a list of countries.
	countries, err := wc.Utils.ListCountries(ctx, utils.NewCountryListRequest(
		wodify.NewPaginationRequest(1, 10),
		wodify.SortAscending(utils.CountryFieldName),
	))
	if err != nil {
		log.Fatalf("listing countries: %v\n", err)
	}

	// Print countries.
	fmt.Println("top 10 countries:")
	for _, country := range countries.Countries {
		fmt.Printf("%+v\n", country)
	}

	// Search for countries containing "America" in the name.
	countries, err = wc.Utils.SearchCountries(ctx, utils.NewCountrySearchRequest(
		wodify.NewPaginationRequest(1, 10),
		wodify.SortAscending(utils.CountryFieldName),
		utils.NewCountryQuery().Contains(utils.CountryFieldName, "America"),
	))
	if err != nil {
		log.Fatalf("searching countries: %v\n", err)
	}

	// Print countries.
	fmt.Println("countries containing 'America':")
	for _, country := range countries.Countries {
		fmt.Printf("%+v\n", country)
	}
}
