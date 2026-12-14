#include "framing.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

void omega_linebuf_init(OmegaLineBuf *b) {
    b->data = NULL;
    b->len = 0;
    b->cap = 0;
}

void omega_linebuf_free(OmegaLineBuf *b) {
    free(b->data);
    b->data = NULL;
    b->len = 0;
    b->cap = 0;
}

bool omega_linebuf_append(OmegaLineBuf *b, const char *chunk, size_t n) {
    if (n == 0) return true;
    size_t need = b->len + n;
    if (need > b->cap) {
        size_t next = b->cap ? b->cap * 2 : 4096;
        while (next < need) next *= 2;
        char *p = realloc(b->data, next);
        if (!p) return false;
        b->data = p;
        b->cap = next;
    }
    memcpy(b->data + b->len, chunk, n);
    b->len += n;
    return true;
}

char *omega_linebuf_pop(OmegaLineBuf *b) {
    if (!b->data || b->len == 0) return NULL;
    char *nl = memchr(b->data, '\n', b->len);
    if (!nl) return NULL;
    size_t line_len = (size_t)(nl - b->data);
    size_t trim = line_len;
    if (trim > 0 && b->data[trim - 1] == '\r') trim--;
    char *out = malloc(trim + 1);
    if (!out) return NULL;
    memcpy(out, b->data, trim);
    out[trim] = '\0';
    size_t rest = b->len - (line_len + 1);
    if (rest > 0) {
        memmove(b->data, nl + 1, rest);
    }
    b->len = rest;
    return out;
}

void omega_format_bytes(int64_t bytes, char *out, size_t out_sz) {
    if (!out || out_sz == 0) return;
    if (bytes < 0) bytes = 0;
    const char *units[] = {"B", "KB", "MB", "GB", "TB"};
    double v = (double)bytes;
    int u = 0;
    while (v >= 1000.0 && u < 4) {
        v /= 1000.0;
        u++;
    }
    if (u == 0) {
        snprintf(out, out_sz, "%lld B", (long long)bytes);
    } else {
        snprintf(out, out_sz, "%.1f %s", v, units[u]);
    }
}

void omega_format_stats(int64_t input_tok, int64_t output_tok,
                        double cost, bool cost_known, double seconds,
                        char *out, size_t out_sz) {
    if (!out || out_sz == 0) return;
    out[0] = '\0';
    size_t pos = 0;
    int64_t total = input_tok + output_tok;
    if (total > 0) {
        int n = snprintf(out + pos, out_sz - pos, "%lld tok", (long long)total);
        if (n > 0) pos += (size_t)n;
    }
    if (cost_known && cost > 0 && pos < out_sz) {
        int n = snprintf(out + pos, out_sz - pos, "%s$%.4f", pos ? " · " : "", cost);
        if (n > 0) pos += (size_t)n;
    }
    if (seconds > 0 && pos < out_sz) {
        snprintf(out + pos, out_sz - pos, "%s%.1fs", pos ? " · " : "", seconds);
    }
}

int omega_disk_alert_level(double free_pct) {
    if (free_pct < 5.0) return 2;
    if (free_pct < 15.0) return 1;
    return 0;
}
