# Changelog

Notable user-facing changes to `gape` are recorded here.

## [Unreleased]

### Added

- Add the `gape-ape-v1` quad-polyglot Actually Portable Executable (APE) format and packer (`github.com/JairusSW/gape/ape`):
  - Native Windows PE32+ execution at file offset `0` (`MZqHpF='` polyglot header with relocated `PE\0\0` sections) for zero-overhead Windows startup.
  - Optional 16-bit x86 IBM PC BIOS MBR boot sector (`--bios` / `--os ...,bios`, `0x55AA` signature).
  - Cross-OS same-arch Zstandard dictionary deduplication (`--compress zstd`, default), using the immutable Windows PE32+ raw sections as a zero-cost dictionary for `amd64` Unix payloads and a sibling base per other architecture, plus `--compress none` (zero-copy `mmap`) and `--compress gzip` modes.
  - Standard PKZIP overlay with `.gape/manifest.json`, SHA-256 payload verification (`Verify`), and arbitrary user asset embedding (`--asset`).
- Add tiny in-memory native fast-loaders (`loader/`) with zero payload disk writes and single-shot per-host bootstrap into `~/.cache/gape/.gape-ldr-1`:
  - **macOS (`arm64` & `amd64`)**: Universal in-memory Mach-O loader supporting `LC_DYLD_INFO_ONLY`, `LC_DYLD_CHAINED_FIXUPS`, `LC_MAIN`, `LC_UNIXTHREAD`, TinyGo `__thread_vars` TLV fixups, W^X `mprotect`, `SG_READ_ONLY`, and `sys_icache_invalidate`.
  - **Linux & FreeBSD (`amd64` & `arm64`)**: Zero-libc freestanding static ELF64 loaders linked at `0x70000000` with zero-copy `mmap` for uncompressed static ELFs, built-in RFC 8878 Zstd + dictionary decompression, in-place `auxv` patching, `memfd_create`/`execveat` fallback for PIE/dynamic ELFs, and Linux `binfmt_misc` registration.
  - **OpenBSD, NetBSD, `riscv64`, and `386`**: Portable 4 KiB-aligned POSIX shell fallback.
- Add the root Go API (`github.com/JairusSW/gape`) with functional options (`Build`, `Pack`, `PackFile`, `Inspect`, `Verify`, `Extract`, `OpenZip`, `InstallLoader`, `InstallBinfmt`, `UninstallBinfmt`), the parallel Go/TinyGo multi-target compiler (`github.com/JairusSW/gape/builder`), and the zero-dependency `os.Chdir`-safe PKZIP self-filesystem (`github.com/JairusSW/gape/zipfs`).
- Add the `gape` CLI (`cmd/gape`) with `build`, `pack`, `inspect`, `verify`, `extract`, `install-loader`, `install-binfmt`, `uninstall-binfmt`, and `version` subcommands, plus runtime control flags (`--assimilate`, `--gape-info`, `GAPE_PASSTHROUGH`, `GAPE_CACHE_DIR`).
- Adopt Mozilla Public License 2.0 (`LICENSE`), SPDX source headers, and third-party attributions (`NOTICE`).
