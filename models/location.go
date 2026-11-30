package models

// Location represents a customer's business location in Wodify.
type Location struct {
	// ID of the location.
	ID int64 `json:"id"`
	// Name of the location.
	Name string `json:"name"`
	// Street address (line 1) of the location.
	StreetAddress1 string `json:"street_address_1"`
	// Street address (line 2) of the location.
	StreetAddress2 string `json:"street_address_2"`
	// City of the location.
	City string `json:"city"`
	// ID of the location's state.
	StateID int64 `json:"state_id"`
	// Name of the location's state.
	StateName string `json:"state"`
	// Zip code of the location.
	ZipCode string `json:"zip_code"`
	// ID of the location's country.
	CountryID int64 `json:"country_id"`
	// Name of the location's country.
	CountryName string `json:"country"`
	// Province of the location.
	Province string `json:"province"`
	// Website of the location.
	Website string `json:"website"`
	// Phone number of the location.
	PhoneNumber string `json:"phone_number"`
	// Email address of the location.
	Email string `json:"email"`
	// Whether the location is shown in WodiFind.
	ShowInWodifind bool `json:"show_in_wodifind"`
	// Name of the location in WodiFind.
	WodifindName string `json:"wodifind_name"`
	// Description of the location in WodiFind.
	WodifindDescription string `json:"wodifind_description"`
	// Email signature of the location.
	EmailSignature string `json:"email_signature"`
	// Whether the location's email signature is enabled.
	EnableEmailSignature bool `json:"enable_email_signature"`
	// Label used in the "from" field of emails sent by the location.
	EmailFromLabel string `json:"email_from_label"`
	// Staff signature of the location.
	StaffSignature string `json:"staff_signature"`
	// Australian business number used at the location (Australian locations only).
	ABNNumber string `json:"abn_number"`
	// GST number used at the location (New Zealand locations only).
	GSTNumber string `json:"gst_number"`
	// ID of the business type the location belongs to.
	BusinessTypeID int64 `json:"business_type_id"`
	// ID of the customer that owns the location.
	CustomerID int64 `json:"customer_id"`
	// Stripe Terminal location ID of the location.
	StripeTerminalLocationID string `json:"stripe_terminal_location_id"`
	// ID of the location's time zone.
	TimeZoneID int64 `json:"time_zone_id"`
	// Name of the location's time zone.
	TimeZoneName string `json:"time_zone"`
	// Time zone of the location in IANA format.
	TimeZoneIANA string `json:"time_zone_iana"`
	// Formatted address of the location.
	FormattedAddress string `json:"formatted_address"`
	// Latitude of the location.
	Latitude float64 `json:"location_latitude"`
	// Longitude of the location.
	Longitude float64 `json:"location_longitude"`
	// User ID of the employee assigned as lead owner.
	LeadOwnerID int64 `json:"lead_owner_id"`
	// Name of the employee assigned as lead owner.
	LeadOwnerName string `json:"lead_owner"`
	// User ID of the employee assigned as client owner.
	ClientOwnerID int64 `json:"client_owner_id"`
	// Name of the employee assigned as client owner.
	ClientOwnerName string `json:"client_owner"`
	// Information about the location's creation.
	Created Created `json:"created"`
	// Information about the location's last update.
	Updated Updated `json:"updated"`
}
