#ifndef OMEGA_LINUX_FRAMING_H
#define OMEGA_LINUX_FRAMING_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

typedef struct {
    char  *data;
    size_t len;
    size_t cap;
} OmegaLineBuf;

void omega_linebuf_init(OmegaLineBuf *b);
void omega_linebuf_free(OmegaLineBuf *b);
bool omega_linebuf_append(OmegaLineBuf *b, const char *chunk, size_t n);
/* Pops the next newline-delimited line (without '\n' or '\r') into a newly
 * malloc'd NUL-terminated string. Returns NULL if no complete line is buffered. */
char *omega_linebuf_pop(OmegaLineBuf *b);

/* Formats a byte count in human-readable units (e.g. "1.4 GB"). */
void omega_format_bytes(int64_t bytes, char *out, size_t out_sz);

/* Formats session token/cost/duration stats into a compact status string. */
void omega_format_stats(int64_t input_tok, int64_t output_tok,
                        double cost, bool cost_known, double seconds,
                        char *out, size_t out_sz);

/* Disk alert level: 0 = ok, 1 = low (<15%), 2 = critical (<5%). */
int omega_disk_alert_level(double free_pct);

#endif
