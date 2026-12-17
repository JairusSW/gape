set shell := ["sh", "-cu"]

# Show available recipes
default:
    @just --list

# Build the gape CLI binary
build out="gape":
    go build -o {{out}} ./cmd/gape

# Run go vet across the repo and corpora
vet:
    go vet ./...
    cd corpora && go vet ./...

# Run unit & integration tests with race detector
test *args:
    go test -race -v {{args}} ./...

# Run the full 235-program APE corpora test suite (build, verify, execute)
corpora *args:
    cd corpora && go test -v -timeout 15m {{args}} .

# Run a filtered subset of corpora programs (regex, e.g. just corpora-filter concurrency/)
corpora-filter pattern:
    cd corpora && CORPORA_FILTER='{{pattern}}' go test -v -timeout 15m .

# List all corpus programs and total count
corpora-list:
    @find corpora -name main.go | sed 's|^corpora/||;s|/main.go$||' | sort
    @echo "---"
    @echo "Total: $(find corpora -name main.go | wc -l | tr -d ' ') programs"

# Rebuild all 5 embedded native C fast-loaders (requires clang, lld, lipo, codesign)
loaders:
    make -C loader clean all
    ls -lh ape/loaders/

# Format all Go source files
fmt:
    gofmt -w .

# Run full local CI (vet + test + corpora)
ci: vet test corpora

# Remove temporary build outputs
clean:
    rm -f gape gape.exe *.com
    make -C loader clean
