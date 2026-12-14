#include "../src/framing.h"

#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static void test_linebuf(void) {
    OmegaLineBuf b;
    omega_linebuf_init(&b);
    assert(omega_linebuf_pop(&b) == NULL);

    const char *p1 = "{\"kind\":\"res\",\"id\":1}";
    assert(omega_linebuf_append(&b, p1, strlen(p1)));
    assert(omega_linebuf_pop(&b) == NULL);

    const char *p2 = "\r\n{\"kind\":\"event\"}\npartial";
    assert(omega_linebuf_append(&b, p2, strlen(p2)));

    char *l1 = omega_linebuf_pop(&b);
    assert(l1 != NULL);
    assert(strcmp(l1, "{\"kind\":\"res\",\"id\":1}") == 0);
    free(l1);

    char *l2 = omega_linebuf_pop(&b);
    assert(l2 != NULL);
    assert(strcmp(l2, "{\"kind\":\"event\"}") == 0);
    free(l2);

    assert(omega_linebuf_pop(&b) == NULL);
    omega_linebuf_free(&b);
}

static void test_format_bytes(void) {
    char buf[64];
    omega_format_bytes(512, buf, sizeof(buf));
    assert(strcmp(buf, "512 B") == 0);
    omega_format_bytes(1500000, buf, sizeof(buf));
    assert(strcmp(buf, "1.5 MB") == 0);
    omega_format_bytes(2500000000LL, buf, sizeof(buf));
    assert(strcmp(buf, "2.5 GB") == 0);
}

static void test_format_stats(void) {
    char buf[128];
    omega_format_stats(1000, 500, 0.0125, true, 3.5, buf, sizeof(buf));
    assert(strstr(buf, "1500 tok") != NULL);
    assert(strstr(buf, "$0.0125") != NULL);
    assert(strstr(buf, "3.5s") != NULL);
}

static void test_disk_alert(void) {
    assert(omega_disk_alert_level(25.0) == 0);
    assert(omega_disk_alert_level(14.9) == 1);
    assert(omega_disk_alert_level(4.9) == 2);
}

int main(void) {
    test_linebuf();
    test_format_bytes();
    test_format_stats();
    test_disk_alert();
    printf("linux framing tests passed\n");
    return 0;
}
