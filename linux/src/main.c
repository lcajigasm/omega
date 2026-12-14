#include "app.h"
#include "framing.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct {
    const char *id;
    const char *title_key;
    const char *fallback;
    const char *icon;
} NavDef;

static const NavDef NAV_ITEMS[] = {
    {"home",      "gui.nav.home",      "Home",      "user-home-symbolic"},
    {"session",   "gui.nav.session",   "Session",   "chat-message-new-symbolic"},
    {"history",   "gui.nav.history",   "History",   "document-open-recent-symbolic"},
    {"tools",     "gui.nav.tools",     "Tools",     "applications-engineering-symbolic"},
    {"skills",    "gui.nav.skills",    "Skills",    "starred-symbolic"},
    {"configure", "gui.nav.configure", "Configure", "preferences-system-symbolic"},
    {"agents",    "gui.nav.agents",    "Agents",    "utilities-system-monitor-symbolic"},
    {"system",    "gui.nav.system",    "System",    "drive-harddisk-symbolic"},
    {"settings",  "gui.nav.settings",  "Settings",  "emblem-system-symbolic"},
};

const char *omega_t(OmegaApp *app, const char *key, const char *fallback) {
    if (app && app->texts) {
        const char *v = g_hash_table_lookup(app->texts, key);
        if (v && *v) return v;
    }
    return fallback ? fallback : key;
}

void omega_toast(OmegaApp *app, const char *msg) {
    if (!app || !app->toast_overlay || !msg || !*msg) return;
    adw_toast_overlay_add_toast(app->toast_overlay, adw_toast_new(msg));
}

void omega_copy_text(OmegaApp *app, const char *text) {
    if (!app || !app->window || !text) return;
    GdkClipboard *cb = gtk_widget_get_clipboard(GTK_WIDGET(app->window));
    gdk_clipboard_set_text(cb, text);
    omega_toast(app, omega_t(app, "gui.copied", "Copied"));
}

void omega_clear_box(GtkWidget *box) {
    if (!box) return;
    GtkWidget *child = gtk_widget_get_first_child(box);
    while (child) {
        GtkWidget *next = gtk_widget_get_next_sibling(child);
        gtk_box_remove(GTK_BOX(box), child);
        child = next;
    }
}

void omega_navigate(OmegaApp *app, const char *view_id) {
    if (!app || !view_id) return;
    g_free(app->current_view);
    app->current_view = g_strdup(view_id);
    gtk_stack_set_visible_child_name(app->stack, view_id);
    for (size_t i = 0; i < G_N_ELEMENTS(NAV_ITEMS); i++) {
        if (strcmp(NAV_ITEMS[i].id, view_id) == 0) {
            adw_navigation_page_set_title(app->content_page,
                omega_t(app, NAV_ITEMS[i].title_key, NAV_ITEMS[i].fallback));
            GtkListBoxRow *row = gtk_list_box_get_row_at_index(app->sidebar, (int)i);
            if (row && gtk_list_box_get_selected_row(app->sidebar) != row) {
                gtk_list_box_select_row(app->sidebar, row);
            }
            break;
        }
    }
    if (strcmp(view_id, "history") == 0) omega_load_history(app);
    else if (strcmp(view_id, "tools") == 0) omega_load_tools(app);
    else if (strcmp(view_id, "skills") == 0) omega_load_skills(app);
    else if (strcmp(view_id, "configure") == 0) omega_load_configure(app);
    else if (strcmp(view_id, "agents") == 0) omega_load_agents(app);
    else if (strcmp(view_id, "system") == 0) omega_load_system(app);
    else if (strcmp(view_id, "settings") == 0) omega_load_settings(app);
}

static void on_monitor_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err || !res || !JSON_NODE_HOLDS_OBJECT(res)) return;
    JsonObject *o = json_node_get_object(res);
    gint64 free_b = omega_json_int(o, "free_bytes", 0);
    gint64 total_b = omega_json_int(o, "total_bytes", 0);
    if (total_b > 0) {
        double used = 1.0 - ((double)free_b / (double)total_b);
        if (used < 0) used = 0;
        if (used > 1) used = 1;
        gtk_progress_bar_set_fraction(GTK_PROGRESS_BAR(app->sidebar_disk_bar), used);
        char fbuf[32];
        omega_format_bytes(free_b, fbuf, sizeof(fbuf));
        g_autofree char *txt = g_strdup_printf("Disk · %s free", fbuf);
        gtk_label_set_text(GTK_LABEL(app->sidebar_disk_label), txt);
        gtk_widget_set_visible(app->sidebar_disk_bar, TRUE);
        gtk_widget_set_visible(app->sidebar_disk_label, TRUE);
    }
}

void omega_refresh_monitor(OmegaApp *app) {
    omega_bridge_call(app->bridge, "Monitor", NULL, on_monitor_loaded, app);
}

static gboolean on_monitor_timer(gpointer user_data) {
    omega_refresh_monitor((OmegaApp *)user_data);
    return G_SOURCE_CONTINUE;
}

static void on_info_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    if (!res || !JSON_NODE_HOLDS_OBJECT(res)) return;
    JsonObject *o = json_node_get_object(res);

    g_hash_table_remove_all(app->texts);
    JsonObject *txts = omega_json_obj(o, "text");
    if (txts) {
        g_autoptr(GList) keys = json_object_get_members(txts);
        for (GList *l = keys; l; l = l->next) {
            const char *k = l->data;
            const char *v = omega_json_str(txts, k, "");
            g_hash_table_insert(app->texts, g_strdup(k), g_strdup(v));
        }
    }

    app->provider_ready = omega_json_bool(o, "ready", false) || omega_json_bool(o, "demo", false);
    const char *prov = omega_json_str(o, "provider", "—");
    const char *ver = omega_json_str(o, "version", "");
    gtk_label_set_text(GTK_LABEL(app->sidebar_provider_label), *prov ? prov : "—");
    g_autofree char *vstr = g_strdup_printf("v%s", ver);
    gtk_label_set_text(GTK_LABEL(app->sidebar_version_label), vstr);

    /* Populate languages combo in Settings */
    JsonArray *langs = omega_json_arr(o, "languages");
    if (langs && app->set_lang_combo) {
        app->updating_settings_ui = true;
        g_ptr_array_set_size(app->lang_codes, 0);
        GtkStringList *sl = gtk_string_list_new(NULL);
        g_ptr_array_add(app->lang_codes, g_strdup("auto"));
        gtk_string_list_append(sl, "Auto");
        const char *cur_lang = omega_json_str(o, "lang", "auto");
        guint sel = 0;
        for (guint i = 0; i < json_array_get_length(langs); i++) {
            JsonObject *lg = json_array_get_object_element(langs, i);
            const char *code = omega_json_str(lg, "code", "");
            const char *name = omega_json_str(lg, "name", code);
            g_ptr_array_add(app->lang_codes, g_strdup(code));
            gtk_string_list_append(sl, name);
            if (strcmp(code, cur_lang) == 0) sel = i + 1;
        }
        adw_combo_row_set_model(ADW_COMBO_ROW(app->set_lang_combo), G_LIST_MODEL(sl));
        adw_combo_row_set_selected(ADW_COMBO_ROW(app->set_lang_combo), sel);
        app->updating_settings_ui = false;
    }

    omega_home_populate(app, o);
    if (!app->provider_ready && app->current_view && strcmp(app->current_view, "home") == 0) {
        omega_navigate(app, "settings");
    }
}

void omega_refresh_info(OmegaApp *app) {
    omega_bridge_call(app->bridge, "Info", NULL, on_info_loaded, app);
}

void omega_refresh_current(OmegaApp *app) {
    omega_refresh_info(app);
    omega_refresh_monitor(app);
    if (app->current_view) omega_navigate(app, app->current_view);
}

static void on_bridge_event(const char *name, JsonNode *data, gpointer user_data) {
    OmegaApp *app = user_data;
    if (!name || strcmp(name, "omega") != 0) return;
    if (!data || !JSON_NODE_HOLDS_OBJECT(data)) return;
    omega_handle_session_event(app, json_node_get_object(data));
}

static void on_sidebar_selected(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    OmegaApp *app = user_data;
    if (!row) return;
    const char *id = g_object_get_data(G_OBJECT(row), "nav-id");
    if (id && (!app->current_view || strcmp(app->current_view, id) != 0)) {
        omega_navigate(app, id);
    }
}

static void on_refresh_clicked(GtkButton *b, gpointer user_data) {
    omega_refresh_current((OmegaApp *)user_data);
}

static void on_quit_response(AdwAlertDialog *dlg, const char *response, gpointer user_data) {
    OmegaApp *app = user_data;
    if (response && strcmp(response, "quit") == 0) {
        app->quitting = true;
        omega_bridge_stop(app->bridge);
        app->bridge = NULL;
        gtk_window_close(GTK_WINDOW(app->window));
    }
}

static gboolean on_close_request(GtkWindow *win, gpointer user_data) {
    OmegaApp *app = user_data;
    if (!app->session_running || app->quitting) {
        omega_bridge_stop(app->bridge);
        app->bridge = NULL;
        return FALSE;
    }
    AdwDialog *dlg = adw_alert_dialog_new(
        "Stop running session?",
        omega_t(app, "gui.quit_ask", "A session is currently running. Closing omega will stop it."));
    adw_alert_dialog_add_responses(ADW_ALERT_DIALOG(dlg),
        "stay", "Keep running",
        "quit", "Stop and quit",
        NULL);
    adw_alert_dialog_set_response_appearance(ADW_ALERT_DIALOG(dlg), "quit", ADW_RESPONSE_DESTRUCTIVE);
    adw_alert_dialog_set_default_response(ADW_ALERT_DIALOG(dlg), "stay");
    g_signal_connect(dlg, "response", G_CALLBACK(on_quit_response), app);
    adw_dialog_present(dlg, GTK_WIDGET(win));
    return TRUE;
}

static void on_activate(GtkApplication *gapp, gpointer user_data) {
    OmegaApp *app = user_data;
    app->window = ADW_APPLICATION_WINDOW(adw_application_window_new(gapp));
    gtk_window_set_title(GTK_WINDOW(app->window), "omega");
    gtk_window_set_default_size(GTK_WINDOW(app->window), 1040, 720);
    g_signal_connect(app->window, "close-request", G_CALLBACK(on_close_request), app);

    app->toast_overlay = ADW_TOAST_OVERLAY(adw_toast_overlay_new());
    adw_application_window_set_content(app->window, GTK_WIDGET(app->toast_overlay));

    app->split_view = ADW_NAVIGATION_SPLIT_VIEW(adw_navigation_split_view_new());
    adw_toast_overlay_set_child(app->toast_overlay, GTK_WIDGET(app->split_view));

    /* Sidebar */
    GtkWidget *side_tb = adw_toolbar_view_new();
    GtkWidget *side_hb = adw_header_bar_new();
    adw_toolbar_view_add_top_bar(ADW_TOOLBAR_VIEW(side_tb), side_hb);

    GtkWidget *side_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    GtkWidget *side_scroll = gtk_scrolled_window_new();
    gtk_widget_set_vexpand(side_scroll, TRUE);
    app->sidebar = GTK_LIST_BOX(gtk_list_box_new());
    gtk_widget_add_css_class(GTK_WIDGET(app->sidebar), "navigation-sidebar");
    g_signal_connect(app->sidebar, "row-selected", G_CALLBACK(on_sidebar_selected), app);

    for (size_t i = 0; i < G_N_ELEMENTS(NAV_ITEMS); i++) {
        GtkWidget *row = gtk_list_box_row_new();
        GtkWidget *hb = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
        gtk_widget_set_margin_top(hb, 6);
        gtk_widget_set_margin_bottom(hb, 6);
        gtk_widget_set_margin_start(hb, 8);
        gtk_widget_set_margin_end(hb, 8);
        GtkWidget *ic = gtk_image_new_from_icon_name(NAV_ITEMS[i].icon);
        GtkWidget *lbl = gtk_label_new(NAV_ITEMS[i].fallback);
        gtk_widget_set_hexpand(lbl, TRUE);
        gtk_label_set_xalign(GTK_LABEL(lbl), 0);
        gtk_box_append(GTK_BOX(hb), ic);
        gtk_box_append(GTK_BOX(hb), lbl);

        if (strcmp(NAV_ITEMS[i].id, "session") == 0) {
            app->badge_session = gtk_label_new("●");
            gtk_widget_add_css_class(app->badge_session, "accent");
            gtk_widget_set_visible(app->badge_session, FALSE);
            gtk_box_append(GTK_BOX(hb), app->badge_session);
        } else if (strcmp(NAV_ITEMS[i].id, "configure") == 0) {
            app->badge_configure = gtk_label_new("");
            gtk_widget_add_css_class(app->badge_configure, "warning");
            gtk_widget_add_css_class(app->badge_configure, "caption");
            gtk_widget_set_visible(app->badge_configure, FALSE);
            gtk_box_append(GTK_BOX(hb), app->badge_configure);
        } else if (strcmp(NAV_ITEMS[i].id, "agents") == 0) {
            app->badge_agents = gtk_label_new("");
            gtk_widget_add_css_class(app->badge_agents, "warning");
            gtk_widget_add_css_class(app->badge_agents, "caption");
            gtk_widget_set_visible(app->badge_agents, FALSE);
            gtk_box_append(GTK_BOX(hb), app->badge_agents);
        }

        gtk_list_box_row_set_child(GTK_LIST_BOX_ROW(row), hb);
        g_object_set_data(G_OBJECT(row), "nav-id", (gpointer)NAV_ITEMS[i].id);
        gtk_list_box_append(app->sidebar, row);
    }
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(side_scroll), GTK_WIDGET(app->sidebar));
    gtk_box_append(GTK_BOX(side_box), side_scroll);

    /* Sidebar footer */
    gtk_box_append(GTK_BOX(side_box), gtk_separator_new(GTK_ORIENTATION_HORIZONTAL));
    GtkWidget *foot = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
    gtk_widget_set_margin_top(foot, 10);
    gtk_widget_set_margin_bottom(foot, 10);
    gtk_widget_set_margin_start(foot, 14);
    gtk_widget_set_margin_end(foot, 14);
    app->sidebar_disk_label = gtk_label_new("");
    gtk_widget_add_css_class(app->sidebar_disk_label, "caption");
    gtk_widget_add_css_class(app->sidebar_disk_label, "dim-label");
    gtk_label_set_xalign(GTK_LABEL(app->sidebar_disk_label), 0);
    gtk_widget_set_visible(app->sidebar_disk_label, FALSE);
    app->sidebar_disk_bar = gtk_progress_bar_new();
    gtk_widget_set_visible(app->sidebar_disk_bar, FALSE);
    app->sidebar_provider_label = gtk_label_new("—");
    gtk_widget_add_css_class(app->sidebar_provider_label, "caption");
    gtk_label_set_xalign(GTK_LABEL(app->sidebar_provider_label), 0);
    app->sidebar_version_label = gtk_label_new("");
    gtk_widget_add_css_class(app->sidebar_version_label, "caption");
    gtk_widget_add_css_class(app->sidebar_version_label, "dim-label");
    gtk_label_set_xalign(GTK_LABEL(app->sidebar_version_label), 0);
    gtk_box_append(GTK_BOX(foot), app->sidebar_disk_label);
    gtk_box_append(GTK_BOX(foot), app->sidebar_disk_bar);
    gtk_box_append(GTK_BOX(foot), app->sidebar_provider_label);
    gtk_box_append(GTK_BOX(foot), app->sidebar_version_label);
    gtk_box_append(GTK_BOX(side_box), foot);

    adw_toolbar_view_set_content(ADW_TOOLBAR_VIEW(side_tb), side_box);
    AdwNavigationPage *side_page = adw_navigation_page_new(side_tb, "omega");
    adw_navigation_split_view_set_sidebar(app->split_view, side_page);

    /* Content pane */
    GtkWidget *content_tb = adw_toolbar_view_new();
    GtkWidget *content_hb = adw_header_bar_new();
    GtkWidget *ref_btn = gtk_button_new_from_icon_name("view-refresh-symbolic");
    gtk_widget_set_tooltip_text(ref_btn, "Refresh");
    g_signal_connect(ref_btn, "clicked", G_CALLBACK(on_refresh_clicked), app);
    adw_header_bar_pack_end(ADW_HEADER_BAR(content_hb), ref_btn);
    adw_toolbar_view_add_top_bar(ADW_TOOLBAR_VIEW(content_tb), content_hb);

    app->stack = GTK_STACK(gtk_stack_new());
    gtk_stack_set_transition_type(app->stack, GTK_STACK_TRANSITION_TYPE_CROSSFADE);
    gtk_stack_add_named(app->stack, omega_build_home_view(app), "home");
    gtk_stack_add_named(app->stack, omega_build_session_view(app), "session");
    gtk_stack_add_named(app->stack, omega_build_history_view(app), "history");
    gtk_stack_add_named(app->stack, omega_build_tools_view(app), "tools");
    gtk_stack_add_named(app->stack, omega_build_skills_view(app), "skills");
    gtk_stack_add_named(app->stack, omega_build_configure_view(app), "configure");
    gtk_stack_add_named(app->stack, omega_build_agents_view(app), "agents");
    gtk_stack_add_named(app->stack, omega_build_system_view(app), "system");
    gtk_stack_add_named(app->stack, omega_build_settings_view(app), "settings");

    adw_toolbar_view_set_content(ADW_TOOLBAR_VIEW(content_tb), GTK_WIDGET(app->stack));
    app->content_page = adw_navigation_page_new(content_tb, "Home");
    adw_navigation_split_view_set_content(app->split_view, app->content_page);

    /* Start bridge */
    g_autofree char *bpath = omega_bridge_resolve_path();
    GError *err = NULL;
    app->bridge = omega_bridge_start(bpath, app->demo, on_bridge_event, app, &err);
    if (!app->bridge) {
        omega_toast(app, err ? err->message : "Could not start omega-gui-bridge");
        g_clear_error(&err);
    } else {
        omega_refresh_info(app);
        omega_refresh_monitor(app);
        omega_load_configure(app);
        omega_load_agents(app);
        g_timeout_add_seconds(60, on_monitor_timer, app);
    }

    omega_navigate(app, "home");
    gtk_window_present(GTK_WINDOW(app->window));
}

int main(int argc, char **argv) {
    OmegaApp *app = g_new0(OmegaApp, 1);
    app->texts = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, g_free);
    for (int i = 1; i < argc; i++) {
        if (strcmp(argv[i], "--demo") == 0) app->demo = true;
    }
    const char *demo_env = g_getenv("OMEGA_DEMO");
    if (demo_env && strcmp(demo_env, "1") == 0) app->demo = true;

    app->adw_app = adw_application_new("io.github.lcajigasm.omega", G_APPLICATION_DEFAULT_FLAGS);
    g_signal_connect(app->adw_app, "activate", G_CALLBACK(on_activate), app);
    int status = g_application_run(G_APPLICATION(app->adw_app), 1, argv);
    omega_bridge_stop(app->bridge);
    g_clear_object(&app->adw_app);
    g_hash_table_unref(app->texts);
    g_free(app->current_view);
    g_free(app);
    return status;
}
