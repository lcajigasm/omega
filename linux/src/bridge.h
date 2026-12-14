#ifndef OMEGA_LINUX_BRIDGE_H
#define OMEGA_LINUX_BRIDGE_H

#include <gio/gio.h>
#include <json-glib/json-glib.h>
#include <stdbool.h>

typedef struct _OmegaBridge OmegaBridge;

/* Called on the GLib main thread when a request finishes.
 * result is owned by the bridge and only valid during the callback; copy or
 * json_node_ref() it if needed beyond the callback. */
typedef void (*OmegaBridgeCallback)(JsonNode *result, const char *error, gpointer user_data);

/* Called on the GLib main thread for push events (name == "omega"). */
typedef void (*OmegaBridgeEventFunc)(const char *name, JsonNode *data, gpointer user_data);

OmegaBridge *omega_bridge_start(const char *bridge_path, bool demo,
                                OmegaBridgeEventFunc on_event, gpointer event_user_data,
                                GError **error);
void omega_bridge_stop(OmegaBridge *b);

/* Resolves omega-gui-bridge: OMEGA_BRIDGE env, sibling of executable, bin/, or PATH. */
char *omega_bridge_resolve_path(void);

/* Calls a guirpc method with a JSON array of params (takes ownership of params_arr,
 * or pass NULL for empty []). */
void omega_bridge_call(OmegaBridge *b, const char *method, JsonArray *params_arr,
                       OmegaBridgeCallback cb, gpointer user_data);

/* Helper: safe string/bool/int/double extraction from JsonObject. */
const char *omega_json_str(JsonObject *obj, const char *key, const char *fallback);
bool        omega_json_bool(JsonObject *obj, const char *key, bool fallback);
gint64      omega_json_int(JsonObject *obj, const char *key, gint64 fallback);
double      omega_json_double(JsonObject *obj, const char *key, double fallback);
JsonArray  *omega_json_arr(JsonObject *obj, const char *key);
JsonObject *omega_json_obj(JsonObject *obj, const char *key);

#endif
