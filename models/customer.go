package models

// Customer represents a customer's data in Wodify
type Customer struct {
	// Customer's ID.
	CustomerID int64 `json:"id"`
	// Customer's name.
	Name string `json:"name"`
	// Indicates whether the customer is active.
	IsActive bool `json:"is_active"`
	// Customer's business type.
	BusinessType string `json:"business_type"`
	// Customer's public-facing name.
	PublicName string `json:"public_name"`
	// Customer's street address (line 1).
	StreetAddress1 string `json:"street_address_1"`
	// Customer's street address (line 2).
	StreetAddress2 string `json:"street_address_2"`
	// Customer's city.
	City string `json:"city"`
	// Customer's state.
	State string `json:"state"`
	// Customer's province, if applicable.
	Province string `json:"province"`
	// Customer's ZIP code.
	ZipCode string `json:"zip_code"`
	// Customer's country.
	Country string `json:"country"`
	// Customer's website URL.
	Website string `json:"website"`
	// Customer's phone number.
	PhoneNumber string `json:"phone_number"`
	// Customer's contact email address.
	ContactEmail string `json:"contact_email"`
	// Email address to CC on customer contact emails.
	ContactCCEmail string `json:"contact_cc_email"`
	// Customer's email address.
	Email string `json:"email"`
	// Customer's Wodify subdomain.
	WodifySubdomain string `json:"wodify_subdomain"`
	// Customer's preferred date format.
	DateFormat string `json:"date_format"`
	// Indicates whether the customer uses 24-hour time.
	Use24HourTime bool `json:"user_24_hour_time"`
	// Customer's custom dictionary terms.
	CustomDictionaryTerms CustomDictionaryTerms `json:"custom_dictionary_terms"`
}

// CustomDictionaryTerms describes the customer's custom dictionary term settings.
type CustomDictionaryTerms struct {
	// Custom term for "Workout".
	TermWorkout string `json:"term_workout"`
	// Custom term for "Administrative Fee".
	TermAdministrativeFee string `json:"term_administrative_fee"`
	// Custom term for "Client".
	TermClient string `json:"term_client"`
	// Custom term for "Component".
	TermComponent string `json:"term_component"`
	// Custom term for "Business".
	TermBusiness string `json:"term_business"`
	// Custom term for "Level".
	TermLevel string `json:"term_level"`
	// Custom term for "Progression".
	TermProgression string `json:"term_progression"`
	// Custom term for "Employee".
	TermEmployee string `json:"term_employee"`
	// Custom term for "Contract".
	TermContract string `json:"term_contract"`
	// Custom term for "Leaderboard".
	TermLeaderboard string `json:"term_leaderboard"`
	// Custom term for "Scaled".
	TermScaled string `json:"term_scaled"`
	// Custom term for "Rx".
	TermRx string `json:"term_rx"`
	// Custom term for "Rx+".
	TermRxPlus string `json:"term_rxplus"`
	// Custom term for "Class Pack".
	TermClassPack string `json:"term_class_pack"`
	// Custom term for "Class Plan".
	TermClassPlan string `json:"term_class_plan"`
	// Custom term for "Appointment Pack".
	TermAppointmentPack string `json:"term_appointment_pack"`
	// Custom term for "Appointment Plan".
	TermAppointmentPlan string `json:"term_appointment_plan"`
	// Custom term for "Free Trial".
	TermFreeTrial string `json:"term_free_trial"`
	// Custom term for "Free Intro".
	TermFreeIntro string `json:"term_free_intro"`
	// Custom term for "Drop In".
	TermDropIn string `json:"term_drop_in"`
	// Custom term for "Membership".
	TermMembership string `json:"term_membership"`
	// Custom term for "Media".
	TermMedia string `json:"term_media"`
}
