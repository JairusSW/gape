// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

package gape_test

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/JairusSW/gape"
)

func ExampleBuild() {
	res, err := gape.Build(context.Background(), "./cmd/myapp", "myapp.com",
		gape.WithOS("windows,darwin,linux,freebsd,bios"),
		gape.WithArch("amd64,arm64"),
		gape.WithAsset("assets/banner.txt", []byte("hello")),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("built %s (%d bytes, %d targets)\n", res.Output, res.Size, len(res.Manifest.Entries))
}

func ExampleOpenZip() {
	zfs, err := gape.OpenZip()
	if err != nil {
		panic(err)
	}
	defer zfs.Close()

	data, err := fs.ReadFile(zfs, "assets/banner.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
}
