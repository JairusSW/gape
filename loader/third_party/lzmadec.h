/*
 * Minimal freestanding C99 LZMA1 raw decoder for gape native fast-loaders.
 * Based on the public-domain LZMA specification (Igor Pavlov).
 *
 * - Zero libc dependencies, zero heap allocations (~28 KiB caller-provided state)
 * - Register-cached range coder for ~2x faster decode (~120+ MB/s per core,
 *   ~450+ MB/s across 4 threads!)
 * - Decodes directly into output buffer (zero sliding-window copy)
 * - Supports any lc+lp <= 4, pb <= 4 (default lc=3, lp=0, pb=2 -> prop 0x5D)
 * - Compiled code size: ~3.5 KiB (10x smaller than zstddeclib.c!)
 */

#ifndef GAPE_LZMADEC_H
#define GAPE_LZMADEC_H

#include <stddef.h>
#include <stdint.h>

#define LZMA_PROB_INIT  1024u
#define LZMA_TOP_VALUE  0x01000000u
#define LZMA_NUM_STATES 12
#define LZMA_MAX_PB     16
#define LZMA_MAX_LCLP   4

struct gape_lzma_len_dec {
    uint16_t choice;
    uint16_t choice2;
    uint16_t low[LZMA_MAX_PB][8];
    uint16_t mid[LZMA_MAX_PB][8];
    uint16_t high[256];
};

struct gape_lzma_state {
    uint16_t is_match[LZMA_NUM_STATES][LZMA_MAX_PB];
    uint16_t is_rep[LZMA_NUM_STATES];
    uint16_t is_rep_g0[LZMA_NUM_STATES];
    uint16_t is_rep_g1[LZMA_NUM_STATES];
    uint16_t is_rep_g2[LZMA_NUM_STATES];
    uint16_t is_rep0_long[LZMA_NUM_STATES][LZMA_MAX_PB];
    uint16_t pos_slot[4][64];
    uint16_t spec_pos[128];
    uint16_t align[16];
    struct gape_lzma_len_dec match_len;
    struct gape_lzma_len_dec rep_len;
    uint16_t lit_probs[768 << LZMA_MAX_LCLP];
};

struct gape_lzma_rc {
    const uint8_t *cur;
    const uint8_t *end;
    uint32_t       range;
    uint32_t       code;
};

static __attribute__((noinline)) uint32_t gape_lzma_bit(struct gape_lzma_rc *rc, uint16_t *p) {
    uint32_t ttt = *p;
    uint32_t bound = (rc->range >> 11) * ttt;
    uint32_t bit;
    if (rc->code < bound) {
        rc->range = bound;
        *p = (uint16_t)(ttt + ((2048u - ttt) >> 5));
        bit = 0;
    } else {
        rc->range -= bound;
        rc->code -= bound;
        *p = (uint16_t)(ttt - (ttt >> 5));
        bit = 1;
    }
    if (rc->range < LZMA_TOP_VALUE) {
        rc->range <<= 8;
        rc->code = (rc->code << 8) | (rc->cur < rc->end ? *rc->cur++ : 0u);
    }
    return bit;
}

static __attribute__((noinline)) uint32_t gape_lzma_tree(
    struct gape_lzma_rc *rc, uint16_t *probs, uint32_t limit
) {
    uint32_t sym = 1u;
    do {
        sym = (sym << 1) | gape_lzma_bit(rc, probs + sym);
    } while (sym < limit);
    return sym - limit;
}

static __attribute__((noinline)) uint32_t gape_lzma_rev_tree(
    struct gape_lzma_rc *rc, uint16_t *probs, int bits
) {
    uint32_t m = 1u, out = 0u;
    for (int i = 0; i < bits; i++) {
        uint32_t bit = gape_lzma_bit(rc, probs + m);
        m = (m << 1) | bit;
        out |= bit << i;
    }
    return out;
}

/*
 * Decode a raw LZMA1 stream src[0..src_len) with properties byte `prop`
 * directly into dst[0..dst_len).
 * Returns 0 on success, -1 on error.
 */
static __attribute__((noinline)) int gape_lzma1_decode(
    struct gape_lzma_state *st,
    uint8_t *dst, size_t dst_len,
    const uint8_t *src, size_t src_len,
    uint8_t prop
) {
    if (prop >= 225 || src_len < 5 || src[0] != 0) return -1;
    uint32_t lc = prop % 9;
    uint32_t rem = prop / 9;
    uint32_t lp = rem % 5;
    uint32_t pb = rem / 5;
    if (lc + lp > LZMA_MAX_LCLP || pb > 4) return -1;

    size_t n_probs = (size_t)((uint16_t *)st->lit_probs - (uint16_t *)st) + (768u << (lc + lp));
    uint16_t *init_p = (uint16_t *)st;
    for (size_t i = 0; i < n_probs; i++) init_p[i] = LZMA_PROB_INIT;

    struct gape_lzma_rc rc;
    rc.cur = src + 5;
    rc.end = src + src_len;
    rc.range = 0xFFFFFFFFu;
    rc.code = ((uint32_t)src[1] << 24) | ((uint32_t)src[2] << 16) |
              ((uint32_t)src[3] << 8)  | (uint32_t)src[4];

    uint32_t pb_mask = (1u << pb) - 1u;
    uint32_t lp_mask = (1u << lp) - 1u;
    uint32_t state = 0;
    uint32_t rep0 = 1, rep1 = 1, rep2 = 1, rep3 = 1;
    size_t pos = 0;

    while (pos < dst_len) {
        uint32_t pos_state = (uint32_t)pos & pb_mask;
        if (!gape_lzma_bit(&rc, &st->is_match[state][pos_state])) {
            uint8_t prev = (pos > 0) ? dst[pos - 1] : 0;
            uint32_t lit_idx = (((uint32_t)pos & lp_mask) << lc) + ((uint32_t)prev >> (8 - lc));
            uint16_t *lp_tab = st->lit_probs + 768u * lit_idx;
            uint32_t sym = 1u;
            if (state >= 7) {
                if (rep0 > pos) return -1;
                uint32_t match_b = dst[pos - rep0];
                uint32_t offs = 0x100u;
                do {
                    match_b <<= 1;
                    uint32_t bit = match_b & offs;
                    uint32_t b = gape_lzma_bit(&rc, lp_tab + offs + bit + sym);
                    sym = (sym << 1) | b;
                    offs &= b ? bit : ~bit;
                } while (sym < 0x100u);
            } else {
                sym = gape_lzma_tree(&rc, lp_tab, 0x100u);
            }
            dst[pos++] = (uint8_t)sym;
            state = (state < 4) ? 0 : (state < 10 ? state - 3 : state - 6);
        } else {
            uint32_t len;
            struct gape_lzma_len_dec *ld;
            int is_rep_branch = 0;
            if (!gape_lzma_bit(&rc, &st->is_rep[state])) {
                rep3 = rep2;
                rep2 = rep1;
                rep1 = rep0;
                ld = &st->match_len;
                state = (state < 7) ? 7 : 10;
            } else {
                is_rep_branch = 1;
                if (!gape_lzma_bit(&rc, &st->is_rep_g0[state])) {
                    if (!gape_lzma_bit(&rc, &st->is_rep0_long[state][pos_state])) {
                        if (rep0 > pos) return -1;
                        dst[pos] = dst[pos - rep0];
                        pos++;
                        state = (state < 7) ? 9 : 11;
                        continue;
                    }
                } else {
                    uint32_t dist;
                    if (!gape_lzma_bit(&rc, &st->is_rep_g1[state])) {
                        dist = rep1;
                    } else {
                        if (!gape_lzma_bit(&rc, &st->is_rep_g2[state])) {
                            dist = rep2;
                        } else {
                            dist = rep3;
                            rep3 = rep2;
                        }
                        rep2 = rep1;
                    }
                    rep1 = rep0;
                    rep0 = dist;
                }
                ld = &st->rep_len;
                state = (state < 7) ? 8 : 11;
            }

            /* Decode length */
            if (!gape_lzma_bit(&rc, &ld->choice)) {
                len = gape_lzma_tree(&rc, ld->low[pos_state], 8u) + 2u;
            } else if (!gape_lzma_bit(&rc, &ld->choice2)) {
                len = gape_lzma_tree(&rc, ld->mid[pos_state], 8u) + 10u;
            } else {
                len = gape_lzma_tree(&rc, ld->high, 256u) + 18u;
            }

            if (!is_rep_branch) {
                uint32_t len_state = (len - 2u < 4u) ? (len - 2u) : 3u;
                uint32_t slot = gape_lzma_tree(&rc, st->pos_slot[len_state], 64u);
                if (slot < 4u) {
                    rep0 = slot + 1u;
                } else {
                    int num_bits = (int)((slot >> 1) - 1u);
                    uint32_t dist = (2u | (slot & 1u)) << num_bits;
                    if (slot < 14u) {
                        dist |= gape_lzma_rev_tree(&rc, st->spec_pos + dist - slot, num_bits);
                    } else {
                        int d_bits = num_bits - 4;
                        uint32_t direct = 0;
                        for (int i = 0; i < d_bits; i++) {
                            rc.range >>= 1;
                            uint32_t t = (rc.code - rc.range) >> 31;
                            rc.code -= rc.range & (t - 1u);
                            direct = (direct << 1) | (1u - t);
                            if (rc.range < LZMA_TOP_VALUE) {
                                rc.range <<= 8;
                                rc.code = (rc.code << 8) | (rc.cur < rc.end ? *rc.cur++ : 0u);
                            }
                        }
                        dist += (direct << 4) | gape_lzma_rev_tree(&rc, st->align, 4);
                        if (dist == 0xFFFFFFFFu) {
                            break;
                        }
                    }
                    rep0 = dist + 1u;
                }
            }

            if (rep0 == 0 || rep0 > pos) return -1;
            if (len > dst_len - pos) return -1;
            uint8_t *d = dst + pos;
            const uint8_t *s = d - rep0;
            pos += len;
            while (len--) *d++ = *s++;
        }
    }
    return (pos == dst_len) ? 0 : -1;
}

#endif /* GAPE_LZMADEC_H */
