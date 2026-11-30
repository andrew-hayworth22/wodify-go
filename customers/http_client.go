package customers

import (
	"github.com/andrew-hayworth22/wodify-go/internal/httpclient"
)

// Client provides access to the Wodify Customers API.
type Client struct {
	hc *httpclient.Client
}

// New returns a new Customers client.
func New(hc *httpclient.Client) *Client {
	return &Client{hc: hc}
}
