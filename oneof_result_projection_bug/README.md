# oneof_result_projection_bug

Minimal reproduction for additional Goa `v3.25.3` code generation failures around `ResultType`, views, and `OneOf`.

This example keeps the shape close to the older Enduro pattern:

- one `ResultType` named `Animal`
- `Animal` contains `OneOf("details", ...)`
- one endpoint returns `CollectionOf(Animal)` with `View("default")`
- one endpoint returns `Animal` directly
- one related request body also uses the same `OneOf("details", ...)`

## Reproduce

This folder is intentionally not added to the repo root `go.work`, so run commands with `GOWORK=off`.

```bash
make gen
make tidy
make build
```

`make build` is expected to fail.

## Actual Failure

The generated code contains missing response-side helper types in addition to the missing client request-body validators.

Expected build failure:

```text
# goa.design/examples/oneof-result-projection-bug/gen/http/zoo/client
gen/http/zoo/client/types.go:40:10: undefined: Details3
gen/http/zoo/client/cli.go:32:16: undefined: ValidateCatDetailsRequestBody
gen/http/zoo/client/cli.go:39:16: undefined: ValidateDogDetailsRequestBody
gen/http/zoo/client/cli.go:46:16: undefined: ValidateBirdDetailsRequestBody
gen/http/zoo/client/cli.go:53:16: undefined: ValidateFishDetailsRequestBody
# goa.design/examples/oneof-result-projection-bug/gen/http/zoo/server
gen/http/zoo/server/types.go:75:8: undefined: CatDetailsResponse
gen/http/zoo/server/types.go:76:8: undefined: DogDetailsResponse
gen/http/zoo/server/types.go:77:8: undefined: BirdDetailsResponse
gen/http/zoo/server/types.go:78:8: undefined: FishDetailsResponse
```

In the generated client code, `ShowAnimalResponseBody` references `Details3`, but no `Details3` type is emitted.

In the generated server code, the `Details` union references `CatDetailsResponse`, `DogDetailsResponse`, `BirdDetailsResponse`, and `FishDetailsResponse`, but those types are not emitted in the server package.
