# Linting
lint:
	golangci-lint run

lint-fix:
	golangci-lint run --fix

# Tests
check:
	@unformatted="$$(gofmt -l .)"; if [ -n "$$unformatted" ]; then echo "gofmt needed:"; echo "$$unformatted"; exit 1; fi
	@golangci-lint run
	@out="$$(go test ./... 2>&1)"; status=$$?; echo "$$out" | grep -v -e '\[no test files\]' -e '^ok ' || true; exit $$status
	@go build ./...
	@echo "check passed"

test:
	go test ./... -cover

test-wodify:
	go test . -cover

test-models:
	go test ./models -cover

test-internal:
	go test ./internal/... -cover

test-utils:
	go test ./utils -cover

test-leads:
	go test ./leads -cover

test-clients:
	go test ./clients -cover

test-customers:
	go test ./customers -cover

# Examples
# Loads .env (if present) into the environment of example targets only, so
# tests never see real credentials.
RUN_EXAMPLE = set -a; [ ! -f .env ] || . ./.env; set +a; go run

utils-countries:
	$(RUN_EXAMPLE) ./examples/utils/countries

utils-states:
	$(RUN_EXAMPLE) ./examples/utils/states

utils-days-of-week:
	$(RUN_EXAMPLE) ./examples/utils/days_of_week

utils-genders:
	$(RUN_EXAMPLE) ./examples/utils/genders

utils-object-types:
	$(RUN_EXAMPLE) ./examples/utils/object_types

utils-units-of-time:
	$(RUN_EXAMPLE) ./examples/utils/units_of_time

leads-crud:
	$(RUN_EXAMPLE) ./examples/leads/crud

leads-search:
	$(RUN_EXAMPLE) ./examples/leads/search

leads-convert:
	$(RUN_EXAMPLE) ./examples/leads/convert

leads-statuses:
	$(RUN_EXAMPLE) ./examples/leads/statuses

leads-sources:
	$(RUN_EXAMPLE) ./examples/leads/sources

leads-tags:
	$(RUN_EXAMPLE) ./examples/leads/tags

leads-groups:
	$(RUN_EXAMPLE) ./examples/leads/groups

leads-bookings:
	$(RUN_EXAMPLE) ./examples/leads/bookings

leads-class-sign-ins:
	$(RUN_EXAMPLE) ./examples/leads/class_sign_ins

leads-reservations:
	$(RUN_EXAMPLE) ./examples/leads/reservations

leads-performance-results:
	$(RUN_EXAMPLE) ./examples/leads/performance_results


clients-crud:
	$(RUN_EXAMPLE) ./examples/clients/crud

clients-search:
	$(RUN_EXAMPLE) ./examples/clients/search

clients-statuses:
	$(RUN_EXAMPLE) ./examples/clients/statuses

clients-actions:
	$(RUN_EXAMPLE) ./examples/clients/actions

clients-groups:
	$(RUN_EXAMPLE) ./examples/clients/groups

clients-register-links:
	$(RUN_EXAMPLE) ./examples/clients/register_links

clients-tags:
	$(RUN_EXAMPLE) ./examples/clients/tags

clients-reservations:
	$(RUN_EXAMPLE) ./examples/clients/reservations

clients-bookings:
	$(RUN_EXAMPLE) ./examples/clients/bookings

clients-class-sign-ins:
	$(RUN_EXAMPLE) ./examples/clients/class_sign_ins

customers-customer:
	$(RUN_EXAMPLE) ./examples/customers/customer

customers-locations:
	$(RUN_EXAMPLE) ./examples/customers/locations

customers-employees:
	$(RUN_EXAMPLE) ./examples/customers/employees

# Profiling
profile-test:
	go test $$(go list ./... | grep -v testutil | grep -v /examples) -coverprofile=coverage.out && go tool cover -html=coverage.out
