# Definition of Done

A prompt is complete when ALL of the following are true:

## Build

- [ ] `make precommit` passes (format, generate, lint, test, security checks)
- [ ] No new linting warnings or errors

## Code Quality

- [ ] No `//nolint` without explanation
- [ ] Follows existing code patterns in the file being modified
- [ ] Exported types, functions and interfaces have doc comments
- [ ] Errors are wrapped with `github.com/bborbe/errors`

## Tests

- [ ] New and changed behavior has tests
- [ ] Existing tests still pass
- [ ] Tests use Ginkgo v2 / Gomega
- [ ] Mocks are generated with Counterfeiter into `mocks/`

## Documentation

- [ ] `README.md` is updated when an endpoint, flag or environment variable changes
- [ ] `CHANGELOG.md` has a bullet under `## Unreleased`, above the newest version section
