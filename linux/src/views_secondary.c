#include "app.h"
#include "framing.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

/* ---- History View ---- */

static void on_run_text_done(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) {
        omega_toast(app, err);
        return;
    }
    const char *txt = (res && JSON_NODE_HOLDS_VALUE(res)) ? json_node_get_string(res) : "";
    g_free(app->history_current_text);
    app->history_current_text = g_strdup(txt ? txt : "");
    GtkTextBuffer *buf = gtk_text_view_get_buffer(GTK_TEXT_VIEW(app->history_text_view));
    gtk_text_buffer_set_text(buf, app->history_current_text, -1);
    gtk_widget_set_sensitive(app->history_copy_btn, *app->history_current_text != '\0');
}

static void on_history_row_selected(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    OmegaApp *app = user_data;
    if (!row) return;
    const char *name = g_object_get_data(G_OBJECT(row), "run-name");
    const char *title = g_object_get_data(G_OBJECT(row), "run-title");
    if (!name) return;
    gtk_label_set_text(GTK_LABEL(app->history_title), (title && *title) ? title : name);
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, name);
    omega_bridge_call(app->bridge, "RunText", p, on_run_text_done, app);
}

static void on_history_copy(GtkButton *btn, gpointer user_data) {
    OmegaApp *app = user_data;
    if (app->history_current_text && *app->history_current_text) {
        omega_copy_text(app, app->history_current_text);
    }
}

static gboolean history_filter_func(GtkListBoxRow *row, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *q = gtk_editable_get_text(GTK_EDITABLE(app->history_search));
    if (!q || !*q) return TRUE;
    const char *hay = g_object_get_data(G_OBJECT(row), "search-text");
    if (!hay) return TRUE;
    g_autofree char *ql = g_utf8_strdown(q, -1);
    g_autofree char *hl = g_utf8_strdown(hay, -1);
    return strstr(hl, ql) != NULL;
}

static void on_history_search_changed(GtkSearchEntry *entry, gpointer user_data) {
    OmegaApp *app = user_data;
    gtk_list_box_invalidate_filter(GTK_LIST_BOX(app->history_list));
}

GtkWidget *omega_build_history_view(OmegaApp *app) {
    GtkWidget *paned = gtk_paned_new(GTK_ORIENTATION_HORIZONTAL);
    gtk_paned_set_position(GTK_PANED(paned), 280);

    GtkWidget *left = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    app->history_search = gtk_search_entry_new();
    gtk_widget_set_margin_top(app->history_search, 8);
    gtk_widget_set_margin_start(app->history_search, 8);
    gtk_widget_set_margin_end(app->history_search, 8);
    g_signal_connect(app->history_search, "search-changed", G_CALLBACK(on_history_search_changed), app);
    gtk_box_append(GTK_BOX(left), app->history_search);

    GtkWidget *lscroll = gtk_scrolled_window_new();
    gtk_widget_set_vexpand(lscroll, TRUE);
    app->history_list = gtk_list_box_new();
    gtk_widget_add_css_class(app->history_list, "navigation-sidebar");
    gtk_list_box_set_filter_func(GTK_LIST_BOX(app->history_list), history_filter_func, app, NULL);
    g_signal_connect(app->history_list, "row-selected", G_CALLBACK(on_history_row_selected), app);
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(lscroll), app->history_list);
    gtk_box_append(GTK_BOX(left), lscroll);
    gtk_paned_set_start_child(GTK_PANED(paned), left);

    GtkWidget *right = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    GtkWidget *rbar = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    gtk_widget_set_margin_top(rbar, 10);
    gtk_widget_set_margin_bottom(rbar, 10);
    gtk_widget_set_margin_start(rbar, 14);
    gtk_widget_set_margin_end(rbar, 14);
    app->history_title = gtk_label_new("Select a run");
    gtk_widget_add_css_class(app->history_title, "heading");
    gtk_widget_set_hexpand(app->history_title, TRUE);
    gtk_label_set_xalign(GTK_LABEL(app->history_title), 0);
    app->history_copy_btn = gtk_button_new_with_label("Copy");
    gtk_widget_set_sensitive(app->history_copy_btn, FALSE);
    g_signal_connect(app->history_copy_btn, "clicked", G_CALLBACK(on_history_copy), app);
    gtk_box_append(GTK_BOX(rbar), app->history_title);
    gtk_box_append(GTK_BOX(rbar), app->history_copy_btn);
    gtk_box_append(GTK_BOX(right), rbar);
    gtk_box_append(GTK_BOX(right), gtk_separator_new(GTK_ORIENTATION_HORIZONTAL));

    GtkWidget *rscroll = gtk_scrolled_window_new();
    gtk_widget_set_vexpand(rscroll, TRUE);
    app->history_text_view = gtk_text_view_new();
    gtk_text_view_set_editable(GTK_TEXT_VIEW(app->history_text_view), FALSE);
    gtk_text_view_set_wrap_mode(GTK_TEXT_VIEW(app->history_text_view), GTK_WRAP_WORD_CHAR);
    gtk_text_view_set_monospace(GTK_TEXT_VIEW(app->history_text_view), TRUE);
    gtk_text_view_set_left_margin(GTK_TEXT_VIEW(app->history_text_view), 14);
    gtk_text_view_set_right_margin(GTK_TEXT_VIEW(app->history_text_view), 14);
    gtk_text_view_set_top_margin(GTK_TEXT_VIEW(app->history_text_view), 12);
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(rscroll), app->history_text_view);
    gtk_box_append(GTK_BOX(right), rscroll);
    gtk_paned_set_end_child(GTK_PANED(paned), right);

    return paned;
}

static void on_runs_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    GtkWidget *child = gtk_widget_get_first_child(app->history_list);
    while (child) {
        GtkWidget *next = gtk_widget_get_next_sibling(child);
        gtk_list_box_remove(GTK_LIST_BOX(app->history_list), child);
        child = next;
    }
    if (!res || !JSON_NODE_HOLDS_ARRAY(res)) return;
    JsonArray *arr = json_node_get_array(res);
    guint n = json_array_get_length(arr);
    for (guint i = 0; i < n; i++) {
        JsonObject *o = json_array_get_object_element(arr, i);
        if (!o) continue;
        const char *name = omega_json_str(o, "name", "");
        const char *title = omega_json_str(o, "title", "");
        const char *ago = omega_json_str(o, "ago", omega_json_str(o, "time", ""));
        GtkWidget *row = gtk_list_box_row_new();
        GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 2);
        gtk_widget_set_margin_top(box, 6);
        gtk_widget_set_margin_bottom(box, 6);
        gtk_widget_set_margin_start(box, 8);
        gtk_widget_set_margin_end(box, 8);
        GtkWidget *l1 = gtk_label_new(*title ? title : name);
        gtk_label_set_xalign(GTK_LABEL(l1), 0);
        gtk_label_set_ellipsize(GTK_LABEL(l1), PANGO_ELLIPSIZE_END);
        GtkWidget *l2 = gtk_label_new(ago);
        gtk_widget_add_css_class(l2, "caption");
        gtk_widget_add_css_class(l2, "dim-label");
        gtk_label_set_xalign(GTK_LABEL(l2), 0);
        gtk_box_append(GTK_BOX(box), l1);
        gtk_box_append(GTK_BOX(box), l2);
        gtk_list_box_row_set_child(GTK_LIST_BOX_ROW(row), box);
        g_object_set_data_full(G_OBJECT(row), "run-name", g_strdup(name), g_free);
        g_object_set_data_full(G_OBJECT(row), "run-title", g_strdup(title), g_free);
        g_object_set_data_full(G_OBJECT(row), "search-text", g_strdup_printf("%s %s %s", name, title, ago), g_free);
        gtk_list_box_append(GTK_LIST_BOX(app->history_list), row);
    }
}

void omega_load_history(OmegaApp *app) {
    omega_bridge_call(app->bridge, "Runs", NULL, on_runs_loaded, app);
}

/* ---- Tools View ---- */

static void on_tool_run_done(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    gtk_spinner_stop(GTK_SPINNER(app->tools_spinner));
    gtk_widget_set_visible(app->tools_run_btn, TRUE);
    gtk_widget_set_visible(app->tools_stop_btn, FALSE);
    const char *out = err ? err : ((res && JSON_NODE_HOLDS_VALUE(res)) ? json_node_get_string(res) : "");
    g_free(app->tools_current_out);
    app->tools_current_out = g_strdup(out ? out : "");
    GtkTextBuffer *buf = gtk_text_view_get_buffer(GTK_TEXT_VIEW(app->tools_out_view));
    gtk_text_buffer_set_text(buf, app->tools_current_out, -1);
    gtk_widget_set_sensitive(app->tools_copy_btn, *app->tools_current_out != '\0');
}

static void on_tool_run_clicked(GtkWidget *w, gpointer user_data) {
    OmegaApp *app = user_data;
    if (!app->selected_tool_id) return;
    const char *arg = gtk_editable_get_text(GTK_EDITABLE(app->tools_arg_entry));
    gtk_spinner_start(GTK_SPINNER(app->tools_spinner));
    gtk_widget_set_visible(app->tools_run_btn, FALSE);
    gtk_widget_set_visible(app->tools_stop_btn, TRUE);
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, app->selected_tool_id);
    json_array_add_string_element(p, arg ? arg : "");
    omega_bridge_call(app->bridge, "RunTool", p, on_tool_run_done, app);
}

static void on_tool_stop_clicked(GtkButton *btn, gpointer user_data) {
    OmegaApp *app = user_data;
    omega_bridge_call(app->bridge, "StopTool", NULL, NULL, NULL);
}

static void on_tool_copy_clicked(GtkButton *btn, gpointer user_data) {
    OmegaApp *app = user_data;
    if (app->tools_current_out && *app->tools_current_out) {
        omega_copy_text(app, app->tools_current_out);
    }
}

static void on_tool_selected(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    OmegaApp *app = user_data;
    if (!row) return;
    g_free(app->selected_tool_id);
    app->selected_tool_id = g_strdup(g_object_get_data(G_OBJECT(row), "tool-id"));
    const char *title = g_object_get_data(G_OBJECT(row), "tool-title");
    const char *cmd = g_object_get_data(G_OBJECT(row), "tool-cmd");
    const char *arg = g_object_get_data(G_OBJECT(row), "tool-arg");
    const char *def = g_object_get_data(G_OBJECT(row), "tool-default");
    gtk_label_set_text(GTK_LABEL(app->tools_title), title ? title : app->selected_tool_id);
    gtk_label_set_text(GTK_LABEL(app->tools_cmd), cmd ? cmd : "");
    bool has_arg = arg && *arg;
    gtk_widget_set_visible(app->tools_arg_entry, has_arg);
    if (has_arg) {
        gtk_entry_set_placeholder_text(GTK_ENTRY(app->tools_arg_entry), arg);
        gtk_editable_set_text(GTK_EDITABLE(app->tools_arg_entry), def ? def : "");
    }
    gtk_widget_set_sensitive(app->tools_run_btn, TRUE);
}

static gboolean tools_filter_func(GtkListBoxRow *row, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *q = gtk_editable_get_text(GTK_EDITABLE(app->tools_search));
    if (!q || !*q) return TRUE;
    const char *hay = g_object_get_data(G_OBJECT(row), "search-text");
    if (!hay) return TRUE;
    g_autofree char *ql = g_utf8_strdown(q, -1);
    g_autofree char *hl = g_utf8_strdown(hay, -1);
    return strstr(hl, ql) != NULL;
}

static void on_tools_search_changed(GtkSearchEntry *entry, gpointer user_data) {
    OmegaApp *app = user_data;
    gtk_list_box_invalidate_filter(GTK_LIST_BOX(app->tools_list));
}

GtkWidget *omega_build_tools_view(OmegaApp *app) {
    GtkWidget *paned = gtk_paned_new(GTK_ORIENTATION_HORIZONTAL);
    gtk_paned_set_position(GTK_PANED(paned), 280);

    GtkWidget *left = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    app->tools_search = gtk_search_entry_new();
    gtk_widget_set_margin_top(app->tools_search, 8);
    gtk_widget_set_margin_start(app->tools_search, 8);
    gtk_widget_set_margin_end(app->tools_search, 8);
    g_signal_connect(app->tools_search, "search-changed", G_CALLBACK(on_tools_search_changed), app);
    gtk_box_append(GTK_BOX(left), app->tools_search);

    GtkWidget *lscroll = gtk_scrolled_window_new();
    gtk_widget_set_vexpand(lscroll, TRUE);
    app->tools_list = gtk_list_box_new();
    gtk_widget_add_css_class(app->tools_list, "navigation-sidebar");
    gtk_list_box_set_filter_func(GTK_LIST_BOX(app->tools_list), tools_filter_func, app, NULL);
    g_signal_connect(app->tools_list, "row-selected", G_CALLBACK(on_tool_selected), app);
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(lscroll), app->tools_list);
    gtk_box_append(GTK_BOX(left), lscroll);
    gtk_paned_set_start_child(GTK_PANED(paned), left);

    GtkWidget *right = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    GtkWidget *top = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
    gtk_widget_set_margin_top(top, 12);
    gtk_widget_set_margin_bottom(top, 12);
    gtk_widget_set_margin_start(top, 14);
    gtk_widget_set_margin_end(top, 14);

    GtkWidget *hrow = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    app->tools_title = gtk_label_new("Select a tool");
    gtk_widget_add_css_class(app->tools_title, "title-3");
    gtk_widget_set_hexpand(app->tools_title, TRUE);
    gtk_label_set_xalign(GTK_LABEL(app->tools_title), 0);
    app->tools_copy_btn = gtk_button_new_with_label("Copy");
    gtk_widget_set_sensitive(app->tools_copy_btn, FALSE);
    g_signal_connect(app->tools_copy_btn, "clicked", G_CALLBACK(on_tool_copy_clicked), app);
    gtk_box_append(GTK_BOX(hrow), app->tools_title);
    gtk_box_append(GTK_BOX(hrow), app->tools_copy_btn);
    gtk_box_append(GTK_BOX(top), hrow);

    app->tools_cmd = gtk_label_new("");
    gtk_widget_add_css_class(app->tools_cmd, "monospace");
    gtk_widget_add_css_class(app->tools_cmd, "caption");
    gtk_widget_add_css_class(app->tools_cmd, "dim-label");
    gtk_label_set_xalign(GTK_LABEL(app->tools_cmd), 0);
    gtk_label_set_selectable(GTK_LABEL(app->tools_cmd), TRUE);
    gtk_box_append(GTK_BOX(top), app->tools_cmd);

    GtkWidget *run_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    app->tools_arg_entry = gtk_entry_new();
    gtk_widget_set_hexpand(app->tools_arg_entry, TRUE);
    gtk_widget_set_visible(app->tools_arg_entry, FALSE);
    g_signal_connect(app->tools_arg_entry, "activate", G_CALLBACK(on_tool_run_clicked), app);
    app->tools_spinner = gtk_spinner_new();
    app->tools_run_btn = gtk_button_new_with_label("Run");
    gtk_widget_add_css_class(app->tools_run_btn, "suggested-action");
    gtk_widget_set_sensitive(app->tools_run_btn, FALSE);
    g_signal_connect(app->tools_run_btn, "clicked", G_CALLBACK(on_tool_run_clicked), app);
    app->tools_stop_btn = gtk_button_new_with_label("Stop");
    gtk_widget_add_css_class(app->tools_stop_btn, "destructive-action");
    gtk_widget_set_visible(app->tools_stop_btn, FALSE);
    g_signal_connect(app->tools_stop_btn, "clicked", G_CALLBACK(on_tool_stop_clicked), app);
    gtk_box_append(GTK_BOX(run_row), app->tools_arg_entry);
    gtk_box_append(GTK_BOX(run_row), app->tools_spinner);
    gtk_box_append(GTK_BOX(run_row), app->tools_run_btn);
    gtk_box_append(GTK_BOX(run_row), app->tools_stop_btn);
    gtk_box_append(GTK_BOX(top), run_row);
    gtk_box_append(GTK_BOX(right), top);
    gtk_box_append(GTK_BOX(right), gtk_separator_new(GTK_ORIENTATION_HORIZONTAL));

    GtkWidget *oscroll = gtk_scrolled_window_new();
    gtk_widget_set_vexpand(oscroll, TRUE);
    app->tools_out_view = gtk_text_view_new();
    gtk_text_view_set_editable(GTK_TEXT_VIEW(app->tools_out_view), FALSE);
    gtk_text_view_set_monospace(GTK_TEXT_VIEW(app->tools_out_view), TRUE);
    gtk_text_view_set_wrap_mode(GTK_TEXT_VIEW(app->tools_out_view), GTK_WRAP_WORD_CHAR);
    gtk_text_view_set_left_margin(GTK_TEXT_VIEW(app->tools_out_view), 14);
    gtk_text_view_set_top_margin(GTK_TEXT_VIEW(app->tools_out_view), 12);
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(oscroll), app->tools_out_view);
    gtk_box_append(GTK_BOX(right), oscroll);
    gtk_paned_set_end_child(GTK_PANED(paned), right);

    return paned;
}

static void on_tools_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    GtkWidget *child = gtk_widget_get_first_child(app->tools_list);
    while (child) {
        GtkWidget *next = gtk_widget_get_next_sibling(child);
        gtk_list_box_remove(GTK_LIST_BOX(app->tools_list), child);
        child = next;
    }
    if (!res || !JSON_NODE_HOLDS_ARRAY(res)) return;
    JsonArray *arr = json_node_get_array(res);
    guint n = json_array_get_length(arr);
    for (guint i = 0; i < n; i++) {
        JsonObject *o = json_array_get_object_element(arr, i);
        if (!o) continue;
        const char *id = omega_json_str(o, "id", "");
        const char *title = omega_json_str(o, "title", id);
        const char *detail = omega_json_str(o, "detail", "");
        const char *group = omega_json_str(o, "group", "");
        GtkWidget *row = gtk_list_box_row_new();
        GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 2);
        gtk_widget_set_margin_top(box, 6);
        gtk_widget_set_margin_bottom(box, 6);
        gtk_widget_set_margin_start(box, 8);
        gtk_widget_set_margin_end(box, 8);
        GtkWidget *l1 = gtk_label_new(title);
        gtk_label_set_xalign(GTK_LABEL(l1), 0);
        GtkWidget *l2 = gtk_label_new(detail);
        gtk_widget_add_css_class(l2, "caption");
        gtk_widget_add_css_class(l2, "dim-label");
        gtk_label_set_xalign(GTK_LABEL(l2), 0);
        gtk_label_set_ellipsize(GTK_LABEL(l2), PANGO_ELLIPSIZE_END);
        gtk_box_append(GTK_BOX(box), l1);
        gtk_box_append(GTK_BOX(box), l2);
        gtk_list_box_row_set_child(GTK_LIST_BOX_ROW(row), box);
        g_object_set_data_full(G_OBJECT(row), "tool-id", g_strdup(id), g_free);
        g_object_set_data_full(G_OBJECT(row), "tool-title", g_strdup(title), g_free);
        g_object_set_data_full(G_OBJECT(row), "tool-cmd", g_strdup(omega_json_str(o, "command", "")), g_free);
        g_object_set_data_full(G_OBJECT(row), "tool-arg", g_strdup(omega_json_str(o, "arg", "")), g_free);
        g_object_set_data_full(G_OBJECT(row), "tool-default", g_strdup(omega_json_str(o, "default", "")), g_free);
        g_object_set_data_full(G_OBJECT(row), "search-text", g_strdup_printf("%s %s %s %s", id, title, detail, group), g_free);
        gtk_list_box_append(GTK_LIST_BOX(app->tools_list), row);
    }
}

void omega_load_tools(OmegaApp *app) {
    omega_bridge_call(app->bridge, "Tools", NULL, on_tools_loaded, app);
}

/* ---- Skills, Configure, Agents (libadwaita PreferencesPages) ---- */

static void on_skill_act_done(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    const char *out = (res && JSON_NODE_HOLDS_VALUE(res)) ? json_node_get_string(res) : "";
    gtk_label_set_text(GTK_LABEL(app->skills_out_label), out ? out : "");
    gtk_widget_set_visible(app->skills_out_label, out && *out);
    omega_load_skills(app);
}

static void run_skill_action(OmegaApp *app, const char *act, const char *name, const char *arg) {
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, act);
    json_array_add_string_element(p, name ? name : "");
    json_array_add_string_element(p, arg ? arg : "");
    omega_bridge_call(app->bridge, "SkillAction", p, on_skill_act_done, app);
}

static void on_skill_install(GtkWidget *w, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *src = gtk_editable_get_text(GTK_EDITABLE(app->skills_install_entry));
    if (!src || !*src) return;
    g_autofree char *s = g_strdup(src);
    gtk_editable_set_text(GTK_EDITABLE(app->skills_install_entry), "");
    run_skill_action(app, "install", "", s);
}

static void on_skill_sync_all(GtkButton *b, gpointer u) { run_skill_action((OmegaApp *)u, "sync", "", ""); }
static void on_skill_update_all(GtkButton *b, gpointer u) { run_skill_action((OmegaApp *)u, "update", "", ""); }

static void on_skill_row_action(GtkButton *btn, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *act = g_object_get_data(G_OBJECT(btn), "skill-act");
    const char *name = g_object_get_data(G_OBJECT(btn), "skill-name");
    if (act && name) run_skill_action(app, act, name, "");
}

GtkWidget *omega_build_skills_view(OmegaApp *app) {
    GtkWidget *page = adw_preferences_page_new();

    GtkWidget *inst_grp = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(inst_grp), "Install & Sync");
    GtkWidget *ibox = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    app->skills_install_entry = gtk_entry_new();
    gtk_widget_set_hexpand(app->skills_install_entry, TRUE);
    gtk_entry_set_placeholder_text(GTK_ENTRY(app->skills_install_entry), "owner/repo, git URL, or folder");
    g_signal_connect(app->skills_install_entry, "activate", G_CALLBACK(on_skill_install), app);
    GtkWidget *ibtn = gtk_button_new_with_label("Install");
    gtk_widget_add_css_class(ibtn, "suggested-action");
    g_signal_connect(ibtn, "clicked", G_CALLBACK(on_skill_install), app);
    GtkWidget *sbtn = gtk_button_new_with_label("Sync all");
    g_signal_connect(sbtn, "clicked", G_CALLBACK(on_skill_sync_all), app);
    GtkWidget *ubtn = gtk_button_new_with_label("Update all");
    g_signal_connect(ubtn, "clicked", G_CALLBACK(on_skill_update_all), app);
    gtk_box_append(GTK_BOX(ibox), app->skills_install_entry);
    gtk_box_append(GTK_BOX(ibox), ibtn);
    gtk_box_append(GTK_BOX(ibox), sbtn);
    gtk_box_append(GTK_BOX(ibox), ubtn);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(inst_grp), ibox);

    app->skills_out_label = gtk_label_new("");
    gtk_widget_add_css_class(app->skills_out_label, "monospace");
    gtk_widget_add_css_class(app->skills_out_label, "caption");
    gtk_label_set_xalign(GTK_LABEL(app->skills_out_label), 0);
    gtk_label_set_wrap(GTK_LABEL(app->skills_out_label), TRUE);
    gtk_label_set_selectable(GTK_LABEL(app->skills_out_label), TRUE);
    gtk_widget_set_visible(app->skills_out_label, FALSE);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(inst_grp), app->skills_out_label);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(inst_grp));

    app->skills_agents_group = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    GtkWidget *ag_grp = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(ag_grp), "Coding agents");
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(ag_grp), app->skills_agents_group);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(ag_grp));

    app->skills_list_group = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    GtkWidget *sk_grp = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(sk_grp), "Installed skills");
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(sk_grp), app->skills_list_group);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(sk_grp));

    return page;
}

static void on_skills_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    omega_clear_box(app->skills_agents_group);
    omega_clear_box(app->skills_list_group);
    if (!res || !JSON_NODE_HOLDS_OBJECT(res)) return;
    JsonObject *o = json_node_get_object(res);

    JsonArray *agents = omega_json_arr(o, "agents");
    if (agents) {
        GtkWidget *lb = gtk_list_box_new();
        gtk_widget_add_css_class(lb, "boxed-list");
        gtk_list_box_set_selection_mode(GTK_LIST_BOX(lb), GTK_SELECTION_NONE);
        for (guint i = 0; i < json_array_get_length(agents); i++) {
            JsonObject *a = json_array_get_object_element(agents, i);
            GtkWidget *row = adw_action_row_new();
            adw_preferences_row_set_title(ADW_PREFERENCES_ROW(row), omega_json_str(a, "name", ""));
            g_autofree char *sub = g_strdup_printf("%lld skills · %s",
                (long long)omega_json_int(a, "skills", 0),
                omega_json_bool(a, "installed", false) ? "installed" : "missing");
            adw_action_row_set_subtitle(ADW_ACTION_ROW(row), sub);
            gtk_list_box_append(GTK_LIST_BOX(lb), row);
        }
        gtk_box_append(GTK_BOX(app->skills_agents_group), lb);
    }

    JsonArray *skills = omega_json_arr(o, "skills");
    if (skills) {
        GtkWidget *lb = gtk_list_box_new();
        gtk_widget_add_css_class(lb, "boxed-list");
        gtk_list_box_set_selection_mode(GTK_LIST_BOX(lb), GTK_SELECTION_NONE);
        for (guint i = 0; i < json_array_get_length(skills); i++) {
            JsonObject *s = json_array_get_object_element(skills, i);
            const char *name = omega_json_str(s, "name", "");
            GtkWidget *row = adw_action_row_new();
            adw_preferences_row_set_title(ADW_PREFERENCES_ROW(row), name);
            adw_action_row_set_subtitle(ADW_ACTION_ROW(row), omega_json_str(s, "description", ""));
            GtkWidget *btns = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
            gtk_widget_set_valign(btns, GTK_ALIGN_CENTER);
            const char *acts[] = {"sync", "update", "remove"};
            const char *lbls[] = {"Sync", "Update", "Remove"};
            for (int k = 0; k < 3; k++) {
                GtkWidget *b = gtk_button_new_with_label(lbls[k]);
                if (k == 2) gtk_widget_add_css_class(b, "destructive-action");
                g_object_set_data(G_OBJECT(b), "skill-act", (gpointer)acts[k]);
                g_object_set_data_full(G_OBJECT(b), "skill-name", g_strdup(name), g_free);
                g_signal_connect(b, "clicked", G_CALLBACK(on_skill_row_action), app);
                gtk_box_append(GTK_BOX(btns), b);
            }
            adw_action_row_add_suffix(ADW_ACTION_ROW(row), btns);
            gtk_list_box_append(GTK_LIST_BOX(lb), row);
        }
        gtk_box_append(GTK_BOX(app->skills_list_group), lb);
    }
}

void omega_load_skills(OmegaApp *app) {
    omega_bridge_call(app->bridge, "Skills", NULL, on_skills_loaded, app);
}

/* ---- Configure View ---- */

static void on_cfg_action_done(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    const char *out = (res && JSON_NODE_HOLDS_VALUE(res)) ? json_node_get_string(res) : "";
    gtk_label_set_text(GTK_LABEL(app->cfg_out_label), out ? out : "");
    gtk_widget_set_visible(app->cfg_out_label, out && *out);
    omega_load_configure(app);
}

static void on_cfg_apply_clicked(GtkButton *btn, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *id = g_object_get_data(G_OBJECT(btn), "cfg-id");
    const char *val = g_object_get_data(G_OBJECT(btn), "cfg-val");
    if (!id) return;
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, id);
    json_array_add_string_element(p, val ? val : "");
    omega_bridge_call(app->bridge, "ConfigureApply", p, on_cfg_action_done, app);
}

static void on_cfg_enforce_clicked(GtkButton *btn, gpointer user_data) {
    OmegaApp *app = user_data;
    omega_bridge_call(app->bridge, "ConfigureEnforce", NULL, on_cfg_action_done, app);
}

GtkWidget *omega_build_configure_view(OmegaApp *app) {
    GtkWidget *page = adw_preferences_page_new();

    GtkWidget *act_grp = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(act_grp), "Disk budgets & assistants");
    GtkWidget *btns = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    GtkWidget *all_btn = gtk_button_new_with_label("Apply all");
    gtk_widget_add_css_class(all_btn, "suggested-action");
    g_object_set_data(G_OBJECT(all_btn), "cfg-id", "all");
    g_signal_connect(all_btn, "clicked", G_CALLBACK(on_cfg_apply_clicked), app);
    GtkWidget *enf_btn = gtk_button_new_with_label("Enforce budgets");
    g_signal_connect(enf_btn, "clicked", G_CALLBACK(on_cfg_enforce_clicked), app);
    gtk_box_append(GTK_BOX(btns), all_btn);
    gtk_box_append(GTK_BOX(btns), enf_btn);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(act_grp), btns);

    app->cfg_out_label = gtk_label_new("");
    gtk_widget_add_css_class(app->cfg_out_label, "monospace");
    gtk_widget_add_css_class(app->cfg_out_label, "caption");
    gtk_label_set_xalign(GTK_LABEL(app->cfg_out_label), 0);
    gtk_label_set_wrap(GTK_LABEL(app->cfg_out_label), TRUE);
    gtk_widget_set_visible(app->cfg_out_label, FALSE);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(act_grp), app->cfg_out_label);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(act_grp));

    app->cfg_disk_group = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    GtkWidget *dg = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(dg), "Disk limits");
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(dg), app->cfg_disk_group);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(dg));

    app->cfg_tools_group = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    GtkWidget *tg = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(tg), "Installed tools");
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(tg), app->cfg_tools_group);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(tg));

    return page;
}

static GtkWidget *make_cfg_check_row(OmegaApp *app, JsonObject *c) {
    GtkWidget *row = adw_action_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(row), omega_json_str(c, "title", ""));
    g_autofree char *sub = g_strdup_printf("Now: %s · Recommended: %s",
        omega_json_str(c, "current", "—"), omega_json_str(c, "recommended", "—"));
    adw_action_row_set_subtitle(ADW_ACTION_ROW(row), sub);
    bool ok = omega_json_bool(c, "ok", false);
    const char *blocked = omega_json_str(c, "blocked", "");
    if (!ok && !*blocked) {
        GtkWidget *b = gtk_button_new_with_label("Apply");
        gtk_widget_set_valign(b, GTK_ALIGN_CENTER);
        g_object_set_data_full(G_OBJECT(b), "cfg-id", g_strdup(omega_json_str(c, "id", "")), g_free);
        g_signal_connect(b, "clicked", G_CALLBACK(on_cfg_apply_clicked), app);
        adw_action_row_add_suffix(ADW_ACTION_ROW(row), b);
    } else {
        GtkWidget *ic = gtk_image_new_from_icon_name(ok ? "emblem-ok-symbolic" : "dialog-warning-symbolic");
        adw_action_row_add_suffix(ADW_ACTION_ROW(row), ic);
    }
    return row;
}

static void on_configure_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    omega_clear_box(app->cfg_disk_group);
    omega_clear_box(app->cfg_tools_group);
    if (!res || !JSON_NODE_HOLDS_OBJECT(res)) return;
    JsonObject *o = json_node_get_object(res);
    int pending_total = 0;

    JsonArray *disk = omega_json_arr(o, "disk");
    if (disk) {
        GtkWidget *lb = gtk_list_box_new();
        gtk_widget_add_css_class(lb, "boxed-list");
        gtk_list_box_set_selection_mode(GTK_LIST_BOX(lb), GTK_SELECTION_NONE);
        for (guint i = 0; i < json_array_get_length(disk); i++) {
            JsonObject *c = json_array_get_object_element(disk, i);
            if (!omega_json_bool(c, "ok", false)) pending_total++;
            gtk_list_box_append(GTK_LIST_BOX(lb), make_cfg_check_row(app, c));
        }
        gtk_box_append(GTK_BOX(app->cfg_disk_group), lb);
    }

    JsonArray *tools = omega_json_arr(o, "tools");
    if (tools) {
        GtkWidget *lb = gtk_list_box_new();
        gtk_widget_add_css_class(lb, "boxed-list");
        gtk_list_box_set_selection_mode(GTK_LIST_BOX(lb), GTK_SELECTION_NONE);
        for (guint i = 0; i < json_array_get_length(tools); i++) {
            JsonObject *t = json_array_get_object_element(tools, i);
            if (!omega_json_bool(t, "installed", false)) continue;
            int p = (int)omega_json_int(t, "pending", 0);
            pending_total += p;
            GtkWidget *exp = adw_expander_row_new();
            adw_preferences_row_set_title(ADW_PREFERENCES_ROW(exp), omega_json_str(t, "name", ""));
            if (p > 0) {
                g_autofree char *ps = g_strdup_printf("%d pending", p);
                adw_expander_row_set_subtitle(ADW_EXPANDER_ROW(exp), ps);
            }
            JsonArray *checks = omega_json_arr(t, "checks");
            if (checks) {
                for (guint j = 0; j < json_array_get_length(checks); j++) {
                    adw_expander_row_add_row(ADW_EXPANDER_ROW(exp),
                        make_cfg_check_row(app, json_array_get_object_element(checks, j)));
                }
            }
            gtk_list_box_append(GTK_LIST_BOX(lb), exp);
        }
        gtk_box_append(GTK_BOX(app->cfg_tools_group), lb);
    }

    if (pending_total > 0) {
        g_autofree char *b = g_strdup_printf("%d", pending_total);
        gtk_label_set_text(GTK_LABEL(app->badge_configure), b);
        gtk_widget_set_visible(app->badge_configure, TRUE);
    } else {
        gtk_widget_set_visible(app->badge_configure, FALSE);
    }
}

void omega_load_configure(OmegaApp *app) {
    omega_bridge_call(app->bridge, "Configure", NULL, on_configure_loaded, app);
}

/* ---- Agents View ---- */

static void on_agent_end_done(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    const char *out = (res && JSON_NODE_HOLDS_VALUE(res)) ? json_node_get_string(res) : "";
    gtk_label_set_text(GTK_LABEL(app->agents_out_label), out ? out : "");
    gtk_widget_set_visible(app->agents_out_label, out && *out);
    omega_load_agents(app);
}

static void on_agent_end_clicked(GtkButton *btn, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *what = g_object_get_data(G_OBJECT(btn), "end-what");
    const char *id = g_object_get_data(G_OBJECT(btn), "end-id");
    if (!what) return;
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, what);
    json_array_add_string_element(p, id ? id : "");
    omega_bridge_call(app->bridge, "AgentEnd", p, on_agent_end_done, app);
}

static void on_agent_end_idle(GtkButton *btn, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *mins[] = {"30", "60", "120", "240", "480"};
    guint idx = adw_combo_row_get_selected(ADW_COMBO_ROW(app->agents_idle_combo));
    if (idx >= 5) idx = 2;
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, "idle");
    json_array_add_string_element(p, mins[idx]);
    omega_bridge_call(app->bridge, "AgentEnd", p, on_agent_end_done, app);
}

GtkWidget *omega_build_agents_view(OmegaApp *app) {
    GtkWidget *vbox = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    app->agents_banner = adw_banner_new("Process inspection is not supported on this OS.");
    adw_banner_set_revealed(ADW_BANNER(app->agents_banner), FALSE);
    gtk_box_append(GTK_BOX(vbox), app->agents_banner);

    GtkWidget *page = adw_preferences_page_new();
    gtk_widget_set_vexpand(page, TRUE);

    app->agents_left_group = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
    GtkWidget *lg = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(lg), "Leftover processes");
    GtkWidget *end_all = gtk_button_new_with_label("End all leftovers");
    gtk_widget_add_css_class(end_all, "destructive-action");
    g_object_set_data(G_OBJECT(end_all), "end-what", "all");
    g_object_set_data(G_OBJECT(end_all), "end-id", "");
    g_signal_connect(end_all, "clicked", G_CALLBACK(on_agent_end_clicked), app);
    adw_preferences_group_set_header_suffix(ADW_PREFERENCES_GROUP(lg), end_all);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(lg), app->agents_left_group);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(lg));

    GtkWidget *og = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(og), "Open sessions");
    const char *idle_opts[] = {"30 min", "1 h", "2 h", "4 h", "8 h", NULL};
    app->agents_idle_combo = adw_combo_row_new();
    adw_preferences_row_set_title(ADW_PREFERENCES_ROW(app->agents_idle_combo), "End sessions idle longer than");
    adw_combo_row_set_model(ADW_COMBO_ROW(app->agents_idle_combo), G_LIST_MODEL(gtk_string_list_new(idle_opts)));
    adw_combo_row_set_selected(ADW_COMBO_ROW(app->agents_idle_combo), 2);
    GtkWidget *idle_btn = gtk_button_new_with_label("End idle");
    gtk_widget_set_valign(idle_btn, GTK_ALIGN_CENTER);
    g_signal_connect(idle_btn, "clicked", G_CALLBACK(on_agent_end_idle), app);
    adw_action_row_add_suffix(ADW_ACTION_ROW(app->agents_idle_combo), idle_btn);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(og), app->agents_idle_combo);

    app->agents_open_group = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(og), app->agents_open_group);

    app->agents_out_label = gtk_label_new("");
    gtk_widget_add_css_class(app->agents_out_label, "monospace");
    gtk_widget_add_css_class(app->agents_out_label, "caption");
    gtk_label_set_xalign(GTK_LABEL(app->agents_out_label), 0);
    gtk_label_set_wrap(GTK_LABEL(app->agents_out_label), TRUE);
    gtk_widget_set_visible(app->agents_out_label, FALSE);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(og), app->agents_out_label);
    adw_preferences_page_add(ADW_PREFERENCES_PAGE(page), ADW_PREFERENCES_GROUP(og));

    gtk_box_append(GTK_BOX(vbox), page);
    return vbox;
}

static void on_agents_loaded(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) { omega_toast(app, err); return; }
    omega_clear_box(app->agents_left_group);
    omega_clear_box(app->agents_open_group);
    if (!res || !JSON_NODE_HOLDS_OBJECT(res)) return;
    JsonObject *o = json_node_get_object(res);
    bool supported = omega_json_bool(o, "supported", true);
    adw_banner_set_revealed(ADW_BANNER(app->agents_banner), !supported);

    int count = (int)omega_json_int(o, "count", 0);
    if (count > 0) {
        g_autofree char *b = g_strdup_printf("%d", count);
        gtk_label_set_text(GTK_LABEL(app->badge_agents), b);
        gtk_widget_set_visible(app->badge_agents, TRUE);
    } else {
        gtk_widget_set_visible(app->badge_agents, FALSE);
    }

    JsonArray *left = omega_json_arr(o, "leftovers");
    if (left && json_array_get_length(left) > 0) {
        GtkWidget *lb = gtk_list_box_new();
        gtk_widget_add_css_class(lb, "boxed-list");
        gtk_list_box_set_selection_mode(GTK_LIST_BOX(lb), GTK_SELECTION_NONE);
        for (guint i = 0; i < json_array_get_length(left); i++) {
            JsonObject *g = json_array_get_object_element(left, i);
            const char *id = omega_json_str(g, "id", "");
            const char *title = omega_json_str(g, "title", omega_json_str(g, "agent", id));
            g_autofree char *sub = g_strdup_printf("%s · %s",
                omega_json_str(g, "memory", "—"), omega_json_str(g, "age", ""));
            GtkWidget *row = adw_action_row_new();
            adw_preferences_row_set_title(ADW_PREFERENCES_ROW(row), title);
            adw_action_row_set_subtitle(ADW_ACTION_ROW(row), sub);
            GtkWidget *b = gtk_button_new_with_label("End");
            gtk_widget_add_css_class(b, "destructive-action");
            gtk_widget_set_valign(b, GTK_ALIGN_CENTER);
            g_object_set_data(G_OBJECT(b), "end-what", "group");
            g_object_set_data_full(G_OBJECT(b), "end-id", g_strdup(id), g_free);
            g_signal_connect(b, "clicked", G_CALLBACK(on_agent_end_clicked), app);
            adw_action_row_add_suffix(ADW_ACTION_ROW(row), b);
            gtk_list_box_append(GTK_LIST_BOX(lb), row);
        }
        gtk_box_append(GTK_BOX(app->agents_left_group), lb);
    } else {
        GtkWidget *lbl = gtk_label_new("No leftover agent processes found.");
        gtk_widget_add_css_class(lbl, "dim-label");
        gtk_label_set_xalign(GTK_LABEL(lbl), 0);
        gtk_box_append(GTK_BOX(app->agents_left_group), lbl);
    }

    JsonArray *sess = omega_json_arr(o, "sessions");
    if (sess && json_array_get_length(sess) > 0) {
        GtkWidget *lb = gtk_list_box_new();
        gtk_widget_add_css_class(lb, "boxed-list");
        gtk_list_box_set_selection_mode(GTK_LIST_BOX(lb), GTK_SELECTION_NONE);
        for (guint i = 0; i < json_array_get_length(sess); i++) {
            JsonObject *s = json_array_get_object_element(sess, i);
            gint64 pid = omega_json_int(s, "pid", 0);
            const char *title = omega_json_str(s, "title", omega_json_str(s, "agent", "session"));
            g_autofree char *sub = g_strdup_printf("pid %lld · %s · %s",
                (long long)pid, omega_json_str(s, "state", omega_json_str(s, "status", "")),
                omega_json_str(s, "memory", ""));
            GtkWidget *row = adw_action_row_new();
            adw_preferences_row_set_title(ADW_PREFERENCES_ROW(row), title);
            adw_action_row_set_subtitle(ADW_ACTION_ROW(row), sub);
            if (!omega_json_bool(s, "current", false)) {
                GtkWidget *b = gtk_button_new_with_label("End");
                gtk_widget_set_valign(b, GTK_ALIGN_CENTER);
                g_object_set_data(G_OBJECT(b), "end-what", "session");
                g_object_set_data_full(G_OBJECT(b), "end-id", g_strdup_printf("%lld", (long long)pid), g_free);
                g_signal_connect(b, "clicked", G_CALLBACK(on_agent_end_clicked), app);
                adw_action_row_add_suffix(ADW_ACTION_ROW(row), b);
            }
            gtk_list_box_append(GTK_LIST_BOX(lb), row);
        }
        gtk_box_append(GTK_BOX(app->agents_open_group), lb);
    }
}

void omega_load_agents(OmegaApp *app) {
    omega_bridge_call(app->bridge, "Agents", NULL, on_agents_loaded, app);
}
