// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

/*
 * Shared header parser and freestanding memory routines for gape native fast-loaders.
 *
 * Scans the first 4 KiB of an gape APE executable for the compact fixed-width metadata line:
 *   #z:<2char> <off:8x><len:8x><raw:8x><comp:1d><doff:8x><dlen:8x><draw:8x><df:1d><hash16:16s>
 *
 * Target codes:
 *   da = darwin/arm64, dx = darwin/amd64
 *   la = linux/arm64,  lx = linux/amd64
 *   fa = freebsd/arm64, fx = freebsd/amd64
 *
 * Compression codes (comp):
 *   0 = uncompressed raw executable
 *   1 = gzip compressed
 *   2 = zstd compressed (optionally delta-compressed against a raw or zstd base dictionary)
 *
 * Dictionary flags (df, valid when dlen > 0):
 *   0 = raw file slice at [doff, doff+dlen) (e.g. native Windows PE sections at offset 0)
 *   1 = zstd-compressed base payload at [doff, doff+dlen) decompressing to draw bytes
 */

#ifndef GAPE_HDR_H
#define GAPE_HDR_H

#include <stddef.h>
#include <stdint.h>

#define GAPE_COMP_NONE 0
#define GAPE_COMP_GZIP 1
#define GAPE_COMP_ZSTD 2

#define GAPE_DICT_RAW  0
#define GAPE_DICT_ZSTD 1

struct gape_entry {
    uint64_t off;
    uint64_t len;
    uint64_t raw;
    int      comp;
    uint64_t doff;
    uint64_t dlen;
    uint64_t draw;
    int      dflags;
    char     hash[17];
};

static inline int gape_parse_hex_fixed(const char *p, size_t digits, uint64_t *out) {
    uint64_t v = 0;
    for (size_t i = 0; i < digits; i++) {
        char c = p[i];
        uint64_t d;
        if (c >= '0' && c <= '9') d = (uint64_t)(c - '0');
        else if (c >= 'a' && c <= 'f') d = (uint64_t)(c - 'a' + 10);
        else if (c >= 'A' && c <= 'F') d = (uint64_t)(c - 'A' + 10);
        else return -1;
        v = (v << 4) | d;
    }
    *out = v;
    return 0;
}

static inline int gape_streq(const char *a, const char *b) {
    while (*a && *b) {
        if (*a != *b) return 0;
        a++;
        b++;
    }
    return *a == *b;
}

static inline size_t gape_strlen(const char *s) {
    size_t n = 0;
    while (s[n]) n++;
    return n;
}

static inline int gape_memeq(const char *a, const char *b, size_t n) {
    for (size_t i = 0; i < n; i++) {
        if (a[i] != b[i]) return 0;
    }
    return 1;
}

static inline int gape_auto_assimilate(const char *hdr, size_t n) {
    const char marker[] = "\n#a:1\n";
    for (size_t i = 0; i + sizeof(marker) - 1 <= n; i++) {
        if (gape_memeq(hdr + i, marker, sizeof(marker) - 1)) return 1;
    }
    return 0;
}

/*
 * Parse a #z:<os>/<arch> metadata line for exact prefix key (e.g. "#z:linux/amd64 ").
 * Returns 0 on success, -1 if not found or malformed.
 */
static inline int gape_parse_entry_key(const char *hdr, size_t n, const char *key, struct gape_entry *e) {
    size_t klen = gape_strlen(key);
    const char *end = hdr + n;
    const char *p = 0;
    for (const char *cur = hdr; cur + klen <= end; cur++) {
        if ((cur == hdr || cur[-1] == '\n') && gape_memeq(cur, key, klen)) {
            p = cur + klen;
            break;
        }
    }
    if (!p) return -1;

    /* Compact 66-byte packed payload:
     * [0..8)=off, [8..16)=len, [16..24)=raw, [24]=comp,
     * [25..33)=doff, [33..41)=dlen, [41..49)=draw, [49]=df, [50..66)=hash16 */
    if (p + 66 > end) return -1;

    if (gape_parse_hex_fixed(p + 0,  8, &e->off)  != 0) return -1;
    if (gape_parse_hex_fixed(p + 8,  8, &e->len)  != 0) return -1;
    if (gape_parse_hex_fixed(p + 16, 8, &e->raw)  != 0) return -1;
    if (p[24] < '0' || p[24] > '9') return -1;
    e->comp = p[24] - '0';
    if (gape_parse_hex_fixed(p + 25, 8, &e->doff) != 0) return -1;
    if (gape_parse_hex_fixed(p + 33, 8, &e->dlen) != 0) return -1;
    if (gape_parse_hex_fixed(p + 41, 8, &e->draw) != 0) return -1;
    if (p[49] < '0' || p[49] > '9') return -1;
    e->dflags = p[49] - '0';
    for (int i = 0; i < 16; i++) e->hash[i] = p[50 + i];
    e->hash[16] = '\0';
    return 0;
}

#ifdef GAPE_FREESTANDING_MEM
typedef uint32_t __attribute__((aligned(1))) gape_u32_ua;
typedef uint64_t __attribute__((aligned(1))) gape_u64_ua;

#if defined(__x86_64__) && defined(__SSE2__)
#include <emmintrin.h>
#define GAPE_SIMD_SSE2 1
typedef __m128i gape_v128;
static inline gape_v128 gape_vload(const void *p) { return _mm_loadu_si128((const __m128i *)p); }
static inline void gape_vstore(void *p, gape_v128 v) { _mm_storeu_si128((__m128i *)p, v); }
static inline gape_v128 gape_vsplat8(uint8_t b) { return _mm_set1_epi8((char)b); }
#elif defined(__aarch64__) && defined(__ARM_NEON)
#include <arm_neon.h>
#define GAPE_SIMD_NEON 1
typedef uint8x16_t gape_v128;
static inline gape_v128 gape_vload(const void *p) { return vld1q_u8((const uint8_t *)p); }
static inline void gape_vstore(void *p, gape_v128 v) { vst1q_u8((uint8_t *)p, v); }
static inline gape_v128 gape_vsplat8(uint8_t b) { return vdupq_n_u8(b); }
#endif

#if defined(__clang__)
#define GAPE_NO_BUILTIN_MEM __attribute__((no_builtin("memcpy", "memmove", "memset")))
#else
#define GAPE_NO_BUILTIN_MEM
#endif

/* Branchless overlapping SWAR + 4x128-bit SIMD memcpy/memmove/memset for freestanding loaders. */
GAPE_NO_BUILTIN_MEM
void *memcpy(void *dst, const void *src, size_t n) {
    uint8_t *d = (uint8_t *)dst;
    const uint8_t *s = (const uint8_t *)src;
    if (n == 0) return dst;
    if (n < 4) {
        d[0] = s[0];
        d[n >> 1] = s[n >> 1];
        d[n - 1] = s[n - 1];
        return dst;
    }
    if (n <= 8) {
        *(gape_u32_ua *)d = *(const gape_u32_ua *)s;
        *(gape_u32_ua *)(d + n - 4) = *(const gape_u32_ua *)(s + n - 4);
        return dst;
    }
    if (n <= 16) {
        *(gape_u64_ua *)d = *(const gape_u64_ua *)s;
        *(gape_u64_ua *)(d + n - 8) = *(const gape_u64_ua *)(s + n - 8);
        return dst;
    }
#if defined(GAPE_SIMD_SSE2) || defined(GAPE_SIMD_NEON)
    if (n <= 32) {
        gape_v128 v0 = gape_vload(s);
        gape_v128 v1 = gape_vload(s + n - 16);
        gape_vstore(d, v0);
        gape_vstore(d + n - 16, v1);
        return dst;
    }
    uint8_t *dend = d + n;
    const uint8_t *send = s + n;
    while (n >= 64) {
        gape_v128 v0 = gape_vload(s);
        gape_v128 v1 = gape_vload(s + 16);
        gape_v128 v2 = gape_vload(s + 32);
        gape_v128 v3 = gape_vload(s + 48);
        gape_vstore(d, v0);
        gape_vstore(d + 16, v1);
        gape_vstore(d + 32, v2);
        gape_vstore(d + 48, v3);
        d += 64;
        s += 64;
        n -= 64;
    }
    while (n >= 16) {
        gape_vstore(d, gape_vload(s));
        d += 16;
        s += 16;
        n -= 16;
    }
    gape_vstore(dend - 16, gape_vload(send - 16));
    return dst;
#else
    while (n >= 8) {
        *(gape_u64_ua *)d = *(const gape_u64_ua *)s;
        d += 8;
        s += 8;
        n -= 8;
    }
    while (n--) *d++ = *s++;
    return dst;
#endif
}

GAPE_NO_BUILTIN_MEM
void *memmove(void *dst, const void *src, size_t n) {
    uint8_t *d = (uint8_t *)dst;
    const uint8_t *s = (const uint8_t *)src;
    if (d == s || n == 0) return dst;
    if (n < 4) {
        uint8_t a = s[0], b = s[n >> 1], c = s[n - 1];
        d[0] = a;
        d[n >> 1] = b;
        d[n - 1] = c;
        return dst;
    }
    if (n <= 8) {
        uint32_t a = *(const gape_u32_ua *)s;
        uint32_t b = *(const gape_u32_ua *)(s + n - 4);
        *(gape_u32_ua *)d = a;
        *(gape_u32_ua *)(d + n - 4) = b;
        return dst;
    }
    if (n <= 16) {
        uint64_t a = *(const gape_u64_ua *)s;
        uint64_t b = *(const gape_u64_ua *)(s + n - 8);
        *(gape_u64_ua *)d = a;
        *(gape_u64_ua *)(d + n - 8) = b;
        return dst;
    }
#if defined(GAPE_SIMD_SSE2) || defined(GAPE_SIMD_NEON)
    if (n <= 32) {
        gape_v128 v0 = gape_vload(s);
        gape_v128 v1 = gape_vload(s + n - 16);
        gape_vstore(d, v0);
        gape_vstore(d + n - 16, v1);
        return dst;
    }
    if ((uintptr_t)(d - s) >= n) {
        uint8_t *dend = d + n;
        const uint8_t *send = s + n;
        while (n >= 64) {
            gape_v128 v0 = gape_vload(s);
            gape_v128 v1 = gape_vload(s + 16);
            gape_v128 v2 = gape_vload(s + 32);
            gape_v128 v3 = gape_vload(s + 48);
            gape_vstore(d, v0);
            gape_vstore(d + 16, v1);
            gape_vstore(d + 32, v2);
            gape_vstore(d + 48, v3);
            d += 64;
            s += 64;
            n -= 64;
        }
        while (n >= 16) {
            gape_vstore(d, gape_vload(s));
            d += 16;
            s += 16;
            n -= 16;
        }
        gape_vstore(dend - 16, gape_vload(send - 16));
        return dst;
    }
    uint8_t *dstart = d;
    const uint8_t *sstart = s;
    d += n;
    s += n;
    while (n >= 64) {
        d -= 64;
        s -= 64;
        gape_v128 v3 = gape_vload(s + 48);
        gape_v128 v2 = gape_vload(s + 32);
        gape_v128 v1 = gape_vload(s + 16);
        gape_v128 v0 = gape_vload(s);
        gape_vstore(d + 48, v3);
        gape_vstore(d + 32, v2);
        gape_vstore(d + 16, v1);
        gape_vstore(d, v0);
        n -= 64;
    }
    while (n >= 16) {
        d -= 16;
        s -= 16;
        gape_vstore(d, gape_vload(s));
        n -= 16;
    }
    gape_vstore(dstart, gape_vload(sstart));
    return dst;
#else
    if (d < s) {
        while (n >= 8) {
            *(gape_u64_ua *)d = *(const gape_u64_ua *)s;
            d += 8;
            s += 8;
            n -= 8;
        }
        while (n--) *d++ = *s++;
    } else {
        d += n;
        s += n;
        while (n >= 8) {
            d -= 8;
            s -= 8;
            *(gape_u64_ua *)d = *(const gape_u64_ua *)s;
            n -= 8;
        }
        while (n--) *--d = *--s;
    }
    return dst;
#endif
}

GAPE_NO_BUILTIN_MEM
void *memset(void *dst, int c, size_t n) {
    uint8_t *d = (uint8_t *)dst;
    uint8_t b = (uint8_t)c;
    if (n == 0) return dst;
    if (n < 4) {
        d[0] = b;
        d[n >> 1] = b;
        d[n - 1] = b;
        return dst;
    }
    uint64_t w = (uint64_t)b * 0x0101010101010101ULL;
    if (n <= 8) {
        *(gape_u32_ua *)d = (uint32_t)w;
        *(gape_u32_ua *)(d + n - 4) = (uint32_t)w;
        return dst;
    }
    if (n <= 16) {
        *(gape_u64_ua *)d = w;
        *(gape_u64_ua *)(d + n - 8) = w;
        return dst;
    }
#if defined(GAPE_SIMD_SSE2) || defined(GAPE_SIMD_NEON)
    gape_v128 v = gape_vsplat8(b);
    if (n <= 32) {
        gape_vstore(d, v);
        gape_vstore(d + n - 16, v);
        return dst;
    }
    uint8_t *dend = d + n;
    while (n >= 64) {
        gape_vstore(d, v);
        gape_vstore(d + 16, v);
        gape_vstore(d + 32, v);
        gape_vstore(d + 48, v);
        d += 64;
        n -= 64;
    }
    while (n >= 16) {
        gape_vstore(d, v);
        d += 16;
        n -= 16;
    }
    gape_vstore(dend - 16, v);
    return dst;
#else
    while (n >= 8) {
        *(gape_u64_ua *)d = w;
        d += 8;
        n -= 8;
    }
    while (n--) *d++ = b;
    return dst;
#endif
}

void *malloc(size_t n) { (void)n; return 0; }
void *calloc(size_t a, size_t b) { (void)a; (void)b; return 0; }
void free(void *p) { (void)p; }
#endif

#endif /* GAPE_HDR_H */
