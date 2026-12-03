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

## General Go style

- Code must be formatted with `gofmt` (tabs, not spaces).
- Exported identifiers use `MixedCaps`, unexported ones `mixedCaps`; no
  underscores. Avoid repeating the package name in identifiers.
- Source file names are lowercase, without spaces or accents, using
  underscores only if needed (`situacion_climatica.go`, `_test.go` for tests).
- Use named types for domain values (`Temperatura`, `HumedadRelativa`) and
  typed constants for their limits instead of bare numbers.
- Keep functions short and return early instead of nesting conditions.
