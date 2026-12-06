# golangci_lint runs the linter pinned in its own module, from any directory
# of this repository.
golangci_lint := "go tool -modfile=" + quote(justfile_directory() / "tools/golangci-lint/go.mod") + " golangci-lint"

# List the recipes.
_default:
    @just --list

# Run everything that the CI pipeline runs.
ci: quality checks

# Lint the code and its format with the pinned golangci-lint.
quality:
    cd tools/golangci-lint && go mod tidy -diff
    {{ golangci_lint }} run ./...

# Verify the module graph and run the tests.
checks: verify test

# Check that the module is tidy and resolves without changes.
verify:
    go mod tidy -diff
    go list -m -mod=readonly all

# Run the tests with the race detector.
test:
    go test -race -count 1 ./...

# Format the code with the formatters of the linter configuration.
fmt:
    {{ golangci_lint }} fmt ./...
