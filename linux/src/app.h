#ifndef OMEGA_LINUX_APP_H
#define OMEGA_LINUX_APP_H

#include <adwaita.h>
#include <gtk/gtk.h>
#include <stdbool.h>

#include "bridge.h"

typedef struct _OmegaApp {
    AdwApplication       *adw_app;
    AdwApplicationWindow *window;
    AdwToastOverlay      *toast_overlay;
    AdwNavigationSplitView *split_view;
    GtkStack             *stack;
    GtkListBox           *sidebar;
    AdwNavigationPage    *content_page;

    OmegaBridge          *bridge;
    bool                  demo;
    bool                  provider_ready;
    bool                  session_running;
    bool                  dry_run;
    bool                  quitting;
    GHashTable           *texts; /* key -> translated string */
    char                 *current_view;

    /* Sidebar status / badges */
    GtkWidget            *sidebar_provider_label;
    GtkWidget            *sidebar_version_label;
    GtkWidget            *sidebar_disk_bar;
    GtkWidget            *sidebar_disk_label;
    GtkWidget            *badge_session;
    GtkWidget            *badge_configure;
    GtkWidget            *badge_agents;

    /* Home view */
    GtkWidget            *home_title;
    GtkWidget            *home_tagline;
    GtkWidget            *home_last_run;
    GtkWidget            *home_setup_banner;
    GtkWidget            *home_lead_box;
    GtkWidget            *home_tasks_grid;
    GtkWidget            *home_ask_entry;
    GtkWidget            *home_dry_check;

    /* Session view */
    GtkWidget            *session_stack;
    GtkWidget            *session_title;
    GtkWidget            *session_subtitle;
    GtkWidget            *session_mode_box;
    GtkWidget            *session_stop_btn;
    GtkWidget            *session_new_btn;
    GtkWidget            *session_log_box;
    GtkWidget            *session_scroll;
    GtkWidget            *session_spinner;
    GtkWidget            *session_status;
    GtkWidget            *session_stats;
    GtkWidget            *session_reply_entry;
    GtkWidget            *session_reply_btn;

    /* History view */
    GtkWidget            *history_list;
    GtkWidget            *history_search;
    GtkWidget            *history_title;
    GtkWidget            *history_text_view;
    GtkWidget            *history_copy_btn;
    char                 *history_current_text;

    /* Tools view */
    GtkWidget            *tools_list;
    GtkWidget            *tools_search;
    GtkWidget            *tools_title;
    GtkWidget            *tools_cmd;
    GtkWidget            *tools_arg_entry;
    GtkWidget            *tools_run_btn;
    GtkWidget            *tools_stop_btn;
    GtkWidget            *tools_copy_btn;
    GtkWidget            *tools_spinner;
    GtkWidget            *tools_out_view;
    char                 *selected_tool_id;
    char                 *tools_current_out;

    /* Skills view */
    GtkWidget            *skills_install_entry;
    GtkWidget            *skills_agents_group;
    GtkWidget            *skills_list_group;
    GtkWidget            *skills_out_label;

    /* Configure view */
    GtkWidget            *cfg_disk_group;
    GtkWidget            *cfg_tools_group;
    GtkWidget            *cfg_out_label;

    /* Agents view */
    GtkWidget            *agents_banner;
    GtkWidget            *agents_left_group;
    GtkWidget            *agents_open_group;
    GtkWidget            *agents_idle_combo;
    GtkWidget            *agents_out_label;

    /* System view */
    GtkWidget            *sys_check_group;
    GtkWidget            *sys_disk_entry;
    GtkWidget            *sys_disk_all;
    GtkWidget            *sys_disk_dry;
    GtkWidget            *sys_disk_rows;
    GtkWidget            *sys_disk_trash_btn;
    GtkWidget            *sys_disk_result;
    GHashTable           *sys_disk_selected; /* path -> TRUE */
    GtkWidget            *sys_steps_group;
    GtkWidget            *sys_routines_group;
    GtkWidget            *sys_notes_view;

    /* Settings view */
    GtkWidget            *set_provider_combo;
    GtkWidget            *set_provider_status;
    GtkWidget            *set_key_entry;
    GtkWidget            *set_url_entry;
    GtkWidget            *set_setup_notes;
    GPtrArray            *provider_names;
    GtkWidget            *set_model_combo;
    GtkWidget            *set_model_custom;
    GPtrArray            *model_ids;
    GtkWidget            *set_lang_combo;
    GPtrArray            *lang_codes;
    GtkWidget            *set_approval_combo;
    GtkWidget            *set_effort_combo;
    GtkWidget            *set_timeout_combo;
    GtkWidget            *set_catalog_switch;
    GtkWidget            *set_config_path;
    bool                  updating_settings_ui;
} OmegaApp;

/* Common helpers (main.c) */
const char *omega_t(OmegaApp *app, const char *key, const char *fallback);
void        omega_toast(OmegaApp *app, const char *msg);
void        omega_copy_text(OmegaApp *app, const char *text);
void        omega_navigate(OmegaApp *app, const char *view_id);
void        omega_clear_box(GtkWidget *box);
void        omega_refresh_info(OmegaApp *app);
void        omega_refresh_monitor(OmegaApp *app);
void        omega_refresh_current(OmegaApp *app);

/* View builders & loaders */
GtkWidget  *omega_build_home_view(OmegaApp *app);
GtkWidget  *omega_build_session_view(OmegaApp *app);
void        omega_home_populate(OmegaApp *app, JsonObject *info);
void        omega_start_task(OmegaApp *app, const char *task, const char *prompt);
void        omega_handle_session_event(OmegaApp *app, JsonObject *msg);
void        omega_stop_session(OmegaApp *app);
void        omega_new_session(OmegaApp *app);

GtkWidget  *omega_build_history_view(OmegaApp *app);
void        omega_load_history(OmegaApp *app);
GtkWidget  *omega_build_tools_view(OmegaApp *app);
void        omega_load_tools(OmegaApp *app);
GtkWidget  *omega_build_skills_view(OmegaApp *app);
void        omega_load_skills(OmegaApp *app);
GtkWidget  *omega_build_configure_view(OmegaApp *app);
void        omega_load_configure(OmegaApp *app);
GtkWidget  *omega_build_agents_view(OmegaApp *app);
void        omega_load_agents(OmegaApp *app);

GtkWidget  *omega_build_system_view(OmegaApp *app);
void        omega_load_system(OmegaApp *app);
GtkWidget  *omega_build_settings_view(OmegaApp *app);
void        omega_load_settings(OmegaApp *app);

#endif
