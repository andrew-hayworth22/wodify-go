package customers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/andrew-hayworth22/wodify-go/internal/query"
	"github.com/andrew-hayworth22/wodify-go/internal/request"
	"github.com/andrew-hayworth22/wodify-go/internal/sort"
	"github.com/andrew-hayworth22/wodify-go/models"
)

///////////////////////////////////////////////////////////////////////
// Client methods
///////////////////////////////////////////////////////////////////////

// GetEmployee fetches an employee by ID.
func (c *Client) GetEmployee(ctx context.Context, id int64) (*Employee, error) {
	var out Employee
	err := c.hc.Do(ctx, http.MethodGet, fmt.Sprintf("/customers/employees/%d", id), nil, nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, err
}

// ListEmployees fetches a list of the customer's employees.
func (c *Client) ListEmployees(ctx context.Context, req EmployeeListRequest) (*EmployeeListResponse, error) {
	var out EmployeeListResponse
	err := c.hc.Do(ctx, http.MethodGet, "/customers/employees", req.ToQuery(), nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, err
}

// SearchEmployees fetches a list of the customer's employees matching the query criteria.
func (c *Client) SearchEmployees(ctx context.Context, req EmployeeSearchRequest) (*EmployeeListResponse, error) {
	if req.Query != nil {
		if err := req.Query.Err(); err != nil {
			return nil, err
		}
	}
	var out EmployeeListResponse
	err := c.hc.Do(ctx, http.MethodGet, "/customers/employees/search", req.ToQuery(), nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, err
}

///////////////////////////////////////////////////////////////////////
// Request Types
///////////////////////////////////////////////////////////////////////

// EmployeeField represents a field that employee lists can be sorted/filtered by.
type EmployeeField string

const (
	EmployeeFieldID                           EmployeeField = "id"
	EmployeeFieldFirstName                    EmployeeField = "first_name"
	EmployeeFieldLastName                     EmployeeField = "last_name"
	EmployeeFieldEmail                        EmployeeField = "email"
	EmployeeFieldPhoneNumber                  EmployeeField = "phone_number"
	EmployeeFieldStatusID                     EmployeeField = "client_status_id"
	EmployeeFieldStatusName                   EmployeeField = "client_status"
	EmployeeFieldLocationID                   EmployeeField = "location_id"
	EmployeeFieldLocationName                 EmployeeField = "location"
	EmployeeFieldDefaultProgramID             EmployeeField = "default_program_id"
	EmployeeFieldDefaultProgramName           EmployeeField = "default_program"
	EmployeeFieldDateOfBirth                  EmployeeField = "date_of_birth"
	EmployeeFieldGenderID                     EmployeeField = "gender_id"
	EmployeeFieldGenderName                   EmployeeField = "gender"
	EmployeeFieldStreetAddress1               EmployeeField = "street_address_1"
	EmployeeFieldStreetAddress2               EmployeeField = "street_address_2"
	EmployeeFieldCity                         EmployeeField = "city"
	EmployeeFieldStateID                      EmployeeField = "state_id"
	EmployeeFieldStateName                    EmployeeField = "state"
	EmployeeFieldProvince                     EmployeeField = "province"
	EmployeeFieldZipCode                      EmployeeField = "zipcode"
	EmployeeFieldCountryID                    EmployeeField = "country_id"
	EmployeeFieldCountryName                  EmployeeField = "country"
	EmployeeFieldTimezoneID                   EmployeeField = "timezone_id"
	EmployeeFieldTimezoneName                 EmployeeField = "timezone"
	EmployeeFieldHeight1Measurement           EmployeeField = "height_measurement_1"
	EmployeeFieldHeight1SystemOfMeasure       EmployeeField = "height1_system_of_measure"
	EmployeeFieldHeight2Measurement           EmployeeField = "height_measurement_2"
	EmployeeFieldHeight2SystemOfMeasure       EmployeeField = "height2_system_of_measure"
	EmployeeFieldWeight                       EmployeeField = "weight"
	EmployeeFieldWeightSystemOfMeasure        EmployeeField = "weight_system_of_measure"
	EmployeeFieldIsEmailSubscribed            EmployeeField = "is_email_subscribed"
	EmployeeFieldIsSMSSubscribed              EmployeeField = "is_sms_subscribed"
	EmployeeFieldIsSMSMarketingSubscribed     EmployeeField = "is_sms_marketing_subscribed"
	EmployeeFieldIsSMSTransactionalSubscribed EmployeeField = "is_sms_transactional_subscribed"
	EmployeeFieldEmergencyContactName         EmployeeField = "emergency_contact_name"
	EmployeeFieldEmergencyContactPhone        EmployeeField = "emergency_contact_phone"
	EmployeeFieldLastAttendance               EmployeeField = "last_attendance"
	EmployeeFieldDaysSinceLastAttendance      EmployeeField = "days_since_last_attendance"
	EmployeeFieldMemberSince                  EmployeeField = "member_since"
	EmployeeFieldLastContacted                EmployeeField = "last_contacted"
	EmployeeFieldIsAtRisk                     EmployeeField = "is_at_risk"
	EmployeeFieldRetainSnoozeUntilDate        EmployeeField = "retain_snooze_until_date"
	EmployeeFieldLeadSourceID                 EmployeeField = "lead_source_id"
	EmployeeFieldLeadSourceName               EmployeeField = "lead_source"
	EmployeeFieldReferringUserID              EmployeeField = "referring_user_id"
	EmployeeFieldReferringUserName            EmployeeField = "referring_user"
	EmployeeFieldIsConvertedFromLead          EmployeeField = "is_converted_from_lead"
	EmployeeFieldOwnerID                      EmployeeField = "client_owner_id"
	EmployeeFieldOwnerName                    EmployeeField = "client_owner"
	EmployeeFieldTotalClassSignIns            EmployeeField = "total_class_sign_ins"
	EmployeeFieldTotalBookingSignIns          EmployeeField = "total_booking_sign_ins"
	EmployeeFieldLastClassSignIn              EmployeeField = "last_class_sign_in"
	EmployeeFieldLastBookingSignIn            EmployeeField = "last_booking_sign_in"
	EmployeeFieldCurrentWeekstreak            EmployeeField = "current_weekstreak"
	EmployeeFieldHighestWeekstreak            EmployeeField = "highest_weekstreak"
	EmployeeFieldCurrentWeekstreakUpdatedOn   EmployeeField = "current_weekstreak_updatedon"
	EmployeeFieldCoachTitle                   EmployeeField = "coach_title"
	EmployeeFieldCoachBio                     EmployeeField = "coach_bio"
	EmployeeFieldIsDisplayCoachOnMobileApp    EmployeeField = "is_display_coach_on_mobile_app"
	EmployeeFieldNextClassReservation         EmployeeField = "next_class_reservation"
	EmployeeFieldNextAppointmentBooking       EmployeeField = "next_appointment_booking"
)

// EmployeeListRequest represents a request to list the customer's employees.
type EmployeeListRequest = request.ListRequest[EmployeeField]

// NewEmployeeListRequest creates a new EmployeeListRequest with the given pagination and sort.
func NewEmployeeListRequest(pagination request.PaginationRequest, sort sort.Sort[EmployeeField]) EmployeeListRequest {
	return EmployeeListRequest{
		Page: pagination,
		Sort: sort,
	}
}

// EmployeeSearchRequest represents a request to search the customer's employees.
type EmployeeSearchRequest = request.SearchRequest[EmployeeField]

// NewEmployeeSearchRequest creates a new EmployeeSearchRequest with the given pagination, sort, and query.
func NewEmployeeSearchRequest(pagination request.PaginationRequest, sort sort.Sort[EmployeeField], query *query.Builder[EmployeeField]) EmployeeSearchRequest {
	return EmployeeSearchRequest{
		Page:  pagination,
		Sort:  sort,
		Query: query,
	}
}

// NewEmployeeQuery creates a new employee query builder.
func NewEmployeeQuery() *query.Builder[EmployeeField] {
	return query.New[EmployeeField]()
}

///////////////////////////////////////////////////////////////////////
// Response Types
///////////////////////////////////////////////////////////////////////

// EmployeeListResponse represents a response to a list or search employees request.
//
// The spec capitalizes this endpoint's top-level keys ("Employees", "Pagination"),
// unlike other list endpoints. JSON decoding is case-insensitive, so either casing decodes.
type EmployeeListResponse struct {
	Employees  []EmployeeListItem        `json:"Employees"`
	Pagination models.PaginationResponse `json:"Pagination"`
}

// EmployeeListItem represents an employee in a list employees response. The API
// returns listed employees with the same schema as listed clients.
type EmployeeListItem struct {
	// Employee's ID.
	ID int64 `json:"id"`
	// Employee's first name.
	FirstName string `json:"first_name"`
	// Employee's last name.
	LastName string `json:"last_name"`
	// Employee's email address.
	Email string `json:"email"`
	// Employee's phone number.
	PhoneNumber string `json:"phone_number"`
	// Employee's client status identifier.
	ClientStatusID int64 `json:"client_status_id"`
	// Employee's client status label.
	ClientStatus string `json:"client_status"`
	// Employee's default location identifier.
	LocationID int64 `json:"location_id"`
	// Employee's default location name.
	Location string `json:"location"`
	// Employee's default program identifier.
	DefaultProgramID int64 `json:"default_program_id"`
	// Default program name.
	DefaultProgram string `json:"default_program"`
	// Employee's date of birth.
	DateOfBirth models.Date `json:"date_of_birth"`
	// Employee's gender ID.
	GenderID int64 `json:"gender_id"`
	// Employee's gender name.
	GenderName string `json:"gender"`
	// Employee's street address (line 1).
	StreetAddress1 string `json:"street_address_1"`
	// Employee's street address (line 2).
	StreetAddress2 string `json:"street_address_2"`
	// Employee's city.
	City string `json:"city"`
	// Employee's state ID.
	StateID int64 `json:"state_id"`
	// Employee's state name.
	StateName string `json:"state"`
	// Employee's province, if applicable.
	Province string `json:"province"`
	// Employee's ZIP code.
	ZipCode string `json:"zipcode"`
	// Employee's country ID.
	CountryID int64 `json:"country_id"`
	// Employee's country name.
	CountryName string `json:"country"`
	// Employee's timezone identifier.
	TimezoneID int64 `json:"timezone_id"`
	// Employee's timezone name.
	TimezoneName string `json:"timezone"`
	// Employee's first height measurement (feet/meters based on UOM).
	Height1Measurement int `json:"height_measurement_1"`
	// Employee's first height measurement unit.
	Height1SystemOfMeasure string `json:"height1_system_of_measure"`
	// Employee's second height measurement (inches/centimeters based on UOM).
	Height2Measurement int `json:"height_measurement_2"`
	// Employee's second height measurement unit.
	Height2SystemOfMeasure string `json:"height2_system_of_measure"`
	// Employee's weight measurement (pounds/kilograms based on UOM).
	Weight float64 `json:"weight"`
	// Employee's weight measurement unit.
	WeightSystemOfMeasure string `json:"weight_system_of_measure"`
	// IsEmailSubscribed indicates whether the employee has subscribed to email notifications.
	IsEmailSubscribed bool `json:"is_email_subscribed"`
	// IsSMSSubscribed indicates whether the employee has subscribed to SMS notifications.
	//
	// Deprecated: the API deprecated this field on 2026-09-21. Use IsSMSMarketingSubscribed
	// and IsSMSTransactionalSubscribed instead.
	IsSMSSubscribed bool `json:"is_sms_subscribed"`
	// IsSMSMarketingSubscribed indicates whether the employee has subscribed to marketing SMS.
	IsSMSMarketingSubscribed bool `json:"is_sms_marketing_subscribed"`
	// IsSMSTransactionalSubscribed indicates whether the employee has subscribed to transactional SMS.
	IsSMSTransactionalSubscribed bool `json:"is_sms_transactional_subscribed"`
	// Tags associated with the employee.
	Tags []string `json:"tags"`
	// Record creation data.
	Created models.Created `json:"created_on"`
	// Record last update data.
	Updated models.Updated `json:"updated"`
	// Emergency contact name.
	EmergencyContactName string `json:"emergency_contact_name"`
	// Emergency contact phone number.
	EmergencyContactPhone string `json:"emergency_contact_phone"`
	// Last time the employee attended a class or appointment booking.
	LastAttendance models.DateTime `json:"last_attendance"`
	// Number of days since the employee last attended a class or appointment booking.
	DaysSinceLastAttendance int `json:"days_since_last_attendance"`
	// Date the employee joined the business.
	MemberSince models.Date `json:"member_since"`
	// Last date the employee was contacted.
	LastContacted models.Date `json:"last_contacted"`
	// Indicates whether the employee is at risk.
	IsAtRisk bool `json:"is_at_risk"`
	// Date that the employee will be snoozed until.
	RetainSnoozeUntilDate models.Date `json:"retain_snooze_until_date"`
	// Identifier of the lead source that the employee was converted from.
	LeadSourceID int64 `json:"lead_source_id"`
	// Name of the lead source that the employee was converted from.
	LeadSourceName string `json:"lead_source"`
	// Identifier of the user that referred the employee.
	ReferringUserID int64 `json:"referring_user_id"`
	// Name of the user that referred the employee.
	ReferringUserName string `json:"referring_user"`
	// Indicates whether the employee was converted from a lead.
	IsConvertedFromLead bool `json:"is_converted_from_lead"`
	// Employee's owner identifier.
	ClientOwnerID int64 `json:"client_owner_id"`
	// Employee's owner name.
	ClientOwnerName string `json:"client_owner"`
	// Number of classes the employee has signed in to.
	TotalClassSignIns int `json:"total_class_sign_ins"`
	// Number of bookings the employee has signed in to.
	TotalBookingSignIns int `json:"total_booking_sign_ins"`
	// Last time the employee signed in to a class.
	LastClassSignIn models.DateTime `json:"last_class_sign_in"`
	// Last time the employee signed in to an appointment booking.
	LastBookingSignIn models.DateTime `json:"last_booking_sign_in"`
	// Current streak of weeks the employee has attended a class or appointment booking.
	CurrentWeekstreak int `json:"current_weekstreak"`
	// Highest streak of weeks the employee has attended a class or appointment booking.
	HighestWeekstreak int `json:"highest_weekstreak"`
	// Last time the employee's streak was updated.
	CurrentWeekstreakUpdatedOn models.DateTime `json:"current_weekstreak_updatedon"`
	// Coach's title.
	CoachTitle string `json:"coach_title"`
	// Coach's bio HTML.
	CoachBio string `json:"coach_bio"`
	// Indicates whether the coach should be displayed on the mobile app.
	IsDisplayCoachOnMobileApp bool `json:"is_display_coach_on_mobile_app"`
	// Coach's first link icon.
	CoachLink1Icon string `json:"coach_link_1_icon"`
	// Coach's first link URL.
	CoachLink1URL string `json:"coach_link_1_url"`
	// Coach's second link icon.
	CoachLink2Icon string `json:"coach_link_2_icon"`
	// Coach's second link URL.
	CoachLink2URL string `json:"coach_link_2_url"`
	// Coach's third link icon.
	CoachLink3Icon string `json:"coach_link_3_icon"`
	// Coach's third link URL.
	CoachLink3URL string `json:"coach_link_3_url"`
	// Coach's fourth link icon.
	CoachLink4Icon string `json:"coach_link_4_icon"`
	// Coach's fourth link URL.
	CoachLink4URL string `json:"coach_link_4_url"`
	// Coach's fifth link icon.
	CoachLink5Icon string `json:"coach_link_5_icon"`
	// Coach's fifth link URL.
	CoachLink5URL string `json:"coach_link_5_url"`
	// Time of the employee's next class reservation.
	NextClassReservation models.DateTime `json:"next_class_reservation"`
	// Time of the employee's next appointment booking.
	NextAppointmentBooking models.DateTime `json:"next_appointment_booking"`
	// Custom field answers for the employee.
	CustomFields []EmployeeCustomField `json:"custom_fields"`
}

// EmployeeCustomField represents an employee's answer to a custom field.
type EmployeeCustomField struct {
	// Custom field's ID.
	CustomFieldID int64 `json:"custom_field_id"`
	// Custom field's label or question.
	CustomFieldLabelOrQuestion string `json:"custom_field_label_or_question"`
	// Indicates whether the custom field is multiple choice.
	CustomFieldIsMultipleChoice bool `json:"custom_field_is_multiple_choice"`
	// ID of the employee's custom field record.
	ClientCustomFieldID int64 `json:"client_custom_field_id"`
	// Free-form answer, for fields that are not multiple choice.
	FreeFormAnswer string `json:"free_form_answer"`
	// Selected answers, for multiple-choice fields.
	Answers []EmployeeCustomFieldAnswer `json:"answers"`
}

// EmployeeCustomFieldAnswer represents a selected answer to a multiple-choice custom field.
type EmployeeCustomFieldAnswer struct {
	// ID of the multiple-choice answer.
	CustomFieldMultipleChoiceAnswerID int64 `json:"custom_field_multiple_choice_answer_id"`
	// Answer text.
	Answer string `json:"answer"`
	// ID of the employee's selected-answer record.
	ClientCustomFieldMultipleChoiceAnswerID int64 `json:"client_custom_field_multiple_choice_answer_id"`
}

// Employee represents a single employee record, as returned by GetEmployee.
// It carries more detail than EmployeeListItem.
type Employee struct {
	// Employee's ID.
	ID int64 `json:"id"`
	// Employee's first name.
	FirstName string `json:"first_name"`
	// Employee's last name.
	LastName string `json:"last_name"`
	// Employee's email address.
	Email string `json:"email"`
	// Employee's phone number.
	PhoneNumber string `json:"phone_number"`
	// Employee's billing credit card email.
	BillingCCEmail string `json:"billing_cc_email"`
	// Employee's client status identifier.
	ClientStatusID int64 `json:"client_status_id"`
	// Employee's client status label.
	ClientStatus string `json:"client_status"`
	// Employee's default location identifier.
	LocationID int64 `json:"location_id"`
	// Employee's default location name.
	Location string `json:"location"`
	// Employee's date of birth.
	DateOfBirth models.Date `json:"date_of_birth"`
	// Employee's gender ID.
	GenderID int64 `json:"gender_id"`
	// Employee's gender name.
	GenderName string `json:"gender"`
	// Employee's street address (line 1).
	StreetAddress1 string `json:"street_address_1"`
	// Employee's street address (line 2).
	StreetAddress2 string `json:"street_address_2"`
	// Employee's city.
	City string `json:"city"`
	// Employee's state ID.
	StateID int64 `json:"state_id"`
	// Employee's state name.
	StateName string `json:"state"`
	// Employee's province, if applicable.
	Province string `json:"province"`
	// Employee's ZIP code.
	ZipCode string `json:"zipcode"`
	// Employee's country ID.
	CountryID int64 `json:"country_id"`
	// Employee's country name.
	CountryName string `json:"country"`
	// Employee's timezone identifier.
	TimezoneID int64 `json:"timezone_id"`
	// Employee's timezone name.
	TimezoneName string `json:"timezone"`
	// Employee's first height measurement (feet/meters based on UOM).
	Height1Measurement int `json:"height_measurement_1"`
	// Employee's first height measurement unit.
	Height1SystemOfMeasure string `json:"height1_system_of_measure"`
	// Employee's second height measurement (inches/centimeters based on UOM).
	Height2Measurement int `json:"height_measurement_2"`
	// Employee's second height measurement unit.
	Height2SystemOfMeasure string `json:"height2_system_of_measure"`
	// Employee's weight measurement (pounds/kilograms based on UOM).
	Weight float64 `json:"weight"`
	// Employee's weight measurement unit.
	WeightSystemOfMeasure string `json:"weight_system_of_measure"`
	// IsEmailSubscribed indicates whether the employee has subscribed to email notifications.
	IsEmailSubscribed bool `json:"is_email_subscribed"`
	// IsSMSSubscribed indicates whether the employee has subscribed to SMS notifications.
	IsSMSSubscribed bool `json:"is_sms_subscribed"`
	// IsSMSMarketingSubscribed indicates whether the employee has subscribed to marketing SMS.
	IsSMSMarketingSubscribed bool `json:"is_sms_marketing_subscribed"`
	// IsSMSTransactionalSubscribed indicates whether the employee has subscribed to transactional SMS.
	IsSMSTransactionalSubscribed bool `json:"is_sms_transactional_subscribed"`
	// Tags associated with the employee.
	Tags []string `json:"tags"`
	// Notes associated with the employee.
	Notes string `json:"notes"`
	// Employee's group data.
	Group models.ClientGroupMemberInfo `json:"group"`
	// Record creation data.
	Created models.Created `json:"created"`
	// Record last update data.
	Updated models.Updated `json:"updated"`
	// Status history of the employee.
	StatusHistory []models.ClientStatusHistory `json:"status_history"`
	// Emergency contact name.
	EmergencyContactName string `json:"emergency_contact_name"`
	// Emergency contact phone number.
	EmergencyContactPhone string `json:"emergency_contact_phone"`
	// Indicates whether the employee has overdue invoices.
	HasOverdueInvoices bool `json:"has_overdue_invoices"`
	// Indicates whether the employee has a membership.
	HasMembership bool `json:"has_membership"`
	// Indicates whether the employee has a payment method.
	HasPaymentMethod bool `json:"has_payment_method"`
	// Indicates whether the employee has store credit.
	HasStoreCredit bool `json:"has_store_credit"`
	// Last time the employee attended a class or appointment booking.
	LastAttendance models.DateTime `json:"last_attendance"`
	// Number of days since the employee last attended a class or appointment booking.
	DaysSinceLastAttended int `json:"days_since_last_attended"`
	// Date the employee joined the business.
	MemberSince models.Date `json:"member_since"`
	// Last date the employee was contacted.
	LastContacted models.Date `json:"last_contacted"`
	// Indicates whether the employee is at risk.
	IsAtRisk bool `json:"is_at_risk"`
	// Date that the employee will be snoozed until.
	RetainSnoozeUntilDate models.Date `json:"retain_snooze_until_date"`
	// Indicates whether the initial email has been sent to the employee.
	IsInitialEmailSent bool `json:"is_initial_email_sent"`
	// Identifier of the lead that the employee was converted from.
	LeadID int64 `json:"lead_id"`
	// Identifier of the lead source that the employee was converted from.
	LeadSourceID int64 `json:"lead_source_id"`
	// Name of the lead source that the employee was converted from.
	LeadSourceName string `json:"lead_source"`
	// Identifier of the user that referred the employee.
	ReferringUserID int64 `json:"referring_user_id"`
	// Name of the user that referred the employee.
	ReferringUserName string `json:"referring_user"`
	// Indicates whether the employee was converted from a lead.
	IsConvertedFromLead bool `json:"is_converted_from_lead"`
	// Reason the employee's membership was deactivated.
	MemberDeactivationReason string `json:"member_deactivation_reason"`
	// Employee's roles.
	Roles []models.ClientRole `json:"roles"`
	// Programs available to the employee.
	AvailablePrograms []models.ClientProgram `json:"available_programs"`
	// Employee's owner identifier.
	ClientOwnerID int64 `json:"client_owner_id"`
	// Employee's owner name.
	ClientOwnerName string `json:"client_owner"`
	// Number of classes the employee has signed in to.
	TotalClassSignIns int `json:"total_class_sign_ins"`
	// Number of bookings the employee has signed in to.
	TotalBookingSignIns int `json:"total_booking_sign_ins"`
	// Last time the employee signed in to a class.
	LastClassSignIn models.DateTime `json:"last_class_sign_in"`
	// Last time the employee signed in to an appointment booking.
	LastBookingSignIn models.DateTime `json:"last_booking_sign_in"`
	// Current streak of weeks the employee has attended a class or appointment booking.
	CurrentWeekstreak int `json:"current_weekstreak"`
	// Highest streak of weeks the employee has attended a class or appointment booking.
	HighestWeekstreak int `json:"highest_weekstreak"`
	// Last time the employee's streak was updated.
	CurrentWeekstreakUpdatedOn models.DateTime `json:"current_weekstreak_updatedon"`
	// Coach's title.
	CoachTitle string `json:"coach_title"`
	// Coach's bio HTML.
	CoachBio string `json:"coach_bio"`
	// Indicates whether the coach should be displayed on the mobile app.
	IsDisplayCoachOnMobileApp bool `json:"is_display_coach_on_mobile_app"`
	// Services that the employee can coach.
	CoachServices []models.ClientService `json:"coach_services"`
	// Programs that the employee can coach.
	CoachPrograms []models.ClientProgram `json:"coach_programs"`
	// Locations that the employee can coach at.
	CoachLocations []models.ClientLocation `json:"coach_locations"`
	// Coach's first link icon.
	CoachLink1Icon string `json:"coach_link_1_icon"`
	// Coach's first link URL.
	CoachLink1URL string `json:"coach_link_1_url"`
	// Coach's second link icon.
	CoachLink2Icon string `json:"coach_link_2_icon"`
	// Coach's second link URL.
	CoachLink2URL string `json:"coach_link_2_url"`
	// Coach's third link icon.
	CoachLink3Icon string `json:"coach_link_3_icon"`
	// Coach's third link URL.
	CoachLink3URL string `json:"coach_link_3_url"`
	// Coach's fourth link icon.
	CoachLink4Icon string `json:"coach_link_4_icon"`
	// Coach's fourth link URL.
	CoachLink4URL string `json:"coach_link_4_url"`
	// Coach's fifth link icon.
	CoachLink5Icon string `json:"coach_link_5_icon"`
	// Coach's fifth link URL.
	CoachLink5URL string `json:"coach_link_5_url"`
}
