# golangci_lint runs the linter pinned in its own module, from any directory
# of this repository.
golangci_lint := "go tool -modfile=" + quote(justfile_directory() / "tools/golangci-lint/go.mod") + " golangci-lint"

# wlz_version is the wlz that CI installs to check the change files.
wlz_version := "v0.4.1-0.20261126211146-838105984dab"

# List the recipes.
_default:
    @just --list

# Run everything that the CI pipeline runs.
ci: quality checks

# Lint the code and its format with the pinned golangci-lint.
quality:
    cd tools/golangci-lint && go mod tidy -diff
    {{ golangci_lint }} run ./...

# Verify the module graph, run the tests, and check the change files.
checks: verify test changes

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

# Check the change files of grundzeug with the wlz on PATH.
changes:
    wlz check

# Install the wlz that CI uses into the bin directory of Go.
install-wlz:
    go install github.com/pkgshed/wandelzeug/cmd/wlz@{{ wlz_version }}
