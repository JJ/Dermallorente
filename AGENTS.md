# Agent instructions

Rules for any agent (or person) writing Go code in this repository. They
follow the Go best practices described in [Effective Go](https://go.dev/doc/effective_go)
and the [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments).

## Project layout

- Module: `github.com/JJ/Dermallorente`, Go version set in `go.mod`.
- Domain code lives in `internal/dermallorente`.
- Test fixtures live in `internal/dermallorente/testdata`.
- Identifiers in the domain model are written in Spanish; keep that
  vocabulary consistent (`Temperatura`, `Momento`, `SituacionClimatica`…).

## Before finishing any change

```sh
make build
make lint
gofmt -l .
```

All three must succeed with no output from `gofmt -l`. Linting is also run
in CI (`.github/workflows/go-lint.yml`).

## Clean code: no comments

- Do not add comments to the code. Code must explain itself through clear
  names for types, functions, constants and variables, and small functions
  with a single responsibility.
- If you feel a comment is needed, rename or extract a function instead.
- Do not leave commented-out code.

## Constructors: no `Nueva`/`Nuevo`

- Do not create constructor functions named `NuevaX`/`NuevoX` (or any other
  Spanish translation of `New`).
- Follow Go conventions:
  - Prefer making the zero value useful, so no constructor is needed.
  - When a constructor is needed, name it `NewX` (for example
    `NewSituacionClimatica`), or just `New` if the package exports a single
    main type.
  - Constructors that can fail return `(X, error)` or `(*X, error)`.

## Errors: implement the `error` interface

- Do not use `errors.New("…")` or `fmt.Errorf("…")` with ad-hoc strings to
  report domain errors.
- Define error types that implement the `error` interface:

  ```go
  type HumedadFueraDeRangoError struct {
  	Humedad HumedadRelativa
  }

  func (e HumedadFueraDeRangoError) Error() string {
  	return fmt.Sprintf("humedad relativa %v fuera de rango (%v-%v%%)", e.Humedad, MinimoHumedad, MaximoHumedad)
  }
  ```

- Error type names end in `Error`; error messages are lowercase and do not
  end in punctuation.
- Return errors as the last return value and check them with `errors.As`
  (or `errors.Is` for comparable values). Never compare error strings.
- When adding context to an error coming from elsewhere, wrap it with
  `%w` so that `errors.As`/`errors.Is` still work.
- Do not ignore returned errors and do not `panic` for expected failures.

## Tests: never put business logic in test files

Tests check the behaviour of domain code. They must not contain that behaviour.

- Test files (`_test.go`) may only hold test cases, fixtures loading and
  small assertion helpers. They must not define domain types, constants,
  validation rules, calculations or any other logic that belongs in
  `internal/dermallorente`.
- When writing tests for an issue and the code under test is missing
  (a type, a function, a rule, a limit…), do not write it inside the test
  file, not even as an unexported helper or a "temporary" stub.
- When you detect that pattern, either because you were about to do it or
  because existing or proposed tests already do it, stop and tell the
  user:
  - which piece of business logic is missing and where it is being
    implemented in the test;
  - why it cannot go there: a test that contains its own implementation
    only tests itself, so it passes whatever the real code does; the
    logic is not available to the rest of the program; it hides that the
    issue is not actually implemented; and it duplicates the domain
    model, which will drift from the real one;
  - what to do instead: implement the logic in the domain package (in
    this issue or in a new one), and keep the test calling that code. A
    test that fails or does not compile because the code does not exist
    yet is the correct, expected state.
- Test data that is expected values (for example the known result for a
  given input) is fine; the rule that computes it is not.

## General Go style

- Code must be formatted with `gofmt` (tabs, not spaces).
- Exported identifiers use `MixedCaps`, unexported ones `mixedCaps`; no
  underscores. Avoid repeating the package name in identifiers.
- Source file names are lowercase, without spaces or accents, using
  underscores only if needed (`situacion_climatica.go`, `_test.go` for tests).
- Use named types for domain values (`Temperatura`, `HumedadRelativa`) and
  typed constants for their limits instead of bare numbers.
- Keep functions short and return early instead of nesting conditions.
