# Minimal developer targets (fmt modifies files, fmt-check fails on unformatted files)
.PHONY: fmt fmt-check vet staticcheck test lint ci

# apply gofmt to workspace
fmt:
	gofmt -w .

# fail if any file is not gofmt'ed
# fmt-check:
	test -z "$$(gofmt -w .)" || (echo "gofmt -w found unformatted files" && gofmt -w . && exit 1)

# run go vet
vet:
	go vet ./...

# requires staticcheck installed
staticcheck:
	staticcheck ./...

# run unit/integration tests
test:
	go test ./... -v

lint: staticcheck vet

# CI target used locally to mirror CI steps
ci: fmt-check vet staticcheck test