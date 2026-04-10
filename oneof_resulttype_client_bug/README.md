# oneof_resulttype_client_bug

Minimal reproduction for a Goa HTTP client code generation bug in `v3.25.3`.

This example keeps the shape small:

- one service
- one method
- a payload type that uses `OneOf("details", ...)`
- a `ResultType` that projects the same shape
- a method result of `CollectionOf(StoredAnimal)`

## Reproduce

This folder is intentionally not added to the repo root `go.work`, so run commands with `GOWORK=off`.

```bash
make gen
make tidy
make build
```

`make build` is expected to fail.

## Actual Failure

The generated HTTP client CLI references request-body validator helpers that are not generated in the client types package:

- `ValidateCatDetailsRequestBody`
- `ValidateDogDetailsRequestBody`
- `ValidateBirdDetailsRequestBody`
- `ValidateFishDetailsRequestBody`

Expected build failure:

```text
# goa.design/examples/oneof-resulttype-client-bug/gen/http/zoo/client
gen/http/zoo/client/cli.go:32:16: undefined: ValidateCatDetailsRequestBody
gen/http/zoo/client/cli.go:39:16: undefined: ValidateDogDetailsRequestBody
gen/http/zoo/client/cli.go:46:16: undefined: ValidateBirdDetailsRequestBody
gen/http/zoo/client/cli.go:53:16: undefined: ValidateFishDetailsRequestBody
```

The generated client references those helpers in `gen/http/zoo/client/cli.go`, but `gen/http/zoo/client/types.go` does not define them. The server-side `gen/http/zoo/server/types.go` does define them.
