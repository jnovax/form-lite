# Repository Guidelines

## Project Structure & Module Organization

The root Go package implements the server: `main.go` handles HTTP routes, rendering, and submission storage; `config.go` loads and validates form configuration. `field.html` is an embedded template for individual controls. Each form lives under `forms/<slug>/`, with `config.yml` and a `static/` directory containing `index.html` and public assets. `forms/dang-ky/` is the example form. Runtime submissions default to `submissions/<slug>/`.

## Build, Test, and Development Commands

Use Go 1.24 or later, and run commands from the repository root:

- `go run .` starts the server at `http://localhost:3000/dang-ky/`.
- `go build ./...` compiles the application.
- `go test ./...` runs all Go tests; there are currently no test files.
- `go vet ./...` checks for common Go mistakes.
- `gofmt -w main.go config.go` formats the Go source after edits.

## Coding Style & Naming Conventions

Follow standard Go formatting with `gofmt` (tabs for indentation) and existing Go naming conventions. Keep HTTP handling, configuration validation, and templates consistent with their current separation. Form directory slugs start with a lowercase letter or digit and may contain lowercase letters, digits, hyphens, and underscores. Field names start with a lowercase letter and use lowercase letters, digits, and underscores. Keep form labels and user-facing messages consistent with the existing Vietnamese content.

## Testing Guidelines

Add Go tests in `*_test.go` files beside the code using the standard `testing` package. Cover validation rules, malformed configuration, HTTP responses, and submission storage when changing those behaviors. Run `go test ./...` before submitting changes. No coverage threshold is configured.

## Configuration & Security

`ADDR`, `FORMS_DIR`, `DATA_DIR`, and `HOME_FORM` override the server address, form directory, submission directory, and default form. Files under a form's `static/` directory are public; keep configuration, secrets, and submission data outside it. Use persistent storage for `DATA_DIR` in deployments.

## Commits & Pull Requests

Git history is unavailable in this checkout, so no established commit convention can be verified. Use concise, descriptive commit subjects. Pull requests should explain the change, include verification commands and results, link relevant issues, and provide screenshots for visible form changes.
