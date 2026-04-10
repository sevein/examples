# oneof_direct_result_bug

Minimal reproduction for a Goa `v3.25.3` result/response generation bug with a direct `ResultType` that contains `OneOf`.

This example is intentionally small:

- one service
- one method
- one `ResultType`
- the `ResultType` contains `OneOf("details", ...)`
- the method returns that `ResultType` directly

## Reproduce

This folder is intentionally not added to the repo root `go.work`, so run commands with `GOWORK=off`.

```bash
make gen
make tidy
make build
```

`make build` is expected to fail.

## Actual Failure

Expected build failure:

```text
# goa.design/examples/oneof-direct-result-bug/gen/http/zoo/server
gen/http/zoo/server/types.go:29:8: undefined: CatDetailsResponseBody
gen/http/zoo/server/types.go:30:8: undefined: DogDetailsResponseBody
gen/http/zoo/server/types.go:31:8: undefined: BirdDetailsResponseBody
gen/http/zoo/server/types.go:32:8: undefined: FishDetailsResponseBody
```

The generated server `Details` union references `CatDetailsResponseBody`, `DogDetailsResponseBody`, `BirdDetailsResponseBody`, and `FishDetailsResponseBody`, but those types are not emitted in the server package.
