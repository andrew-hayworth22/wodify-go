package models

// Employee represents a single employee record, as returned by customers.Client.GetEmployee.
// It carries more detail than customers.EmployeeListItem.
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
	DateOfBirth Date `json:"date_of_birth"`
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
	Group ClientGroupMemberInfo `json:"group"`
	// Record creation data.
	Created Created `json:"created"`
	// Record last update data.
	Updated Updated `json:"updated"`
	// Status history of the employee.
	StatusHistory []ClientStatusHistory `json:"status_history"`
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
	LastAttendance DateTime `json:"last_attendance"`
	// Number of days since the employee last attended a class or appointment booking.
	DaysSinceLastAttended int `json:"days_since_last_attended"`
	// Date the employee joined the business.
	MemberSince Date `json:"member_since"`
	// Last date the employee was contacted.
	LastContacted Date `json:"last_contacted"`
	// Indicates whether the employee is at risk.
	IsAtRisk bool `json:"is_at_risk"`
	// Date that the employee will be snoozed until.
	RetainSnoozeUntilDate Date `json:"retain_snooze_until_date"`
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
	Roles []ClientRole `json:"roles"`
	// Programs available to the employee.
	AvailablePrograms []ClientProgram `json:"available_programs"`
	// Employee's owner identifier.
	ClientOwnerID int64 `json:"client_owner_id"`
	// Employee's owner name.
	ClientOwnerName string `json:"client_owner"`
	// Number of classes the employee has signed in to.
	TotalClassSignIns int `json:"total_class_sign_ins"`
	// Number of bookings the employee has signed in to.
	TotalBookingSignIns int `json:"total_booking_sign_ins"`
	// Last time the employee signed in to a class.
	LastClassSignIn DateTime `json:"last_class_sign_in"`
	// Last time the employee signed in to an appointment booking.
	LastBookingSignIn DateTime `json:"last_booking_sign_in"`
	// Current streak of weeks the employee has attended a class or appointment booking.
	CurrentWeekstreak int `json:"current_weekstreak"`
	// Highest streak of weeks the employee has attended a class or appointment booking.
	HighestWeekstreak int `json:"highest_weekstreak"`
	// Last time the employee's streak was updated.
	CurrentWeekstreakUpdatedOn DateTime `json:"current_weekstreak_updatedon"`
	// Coach's title.
	CoachTitle string `json:"coach_title"`
	// Coach's bio HTML.
	CoachBio string `json:"coach_bio"`
	// Indicates whether the coach should be displayed on the mobile app.
	IsDisplayCoachOnMobileApp bool `json:"is_display_coach_on_mobile_app"`
	// Services that the employee can coach.
	CoachServices []ClientService `json:"coach_services"`
	// Programs that the employee can coach.
	CoachPrograms []ClientProgram `json:"coach_programs"`
	// Locations that the employee can coach at.
	CoachLocations []ClientLocation `json:"coach_locations"`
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
