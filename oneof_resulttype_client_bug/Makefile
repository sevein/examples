GOA_VERSION := v3.25.3
MODULE := goa.design/examples/oneof-resulttype-client-bug
GOA := env GOWORK=off go run goa.design/goa/v3/cmd/goa@$(GOA_VERSION)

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
