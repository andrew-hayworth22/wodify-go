package customers

import (
	"context"
	"net/http"

	"github.com/andrew-hayworth22/wodify-go/internal/request"
	"github.com/andrew-hayworth22/wodify-go/models"
)

///////////////////////////////////////////////////////////////////////
// Client methods
///////////////////////////////////////////////////////////////////////

// ListLocations fetches a list of the customer's locations.
func (c *Client) ListLocations(ctx context.Context, req LocationListRequest) (*LocationListResponse, error) {
	var out LocationListResponse
	err := c.hc.Do(ctx, http.MethodGet, "/customers/locations", req.ToQuery(), nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, err
}

///////////////////////////////////////////////////////////////////////
// Request Types
///////////////////////////////////////////////////////////////////////

// LocationListRequest represents a request to list the customer's locations.
type LocationListRequest = request.ListRequest[string]

// NewLocationListRequest creates a new LocationListRequest with the given pagination.
func NewLocationListRequest(pagination request.PaginationRequest) LocationListRequest {
	return LocationListRequest{
		Page: pagination,
	}
}

///////////////////////////////////////////////////////////////////////
// Response Types
///////////////////////////////////////////////////////////////////////

// LocationListResponse represents a response to a list locations request.
type LocationListResponse struct {
	Locations  []models.Location         `json:"locations"`
	Pagination models.PaginationResponse `json:"pagination"`
}
