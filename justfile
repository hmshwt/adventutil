# Adventutil command shortcuts (the raw commands live in AGENTS.md).

default:
    @just --list

test:
    go test ./...
    cd experiments && go test ./...

experiments-test:
    cd experiments && go test ./...

experiments-bench:
    cd experiments && go test ./... -run xxx -bench . -benchmem

cover:
    go test ./... -cover

bench:
    go test ./... -run xxx -bench . -benchmem

vet:
    go vet ./...

fmt:
    gofmt -l .

# Regenerate the per-package zero-allocation golden files and the aggregate
# docs/allocations.md from the registries in */zero_alloc_test.go.
docs:
    AUTIL_UPDATE_DOCS=1 go test ./... -run 'TestZeroAlloc'
    { echo "# Zero-allocation pins"; echo; echo "Generated from each package's \`zero_alloc_test.go\` registry by \`just docs\`. Do not edit by hand."; echo; for f in */zero_alloc.golden.md; do cat "$f"; done; } > docs/allocations.md
