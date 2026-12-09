// Package customers provides access to the Wodify Customers API, including
// listing a customer's locations.
package customers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/andrew-hayworth22/wodify-go/models"
)

// /////////////////////////////////////////////////////////////////////
// Client methods
// /////////////////////////////////////////////////////////////////////

// GetCustomer fetches a customer's information by their ID.
func (c *Client) GetCustomer(ctx context.Context, id int64) (*models.Customer, error) {
	var out models.Customer
	err := c.hc.Do(ctx, http.MethodGet, fmt.Sprintf("/customers/%d", id), nil, nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
