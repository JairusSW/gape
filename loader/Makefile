# This Source Code Form is subject to the terms of the Mozilla Public
# License, v. 2.0. If a copy of the MPL was not distributed with this
# file, You can obtain one at https://mozilla.org/MPL/2.0/.
#
# SPDX-License-Identifier: MPL-2.0
# Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

# Reproducible build script for gape's tiny native fast-loaders.
# Requires clang (macOS) and clang+lld (Linux/FreeBSD freestanding zero-libc).
# Outputs are stored gzip-compressed (.bin.gz) so embedding them adds only ~17-34 KiB
# to an APE file and is extracted once per host into ~/.cache/gape/.gape-ldr-3.

.PHONY: all darwin linux freebsd windows clean

FREESTANDING_CFLAGS = -Os -ffreestanding -nostdlib -static \
	-fno-stack-protector -fno-asynchronous-unwind-tables \
	-ffunction-sections -fdata-sections -Ifreestanding_inc -Wall -Wextra \
	-Wl,--gc-sections,--build-id=none,-s,-z,max-page-size=4096,--image-base=0x70000000

all: darwin linux freebsd windows

darwin: ../ape/loaders/darwin_universal.bin.gz

../ape/loaders/darwin_universal.bin.gz: loader_darwin.c gape_hdr.h third_party/zstddeclib.c
	@mkdir -p ../ape/loaders
	clang -arch arm64 -Os -mmacosx-version-min=11.0 -Wall -Wextra -Wl,-dead_strip -o ../ape/loaders/.darwin_arm64.bin loader_darwin.c
	strip -x ../ape/loaders/.darwin_arm64.bin
	codesign -s - --force ../ape/loaders/.darwin_arm64.bin
	clang -arch x86_64 -Os -mmacosx-version-min=11.0 -Wall -Wextra -Wl,-dead_strip -o ../ape/loaders/.darwin_amd64.bin loader_darwin.c
	strip -x ../ape/loaders/.darwin_amd64.bin
	codesign -s - --force ../ape/loaders/.darwin_amd64.bin
	lipo -create ../ape/loaders/.darwin_arm64.bin ../ape/loaders/.darwin_amd64.bin -output ../ape/loaders/.darwin_universal.bin
	gzip -9 -n -c ../ape/loaders/.darwin_universal.bin > $@
	rm -f ../ape/loaders/.darwin_arm64.bin ../ape/loaders/.darwin_amd64.bin ../ape/loaders/.darwin_universal.bin

linux: ../ape/loaders/linux_amd64.bin.gz ../ape/loaders/linux_arm64.bin.gz

../ape/loaders/linux_amd64.bin.gz: loader_linux.c gape_hdr.h third_party/zstddeclib.c
	@mkdir -p ../ape/loaders
	clang --target=x86_64-linux-gnu -fuse-ld=lld $(FREESTANDING_CFLAGS) -o ../ape/loaders/.linux_amd64.bin loader_linux.c
	gzip -9 -n -c ../ape/loaders/.linux_amd64.bin > $@
	rm -f ../ape/loaders/.linux_amd64.bin

../ape/loaders/linux_arm64.bin.gz: loader_linux.c gape_hdr.h third_party/zstddeclib.c
	@mkdir -p ../ape/loaders
	clang --target=aarch64-linux-gnu -fuse-ld=lld $(FREESTANDING_CFLAGS) -o ../ape/loaders/.linux_arm64.bin loader_linux.c
	gzip -9 -n -c ../ape/loaders/.linux_arm64.bin > $@
	rm -f ../ape/loaders/.linux_arm64.bin

freebsd: ../ape/loaders/freebsd_amd64.bin.gz ../ape/loaders/freebsd_arm64.bin.gz

../ape/loaders/freebsd_amd64.bin.gz: loader_freebsd.c gape_hdr.h third_party/zstddeclib.c
	@mkdir -p ../ape/loaders
	clang --target=x86_64-unknown-freebsd13 -fuse-ld=lld $(FREESTANDING_CFLAGS) -o ../ape/loaders/.freebsd_amd64.bin loader_freebsd.c
	gzip -9 -n -c ../ape/loaders/.freebsd_amd64.bin > $@
	rm -f ../ape/loaders/.freebsd_amd64.bin

../ape/loaders/freebsd_arm64.bin.gz: loader_freebsd.c gape_hdr.h third_party/zstddeclib.c
	@mkdir -p ../ape/loaders
	clang --target=aarch64-unknown-freebsd13 -fuse-ld=lld $(FREESTANDING_CFLAGS) -o ../ape/loaders/.freebsd_arm64.bin loader_freebsd.c
	gzip -9 -n -c ../ape/loaders/.freebsd_arm64.bin > $@
	rm -f ../ape/loaders/.freebsd_arm64.bin

windows: ../ape/loaders/windows_amd64.bin.gz

../ape/loaders/windows_amd64.bin.gz: loader_windows.c gape_hdr.h third_party/zstddeclib.c
	@mkdir -p ../ape/loaders
	clang --target=x86_64-pc-windows-msvc -Oz -ffreestanding -fno-stack-protector \
		-mno-stack-arg-probe -Ifreestanding_inc -Wall -Wextra \
		-c -o ../ape/loaders/.windows_amd64.obj loader_windows.c
	lld-link /entry:gape_win_entry /subsystem:console /nodefaultlib \
		/base:0x170000000 /fixed:no /dynamicbase /nxcompat \
		/merge:.rdata=.text /filealign:512 /opt:ref /opt:icf \
		/out:../ape/loaders/.windows_amd64.bin ../ape/loaders/.windows_amd64.obj
	gzip -9 -n -c ../ape/loaders/.windows_amd64.bin > $@
	rm -f ../ape/loaders/.windows_amd64.obj ../ape/loaders/.windows_amd64.bin

clean:
	rm -f ../ape/loaders/*.bin ../ape/loaders/*.bin.gz
