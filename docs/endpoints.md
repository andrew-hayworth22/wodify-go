# Endpoint coverage

Every endpoint in the Wodify API spec, and the SDK method that implements it. `—` means not yet implemented.

- Source: the spec index at https://docs.wodify.com/reference (last synced 2026-11-30). Add `.md` to any link for plain Markdown.
- When you add an endpoint, replace its `—` with the method. When the spec adds endpoints, add rows.
- This table decides whether a domain is complete, but don't edit the README **Domain Coverage** table unless the user asks.

## Summary

| Spec domain | SDK package | Implemented |
|---|---|---|
| Utils | `utils` | 12 / 16 |
| Leads | `leads` | 25 / 27 |
| Clients | `clients` | 26 / 27 |
| Customers | `customers` | 4 / 11 |
| Documents | — | 0 / 4 |
| Financials | — | 0 / 11 |
| Memberships | — | 0 / 56 |
| Programs | — | 0 / 8 |
| Classes | — | 0 / 42 |
| Communications | — | 0 / 26 |
| Appointments | — | 0 / 16 |
| Workouts | — | 0 / 6 |
| Progressions | — | 0 / 35 |

Domains with no SDK package aren't broken down per endpoint below. Use the spec index for their endpoint lists, and add a section here when work starts on one.

## Utils (`utils`)

| Spec endpoint | SDK method |
|---|---|
| [Get Countries](https://docs.wodify.com/reference/get_countries-1) | `ListCountries` |
| [Search Countries](https://docs.wodify.com/reference/search_countries-1) | `SearchCountries` |
| [Get Days of Week](https://docs.wodify.com/reference/get_daysofweek-1) | `ListDaysOfWeek` |
| [Get Genders](https://docs.wodify.com/reference/get_genders-1) | `ListGenders` |
| [Get Object Action Types](https://docs.wodify.com/reference/get_objecttypeactiontypes-1) | `ListObjectActionTypes` |
| [Search Object Action Types](https://docs.wodify.com/reference/search_objecttypeactiontypes-1) | `SearchObjectActionTypes` |
| [Get Object Types](https://docs.wodify.com/reference/get_objecttypes-1) | `ListObjectTypes` |
| [Search Object Types](https://docs.wodify.com/reference/search_objecttypes-1) | `SearchObjectTypes` |
| [Get PayRates](https://docs.wodify.com/reference/get_payrates) | — |
| [Get States](https://docs.wodify.com/reference/get_states-1) | `ListStates` |
| [Search States](https://docs.wodify.com/reference/search_states-1) | `SearchStates` |
| [Get Time formats](https://docs.wodify.com/reference/get_timeformats) | — |
| [Get Time point types](https://docs.wodify.com/reference/get_timepointtypes) | — |
| [Get Time relation types](https://docs.wodify.com/reference/get_timerelationtypes) | — |
| [Get Units of Time](https://docs.wodify.com/reference/get_unitsoftime-1) | `ListUnitsOfTime` |
| [Search Units of Time](https://docs.wodify.com/reference/search_unitsoftime-1) | `SearchUnitsOfTime` |

## Leads (`leads`)

| Spec endpoint | SDK method |
|---|---|
| [Get Drop-In](https://docs.wodify.com/reference/get_dropin) | — |
| [Convert Drop-In to Lead](https://docs.wodify.com/reference/convert_to_lead) | — |
| [Create Lead](https://docs.wodify.com/reference/post_lead-1) | `Create` |
| [Get Leads](https://docs.wodify.com/reference/get_leads-1) | `List` |
| [Delete Lead](https://docs.wodify.com/reference/delete_lead-1) | `Delete` |
| [Get Lead](https://docs.wodify.com/reference/get_lead-1) | `Get` |
| [Update Lead](https://docs.wodify.com/reference/put_lead-1) | `Update` |
| [Convert Lead to Client](https://docs.wodify.com/reference/convert_to_client-1) | `Convert` |
| [Search Leads](https://docs.wodify.com/reference/search_leads-1) | `Search` |
| [Get Lead Bookings](https://docs.wodify.com/reference/get_leadappointmentbookings-1) | `ListBookings` |
| [Search Lead Bookings](https://docs.wodify.com/reference/search_leadappointmentbookings-1) | `SearchBookings` |
| [Get Lead Reservations](https://docs.wodify.com/reference/get_leadclassreservations-1) | `ListReservations` |
| [Search Lead Reservations](https://docs.wodify.com/reference/search_leadclassreservations-1) | `SearchReservations` |
| [Get Class Sign-ins](https://docs.wodify.com/reference/get_leadclasssignins-1) | `ListClassSignIns` |
| [Search Class Sign-ins](https://docs.wodify.com/reference/search_leadclasssignins-1) | `SearchClassSignIns` |
| [Convert Lead from Dependent](https://docs.wodify.com/reference/convert_from_dependent-1) | `ConvertFromDependent` |
| [Add Leads to Group](https://docs.wodify.com/reference/put_group-1) | `AddGroupParticipants` |
| [Delete Leads from Group](https://docs.wodify.com/reference/delete_group-1) | `RemoveGroupParticipants` |
| [Create Lead Group](https://docs.wodify.com/reference/post_group-1) | `CreateGroup` |
| [Search Lead Group Roles](https://docs.wodify.com/reference/search_leadsgrouproles) | `SearchGroupRoles` |
| [Get Lead Group Roles](https://docs.wodify.com/reference/get_leadgrouproles) | `ListGroupRoles` |
| [Get Lead Performance Results](https://docs.wodify.com/reference/get_leadperformanceresults-1) | `ListPerformanceResults` |
| [Get Lead Performance Results by Component](https://docs.wodify.com/reference/get_leadperformanceresults_bycomponent-1) | `ListPerformanceResultsByComponent` |
| [Add Lead Tags](https://docs.wodify.com/reference/put_tags-1) | `AddTags` |
| [Delete Lead Tags](https://docs.wodify.com/reference/delete_tags-1) | `DeleteTags` |
| [Get Lead Sources](https://docs.wodify.com/reference/get_sources-1) | `ListSources` |
| [Get Lead Statuses](https://docs.wodify.com/reference/get_statuses-1) | `ListStatuses` |

## Clients (`clients`)

| Spec endpoint | SDK method |
|---|---|
| [Create Client](https://docs.wodify.com/reference/post_client) | `Create` |
| [Get Clients](https://docs.wodify.com/reference/get_clients) | `List` |
| [Update Client](https://docs.wodify.com/reference/put_client) | `Update` |
| [Get Client](https://docs.wodify.com/reference/get_client) | `Get` |
| [Deactivate Client](https://docs.wodify.com/reference/deactivate_client) | `Deactivate` |
| [Reactivate Client](https://docs.wodify.com/reference/reactivate_client) | `Reactivate` |
| [Reinstate Client](https://docs.wodify.com/reference/reinstate_client) | `Reinstate` |
| [Suspend Client](https://docs.wodify.com/reference/suspend_client) | `Suspend` |
| [Search Clients](https://docs.wodify.com/reference/search_clients) | `Search` |
| [Delete Client](https://docs.wodify.com/reference/delete_client) | — |
| [Get Client Bookings](https://docs.wodify.com/reference/get_clientappointmentbookings-1) | `ListBookings` |
| [Search Client Bookings](https://docs.wodify.com/reference/search_clientappointmentbookings-1) | `SearchBookings` |
| [Get Client Reservations](https://docs.wodify.com/reference/get_clientclassreservations) | `ListReservations` |
| [Search Client Reservations](https://docs.wodify.com/reference/search_clientclassreservations) | `SearchReservations` |
| [Get Class Sign-ins](https://docs.wodify.com/reference/get_clientclasssignins-1) | `ListClassSignIns` |
| [Search Class Sign-ins](https://docs.wodify.com/reference/search_clientclasssignins-1) | `SearchClassSignIns` |
| [Convert Client from Dependent](https://docs.wodify.com/reference/convert_from_dependent-3) | `ConvertFromDependent` |
| [Generate Client Register Link](https://docs.wodify.com/reference/post_clientregisterlink-1) | `GenerateRegisterLink` |
| [Delete Client Tags](https://docs.wodify.com/reference/delete_tags-3) | `DeleteTags` |
| [Add Client Tags](https://docs.wodify.com/reference/put_tags-3) | `AddTags` |
| [Delete Clients from Group](https://docs.wodify.com/reference/delete_group-3) | `RemoveGroupParticipants` |
| [Add Clients to Group](https://docs.wodify.com/reference/put_group-3) | `AddGroupParticipants` |
| [Create Client Group](https://docs.wodify.com/reference/post_group-3) | `CreateGroup` |
| [Get Client Group Roles](https://docs.wodify.com/reference/get_grouproles) | `ListGroupRoles` |
| [Search Client Group Roles](https://docs.wodify.com/reference/search_grouproles) | `SearchGroupRoles` |
| [Get Client Statuses](https://docs.wodify.com/reference/get_clientstatuses) | `ListStatuses` |
| [Search Client Statuses](https://docs.wodify.com/reference/search_statuses) | `SearchStatuses` |

## Customers (`customers`)

| Spec endpoint | SDK method |
|---|---|
| Get Customer (`GET /customers/{id}`; undocumented, not counted in the summary) | `GetCustomer` |
| [Get Year in Review](https://docs.wodify.com/reference/get_yearinreview) | — (server-to-server; uses a shared key, not a customer API key) |
| [Get Custom Fields](https://docs.wodify.com/reference/get_customfields) | — |
| [Get Custom Fields URL](https://docs.wodify.com/reference/get_customfields_url) | — |
| [Get Employees](https://docs.wodify.com/reference/get_employees-1) | `ListEmployees` |
| [Get Employee](https://docs.wodify.com/reference/get_employee) | `GetEmployee` |
| [Search Employees](https://docs.wodify.com/reference/search_employees) | `SearchEmployees` |
| [Get Locations](https://docs.wodify.com/reference/get_locations-1) | `ListLocations` |
| [Get Roles](https://docs.wodify.com/reference/get_roles) | — |
| [Add Roles](https://docs.wodify.com/reference/put_roles) | — |
| [Remove Roles](https://docs.wodify.com/reference/delete_roles) | — |
| [Search Roles](https://docs.wodify.com/reference/search_roles) | — |
