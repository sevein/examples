MODULE := goa.design/examples/oneof-resulttype-client-bug
# Run Goa through the module so go.mod's fork replacement is honored.
GOA := env GOWORK=off go run goa.design/goa/v3/cmd/goa

.PHONY: gen tidy build repro clean

gen:
	$(GOA) gen $(MODULE)/design

tidy:
	env GOWORK=off go mod tidy

build:
	env GOWORK=off go build ./...

repro: gen tidy build

clean:
	rm -rf gen
