// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 gape authors and contributors

#pragma once
#include <stddef.h>
void *malloc(size_t n);
void *calloc(size_t nmemb, size_t size);
void free(void *p);
