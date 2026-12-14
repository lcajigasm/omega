#include "app.h"
#include "framing.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

/* ---- System View (Doctor, DiskTree, Steps, Routines, Notes) ---- */

static void on_check_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    omega_clear_box(app->sys_check_group);
    if (!res || !JSON_NODE_HOLDS_OBJECT(res)) return;
    JsonObject *o = json_node_get_object(res);
    bool ok = omega_json_bool(o, "ok", false);
    GtkWidget *hdr = gtk_label_new(ok ? "✓ System check passed" : "⚠ Issues found");
    gtk_widget_add_css_class(hdr, "heading");
    gtk_widget_add_css_class(hdr, ok ? "success" : "warning");
    gtk_label_set_xalign(GTK_LABEL(hdr), 0);
    gtk_box_append(GTK_BOX(app->sys_check_group), hdr);

    JsonArray *lines = omega_json_arr(o, "lines");
    if (lines) {
        GString *sb = g_string_new("");
        for (guint i = 0; i < json_array_get_length(lines); i++) {
            const char *l = json_array_get_string_element(lines, i);
            if (l) {
                g_string_append(sb, l);
                g_string_append_c(sb, '\n');
            }
        }
        GtkWidget *lbl = gtk_label_new(sb->str);
        gtk_widget_add_css_class(lbl, "monospace");
        gtk_widget_add_css_class(lbl, "caption");
        gtk_label_set_xalign(GTK_LABEL(lbl), 0);
        gtk_label_set_wrap(GTK_LABEL(lbl), TRUE);
        gtk_label_set_selectable(GTK_LABEL(lbl), TRUE);
        gtk_box_append(GTK_BOX(app->sys_check_group), lbl);
        g_string_free(sb, TRUE);
    }
}

static void on_run_check_clicked(GtkButton *b, gpointer user_data) {
    OmegaApp *app = user_data;
    omega_bridge_call(app->bridge, "Check", NULL, on_check_loaded, app);
}

static void on_folder_picked(GObject *src, GAsyncResult *res, gpointer user_data) {
    OmegaApp *app = user_data;
    g_autoptr(GFile) f = gtk_file_dialog_select_folder_finish(GTK_FILE_DIALOG(src), res, NULL);
    if (!f) return;
    g_autofree char *path = g_file_get_path(f);
    if (path) {
        gtk_editable_set_text(GTK_EDITABLE(app->sys_disk_entry), path);
    }
}

static void on_disk_browse(GtkButton *b, gpointer user_data) {
    OmegaApp *app = user_data;
    GtkFileDialog *dlg = gtk_file_dialog_new();
    gtk_file_dialog_set_title(dlg, "Select folder to scan");
    gtk_file_dialog_select_folder(dlg, GTK_WINDOW(app->window), NULL, on_folder_picked, app);
    g_object_unref(dlg);
}

static void update_disk_trash_btn(OmegaApp *app) {
    guint n = g_hash_table_size(app->sys_disk_selected);
    g_autofree char *lbl = g_strdup_printf("Move to Trash (%u)", n);
    gtk_button_set_label(GTK_BUTTON(app->sys_disk_trash_btn), lbl);
    gtk_widget_set_sensitive(app->sys_disk_trash_btn, n > 0);
}

static void on_disk_entry_toggled(GtkCheckButton *chk, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *path = g_object_get_data(G_OBJECT(chk), "disk-path");
    if (!path) return;
    if (gtk_check_button_get_active(chk)) {
        g_hash_table_insert(app->sys_disk_selected, g_strdup(path), GINT_TO_POINTER(1));
    } else {
        g_hash_table_remove(app->sys_disk_selected, path);
    }
    update_disk_trash_btn(app);
}

static void on_disk_scan_done(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    omega_clear_box(app->sys_disk_rows);
    g_hash_table_remove_all(app->sys_disk_selected);
    update_disk_trash_btn(app);
    if (!res || !JSON_NODE_HOLDS_OBJECT(res)) return;
    JsonObject *o = json_node_get_object(res);
    JsonArray *entries = omega_json_arr(o, "entries");
    if (!entries) return;
    guint n = json_array_get_length(entries);
    gint64 max_sz = 1;
    for (guint i = 0; i < n; i++) {
        JsonObject *e = json_array_get_object_element(entries, i);
        gint64 sz = omega_json_int(e, "size", 0);
        if (sz > max_sz) max_sz = sz;
    }
    for (guint i = 0; i < n; i++) {
        JsonObject *e = json_array_get_object_element(entries, i);
        const char *path = omega_json_str(e, "path", "");
        const char *name = omega_json_str(e, "name", path);
        gint64 sz = omega_json_int(e, "size", 0);
        bool trashable = omega_json_bool(e, "trashable", false);

        GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
        if (trashable) {
            GtkWidget *chk = gtk_check_button_new();
            g_object_set_data_full(G_OBJECT(chk), "disk-path", g_strdup(path), g_free);
            g_signal_connect(chk, "toggled", G_CALLBACK(on_disk_entry_toggled), app);
            gtk_box_append(GTK_BOX(row), chk);
        } else {
            GtkWidget *ic = gtk_image_new_from_icon_name("changes-prevent-symbolic");
            gtk_box_append(GTK_BOX(row), ic);
        }

        GtkWidget *col = gtk_box_new(GTK_ORIENTATION_VERTICAL, 3);
        gtk_widget_set_hexpand(col, TRUE);
        GtkWidget *top = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
        GtkWidget *nl = gtk_label_new(name);
        gtk_widget_set_hexpand(nl, TRUE);
        gtk_label_set_xalign(GTK_LABEL(nl), 0);
        gtk_label_set_ellipsize(GTK_LABEL(nl), PANGO_ELLIPSIZE_MIDDLE);
        char sbuf[32];
        omega_format_bytes(sz, sbuf, sizeof(sbuf));
        GtkWidget *sl = gtk_label_new(sbuf);
        gtk_widget_add_css_class(sl, "caption");
        gtk_widget_add_css_class(sl, "dim-label");
        gtk_box_append(GTK_BOX(top), nl);
        gtk_box_append(GTK_BOX(top), sl);
        GtkWidget *bar = gtk_progress_bar_new();
        gtk_progress_bar_set_fraction(GTK_PROGRESS_BAR(bar), (double)sz / (double)max_sz);
        gtk_box_append(GTK_BOX(col), top);
        gtk_box_append(GTK_BOX(col), bar);
        gtk_box_append(GTK_BOX(row), col);
        gtk_box_append(GTK_BOX(app->sys_disk_rows), row);
    }
}

static void on_disk_scan_clicked(GtkWidget *w, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *folder = gtk_editable_get_text(GTK_EDITABLE(app->sys_disk_entry));
    bool all = gtk_check_button_get_active(GTK_CHECK_BUTTON(app->sys_disk_all));
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, folder ? folder : "");
    json_array_add_int_element(p, 2);
    json_array_add_int_element(p, 40);
    json_array_add_boolean_element(p, all);
    omega_bridge_call(app->bridge, "DiskTree", p, on_disk_scan_done, app);
}

static void on_disk_trash_done(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    GString *sb = g_string_new("");
    if (res && JSON_NODE_HOLDS_ARRAY(res)) {
        JsonArray *arr = json_node_get_array(res);
        for (guint i = 0; i < json_array_get_length(arr); i++) {
            JsonObject *o = json_array_get_object_element(arr, i);
            g_string_append_printf(sb, "%s %s: %s\n",
                omega_json_bool(o, "ok", false) ? "✓" : "✗",
                omega_json_str(o, "path", ""),
                omega_json_str(o, "detail", ""));
        }
    }
    gtk_label_set_text(GTK_LABEL(app->sys_disk_result), sb->str);
    gtk_widget_set_visible(app->sys_disk_result, sb->len > 0);
    g_string_free(sb, TRUE);
    if (!gtk_check_button_get_active(GTK_CHECK_BUTTON(app->sys_disk_dry))) {
        on_disk_scan_clicked(NULL, app);
        omega_refresh_monitor(app);
    }
}

static void on_disk_trash_clicked(GtkButton *b, gpointer user_data) {
    OmegaApp *app = user_data;
    if (g_hash_table_size(app->sys_disk_selected) == 0) return;
    JsonArray *paths = json_array_new();
    GHashTableIter iter;
    gpointer k, v;
    g_hash_table_iter_init(&iter, app->sys_disk_selected);
    while (g_hash_table_iter_next(&iter, &k, &v)) {
        json_array_add_string_element(paths, (const char *)k);
    }
    bool dry = gtk_check_button_get_active(GTK_CHECK_BUTTON(app->sys_disk_dry));
    JsonArray *p = json_array_new();
    json_array_add_array_element(p, paths);
    json_array_add_boolean_element(p, dry);
    omega_bridge_call(app->bridge, "DiskTreeTrash", p, on_disk_trash_done, app);
}

static void on_step_toggled(GObject *row, GParamSpec *pspec, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *id = g_object_get_data(row, "step-id");
    if (!id) return;
    bool active = adw_switch_row_get_active(ADW_SWITCH_ROW(row));
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, id);
    json_array_add_boolean_element(p, !active);
    omega_bridge_call(app->bridge, "SkipStep", p, NULL, NULL);
}

static void on_steps_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) return;
    omega_clear_box(app->sys_steps_group);
    if (!res || !JSON_NODE_HOLDS_ARRAY(res)) return;
    JsonArray *arr = json_node_get_array(res);
    GtkWidget *lb = gtk_list_box_new();
    gtk_widget_add_css_class(lb, "boxed-list");
    gtk_list_box_set_selection_mode(GTK_LIST_BOX(lb), GTK_SELECTION_NONE);
    for (guint i = 0; i < json_array_get_length(arr); i++) {
        JsonObject *s = json_array_get_object_element(arr, i);
        const char *id = omega_json_str(s, "id", "");
        GtkWidget *row = adw_switch_row_new();
        adw_preferences_row_set_title(ADW_PREFERENCES_ROW(row), omega_json_str(s, "name", id));
        g_autofree char *sub = g_strdup_printf("%s · %s",
            omega_json_str(s, "category", ""), omega_json_str(s, "risk", ""));
        adw_action_row_set_subtitle(ADW_ACTION_ROW(row), sub);
        adw_switch_row_set_active(ADW_SWITCH_ROW(row), !omega_json_bool(s, "skipped", false));
        g_object_set_data_full(G_OBJECT(row), "step-id", g_strdup(id), g_free);
        g_signal_connect(row, "notify::active", G_CALLBACK(on_step_toggled), app);
        gtk_list_box_append(GTK_LIST_BOX(lb), row);
    }
    gtk_box_append(GTK_BOX(app->sys_steps_group), lb);
}

static void on_routines_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) return;
    omega_clear_box(app->sys_routines_group);
    if (!res || !JSON_NODE_HOLDS_OBJECT(res)) return;
    JsonObject *o = json_node_get_object(res);
    JsonArray *arr = omega_json_arr(o, "routines");
    if (!arr || json_array_get_length(arr) == 0) {
        GtkWidget *lbl = gtk_label_new("No custom routines configured yet. Use `omega custom` to create one.");
        gtk_widget_add_css_class(lbl, "dim-label");
        gtk_label_set_xalign(GTK_LABEL(lbl), 0);
        gtk_box_append(GTK_BOX(app->sys_routines_group), lbl);
        return;
    }
    GtkWidget *lb = gtk_list_box_new();
    gtk_widget_add_css_class(lb, "boxed-list");
    gtk_list_box_set_selection_mode(GTK_LIST_BOX(lb), GTK_SELECTION_NONE);
    for (guint i = 0; i < json_array_get_length(arr); i++) {
        JsonObject *r = json_array_get_object_element(arr, i);
        GtkWidget *row = adw_action_row_new();
        adw_preferences_row_set_title(ADW_PREFERENCES_ROW(row), omega_json_str(r, "name", ""));
        JsonArray *st = omega_json_arr(r, "steps");
        g_autofree char *sub = g_strdup_printf("%u steps · %s",
            st ? json_array_get_length(st) : 0, omega_json_str(r, "options", "every day"));
        adw_action_row_set_subtitle(ADW_ACTION_ROW(row), sub);
        gtk_list_box_append(GTK_LIST_BOX(lb), row);
    }
    gtk_box_append(GTK_BOX(app->sys_routines_group), lb);
}

static void on_notes_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) return;
    const char *txt = (res && JSON_NODE_HOLDS_VALUE(res)) ? json_node_get_string(res) : "";
    GtkTextBuffer *buf = gtk_text_view_get_buffer(GTK_TEXT_VIEW(app->sys_notes_view));
    gtk_text_buffer_set_text(buf, (txt && *txt) ? txt : "(No notes recorded yet)", -1);
}

static void on_clear_notes(GtkButton *b, gpointer user_data) {
    OmegaApp *app = user_data;
    omega_bridge_call(app->bridge, "ClearNotes", NULL, NULL, NULL);
    GtkTextBuffer *buf = gtk_text_view_get_buffer(GTK_TEXT_VIEW(app->sys_notes_view));
    gtk_text_buffer_set_text(buf, "(No notes recorded yet)", -1);
    omega_toast(app, "Notes cleared");
}

GtkWidget *omega_build_system_view(OmegaApp *app) {
    app->sys_disk_selected = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, NULL);
    GtkWidget *page = adw_preferences_page_new();

    GtkWidget *cg = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(cg), "System check");
    GtkWidget *cbtn = gtk_button_new_with_label("Run check");
    gtk_widget_add_css_class(cbtn, "suggested-action");
    g_signal_connect(cbtn, "clicked", G_CALLBACK(on_run_check_clicked), app);
    adw_preferences_group_set_header_suffix(ADW_PREFERENCES_GROUP(cg), cbtn);
    app->sys_check_group = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(cg), app->sys_check_group);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(cg));

    GtkWidget *dg = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(dg), "Disk usage scanner");
    GtkWidget *dbar = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    app->sys_disk_entry = gtk_entry_new();
    gtk_widget_set_hexpand(app->sys_disk_entry, TRUE);
    gtk_entry_set_placeholder_text(GTK_ENTRY(app->sys_disk_entry), "Folder (default: Home)");
    g_signal_connect(app->sys_disk_entry, "activate", G_CALLBACK(on_disk_scan_clicked), app);
    GtkWidget *brw = gtk_button_new_with_label("Browse…");
    g_signal_connect(brw, "clicked", G_CALLBACK(on_disk_browse), app);
    GtkWidget *scn = gtk_button_new_with_label("Scan");
    gtk_widget_add_css_class(scn, "suggested-action");
    g_signal_connect(scn, "clicked", G_CALLBACK(on_disk_scan_clicked), app);
    gtk_box_append(GTK_BOX(dbar), app->sys_disk_entry);
    gtk_box_append(GTK_BOX(dbar), brw);
    gtk_box_append(GTK_BOX(dbar), scn);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(dg), dbar);

    GtkWidget *dopts = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
    gtk_widget_set_margin_top(dopts, 8);
    app->sys_disk_all = gtk_check_button_new_with_label("Include caches & heavy directories");
    app->sys_disk_dry = gtk_check_button_new_with_label("Dry run");
    app->sys_disk_trash_btn = gtk_button_new_with_label("Move to Trash (0)");
    gtk_widget_add_css_class(app->sys_disk_trash_btn, "destructive-action");
    gtk_widget_set_sensitive(app->sys_disk_trash_btn, FALSE);
    g_signal_connect(app->sys_disk_trash_btn, "clicked", G_CALLBACK(on_disk_trash_clicked), app);
    gtk_box_append(GTK_BOX(dopts), app->sys_disk_all);
    gtk_box_append(GTK_BOX(dopts), app->sys_disk_dry);
    gtk_box_append(GTK_BOX(dopts), app->sys_disk_trash_btn);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(dg), dopts);

    app->sys_disk_rows = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
    gtk_widget_set_margin_top(app->sys_disk_rows, 10);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(dg), app->sys_disk_rows);

    app->sys_disk_result = gtk_label_new("");
    gtk_widget_add_css_class(app->sys_disk_result, "monospace");
    gtk_widget_add_css_class(app->sys_disk_result, "caption");
    gtk_label_set_xalign(GTK_LABEL(app->sys_disk_result), 0);
    gtk_label_set_wrap(GTK_LABEL(app->sys_disk_result), TRUE);
    gtk_widget_set_visible(app->sys_disk_result, FALSE);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(dg), app->sys_disk_result);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(dg));

    GtkWidget *rg = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(rg), "Routines");
    app->sys_routines_group = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(rg), app->sys_routines_group);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(rg));

    GtkWidget *sg = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(sg), "Maintenance steps");
    app->sys_steps_group = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(sg), app->sys_steps_group);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(sg));

    GtkWidget *ng = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(ng), "Notes");
    GtkWidget *clr = gtk_button_new_with_label("Clear notes");
    gtk_widget_add_css_class(clr, "destructive-action");
    g_signal_connect(clr, "clicked", G_CALLBACK(on_clear_notes), app);
    adw_preferences_group_set_header_suffix(ADW_PREFERENCES_GROUP(ng), clr);
    app->sys_notes_view = gtk_text_view_new();
    gtk_text_view_set_editable(GTK_TEXT_VIEW(app->sys_notes_view), FALSE);
    gtk_text_view_set_monospace(GTK_TEXT_VIEW(app->sys_notes_view), TRUE);
    gtk_text_view_set_wrap_mode(GTK_TEXT_VIEW(app->sys_notes_view), GTK_WRAP_WORD_CHAR);
    gtk_widget_set_size_request(app->sys_notes_view, -1, 100);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(ng), app->sys_notes_view);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(ng));

    return page;
}

void omega_load_system(OmegaApp *app) {
    omega_bridge_call(app->bridge, "Check", NULL, on_check_loaded, app);
    omega_bridge_call(app->bridge, "Steps", NULL, on_steps_loaded, app);
    omega_bridge_call(app->bridge, "Routines", NULL, on_routines_loaded, app);
    omega_bridge_call(app->bridge, "Notes", NULL, on_notes_loaded, app);
}

/* ---- Settings View (AdwPreferencesPage) ---- */

static void on_setting_saved(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    omega_toast(app, "Saved");
    omega_refresh_info(app);
}

static void send_setting(OmegaApp *app, const char *key, const char *val) {
    if (app->updating_settings_ui) return;
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, key);
    json_array_add_string_element(p, val);
    omega_bridge_call(app->bridge, "SetSetting", p, on_setting_saved, app);
}

static void on_save_setup_done(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    gtk_editable_set_text(GTK_EDITABLE(app->set_key_entry), "");
    omega_toast(app, "Provider saved");
    omega_refresh_info(app);
    omega_load_settings(app);
}

static void on_save_setup_clicked(GtkButton *b, gpointer user_data) {
    OmegaApp *app = user_data;
    guint idx = adw_combo_row_get_selected(ADW_COMBO_ROW(app->set_provider_combo));
    if (!app->provider_names || idx >= app->provider_names->len) return;
    const char *prov = g_ptr_array_index(app->provider_names, idx);
    const char *key = gtk_editable_get_text(GTK_EDITABLE(app->set_key_entry));
    const char *url = gtk_editable_get_text(GTK_EDITABLE(app->set_url_entry));
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, prov);
    json_array_add_string_element(p, key ? key : "");
    json_array_add_string_element(p, url ? url : "");
    omega_bridge_call(app->bridge, "SaveSetup", p, on_save_setup_done, app);
}

static void on_model_changed(GObject *row, GParamSpec *pspec, gpointer user_data) {
    OmegaApp *app = user_data;
    if (app->updating_settings_ui) return;
    guint idx = adw_combo_row_get_selected(ADW_COMBO_ROW(row));
    if (!app->model_ids || idx >= app->model_ids->len) return;
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, g_ptr_array_index(app->model_ids, idx));
    omega_bridge_call(app->bridge, "SetModel", p, on_setting_saved, app);
}

static void on_model_custom_apply(GtkButton *b, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *m = gtk_editable_get_text(GTK_EDITABLE(app->set_model_custom));
    if (!m || !*m) return;
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, m);
    omega_bridge_call(app->bridge, "SetModel", p, on_setting_saved, app);
}

static void on_lang_changed(GObject *row, GParamSpec *pspec, gpointer user_data) {
    OmegaApp *app = user_data;
    if (app->updating_settings_ui) return;
    guint idx = adw_combo_row_get_selected(ADW_COMBO_ROW(row));
    if (app->lang_codes && idx < app->lang_codes->len) {
        send_setting(app, "language", g_ptr_array_index(app->lang_codes, idx));
    }
}

static void on_approval_changed(GObject *row, GParamSpec *pspec, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *vals[] = {"dangerous", "all", "never"};
    guint idx = adw_combo_row_get_selected(ADW_COMBO_ROW(row));
    if (idx < 3) send_setting(app, "approval", vals[idx]);
}

static void on_effort_changed(GObject *row, GParamSpec *pspec, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *vals[] = {"", "low", "medium", "high", "xhigh", "max"};
    guint idx = adw_combo_row_get_selected(ADW_COMBO_ROW(row));
    if (idx < 6) send_setting(app, "effort", vals[idx]);
}

static void on_timeout_changed(GObject *row, GParamSpec *pspec, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *vals[] = {"30s", "1m", "2m", "5m", "10m", "15m"};
    guint idx = adw_combo_row_get_selected(ADW_COMBO_ROW(row));
    if (idx < 6) send_setting(app, "command_timeout", vals[idx]);
}

static void on_catalog_changed(GObject *row, GParamSpec *pspec, gpointer user_data) {
    OmegaApp *app = user_data;
    bool on = adw_switch_row_get_active(ADW_SWITCH_ROW(row));
    send_setting(app, "model_catalog", on ? "live" : "off");
}

GtkWidget *omega_build_settings_view(OmegaApp *app) {
    app->provider_names = g_ptr_array_new_with_free_func(g_free);
    app->model_ids = g_ptr_array_new_with_free_func(g_free);
    app->lang_codes = g_ptr_array_new_with_free_func(g_free);

    GtkWidget *page = adw_preferences_page_new();

    GtkWidget *pg = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(pg), "AI Provider");
    app->set_provider_combo = adw_combo_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(app->set_provider_combo), "Provider");
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(pg), app->set_provider_combo);

    app->set_key_entry = adw_password_entry_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(app->set_key_entry), "API Key");
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(pg), app->set_key_entry);

    app->set_url_entry = adw_entry_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(app->set_url_entry), "Base URL (optional)");
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(pg), app->set_url_entry);

    GtkWidget *save_btn = gtk_button_new_with_label("Save provider");
    gtk_widget_add_css_class(save_btn, "suggested-action");
    gtk_widget_set_halign(save_btn, GTK_ALIGN_START);
    gtk_widget_set_margin_top(save_btn, 8);
    g_signal_connect(save_btn, "clicked", G_CALLBACK(on_save_setup_clicked), app);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(pg), save_btn);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(pg));

    GtkWidget *mg = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(mg), "Model");
    app->set_model_combo = adw_combo_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(app->set_model_combo), "Selected model");
    g_signal_connect(app->set_model_combo, "notify::selected", G_CALLBACK(on_model_changed), app);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(mg), app->set_model_combo);

    app->set_model_custom = adw_entry_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(app->set_model_custom), "Custom model ID");
    GtkWidget *mbtn = gtk_button_new_with_label("Apply");
    gtk_widget_set_valign(mbtn, GTK_ALIGN_CENTER);
    g_signal_connect(mbtn, "clicked", G_CALLBACK(on_model_custom_apply), app);
    adw_entry_row_add_suffix(ADW_ENTRY_ROW(app->set_model_custom), mbtn);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(mg), app->set_model_custom);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(mg));

    GtkWidget *gg = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(gg), "General");

    app->set_lang_combo = adw_combo_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(app->set_lang_combo), "Language");
    g_signal_connect(app->set_lang_combo, "notify::selected", G_CALLBACK(on_lang_changed), app);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(gg), app->set_lang_combo);

    const char *app_opts[] = {"Dangerous", "All", "Never", NULL};
    app->set_approval_combo = adw_combo_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(app->set_approval_combo), "Approval");
    adw_combo_row_set_model(ADW_COMBO_ROW(app->set_approval_combo), G_LIST_MODEL(gtk_string_list_new(app_opts)));
    g_signal_connect(app->set_approval_combo, "notify::selected", G_CALLBACK(on_approval_changed), app);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(gg), app->set_approval_combo);

    const char *eff_opts[] = {"Default", "Low", "Medium", "High", "XHigh", "Max", NULL};
    app->set_effort_combo = adw_combo_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(app->set_effort_combo), "Reasoning effort");
    adw_combo_row_set_model(ADW_COMBO_ROW(app->set_effort_combo), G_LIST_MODEL(gtk_string_list_new(eff_opts)));
    g_signal_connect(app->set_effort_combo, "notify::selected", G_CALLBACK(on_effort_changed), app);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(gg), app->set_effort_combo);

    const char *to_opts[] = {"30s", "1m", "2m", "5m", "10m", "15m", NULL};
    app->set_timeout_combo = adw_combo_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(app->set_timeout_combo), "Command timeout");
    adw_combo_row_set_model(ADW_COMBO_ROW(app->set_timeout_combo), G_LIST_MODEL(gtk_string_list_new(to_opts)));
    g_signal_connect(app->set_timeout_combo, "notify::selected", G_CALLBACK(on_timeout_changed), app);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(gg), app->set_timeout_combo);

    app->set_catalog_switch = adw_switch_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(app->set_catalog_switch), "Download public model catalog");
    g_signal_connect(app->set_catalog_switch, "notify::active", G_CALLBACK(on_catalog_changed), app);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(gg), app->set_catalog_switch);

    app->set_config_path = adw_action_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(app->set_config_path), "Config file");
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(gg), app->set_config_path);

    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(gg));
    return page;
}

static void on_providers_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err || !res || !JSON_NODE_HOLDS_ARRAY(res)) return;
    app->updating_settings_ui = true;
    g_ptr_array_set_size(app->provider_names, 0);
    JsonArray *arr = json_node_get_array(res);
    GtkStringList *sl = gtk_string_list_new(NULL);
    guint sel = 0;
    for (guint i = 0; i < json_array_get_length(arr); i++) {
        JsonObject *p = json_array_get_object_element(arr, i);
        const char *name = omega_json_str(p, "name", "");
        const char *lbl = omega_json_str(p, "label", name);
        bool cur = omega_json_bool(p, "current", false);
        g_ptr_array_add(app->provider_names, g_strdup(name));
        g_autofree char *disp = cur ? g_strdup_printf("%s ★", lbl) : g_strdup(lbl);
        gtk_string_list_append(sl, disp);
        if (cur) {
            sel = i;
            const char *url = omega_json_str(p, "baseURL", omega_json_str(p, "defaultURL", ""));
            gtk_editable_set_text(GTK_EDITABLE(app->set_url_entry), url);
        }
    }
    adw_combo_row_set_model(ADW_COMBO_ROW(app->set_provider_combo), G_LIST_MODEL(sl));
    adw_combo_row_set_selected(ADW_COMBO_ROW(app->set_provider_combo), sel);
    app->updating_settings_ui = false;
}

static void on_models_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err || !res || !JSON_NODE_HOLDS_ARRAY(res)) return;
    app->updating_settings_ui = true;
    g_ptr_array_set_size(app->model_ids, 0);
    JsonArray *arr = json_node_get_array(res);
    GtkStringList *sl = gtk_string_list_new(NULL);
    for (guint i = 0; i < json_array_get_length(arr); i++) {
        JsonObject *m = json_array_get_object_element(arr, i);
        const char *id = omega_json_str(m, "id", "");
        const char *lbl = omega_json_str(m, "label", id);
        g_ptr_array_add(app->model_ids, g_strdup(id));
        gtk_string_list_append(sl, lbl);
    }
    adw_combo_row_set_model(ADW_COMBO_ROW(app->set_model_combo), G_LIST_MODEL(sl));
    app->updating_settings_ui = false;
}

static void on_settings_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err || !res || !JSON_NODE_HOLDS_OBJECT(res)) return;
    app->updating_settings_ui = true;
    JsonObject *o = json_node_get_object(res);
    const char *appr = omega_json_str(o, "approval", "dangerous");
    if (strcmp(appr, "all") == 0) adw_combo_row_set_selected(ADW_COMBO_ROW(app->set_approval_combo), 1);
    else if (strcmp(appr, "never") == 0) adw_combo_row_set_selected(ADW_COMBO_ROW(app->set_approval_combo), 2);
    else adw_combo_row_set_selected(ADW_COMBO_ROW(app->set_approval_combo), 0);

    const char *eff = omega_json_str(o, "effort", "");
    const char *effs[] = {"", "low", "medium", "high", "xhigh", "max"};
    for (guint i = 0; i < 6; i++) {
        if (strcmp(eff, effs[i]) == 0) adw_combo_row_set_selected(ADW_COMBO_ROW(app->set_effort_combo), i);
    }

    const char *to = omega_json_str(o, "timeout", "2m");
    const char *tos[] = {"30s", "1m", "2m", "5m", "10m", "15m"};
    for (guint i = 0; i < 6; i++) {
        if (strcmp(to, tos[i]) == 0) adw_combo_row_set_selected(ADW_COMBO_ROW(app->set_timeout_combo), i);
    }

    adw_switch_row_set_active(ADW_SWITCH_ROW(app->set_catalog_switch), omega_json_bool(o, "catalog", true));
    adw_action_row_set_subtitle(ADW_ACTION_ROW(app->set_config_path), omega_json_str(o, "path", ""));
    app->updating_settings_ui = false;
}

void omega_load_settings(OmegaApp *app) {
    omega_bridge_call(app->bridge, "Settings", NULL, on_settings_loaded, app);
    omega_bridge_call(app->bridge, "Providers", NULL, on_providers_loaded, app);
    omega_bridge_call(app->bridge, "Models", NULL, on_models_loaded, app);
}
