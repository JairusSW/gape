# Contributing

Thank you for helping with `go-ape`! Please keep each change small, tested, and easy to review.

I'd recommend starting with [README.md](README.md).

## Before You Start

`go-ape` supports Go **1.22+** and builds APE executables targeting Windows, macOS, Linux, FreeBSD, NetBSD, OpenBSD, and IBM PC BIOS across `amd64`, `arm64`, `riscv64`, and `386`. Rebuilding the native C fast-loaders in `loader/` requires `clang` (macOS) and `clang` + `lld` (freestanding Linux/FreeBSD).

## Set Up a Checkout

```bash
git clone https://github.com/JairusSW/go-ape
cd go-ape
go vet ./...
go test -race ./...
go build ./cmd/go-ape
```

To rebuild the embedded native fast-loaders after editing `loader/*.c` or `loader/*.h`:

```bash
make -C loader clean all
```

## Make a Change

- Prefer the existing design over a new abstraction.
- Keep shell-stub, PE32+ relocator, and native loader changes narrow and cover them with tests.
- Return clear Go errors for bad public API input. Do not panic.
- Keep `zipfs` zero-dependency so target apps can import it without pulling in packer or compression code.
- Use short comments. Add doc comments for exported API and for non-obvious loader or polyglot layout invariants.

Take extra care in `loader/` code — it executes directly in native address spaces before user code starts:

- Bounds-check every header, offset, and segment length parsed from the APE file.
- Maintain strict W^X permissions (`PROT_READ|PROT_WRITE` while loading, `PROT_READ|PROT_EXEC` before jumping) and flush icache on ARM64.
- Keep Linux and FreeBSD loaders zero-libc, zero-`.bss`, and linked at `0x70000000` with `-z max-page-size=4096`.
- Test both `--compress zstd`, `--compress none`, and `--compress gzip`, plus virgin empty caches and spaces in paths.

## Test Your Change

Before you open a pull request, run:

```bash
go vet ./...
go test -race -count=1 ./...
```

If you change startup latency, binary size, or compression behavior, include before-and-after measurements in the pull request (medians and ranges, not a single best sample).

## Make a Commit

Keep each commit small, measurable, and focused on one topic. Use a short, specific subject such as `ape: preserve PE overlay alignment` or `loader: handle chained fixups on arm64`.

## Write Docs and Open a Pull Request

Keep README examples runnable from a fresh checkout and describe only supported behavior. Every pull request should follow the [Pull Request Template](.github/PULL_REQUEST_TEMPLATE.md).

## AI-Assisted Work

AI tools are allowed, but you own the patch. Add a short pull-request note stating how you used them, read every changed line, check edge cases, and run the same tests you would run for handwritten code.

## Source Licensing

`go-ape` source contributions use [MPL-2.0](LICENSE). Keep the MPL-2.0 Exhibit A and SPDX header on all project source files (`.go`, `.c`, `.h`, `Makefile`), and retain existing third-party notices in `loader/third_party/` and [NOTICE](NOTICE). List your name and email in [NOTICE](NOTICE) when contributing.
