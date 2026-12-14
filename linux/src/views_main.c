#include "app.h"
#include "framing.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct {
    OmegaApp *app;
    char     *task_id;
} TaskClickData;

static void task_click_free(gpointer data, GClosure *closure) {
    TaskClickData *d = data;
    g_free(d->task_id);
    g_free(d);
}

static void on_task_clicked(GtkButton *btn, gpointer user_data) {
    TaskClickData *d = user_data;
    omega_start_task(d->app, d->task_id, "");
}

static void on_ask_submit(GtkWidget *w, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *text = gtk_editable_get_text(GTK_EDITABLE(app->home_ask_entry));
    if (!text) return;
    g_autofree char *trimmed = g_strstrip(g_strdup(text));
    if (!*trimmed) return;
    gtk_editable_set_text(GTK_EDITABLE(app->home_ask_entry), "");
    omega_start_task(app, "", trimmed);
}

static void on_dry_toggled(GtkCheckButton *btn, gpointer user_data) {
    OmegaApp *app = user_data;
    app->dry_run = gtk_check_button_get_active(btn);
}

static void on_open_settings(AdwBanner *banner, gpointer user_data) {
    OmegaApp *app = user_data;
    omega_navigate(app, "settings");
}

static const char *task_icon_name(const char *id) {
    if (!id) return "media-playback-start-symbolic";
    if (strcmp(id, "full") == 0) return "starred-symbolic";
    if (strcmp(id, "ultra") == 0) return "security-high-symbolic";
    if (strcmp(id, "quick") == 0) return "system-run-symbolic";
    if (strcmp(id, "update") == 0) return "software-update-available-symbolic";
    if (strcmp(id, "clean") == 0) return "user-trash-symbolic";
    if (strcmp(id, "analyze") == 0) return "system-search-symbolic";
    if (strcmp(id, "health") == 0) return "emblem-ok-symbolic";
    if (strcmp(id, "fix") == 0) return "preferences-system-symbolic";
    if (strcmp(id, "tune") == 0) return "preferences-other-symbolic";
    if (strcmp(id, "dev") == 0) return "utilities-terminal-symbolic";
    if (strcmp(id, "docker") == 0) return "package-x-generic-symbolic";
    return "media-playback-start-symbolic";
}

GtkWidget *omega_build_home_view(OmegaApp *app) {
    GtkWidget *scroll = gtk_scrolled_window_new();
    gtk_scrolled_window_set_policy(GTK_SCROLLED_WINDOW(scroll), GTK_POLICY_NEVER, GTK_POLICY_AUTOMATIC);

    GtkWidget *clamp = adw_clamp_new();
    adw_clamp_set_maximum_size(ADW_CLAMP(clamp), 860);
    adw_clamp_set_tightening_threshold(ADW_CLAMP(clamp), 600);
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(scroll), clamp);

    GtkWidget *vbox = gtk_box_new(GTK_ORIENTATION_VERTICAL, 18);
    gtk_widget_set_margin_top(vbox, 24);
    gtk_widget_set_margin_bottom(vbox, 28);
    gtk_widget_set_margin_start(vbox, 24);
    gtk_widget_set_margin_end(vbox, 24);
    adw_clamp_set_child(ADW_CLAMP(clamp), vbox);

    app->home_setup_banner = adw_banner_new("Configure an AI provider to start.");
    adw_banner_set_button_label(ADW_BANNER(app->home_setup_banner), "Open Settings");
    adw_banner_set_revealed(ADW_BANNER(app->home_setup_banner), FALSE);
    g_signal_connect(app->home_setup_banner, "button-clicked", G_CALLBACK(on_open_settings), app);
    gtk_box_append(GTK_BOX(vbox), app->home_setup_banner);

    GtkWidget *header_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
    app->home_title = gtk_label_new("omega");
    gtk_widget_add_css_class(app->home_title, "title-1");
    gtk_label_set_xalign(GTK_LABEL(app->home_title), 0);
    app->home_tagline = gtk_label_new("");
    gtk_widget_add_css_class(app->home_tagline, "dim-label");
    gtk_label_set_xalign(GTK_LABEL(app->home_tagline), 0);
    gtk_label_set_wrap(GTK_LABEL(app->home_tagline), TRUE);
    app->home_last_run = gtk_label_new("");
    gtk_widget_add_css_class(app->home_last_run, "caption");
    gtk_widget_add_css_class(app->home_last_run, "dim-label");
    gtk_label_set_xalign(GTK_LABEL(app->home_last_run), 0);
    gtk_box_append(GTK_BOX(header_box), app->home_title);
    gtk_box_append(GTK_BOX(header_box), app->home_tagline);
    gtk_box_append(GTK_BOX(header_box), app->home_last_run);
    gtk_box_append(GTK_BOX(vbox), header_box);

    app->home_lead_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
    gtk_box_append(GTK_BOX(vbox), app->home_lead_box);

    app->home_tasks_grid = gtk_flow_box_new();
    gtk_flow_box_set_selection_mode(GTK_FLOW_BOX(app->home_tasks_grid), GTK_SELECTION_NONE);
    gtk_flow_box_set_column_spacing(GTK_FLOW_BOX(app->home_tasks_grid), 12);
    gtk_flow_box_set_row_spacing(GTK_FLOW_BOX(app->home_tasks_grid), 12);
    gtk_flow_box_set_min_children_per_line(GTK_FLOW_BOX(app->home_tasks_grid), 2);
    gtk_flow_box_set_max_children_per_line(GTK_FLOW_BOX(app->home_tasks_grid), 3);
    gtk_flow_box_set_homogeneous(GTK_FLOW_BOX(app->home_tasks_grid), TRUE);
    gtk_box_append(GTK_BOX(vbox), app->home_tasks_grid);

    GtkWidget *ask_group = adw_preferences_group_new();
    adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(ask_group), "Ask anything");
    GtkWidget *ask_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    app->home_ask_entry = gtk_entry_new();
    gtk_widget_set_hexpand(app->home_ask_entry, TRUE);
    gtk_entry_set_placeholder_text(GTK_ENTRY(app->home_ask_entry), "Describe what you want omega to do…");
    g_signal_connect(app->home_ask_entry, "activate", G_CALLBACK(on_ask_submit), app);
    GtkWidget *send_btn = gtk_button_new_with_label("Send");
    gtk_widget_add_css_class(send_btn, "suggested-action");
    g_signal_connect(send_btn, "clicked", G_CALLBACK(on_ask_submit), app);
    gtk_box_append(GTK_BOX(ask_row), app->home_ask_entry);
    gtk_box_append(GTK_BOX(ask_row), send_btn);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(ask_group), ask_row);

    app->home_dry_check = gtk_check_button_new_with_label("Dry run (make no changes)");
    g_signal_connect(app->home_dry_check, "toggled", G_CALLBACK(on_dry_toggled), app);
    gtk_widget_set_margin_top(app->home_dry_check, 8);
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(ask_group), app->home_dry_check);
    gtk_box_append(GTK_BOX(vbox), ask_group);

    return scroll;
}

void omega_home_populate(OmegaApp *app, JsonObject *info) {
    gtk_label_set_text(GTK_LABEL(app->home_title), omega_t(app, "gui.home.title", "omega"));
    gtk_label_set_text(GTK_LABEL(app->home_tagline), omega_json_str(info, "tagline", ""));
    const char *last = omega_json_str(info, "lastRun", "");
    if (*last) {
        g_autofree char *s = g_strdup_printf("%s: %s", omega_t(app, "gui.home.last_run", "Last run"), last);
        gtk_label_set_text(GTK_LABEL(app->home_last_run), s);
        gtk_widget_set_visible(app->home_last_run, TRUE);
    } else {
        gtk_widget_set_visible(app->home_last_run, FALSE);
    }

    adw_banner_set_title(ADW_BANNER(app->home_setup_banner),
                         omega_t(app, "gui.home.need_setup", "Configure an AI provider to start."));
    adw_banner_set_revealed(ADW_BANNER(app->home_setup_banner), !app->provider_ready);
    gtk_entry_set_placeholder_text(GTK_ENTRY(app->home_ask_entry),
                                   omega_t(app, "gui.ask", "Describe what you want omega to do…"));
    gtk_check_button_set_label(GTK_CHECK_BUTTON(app->home_dry_check),
                               omega_t(app, "gui.dry_run", "Dry run (make no changes)"));

    omega_clear_box(app->home_lead_box);
    GtkWidget *child = gtk_widget_get_first_child(app->home_tasks_grid);
    while (child) {
        GtkWidget *next = gtk_widget_get_next_sibling(child);
        gtk_flow_box_remove(GTK_FLOW_BOX(app->home_tasks_grid), child);
        child = next;
    }

    JsonArray *tasks = omega_json_arr(info, "tasks");
    if (!tasks) return;
    guint n = json_array_get_length(tasks);
    for (guint i = 0; i < n; i++) {
        JsonObject *t = json_array_get_object_element(tasks, i);
        if (!t) continue;
        const char *id = omega_json_str(t, "id", "");
        const char *title = omega_json_str(t, "title", id);
        const char *detail = omega_json_str(t, "detail", "");

        GtkWidget *btn = gtk_button_new();
        gtk_widget_add_css_class(btn, "card");
        gtk_widget_set_sensitive(btn, app->provider_ready && !app->session_running);

        GtkWidget *inner = gtk_box_new(i == 0 ? GTK_ORIENTATION_HORIZONTAL : GTK_ORIENTATION_VERTICAL, i == 0 ? 14 : 6);
        gtk_widget_set_margin_top(inner, 14);
        gtk_widget_set_margin_bottom(inner, 14);
        gtk_widget_set_margin_start(inner, 14);
        gtk_widget_set_margin_end(inner, 14);

        GtkWidget *icon = gtk_image_new_from_icon_name(task_icon_name(id));
        gtk_image_set_pixel_size(GTK_IMAGE(icon), i == 0 ? 32 : 20);
        gtk_widget_set_halign(icon, GTK_ALIGN_START);

        GtkWidget *txt_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
        gtk_widget_set_hexpand(txt_box, TRUE);
        GtkWidget *lbl_t = gtk_label_new(title);
        gtk_widget_add_css_class(lbl_t, i == 0 ? "title-3" : "heading");
        gtk_label_set_xalign(GTK_LABEL(lbl_t), 0);
        GtkWidget *lbl_d = gtk_label_new(detail);
        gtk_widget_add_css_class(lbl_d, "dim-label");
        gtk_widget_add_css_class(lbl_d, "caption");
        gtk_label_set_xalign(GTK_LABEL(lbl_d), 0);
        gtk_label_set_wrap(GTK_LABEL(lbl_d), TRUE);
        gtk_box_append(GTK_BOX(txt_box), lbl_t);
        gtk_box_append(GTK_BOX(txt_box), lbl_d);

        gtk_box_append(GTK_BOX(inner), icon);
        gtk_box_append(GTK_BOX(inner), txt_box);
        if (i == 0) {
            GtkWidget *go = gtk_label_new(omega_t(app, "gui.home.start", "Start →"));
            gtk_widget_add_css_class(go, "accent");
            gtk_widget_add_css_class(go, "heading");
            gtk_box_append(GTK_BOX(inner), go);
        }
        gtk_button_set_child(GTK_BUTTON(btn), inner);

        TaskClickData *cd = g_new0(TaskClickData, 1);
        cd->app = app;
        cd->task_id = g_strdup(id);
        g_signal_connect_data(btn, "clicked", G_CALLBACK(on_task_clicked), cd, task_click_free, 0);

        if (i == 0) {
            gtk_box_append(GTK_BOX(app->home_lead_box), btn);
        } else {
            gtk_flow_box_append(GTK_FLOW_BOX(app->home_tasks_grid), btn);
        }
    }
}

/* ---- Session View ---- */

static void on_session_go_home(GtkButton *btn, gpointer user_data) {
    omega_navigate((OmegaApp *)user_data, "home");
}

static void on_session_stop(GtkButton *btn, gpointer user_data) {
    omega_stop_session((OmegaApp *)user_data);
}

static void on_session_new(GtkButton *btn, gpointer user_data) {
    omega_new_session((OmegaApp *)user_data);
}

static void on_mode_clicked(GtkButton *btn, gpointer user_data) {
    OmegaApp *app = user_data;
    const char *mode = g_object_get_data(G_OBJECT(btn), "omega-mode");
    if (!mode || !app->session_running) return;
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, mode);
    omega_bridge_call(app->bridge, "SetMode", p, NULL, NULL);
}

static void on_reply_submit(GtkWidget *w, gpointer user_data) {
    OmegaApp *app = user_data;
    if (!app->session_running) return;
    const char *text = gtk_editable_get_text(GTK_EDITABLE(app->session_reply_entry));
    if (!text) return;
    g_autofree char *trimmed = g_strstrip(g_strdup(text));
    if (!*trimmed) return;
    gtk_editable_set_text(GTK_EDITABLE(app->session_reply_entry), "");
    JsonArray *p = json_array_new();
    json_array_add_string_element(p, trimmed);
    omega_bridge_call(app->bridge, "Send", p, NULL, NULL);
}

GtkWidget *omega_build_session_view(OmegaApp *app) {
    app->session_stack = gtk_stack_new();

    GtkWidget *empty = adw_status_page_new();
    adw_status_page_set_icon_name(ADW_STATUS_PAGE(empty), "chat-message-new-symbolic");
    adw_status_page_set_title(ADW_STATUS_PAGE(empty), "No active session");
    adw_status_page_set_description(ADW_STATUS_PAGE(empty), "Pick a task on Home to begin.");
    GtkWidget *home_btn = gtk_button_new_with_label("Go to Home");
    gtk_widget_add_css_class(home_btn, "suggested-action");
    gtk_widget_add_css_class(home_btn, "pill");
    gtk_widget_set_halign(home_btn, GTK_ALIGN_CENTER);
    g_signal_connect(home_btn, "clicked", G_CALLBACK(on_session_go_home), app);
    adw_status_page_set_child(ADW_STATUS_PAGE(empty), home_btn);
    gtk_stack_add_named(GTK_STACK(app->session_stack), empty, "empty");

    GtkWidget *body = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);

    GtkWidget *bar = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
    gtk_widget_set_margin_top(bar, 10);
    gtk_widget_set_margin_bottom(bar, 10);
    gtk_widget_set_margin_start(bar, 16);
    gtk_widget_set_margin_end(bar, 16);

    GtkWidget *titles = gtk_box_new(GTK_ORIENTATION_VERTICAL, 2);
    gtk_widget_set_hexpand(titles, TRUE);
    app->session_title = gtk_label_new("Session");
    gtk_widget_add_css_class(app->session_title, "heading");
    gtk_label_set_xalign(GTK_LABEL(app->session_title), 0);
    app->session_subtitle = gtk_label_new("");
    gtk_widget_add_css_class(app->session_subtitle, "caption");
    gtk_widget_add_css_class(app->session_subtitle, "dim-label");
    gtk_label_set_xalign(GTK_LABEL(app->session_subtitle), 0);
    gtk_box_append(GTK_BOX(titles), app->session_title);
    gtk_box_append(GTK_BOX(titles), app->session_subtitle);
    gtk_box_append(GTK_BOX(bar), titles);

    app->session_mode_box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
    gtk_widget_add_css_class(app->session_mode_box, "linked");
    const char *modes[] = {"ask", "auto", "readonly"};
    const char *mlbls[] = {"Ask", "Auto", "Read-only"};
    for (int i = 0; i < 3; i++) {
        GtkWidget *b = gtk_button_new_with_label(mlbls[i]);
        g_object_set_data(G_OBJECT(b), "omega-mode", (gpointer)modes[i]);
        g_signal_connect(b, "clicked", G_CALLBACK(on_mode_clicked), app);
        gtk_box_append(GTK_BOX(app->session_mode_box), b);
    }
    gtk_box_append(GTK_BOX(bar), app->session_mode_box);

    app->session_stop_btn = gtk_button_new_with_label("Stop");
    gtk_widget_add_css_class(app->session_stop_btn, "destructive-action");
    g_signal_connect(app->session_stop_btn, "clicked", G_CALLBACK(on_session_stop), app);
    gtk_box_append(GTK_BOX(bar), app->session_stop_btn);

    app->session_new_btn = gtk_button_new_with_label("New");
    gtk_widget_add_css_class(app->session_new_btn, "suggested-action");
    gtk_widget_set_visible(app->session_new_btn, FALSE);
    g_signal_connect(app->session_new_btn, "clicked", G_CALLBACK(on_session_new), app);
    gtk_box_append(GTK_BOX(bar), app->session_new_btn);

    gtk_box_append(GTK_BOX(body), bar);
    gtk_box_append(GTK_BOX(body), gtk_separator_new(GTK_ORIENTATION_HORIZONTAL));

    app->session_scroll = gtk_scrolled_window_new();
    gtk_widget_set_vexpand(app->session_scroll, TRUE);
    app->session_log_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
    gtk_widget_set_margin_top(app->session_log_box, 14);
    gtk_widget_set_margin_bottom(app->session_log_box, 14);
    gtk_widget_set_margin_start(app->session_log_box, 16);
    gtk_widget_set_margin_end(app->session_log_box, 16);
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(app->session_scroll), app->session_log_box);
    gtk_box_append(GTK_BOX(body), app->session_scroll);

    gtk_box_append(GTK_BOX(body), gtk_separator_new(GTK_ORIENTATION_HORIZONTAL));
    GtkWidget *status_bar = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    gtk_widget_set_margin_top(status_bar, 6);
    gtk_widget_set_margin_bottom(status_bar, 6);
    gtk_widget_set_margin_start(status_bar, 16);
    gtk_widget_set_margin_end(status_bar, 16);
    app->session_spinner = gtk_spinner_new();
    app->session_status = gtk_label_new("");
    gtk_widget_add_css_class(app->session_status, "caption");
    gtk_widget_add_css_class(app->session_status, "dim-label");
    gtk_widget_set_hexpand(app->session_status, TRUE);
    gtk_label_set_xalign(GTK_LABEL(app->session_status), 0);
    app->session_stats = gtk_label_new("");
    gtk_widget_add_css_class(app->session_stats, "caption");
    gtk_widget_add_css_class(app->session_stats, "dim-label");
    gtk_box_append(GTK_BOX(status_bar), app->session_spinner);
    gtk_box_append(GTK_BOX(status_bar), app->session_status);
    gtk_box_append(GTK_BOX(status_bar), app->session_stats);
    gtk_box_append(GTK_BOX(body), status_bar);

    gtk_box_append(GTK_BOX(body), gtk_separator_new(GTK_ORIENTATION_HORIZONTAL));
    GtkWidget *reply_bar = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    gtk_widget_set_margin_top(reply_bar, 10);
    gtk_widget_set_margin_bottom(reply_bar, 10);
    gtk_widget_set_margin_start(reply_bar, 16);
    gtk_widget_set_margin_end(reply_bar, 16);
    app->session_reply_entry = gtk_entry_new();
    gtk_widget_set_hexpand(app->session_reply_entry, TRUE);
    gtk_entry_set_placeholder_text(GTK_ENTRY(app->session_reply_entry), "Reply to omega…");
    gtk_widget_set_sensitive(app->session_reply_entry, FALSE);
    g_signal_connect(app->session_reply_entry, "activate", G_CALLBACK(on_reply_submit), app);
    app->session_reply_btn = gtk_button_new_with_label("Send");
    gtk_widget_add_css_class(app->session_reply_btn, "suggested-action");
    gtk_widget_set_sensitive(app->session_reply_btn, FALSE);
    g_signal_connect(app->session_reply_btn, "clicked", G_CALLBACK(on_reply_submit), app);
    gtk_box_append(GTK_BOX(reply_bar), app->session_reply_entry);
    gtk_box_append(GTK_BOX(reply_bar), app->session_reply_btn);
    gtk_box_append(GTK_BOX(body), reply_bar);

    gtk_stack_add_named(GTK_STACK(app->session_stack), body, "body");
    gtk_stack_set_visible_child_name(GTK_STACK(app->session_stack), "empty");
    return app->session_stack;
}

static void on_start_done(JsonNode *res, const char *err, gpointer user_data) {
    OmegaApp *app = user_data;
    if (err) {
        app->session_running = false;
        gtk_spinner_stop(GTK_SPINNER(app->session_spinner));
        gtk_widget_set_visible(app->badge_session, FALSE);
        omega_toast(app, err);
        return;
    }
    if (res && JSON_NODE_HOLDS_OBJECT(res)) {
        JsonObject *o = json_node_get_object(res);
        const char *task = omega_json_str(o, "task", "Session");
        const char *prov = omega_json_str(o, "provider", "");
        const char *model = omega_json_str(o, "model", "");
        const char *mode = omega_json_str(o, "mode", "");
        gtk_label_set_text(GTK_LABEL(app->session_title), *task ? task : "Session");
        g_autofree char *sub = g_strdup_printf("%s · %s · %s", prov, model, mode);
        gtk_label_set_text(GTK_LABEL(app->session_subtitle), sub);
    }
}

void omega_start_task(OmegaApp *app, const char *task, const char *prompt) {
    if (app->session_running || !app->provider_ready) return;
    omega_clear_box(app->session_log_box);
    app->session_running = true;
    gtk_stack_set_visible_child_name(GTK_STACK(app->session_stack), "body");
    gtk_widget_set_visible(app->session_stop_btn, TRUE);
    gtk_widget_set_visible(app->session_new_btn, FALSE);
    gtk_widget_set_visible(app->session_mode_box, TRUE);
    gtk_widget_set_sensitive(app->session_reply_entry, TRUE);
    gtk_widget_set_sensitive(app->session_reply_btn, TRUE);
    gtk_spinner_start(GTK_SPINNER(app->session_spinner));
    gtk_label_set_text(GTK_LABEL(app->session_status), "Working…");
    gtk_label_set_text(GTK_LABEL(app->session_stats), "");
    gtk_widget_set_visible(app->badge_session, TRUE);
    omega_navigate(app, "session");

    JsonArray *p = json_array_new();
    json_array_add_string_element(p, task ? task : "");
    json_array_add_string_element(p, prompt ? prompt : "");
    json_array_add_boolean_element(p, app->dry_run);
    omega_bridge_call(app->bridge, "Start", p, on_start_done, app);
}

void omega_stop_session(OmegaApp *app) {
    if (!app->session_running) return;
    omega_bridge_call(app->bridge, "Stop", NULL, NULL, NULL);
}

void omega_new_session(OmegaApp *app) {
    if (app->session_running) return;
    omega_clear_box(app->session_log_box);
    gtk_stack_set_visible_child_name(GTK_STACK(app->session_stack), "empty");
    omega_navigate(app, "home");
}

/* Confirm / Choice / Password card callbacks */
typedef struct {
    OmegaApp  *app;
    int        req_id;
    char      *decision;
    GtkWidget *btn_box;
} ConfirmData;

static void confirm_data_free(gpointer data, GClosure *closure) {
    ConfirmData *d = data;
    g_free(d->decision);
    g_free(d);
}

static void on_confirm_clicked(GtkButton *btn, gpointer user_data) {
    ConfirmData *d = user_data;
    gtk_widget_set_sensitive(d->btn_box, FALSE);
    JsonArray *p = json_array_new();
    json_array_add_int_element(p, d->req_id);
    json_array_add_string_element(p, d->decision);
    omega_bridge_call(d->app->bridge, "Confirm", p, NULL, NULL);
}

typedef struct {
    OmegaApp  *app;
    int        req_id;
    GtkWidget *entry;
    GtkWidget *box;
    bool       skip;
} PasswordData;

static void on_password_clicked(GtkButton *btn, gpointer user_data) {
    PasswordData *d = user_data;
    gtk_widget_set_sensitive(d->box, FALSE);
    const char *sec = d->skip ? "" : gtk_editable_get_text(GTK_EDITABLE(d->entry));
    JsonArray *p = json_array_new();
    json_array_add_int_element(p, d->req_id);
    json_array_add_string_element(p, sec ? sec : "");
    gtk_editable_set_text(GTK_EDITABLE(d->entry), "");
    omega_bridge_call(d->app->bridge, "Password", p, NULL, NULL);
}

typedef struct {
    OmegaApp  *app;
    int        req_id;
    GPtrArray *checks; /* GtkCheckButton* */
    GtkWidget *box;
    bool       skip;
} ChoiceData;

static void on_choice_clicked(GtkButton *btn, gpointer user_data) {
    ChoiceData *d = user_data;
    gtk_widget_set_sensitive(d->box, FALSE);
    JsonArray *picks = json_array_new();
    if (!d->skip && d->checks) {
        for (guint i = 0; i < d->checks->len; i++) {
            GtkWidget *chk = g_ptr_array_index(d->checks, i);
            if (gtk_check_button_get_active(GTK_CHECK_BUTTON(chk))) {
                const char *cid = g_object_get_data(G_OBJECT(chk), "choice-id");
                if (cid) json_array_add_string_element(picks, cid);
            }
        }
    }
    JsonArray *p = json_array_new();
    json_array_add_int_element(p, d->req_id);
    json_array_add_array_element(p, picks);
    omega_bridge_call(d->app->bridge, "Choose", p, NULL, NULL);
}

static gboolean scroll_log_bottom(gpointer user_data) {
    OmegaApp *app = user_data;
    GtkAdjustment *adj = gtk_scrolled_window_get_vadjustment(GTK_SCROLLED_WINDOW(app->session_scroll));
    if (adj) {
        gtk_adjustment_set_value(adj, gtk_adjustment_get_upper(adj) - gtk_adjustment_get_page_size(adj));
    }
    return G_SOURCE_REMOVE;
}

void omega_handle_session_event(OmegaApp *app, JsonObject *msg) {
    const char *kind = omega_json_str(msg, "kind", "");
    JsonObject *st = omega_json_obj(msg, "stats");
    if (st) {
        char sbuf[128];
        omega_format_stats(
            omega_json_int(st, "input", 0),
            omega_json_int(st, "output", 0),
            omega_json_double(st, "cost", 0.0),
            omega_json_bool(st, "costKnown", false),
            omega_json_double(st, "seconds", 0.0),
            sbuf, sizeof(sbuf));
        gtk_label_set_text(GTK_LABEL(app->session_stats), sbuf);
    }

    if (strcmp(kind, "closed") == 0 || strcmp(kind, "done") == 0) {
        app->session_running = false;
        gtk_spinner_stop(GTK_SPINNER(app->session_spinner));
        gtk_label_set_text(GTK_LABEL(app->session_status), "Done");
        gtk_widget_set_visible(app->session_stop_btn, FALSE);
        gtk_widget_set_visible(app->session_new_btn, TRUE);
        gtk_widget_set_visible(app->session_mode_box, FALSE);
        gtk_widget_set_sensitive(app->session_reply_entry, FALSE);
        gtk_widget_set_sensitive(app->session_reply_btn, FALSE);
        gtk_widget_set_visible(app->badge_session, FALSE);
        omega_refresh_monitor(app);
        return;
    }
    if (strcmp(kind, "idle") == 0) {
        gtk_spinner_stop(GTK_SPINNER(app->session_spinner));
        gtk_label_set_text(GTK_LABEL(app->session_status), "Waiting for your reply");
        return;
    }
    if (strcmp(kind, "usage") == 0 || strcmp(kind, "mode") == 0 ||
        strcmp(kind, "model") == 0 || strcmp(kind, "answered") == 0 ||
        strcmp(kind, "quit_ask") == 0) {
        return;
    }

    const char *text = omega_json_str(msg, "text", "");

    if (strcmp(kind, "assistant") == 0 || strcmp(kind, "thinking") == 0 ||
        strcmp(kind, "error") == 0 || strcmp(kind, "denied") == 0) {
        if (!*text && strcmp(kind, "thinking") == 0) {
            gtk_spinner_start(GTK_SPINNER(app->session_spinner));
            gtk_label_set_text(GTK_LABEL(app->session_status), "Thinking…");
            return;
        }
        GtkWidget *lbl = gtk_label_new(*text ? text : omega_json_str(msg, "reason", kind));
        gtk_label_set_wrap(GTK_LABEL(lbl), TRUE);
        gtk_label_set_selectable(GTK_LABEL(lbl), TRUE);
        gtk_label_set_xalign(GTK_LABEL(lbl), 0);
        gtk_widget_set_margin_top(lbl, 8);
        gtk_widget_set_margin_bottom(lbl, 8);
        gtk_widget_set_margin_start(lbl, 12);
        gtk_widget_set_margin_end(lbl, 12);
        GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
        gtk_widget_add_css_class(card, "card");
        if (strcmp(kind, "error") == 0 || strcmp(kind, "denied") == 0) {
            gtk_widget_add_css_class(lbl, "error");
        } else if (strcmp(kind, "thinking") == 0) {
            gtk_widget_add_css_class(lbl, "dim-label");
        }
        gtk_box_append(GTK_BOX(card), lbl);
        gtk_box_append(GTK_BOX(app->session_log_box), card);
    } else if (strcmp(kind, "tool_start") == 0 || strcmp(kind, "tool_end") == 0 || strcmp(kind, "output") == 0) {
        const char *tool = omega_json_str(msg, "tool", "");
        const char *cmd = omega_json_str(msg, "command", "");
        g_autofree char *hdr = g_strdup_printf("%s %s", tool, cmd);
        GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
        gtk_widget_add_css_class(box, "card");
        gtk_widget_set_margin_top(box, 2);
        GtkWidget *hlbl = gtk_label_new(hdr);
        gtk_widget_add_css_class(hlbl, "monospace");
        gtk_widget_add_css_class(hlbl, "caption");
        gtk_widget_add_css_class(hlbl, "dim-label");
        gtk_label_set_xalign(GTK_LABEL(hlbl), 0);
        gtk_label_set_wrap(GTK_LABEL(hlbl), TRUE);
        gtk_widget_set_margin_top(hlbl, 6);
        gtk_widget_set_margin_bottom(hlbl, *text ? 2 : 6);
        gtk_widget_set_margin_start(hlbl, 10);
        gtk_widget_set_margin_end(hlbl, 10);
        gtk_box_append(GTK_BOX(box), hlbl);
        if (*text) {
            GtkWidget *olbl = gtk_label_new(text);
            gtk_widget_add_css_class(olbl, "monospace");
            gtk_widget_add_css_class(olbl, "caption");
            gtk_label_set_xalign(GTK_LABEL(olbl), 0);
            gtk_label_set_wrap(GTK_LABEL(olbl), TRUE);
            gtk_label_set_selectable(GTK_LABEL(olbl), TRUE);
            gtk_widget_set_margin_bottom(olbl, 6);
            gtk_widget_set_margin_start(olbl, 10);
            gtk_widget_set_margin_end(olbl, 10);
            gtk_box_append(GTK_BOX(box), olbl);
        }
        gtk_box_append(GTK_BOX(app->session_log_box), box);
    } else if (strcmp(kind, "confirm") == 0) {
        int id = (int)omega_json_int(msg, "id", 0);
        GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
        gtk_widget_add_css_class(card, "card");
        gtk_widget_set_margin_top(card, 4);
        GtkWidget *inner = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
        gtk_widget_set_margin_top(inner, 12);
        gtk_widget_set_margin_bottom(inner, 12);
        gtk_widget_set_margin_start(inner, 12);
        gtk_widget_set_margin_end(inner, 12);

        const char *cmd = omega_json_str(msg, "command", "");
        const char *reason = omega_json_str(msg, "reason", text);
        if (*cmd) {
            GtkWidget *cl = gtk_label_new(cmd);
            gtk_widget_add_css_class(cl, "monospace");
            gtk_label_set_xalign(GTK_LABEL(cl), 0);
            gtk_label_set_wrap(GTK_LABEL(cl), TRUE);
            gtk_label_set_selectable(GTK_LABEL(cl), TRUE);
            gtk_box_append(GTK_BOX(inner), cl);
        }
        if (*reason) {
            GtkWidget *rl = gtk_label_new(reason);
            gtk_label_set_xalign(GTK_LABEL(rl), 0);
            gtk_label_set_wrap(GTK_LABEL(rl), TRUE);
            gtk_box_append(GTK_BOX(inner), rl);
        }
        GtkWidget *btns = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
        const char *decs[] = {"approve", "all", "deny"};
        const char *dlbls[] = {"Approve", "Approve all", "Deny"};
        for (int i = 0; i < 3; i++) {
            if (i == 1 && omega_json_bool(msg, "always", false)) continue;
            GtkWidget *b = gtk_button_new_with_label(dlbls[i]);
            if (i == 0) gtk_widget_add_css_class(b, "suggested-action");
            if (i == 2) gtk_widget_add_css_class(b, "destructive-action");
            ConfirmData *cd = g_new0(ConfirmData, 1);
            cd->app = app;
            cd->req_id = id;
            cd->decision = g_strdup(decs[i]);
            cd->btn_box = btns;
            g_signal_connect_data(b, "clicked", G_CALLBACK(on_confirm_clicked), cd, confirm_data_free, 0);
            gtk_box_append(GTK_BOX(btns), b);
        }
        gtk_box_append(GTK_BOX(inner), btns);
        gtk_box_append(GTK_BOX(card), inner);
        gtk_box_append(GTK_BOX(app->session_log_box), card);
        omega_navigate(app, "session");
    } else if (strcmp(kind, "choice") == 0) {
        int id = (int)omega_json_int(msg, "id", 0);
        GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
        gtk_widget_add_css_class(card, "card");
        GtkWidget *inner = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
        gtk_widget_set_margin_top(inner, 12);
        gtk_widget_set_margin_bottom(inner, 12);
        gtk_widget_set_margin_start(inner, 12);
        gtk_widget_set_margin_end(inner, 12);
        GtkWidget *tl = gtk_label_new(*text ? text : "Choose");
        gtk_widget_add_css_class(tl, "heading");
        gtk_label_set_xalign(GTK_LABEL(tl), 0);
        gtk_box_append(GTK_BOX(inner), tl);

        GPtrArray *checks = g_ptr_array_new();
        JsonArray *choices = omega_json_arr(msg, "choices");
        bool multi = omega_json_bool(msg, "multi", true);
        GtkCheckButton *group = NULL;
        if (choices) {
            guint n = json_array_get_length(choices);
            for (guint i = 0; i < n; i++) {
                JsonObject *c = json_array_get_object_element(choices, i);
                if (!c) continue;
                const char *cid = omega_json_str(c, "id", "");
                const char *clbl = omega_json_str(c, "label", cid);
                GtkWidget *chk = gtk_check_button_new_with_label(clbl);
                if (!multi) {
                    if (group) gtk_check_button_set_group(GTK_CHECK_BUTTON(chk), group);
                    else group = GTK_CHECK_BUTTON(chk);
                }
                g_object_set_data_full(G_OBJECT(chk), "choice-id", g_strdup(cid), g_free);
                g_ptr_array_add(checks, chk);
                gtk_box_append(GTK_BOX(inner), chk);
            }
        }
        GtkWidget *btns = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
        GtkWidget *ok = gtk_button_new_with_label("Confirm");
        gtk_widget_add_css_class(ok, "suggested-action");
        ChoiceData *cd_ok = g_new0(ChoiceData, 1);
        cd_ok->app = app; cd_ok->req_id = id; cd_ok->checks = checks; cd_ok->box = inner; cd_ok->skip = false;
        g_signal_connect(ok, "clicked", G_CALLBACK(on_choice_clicked), cd_ok);
        GtkWidget *sk = gtk_button_new_with_label("Skip");
        ChoiceData *cd_sk = g_new0(ChoiceData, 1);
        cd_sk->app = app; cd_sk->req_id = id; cd_sk->checks = checks; cd_sk->box = inner; cd_sk->skip = true;
        g_signal_connect(sk, "clicked", G_CALLBACK(on_choice_clicked), cd_sk);
        gtk_box_append(GTK_BOX(btns), ok);
        gtk_box_append(GTK_BOX(btns), sk);
        gtk_box_append(GTK_BOX(inner), btns);
        gtk_box_append(GTK_BOX(card), inner);
        gtk_box_append(GTK_BOX(app->session_log_box), card);
        omega_navigate(app, "session");
    } else if (strcmp(kind, "password") == 0) {
        int id = (int)omega_json_int(msg, "id", 0);
        GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
        gtk_widget_add_css_class(card, "card");
        GtkWidget *inner = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
        gtk_widget_set_margin_top(inner, 12);
        gtk_widget_set_margin_bottom(inner, 12);
        gtk_widget_set_margin_start(inner, 12);
        gtk_widget_set_margin_end(inner, 12);
        GtkWidget *tl = gtk_label_new(*text ? text : "Administrator password");
        gtk_widget_add_css_class(tl, "heading");
        gtk_label_set_xalign(GTK_LABEL(tl), 0);
        GtkWidget *pw = gtk_password_entry_new();
        gtk_password_entry_set_show_peek_icon(GTK_PASSWORD_ENTRY(pw), TRUE);
        GtkWidget *btns = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
        GtkWidget *ok = gtk_button_new_with_label("Submit");
        gtk_widget_add_css_class(ok, "suggested-action");
        PasswordData *pd_ok = g_new0(PasswordData, 1);
        pd_ok->app = app; pd_ok->req_id = id; pd_ok->entry = pw; pd_ok->box = inner; pd_ok->skip = false;
        g_signal_connect(ok, "clicked", G_CALLBACK(on_password_clicked), pd_ok);
        GtkWidget *sk = gtk_button_new_with_label("Skip");
        PasswordData *pd_sk = g_new0(PasswordData, 1);
        pd_sk->app = app; pd_sk->req_id = id; pd_sk->entry = pw; pd_sk->box = inner; pd_sk->skip = true;
        g_signal_connect(sk, "clicked", G_CALLBACK(on_password_clicked), pd_sk);
        gtk_box_append(GTK_BOX(btns), ok);
        gtk_box_append(GTK_BOX(btns), sk);
        gtk_box_append(GTK_BOX(inner), tl);
        gtk_box_append(GTK_BOX(inner), pw);
        gtk_box_append(GTK_BOX(inner), btns);
        gtk_box_append(GTK_BOX(card), inner);
        gtk_box_append(GTK_BOX(app->session_log_box), card);
        omega_navigate(app, "session");
    }

    g_idle_add(scroll_log_bottom, app);
}
