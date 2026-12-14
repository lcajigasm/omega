#define _POSIX_C_SOURCE 200809L
#include "bridge.h"
#include "framing.h"

#include <stdlib.h>
#include <string.h>
#include <unistd.h>

typedef struct {
    OmegaBridgeCallback cb;
    gpointer            user_data;
} PendingCall;

struct _OmegaBridge {
    GSubprocess      *proc;
    GOutputStream    *stdin_stream;
    GInputStream     *stdout_stream;
    GCancellable     *cancellable;
    OmegaLineBuf      buf;
    guint8            chunk[8192];
    int               next_id;
    GHashTable       *pending; /* int -> PendingCall* */
    OmegaBridgeEventFunc on_event;
    gpointer             event_user_data;
};

static void fail_all_pending(OmegaBridge *b, const char *msg) {
    if (!b || !b->pending) return;
    GHashTableIter iter;
    gpointer k, v;
    GPtrArray *calls = g_ptr_array_new();
    g_hash_table_iter_init(&iter, b->pending);
    while (g_hash_table_iter_next(&iter, &k, &v)) {
        g_ptr_array_add(calls, v);
        g_hash_table_iter_steal(&iter);
    }
    for (guint i = 0; i < calls->len; i++) {
        PendingCall *pc = g_ptr_array_index(calls, i);
        if (pc->cb) pc->cb(NULL, msg, pc->user_data);
        g_free(pc);
    }
    g_ptr_array_unref(calls);
}

static void handle_line(OmegaBridge *b, const char *line) {
    if (!line || !*line) return;
    g_autoptr(JsonParser) parser = json_parser_new();
    if (!json_parser_load_from_data(parser, line, -1, NULL)) return;
    JsonNode *root = json_parser_get_root(parser);
    if (!root || !JSON_NODE_HOLDS_OBJECT(root)) return;
    JsonObject *obj = json_node_get_object(root);
    const char *kind = omega_json_str(obj, "kind", "");

    if (strcmp(kind, "res") == 0) {
        int id = (int)omega_json_int(obj, "id", 0);
        PendingCall *pc = g_hash_table_lookup(b->pending, GINT_TO_POINTER(id));
        if (!pc) return;
        g_hash_table_steal(b->pending, GINT_TO_POINTER(id));
        const char *err = omega_json_str(obj, "error", "");
        JsonNode *res = json_object_has_member(obj, "result")
            ? json_object_get_member(obj, "result")
            : NULL;
        if (pc->cb) {
            pc->cb(res, (err && *err) ? err : NULL, pc->user_data);
        }
        g_free(pc);
    } else if (strcmp(kind, "event") == 0) {
        if (!b->on_event) return;
        const char *name = omega_json_str(obj, "name", "");
        JsonNode *data = json_object_has_member(obj, "data")
            ? json_object_get_member(obj, "data")
            : NULL;
        b->on_event(name, data, b->event_user_data);
    }
}

static void schedule_read(OmegaBridge *b);

static void on_read_ready(GObject *src, GAsyncResult *res, gpointer user_data) {
    OmegaBridge *b = user_data;
    GError *err = NULL;
    gssize n = g_input_stream_read_finish(G_INPUT_STREAM(src), res, &err);
    if (n <= 0) {
        const char *msg = err ? err->message : "bridge closed";
        fail_all_pending(b, msg);
        g_clear_error(&err);
        return;
    }
    omega_linebuf_append(&b->buf, (const char *)b->chunk, (size_t)n);
    char *line = NULL;
    while ((line = omega_linebuf_pop(&b->buf)) != NULL) {
        handle_line(b, line);
        free(line);
    }
    schedule_read(b);
}

static void schedule_read(OmegaBridge *b) {
    g_input_stream_read_async(b->stdout_stream, b->chunk, sizeof(b->chunk),
                              G_PRIORITY_DEFAULT, b->cancellable,
                              on_read_ready, b);
}

char *omega_bridge_resolve_path(void) {
    const char *env = g_getenv("OMEGA_BRIDGE");
    if (env && *env && g_file_test(env, G_FILE_TEST_IS_EXECUTABLE)) {
        return g_strdup(env);
    }
    char exe_buf[4096];
    ssize_t n = readlink("/proc/self/exe", exe_buf, sizeof(exe_buf) - 1);
    if (n > 0) {
        exe_buf[n] = '\0';
        g_autofree char *dir = g_path_get_dirname(exe_buf);
        char *sib = g_build_filename(dir, "omega-gui-bridge", NULL);
        if (g_file_test(sib, G_FILE_TEST_IS_EXECUTABLE)) return sib;
        g_free(sib);
    }
    g_autofree char *cwd = g_get_current_dir();
    char *dir = g_strdup(cwd);
    for (int i = 0; i < 6 && dir; i++) {
        char *cand = g_build_filename(dir, "bin", "omega-gui-bridge", NULL);
        if (g_file_test(cand, G_FILE_TEST_IS_EXECUTABLE)) {
            g_free(dir);
            return cand;
        }
        g_free(cand);
        char *parent = g_path_get_dirname(dir);
        if (strcmp(parent, dir) == 0) {
            g_free(parent);
            break;
        }
        g_free(dir);
        dir = parent;
    }
    g_free(dir);
    char *in_path = g_find_program_in_path("omega-gui-bridge");
    return in_path ? in_path : g_strdup("omega-gui-bridge");
}

OmegaBridge *omega_bridge_start(const char *bridge_path, bool demo,
                                OmegaBridgeEventFunc on_event, gpointer event_user_data,
                                GError **error) {
    GSubprocessFlags flags = G_SUBPROCESS_FLAGS_STDIN_PIPE | G_SUBPROCESS_FLAGS_STDOUT_PIPE;
    GSubprocess *proc = demo
        ? g_subprocess_new(flags, error, bridge_path, "--demo", NULL)
        : g_subprocess_new(flags, error, bridge_path, NULL);
    if (!proc) return NULL;

    OmegaBridge *b = g_new0(OmegaBridge, 1);
    b->proc = proc;
    b->stdin_stream = g_subprocess_get_stdin_pipe(proc);
    b->stdout_stream = g_subprocess_get_stdout_pipe(proc);
    b->cancellable = g_cancellable_new();
    omega_linebuf_init(&b->buf);
    b->next_id = 1;
    b->pending = g_hash_table_new(g_direct_hash, g_direct_equal);
    b->on_event = on_event;
    b->event_user_data = event_user_data;

    schedule_read(b);
    return b;
}

void omega_bridge_stop(OmegaBridge *b) {
    if (!b) return;
    g_cancellable_cancel(b->cancellable);
    fail_all_pending(b, "bridge stopped");
    if (b->stdin_stream) {
        g_output_stream_close(b->stdin_stream, NULL, NULL);
    }
    if (b->proc) {
        g_subprocess_force_exit(b->proc);
        g_clear_object(&b->proc);
    }
    g_clear_object(&b->cancellable);
    g_clear_pointer(&b->pending, g_hash_table_unref);
    omega_linebuf_free(&b->buf);
    g_free(b);
}

void omega_bridge_call(OmegaBridge *b, const char *method, JsonArray *params_arr,
                       OmegaBridgeCallback cb, gpointer user_data) {
    if (!b || !b->stdin_stream) {
        if (params_arr) json_array_unref(params_arr);
        if (cb) cb(NULL, "bridge not running", user_data);
        return;
    }
    int id = b->next_id++;
    JsonObject *req = json_object_new();
    json_object_set_string_member(req, "kind", "req");
    json_object_set_int_member(req, "id", id);
    json_object_set_string_member(req, "method", method);
    json_object_set_array_member(req, "params", params_arr ? params_arr : json_array_new());

    JsonNode *root = json_node_new(JSON_NODE_OBJECT);
    json_node_take_object(root, req);

    g_autoptr(JsonGenerator) gen = json_generator_new();
    json_generator_set_root(gen, root);
    gsize len = 0;
    g_autofree char *json = json_generator_to_data(gen, &len);
    json_node_unref(root);

    g_autofree char *line = g_strconcat(json, "\n", NULL);

    if (cb) {
        PendingCall *pc = g_new0(PendingCall, 1);
        pc->cb = cb;
        pc->user_data = user_data;
        g_hash_table_insert(b->pending, GINT_TO_POINTER(id), pc);
    }

    GError *err = NULL;
    gsize written = 0;
    if (!g_output_stream_write_all(b->stdin_stream, line, strlen(line), &written, NULL, &err)) {
        PendingCall *pc = g_hash_table_lookup(b->pending, GINT_TO_POINTER(id));
        if (pc) {
            g_hash_table_steal(b->pending, GINT_TO_POINTER(id));
            if (pc->cb) pc->cb(NULL, err ? err->message : "write failed", pc->user_data);
            g_free(pc);
        }
        g_clear_error(&err);
    }
}

const char *omega_json_str(JsonObject *obj, const char *key, const char *fallback) {
    if (!obj || !json_object_has_member(obj, key)) return fallback;
    JsonNode *n = json_object_get_member(obj, key);
    if (!n || JSON_NODE_HOLDS_NULL(n)) return fallback;
    const char *s = json_node_get_string(n);
    return s ? s : fallback;
}

bool omega_json_bool(JsonObject *obj, const char *key, bool fallback) {
    if (!obj || !json_object_has_member(obj, key)) return fallback;
    JsonNode *n = json_object_get_member(obj, key);
    if (!n || JSON_NODE_HOLDS_NULL(n)) return fallback;
    return json_node_get_boolean(n);
}

gint64 omega_json_int(JsonObject *obj, const char *key, gint64 fallback) {
    if (!obj || !json_object_has_member(obj, key)) return fallback;
    JsonNode *n = json_object_get_member(obj, key);
    if (!n || JSON_NODE_HOLDS_NULL(n)) return fallback;
    return json_node_get_int(n);
}

double omega_json_double(JsonObject *obj, const char *key, double fallback) {
    if (!obj || !json_object_has_member(obj, key)) return fallback;
    JsonNode *n = json_object_get_member(obj, key);
    if (!n || JSON_NODE_HOLDS_NULL(n)) return fallback;
    return json_node_get_double(n);
}

JsonArray *omega_json_arr(JsonObject *obj, const char *key) {
    if (!obj || !json_object_has_member(obj, key)) return NULL;
    JsonNode *n = json_object_get_member(obj, key);
    if (!n || !JSON_NODE_HOLDS_ARRAY(n)) return NULL;
    return json_node_get_array(n);
}

JsonObject *omega_json_obj(JsonObject *obj, const char *key) {
    if (!obj || !json_object_has_member(obj, key)) return NULL;
    JsonNode *n = json_object_get_member(obj, key);
    if (!n || !JSON_NODE_HOLDS_OBJECT(n)) return NULL;
    return json_node_get_object(n);
}
