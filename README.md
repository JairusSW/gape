<h1 align="center"><pre>╔═╗╔═╗╔═╗╔═╗
║ ╦╠═╣╠═╝║╣ 
╚═╝╩ ╩╩  ╚═╝</pre></h1>

<p align="center">
  build-once, run-anywhere actually portable executables for go
</p>

<p align="center">
  <a href="https://github.com/JairusSW/gape/actions/workflows/ci.yml"><img src="https://github.com/JairusSW/gape/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/go-%3E%3D1.22-00ADD8.svg" alt="Go >= 1.22"></a>
  <a href="https://github.com/JairusSW/gape/releases"><img src="https://img.shields.io/github/v/release/JairusSW/gape?include_prereleases&label=release" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/JairusSW/gape" alt="License"></a>
</p>

<p align="center">
  <a href="#build-an-executable">quick start</a> ·
  <a href="#use-gape-from-go">go library</a> ·
  <a href="#performance">benchmarks</a> ·
  <a href="#platforms">platforms</a> ·
  <a href="CHANGELOG.md">changelog</a> ·
  <a href="https://github.com/sponsors/JairusSW">sponsor us</a>
</p>

`gape` compiles any Go or TinyGo program into a single [αcτµαlly pδrταblε εxεcµταblε (APE)](https://jart.dev/ape.html) `.com` binary that runs natively across Windows, macOS, Linux, FreeBSD, NetBSD, OpenBSD, and IBM PC BIOS!

> [!NOTE]
> `gape` is early and moving quickly. Bug reports, platform testing, and pull requests are very welcome!

## Why gape?

* **100% Go & TinyGo compatible.** No custom libc, no CGO, and no external C toolchains — your existing `go` code and standard library *just work*.
* **Smaller than Cosmopolitan.** Cross-OS same-arch Zstd dictionary deduplication shrinks a 4-target TinyGo APE down to _219 KiB_ (vs 817 KiB) and a 5-target Go APE to _2.40 MiB_.
* **Zero-overhead & zero-disk-write startup.** Windows executes the PE32+ image directly at offset `0` with _0.00 ms_ overhead; macOS, Linux, and FreeBSD map payloads straight into memory with _0 bytes_ written to disk.
* **Built-in `/zip` virtual filesystem.** Every `.com` binary is also a valid PKZIP archive — bundle assets with `--asset` and read them from any OS via `gape/zipfs`.
* **Drop-in CLI & 1-line Go API.** Swap `go build` for `gape build`, pack binaries from any compiler with `gape pack`, or embed `gape.Build(...)` in your own toolchain.

> Short for **Go Actually Portable Executable**. When googling, please use *[Safe Search](https://support.google.com/websearch/answer/510)* or append "Golang" to it

## Install

Install the CLI with Go:

```sh
go install github.com/JairusSW/gape/cmd/gape@latest
```

## Build an executable

Compile any Go package into a single `.com` binary that runs natively on Windows, macOS (`arm64` & `amd64`), and Linux (`amd64` & `arm64`):

```sh
gape build -o myapp.com ./cmd/myapp
```

Run the exact same file everywhere:

```sh
./myapp.com
```

Pick specific operating systems, architectures, compression modes, or TinyGo:

```sh
# Select any combination of OSes (windows, darwin, linux, freebsd, netbsd, openbsd, bios;
# presets: default, unix, all) and arches (amd64, arm64, riscv64, 386; presets: default, all):
gape build --os all --arch amd64,arm64 -o app.com ./cmd/app
gape build --targets linux/amd64,darwin/arm64 -o app.com ./cmd/app

# Bundle assets into the PKZIP overlay and attach custom manifest metadata:
gape build --asset data/model.bin=./model.bin --metadata version=1.0.0 -o app.com .

# Choose compression: zstd (default, cross-OS delta), gzip, or none (zero-copy mmap):
gape build --compress none -o app-fast.com .

# Build tiny APEs with TinyGo:
gape build --tinygo --targets darwin/arm64,darwin/amd64,linux/amd64,linux/arm64 -o app.com .
```

Pack pre-built binaries from *any* compiler (Go, TinyGo, Rust, Zig, C):

```sh
gape pack -o app.com \
  --windows-amd64 ./bin/app.exe \
  --linux-amd64   ./bin/app-linux-amd64 \
  --darwin-arm64  ./bin/app-darwin-arm64
```

Inspect, verify, extract, or eliminate `/bin/sh` overhead on Linux via `binfmt_misc`:

```sh
gape inspect [--json] app.com
gape verify app.com
gape extract app.com linux/arm64 -o app-linux-arm64

gape install-loader
sudo gape install-binfmt
sudo gape uninstall-binfmt
```

## Use gape from Go

Add `gape` to your module:

```sh
go get github.com/JairusSW/gape
```

Build an APE in one call:

```go
res, err := gape.Build(ctx, "./cmd/myapp", "myapp.com",
	gape.WithOS("windows,darwin,linux,freebsd,bios"),
	gape.WithArch("amd64,arm64"),
	gape.WithAsset("assets/config.json", []byte(`{"env":"prod"}`)),
)
if err != nil {
	return err
}
fmt.Printf("built %s (%d bytes, %d targets)\n", res.Output, res.Size, len(res.Manifest.Entries))
```

Inside your compiled application, import the zero-dependency `zipfs` subpackage to read bundled PKZIP assets at runtime from any OS (safe even after `os.Chdir`):

```go
import "github.com/JairusSW/gape/zipfs"

zfs, err := zipfs.Open()
if err != nil {
	return err
}
defer zfs.Close()

data, err := fs.ReadFile(zfs, "assets/config.json")
```

## How it works

Every `gape` binary (`gape-ape-v1`) is a quad-polyglot modeled on [Cosmopolitan APE](https://jart.dev/ape.html):

1. **Native Windows PE32+ (`0x00`..`peSize`)** — Valid `MZ` DOS header (`MZqHpF='`) with relocated `PE\0\0` headers. Windows launches it natively via the kernel PE loader with **0.00 ms** overhead, and its immutable raw sections double as the zero-cost Zstd dictionary for all other `amd64` OSes.
2. **Optional 16-bit x86 BIOS MBR (`0x00`..`0x1FF`, `0x55AA`)** — Enabled with `--bios` or `--os ...,bios`.
3. **In-memory native loaders (`macOS`, `Linux`, `FreeBSD`)** — Bootstrapped once per host into `~/.cache/gape/.gape-ldr-1` (`20–27 KiB` gzipped for Linux/FreeBSD, `62 KiB` universal macOS) with zero-fork dispatch:
   - **macOS (`arm64` & `amd64`)**: In-memory Mach-O loader (`MAP_ANONYMOUS`, `LC_DYLD_INFO_ONLY` & `LC_DYLD_CHAINED_FIXUPS`, TinyGo `__thread_vars` TLV, W^X `mprotect`, `sys_icache_invalidate`) — zero payload disk writes and zero per-binary AMFI scans.
   - **Linux & FreeBSD (`amd64` & `arm64`)**: Zero-libc static ELF64 loader linked at `0x70000000` with zero-copy `mmap` (`--compress none`), in-memory Zstd+delta (`--compress zstd`), in-place `auxv` patching, `memfd_create`/`execveat` fallback for PIE/dynamic ELFs, and Linux `binfmt_misc` support.
   - **OpenBSD / NetBSD / `riscv64` / `386`**: Portable 4 KiB-aligned POSIX `dd | gzip -dc` fallback.
4. **Standard PKZIP overlay & `/zip` self-FS (`peSize`..EOF)** — All Unix payloads, `--asset` files, and `.gape/manifest.json` live in a standard PKZIP archive inspectable with `unzip -l`, `archive/zip`, or `zipfs.Open()`.

## Performance

Measured on `true.com` comparing Cosmopolitan APE against `gape` (TinyGo and standard Go):

| Metric | Cosmopolitan | `gape` TinyGo (`zstd` / `none`) | `gape` Go (`zstd` / `none`) |
| --- | --- | --- | --- |
| **Multi-platform Size** | 817 KiB | **219 KiB** / **342 KiB** (4 Unix) | **2.40 MiB** / 5.9 MiB (5 targets incl. Win PE) |
| **Windows Startup Overhead** | 0.00 ms | **0.00 ms** | **0.00 ms** |
| **macOS M4 Max Cold (`/bin/sh`)** | 6.13 ms | **4.95 ms** / **4.91 ms** | **6.79 ms** / **5.73 ms** |
| **macOS M4 Max Direct Loader** | 2.53 ms | **2.32 ms** | **3.98 ms** / **2.80 ms** |
| **macOS Virgin Empty Cache** | 224.46 ms | **~42 ms** | **42.64 ms** |
| **Linux 5950X Cold (`/bin/sh`)** | 1.06 ms | **1.07 ms** / **0.93 ms** | **4.30 ms** / **1.83 ms** |
| **Linux 5950X Direct / `binfmt_misc`** | 0.71 ms | **0.84 ms** / **0.60 ms** | **3.09 ms** / **1.49 ms** |
| **Cold-Start Payload Disk Writes** | 0 B | **0 B** | **0 B** |

## Platforms

`gape` targets **Windows**, **macOS**, **Linux**, **FreeBSD**, **NetBSD**, **OpenBSD**, and **IBM PC BIOS** across `amd64`, `arm64`, `riscv64`, `386`, `arm`, `ppc64le`, `ppc64`, `s390x`, and `loong64`.

| OS | Architectures | Execution Path | Default Compression | 0-Byte Disk Writes | Default Build |
| --- | --- | --- | --- | --- | --- |
| **Windows** | `amd64`¹, `arm64` | Native PE32+ at offset `0` (**0.00 ms** overhead) | Uncompressed (PE dict base) | Yes | `amd64` |
| **macOS** | `amd64`, `arm64` | In-memory Mach-O fast-loader (`gape-ldr`) | Zstd + cross-OS delta | Yes | `amd64`, `arm64` |
| **Linux** | `amd64`, `arm64` | In-memory ELF64 fast-loader (`gape-ldr` / `binfmt_misc`) | Zstd + cross-OS delta | Yes | `amd64`, `arm64` |
| **Linux** | `riscv64`, `386`, `arm`, `ppc64le`, `ppc64`, `s390x`, `loong64` | Portable POSIX `/bin/sh` (`dd \| gzip -dc`) | Gzip (auto fallback) | Cached in `$GAPE_CACHE_DIR` | Opt-in (`--arch` / `--targets`) |
| **FreeBSD** | `amd64`, `arm64` | In-memory ELF64 fast-loader (`gape-ldr`) | Zstd + cross-OS delta | Yes | Opt-in (`--os freebsd`) |
| **FreeBSD** | `riscv64`, `386`, `arm` | Portable POSIX `/bin/sh` (`dd \| gzip -dc`) | Gzip (auto fallback) | Cached in `$GAPE_CACHE_DIR` | Opt-in (`--os` / `--arch`) |
| **OpenBSD** | `amd64`, `arm64`, `riscv64`, `386`, `arm` | Portable POSIX `/bin/sh` (`dd \| gzip -dc`) | Gzip (auto fallback) | Cached in `$GAPE_CACHE_DIR` | Opt-in (`--os openbsd`) |
| **NetBSD** | `amd64`, `arm64`, `386`, `arm` | Portable POSIX `/bin/sh` (`dd \| gzip -dc`) | Gzip (auto fallback) | Cached in `$GAPE_CACHE_DIR` | Opt-in (`--os netbsd`) |
| **IBM PC BIOS** | `x86` (16-bit real mode) | Bootable MBR sector 0 (`0x55AA`) | Uncompressed (512 B) | Yes | Opt-in (`--bios`) |

¹ `windows/amd64` runs natively on x64 Windows and via Prism emulation on ARM64 Windows. Only one Windows PE image can sit at offset `0`; when packing many targets alongside Windows PE + BIOS, `gape` enforces the 4 KiB Windows PE `SizeOfHeaders` limit with an actionable error.

### Runtime flags & environment variables

- `./app.com --assimilate` — Atomically replaces `app.com` in-place with the host platform's native executable (ELF / Mach-O).
- `gape build --auto-assimilate` (or `gape pack --auto-assimilate`) — Automatically assimilates the binary in-place on its first writable Unix run for 0ms native startup thereafter; set `GAPE_NO_ASSIMILATE=1` to opt out at runtime.
- `./app.com --gape-info` — Prints format version, host OS/Arch, and embedded targets.
- `GAPE_PASSTHROUGH=1` (or build with `--no-control-flags`) — Forwards every argument verbatim without intercepting control flags.
- `GAPE_CACHE_DIR` — Overrides the Unix loader/cache directory (defaults to `$XDG_CACHE_HOME/gape` or `$HOME/.cache/gape`).

## Packages

- [`github.com/JairusSW/gape`](.) — High-level functional-options API (`Build`, `Pack`, `PackFile`, `Inspect`, `Verify`, `Extract`, `OpenZip`, `InstallLoader`, `InstallBinfmt`).
- [`github.com/JairusSW/gape/ape`](ape) — Low-level APE polyglot packer, PE32+ relocator, BIOS MBR builder, Zstd cross-OS delta encoder, and verifier.
- [`github.com/JairusSW/gape/builder`](builder) — Parallel multi-target Go/TinyGo compiler with per-target hooks (`TargetFlags`, `TargetEnv`, `TargetDir`, `TargetPackages`).
- [`github.com/JairusSW/gape/zipfs`](zipfs) — Zero-dependency `io/fs.FS` reader for the running APE's PKZIP overlay (safe across `os.Chdir`).

## Learn more

> 💖 We develop `gape` free-of-charge. If you or your company benefits from using `gape` or you'd like development to continue, *please* consider sponsoring us! It'd truly mean the world

`gape` is licensed under the [Mozilla Public License 2.0](LICENSE).
See [NOTICE](NOTICE) for contributors and retained third-party attributions.

[Changelog](CHANGELOG.md) ·
[Contributing](CONTRIBUTING.md) ·
[Code of Conduct](CODE_OF_CONDUCT.md) ·
[Issues](https://github.com/JairusSW/gape/issues) ·
[Sponsor us!](https://github.com/sponsors/JairusSW)

P.S. *pleaseeeee* consider leaving us a star! i really believe in `gape` and if it makes it big some day, you'll know cuz you starred it!
