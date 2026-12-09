//go:build linux

package main

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>
#include <stdlib.h>
#include <string.h>

extern int goValidateSubscription(const char *raw_server, const char *raw_topic, char **out_server, char **out_topic, char **out_err);

typedef struct {
    const char *server;
    const char *topic;
} CSubscription;

typedef struct {
    GtkWidget *window;
    GtkWidget *treeview;
    GtkListStore *store;
    GtkWidget *server_entry;
    GtkWidget *topic_entry;
    GtkWidget *autorun_check;
    int saved;
    char *result_json;
    int result_autorun;
} SettingsUI;

static void show_message(GtkWindow *parent, GtkMessageType type, const char *title, const char *msg) {
    GtkWidget *dialog = gtk_message_dialog_new(parent,
                                               GTK_DIALOG_MODAL | GTK_DIALOG_DESTROY_WITH_PARENT,
                                               type,
                                               GTK_BUTTONS_OK,
                                               "%s", msg);
    gtk_window_set_title(GTK_WINDOW(dialog), title);
    gtk_dialog_run(GTK_DIALOG(dialog));
    gtk_widget_destroy(dialog);
}

static void show_standalone_error_dialog(const char *title, const char *msg) {
    if (!gtk_init_check(NULL, NULL)) {
        return;
    }
    show_message(NULL, GTK_MESSAGE_ERROR, title, msg);
}

static void on_add_clicked(GtkWidget *widget, gpointer data) {
    SettingsUI *ui = (SettingsUI*)data;
    const char *raw_server = gtk_entry_get_text(GTK_ENTRY(ui->server_entry));
    const char *raw_topic = gtk_entry_get_text(GTK_ENTRY(ui->topic_entry));

    char *server = NULL;
    char *topic = NULL;
    char *err_msg = NULL;
    if (!goValidateSubscription(raw_server ? raw_server : "", raw_topic ? raw_topic : "", &server, &topic, &err_msg)) {
        show_message(GTK_WINDOW(ui->window), GTK_MESSAGE_WARNING, "Validation", err_msg ? err_msg : "Invalid subscription.");
        if (err_msg) free(err_msg);
        return;
    }

    GtkTreeIter iter;
    gboolean valid = gtk_tree_model_get_iter_first(GTK_TREE_MODEL(ui->store), &iter);
    while (valid) {
        gchar *s = NULL;
        gchar *t = NULL;
        gtk_tree_model_get(GTK_TREE_MODEL(ui->store), &iter, 0, &s, 1, &t, -1);
        if (s && t && g_strcmp0(s, server) == 0 && g_strcmp0(t, topic) == 0) {
            gchar *warn = g_strdup_printf("Subscription to %s/%s already exists.", server, topic);
            show_message(GTK_WINDOW(ui->window), GTK_MESSAGE_WARNING, "Duplicate", warn);
            g_free(warn);
            g_free(s);
            g_free(t);
            free(server);
            free(topic);
            return;
        }
        if (s) g_free(s);
        if (t) g_free(t);
        valid = gtk_tree_model_iter_next(GTK_TREE_MODEL(ui->store), &iter);
    }

    gtk_list_store_append(ui->store, &iter);
    gtk_list_store_set(ui->store, &iter, 0, server, 1, topic, -1);
    gtk_entry_set_text(GTK_ENTRY(ui->topic_entry), "");

    free(server);
    free(topic);
}

static void on_remove_clicked(GtkWidget *widget, gpointer data) {
    SettingsUI *ui = (SettingsUI*)data;
    GtkTreeSelection *selection = gtk_tree_view_get_selection(GTK_TREE_VIEW(ui->treeview));
    GtkTreeModel *model;
    GtkTreeIter iter;

    if (gtk_tree_selection_get_selected(selection, &model, &iter)) {
        gtk_list_store_remove(GTK_LIST_STORE(model), &iter);
    } else {
        show_message(GTK_WINDOW(ui->window), GTK_MESSAGE_INFO, "Selection", "Please select a subscription to remove.");
    }
}

static void append_json_escaped(GString *out, const char *str) {
    g_string_append_c(out, '"');
    for (const char *p = str; *p; p++) {
        switch (*p) {
            case '"': g_string_append(out, "\\\""); break;
            case '\\': g_string_append(out, "\\\\"); break;
            case '\b': g_string_append(out, "\\b"); break;
            case '\f': g_string_append(out, "\\f"); break;
            case '\n': g_string_append(out, "\\n"); break;
            case '\r': g_string_append(out, "\\r"); break;
            case '\t': g_string_append(out, "\\t"); break;
            default:
                if ((unsigned char)*p < 32) {
                    g_string_append_printf(out, "\\u%04x", (unsigned int)*p);
                } else {
                    g_string_append_c(out, *p);
                }
                break;
        }
    }
    g_string_append_c(out, '"');
}

static void on_save_clicked(GtkWidget *widget, gpointer data) {
    SettingsUI *ui = (SettingsUI*)data;
    GString *json = g_string_new("[");
    GtkTreeIter iter;
    gboolean valid = gtk_tree_model_get_iter_first(GTK_TREE_MODEL(ui->store), &iter);
    int first = 1;

    while (valid) {
        gchar *s = NULL;
        gchar *t = NULL;
        gtk_tree_model_get(GTK_TREE_MODEL(ui->store), &iter, 0, &s, 1, &t, -1);
        if (s && t) {
            if (!first) g_string_append(json, ",");
            first = 0;
            g_string_append(json, "{\"server\":");
            append_json_escaped(json, s);
            g_string_append(json, ",\"topic\":");
            append_json_escaped(json, t);
            g_string_append(json, "}");
        }
        if (s) g_free(s);
        if (t) g_free(t);
        valid = gtk_tree_model_iter_next(GTK_TREE_MODEL(ui->store), &iter);
    }
    g_string_append(json, "]");

    ui->result_json = g_string_free(json, FALSE);
    ui->result_autorun = gtk_toggle_button_get_active(GTK_TOGGLE_BUTTON(ui->autorun_check)) ? 1 : 0;
    ui->saved = 1;

    show_message(GTK_WINDOW(ui->window), GTK_MESSAGE_INFO, "Saved", "Configuration saved successfully.");
    gtk_window_close(GTK_WINDOW(ui->window));
}

static gboolean smoke_close_cb(gpointer data) {
    GtkWidget *win = (GtkWidget*)data;
    if (win) {
        gtk_window_close(GTK_WINDOW(win));
    }
    return G_SOURCE_REMOVE;
}

static int run_gtk_settings_dialog(const CSubscription *items, int count, int initial_autorun, const void *icon_data, int icon_len, int auto_close_ms, char **out_json, int *out_autorun) {
    if (!gtk_init_check(NULL, NULL)) {
        return -1;
    }

    SettingsUI ui;
    memset(&ui, 0, sizeof(ui));

    ui.window = gtk_window_new(GTK_WINDOW_TOPLEVEL);
    gtk_window_set_title(GTK_WINDOW(ui.window), "ntfy Client Settings");
    gtk_window_set_default_size(GTK_WINDOW(ui.window), 460, 420);
    gtk_container_set_border_width(GTK_CONTAINER(ui.window), 12);
    g_signal_connect(ui.window, "destroy", G_CALLBACK(gtk_main_quit), NULL);

    if (icon_data && icon_len > 0) {
        GInputStream *stream = g_memory_input_stream_new_from_data(icon_data, icon_len, NULL);
        GdkPixbuf *pixbuf = gdk_pixbuf_new_from_stream(stream, NULL, NULL);
        if (pixbuf) {
            gtk_window_set_icon(GTK_WINDOW(ui.window), pixbuf);
            g_object_unref(pixbuf);
        }
        g_object_unref(stream);
    }

    GtkWidget *main_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
    gtk_container_add(GTK_CONTAINER(ui.window), main_box);

    GtkWidget *list_label = gtk_label_new("Subscriptions:");
    gtk_widget_set_halign(list_label, GTK_ALIGN_START);
    gtk_box_pack_start(GTK_BOX(main_box), list_label, FALSE, FALSE, 0);

    ui.store = gtk_list_store_new(2, G_TYPE_STRING, G_TYPE_STRING);
    for (int i = 0; i < count; i++) {
        GtkTreeIter iter;
        gtk_list_store_append(ui.store, &iter);
        gtk_list_store_set(ui.store, &iter, 0, items[i].server, 1, items[i].topic, -1);
    }

    ui.treeview = gtk_tree_view_new_with_model(GTK_TREE_MODEL(ui.store));
    g_object_unref(ui.store);

    GtkCellRenderer *renderer = gtk_cell_renderer_text_new();
    GtkTreeViewColumn *col1 = gtk_tree_view_column_new_with_attributes("Server", renderer, "text", 0, NULL);
    gtk_tree_view_column_set_min_width(col1, 220);
    gtk_tree_view_column_set_resizable(col1, TRUE);
    gtk_tree_view_append_column(GTK_TREE_VIEW(ui.treeview), col1);

    GtkTreeViewColumn *col2 = gtk_tree_view_column_new_with_attributes("Topic", renderer, "text", 1, NULL);
    gtk_tree_view_column_set_min_width(col2, 160);
    gtk_tree_view_column_set_resizable(col2, TRUE);
    gtk_tree_view_append_column(GTK_TREE_VIEW(ui.treeview), col2);

    GtkWidget *scrolled = gtk_scrolled_window_new(NULL, NULL);
    gtk_scrolled_window_set_policy(GTK_SCROLLED_WINDOW(scrolled), GTK_POLICY_AUTOMATIC, GTK_POLICY_AUTOMATIC);
    gtk_scrolled_window_set_shadow_type(GTK_SCROLLED_WINDOW(scrolled), GTK_SHADOW_IN);
    gtk_container_add(GTK_CONTAINER(scrolled), ui.treeview);
    gtk_box_pack_start(GTK_BOX(main_box), scrolled, TRUE, TRUE, 0);

    GtkWidget *server_box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    GtkWidget *server_lbl = gtk_label_new("Server URL:");
    gtk_widget_set_size_request(server_lbl, 85, -1);
    gtk_widget_set_halign(server_lbl, GTK_ALIGN_START);
    ui.server_entry = gtk_entry_new();
    gtk_entry_set_text(GTK_ENTRY(ui.server_entry), "https://ntfy.sh");
    gtk_box_pack_start(GTK_BOX(server_box), server_lbl, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(server_box), ui.server_entry, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(main_box), server_box, FALSE, FALSE, 0);

    GtkWidget *topic_box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    GtkWidget *topic_lbl = gtk_label_new("Topic:");
    gtk_widget_set_size_request(topic_lbl, 85, -1);
    gtk_widget_set_halign(topic_lbl, GTK_ALIGN_START);
    ui.topic_entry = gtk_entry_new();
    gtk_entry_set_placeholder_text(GTK_ENTRY(ui.topic_entry), "e.g. my-topic");
    gtk_box_pack_start(GTK_BOX(topic_box), topic_lbl, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(topic_box), ui.topic_entry, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(main_box), topic_box, FALSE, FALSE, 0);

    GtkWidget *btn_box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    GtkWidget *add_btn = gtk_button_new_with_label("Add");
    GtkWidget *rem_btn = gtk_button_new_with_label("Remove");
    g_signal_connect(add_btn, "clicked", G_CALLBACK(on_add_clicked), &ui);
    g_signal_connect(rem_btn, "clicked", G_CALLBACK(on_remove_clicked), &ui);
    gtk_box_pack_start(GTK_BOX(btn_box), add_btn, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(btn_box), rem_btn, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(main_box), btn_box, FALSE, FALSE, 0);

    ui.autorun_check = gtk_check_button_new_with_label("Run automatically when system starts");
    gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(ui.autorun_check), initial_autorun ? TRUE : FALSE);
    gtk_box_pack_start(GTK_BOX(main_box), ui.autorun_check, FALSE, FALSE, 0);

    GtkWidget *bottom_box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    GtkWidget *save_btn = gtk_button_new_with_label("Save & Apply");
    gtk_widget_set_size_request(save_btn, 110, -1);
    g_signal_connect(save_btn, "clicked", G_CALLBACK(on_save_clicked), &ui);
    gtk_box_pack_end(GTK_BOX(bottom_box), save_btn, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(main_box), bottom_box, FALSE, FALSE, 0);

    gtk_widget_show_all(ui.window);
    if (auto_close_ms > 0) {
        g_timeout_add((guint)auto_close_ms, smoke_close_cb, ui.window);
    }
    gtk_main();

    if (ui.saved) {
        *out_json = ui.result_json;
        *out_autorun = ui.result_autorun;
        return 1;
    }
    if (ui.result_json) {
        g_free(ui.result_json);
    }
    return 0;
}
*/
import "C"
import (
	"encoding/json"
	"fmt"
	"log"
	"unsafe"
)

// openSettingsWindow creates and runs the native Linux GTK-3 settings dialog.
func openSettingsWindow() {
	cfgPath, _ := getConfigPath()
	configs, err := loadConfig()
	if err != nil {
		msg := fmt.Sprintf("Failed to load configuration from:\n%s\n\nError: %v\n\nYour existing file was NOT modified. Please fix or back up the file before opening Settings again.", cfgPath, err)
		log.Print(msg)
		cTitle := C.CString("Configuration Error")
		cMsg := C.CString(msg)
		C.show_standalone_error_dialog(cTitle, cMsg)
		C.free(unsafe.Pointer(cTitle))
		C.free(unsafe.Pointer(cMsg))
		return
	}

	initialAutoRun := IsAutoRunRegistered()
	var cAutoRun C.int
	if initialAutoRun {
		cAutoRun = 1
	}

	var cItems []C.CSubscription
	if len(configs) > 0 {
		cItems = make([]C.CSubscription, len(configs))
		for i, c := range configs {
			cItems[i].server = C.CString(c.Server)
			cItems[i].topic = C.CString(c.Topic)
		}
		defer func() {
			for _, item := range cItems {
				C.free(unsafe.Pointer(item.server))
				C.free(unsafe.Pointer(item.topic))
			}
		}()
	}

	var itemsPtr *C.CSubscription
	if len(cItems) > 0 {
		itemsPtr = &cItems[0]
	}

	var outJSON *C.char
	var outAutoRun C.int

	var iconPtr unsafe.Pointer
	if len(iconBytes) > 0 {
		iconPtr = unsafe.Pointer(&iconBytes[0])
	}

	res := C.run_gtk_settings_dialog(
		itemsPtr,
		C.int(len(configs)),
		cAutoRun,
		iconPtr,
		C.int(len(iconBytes)),
		0,
		&outJSON,
		&outAutoRun,
	)

	if res == -1 {
		log.Println("Failed to initialize GTK-3 display; cannot open Settings window.")
		return
	}

	if res == 1 && outJSON != nil {
		defer C.free(unsafe.Pointer(outJSON))
		jsonBytes := []byte(C.GoString(outJSON))

		var updatedConfigs []SubscriptionConfig
		if err := json.Unmarshal(jsonBytes, &updatedConfigs); err == nil {
			if saveErr := saveConfig(updatedConfigs); saveErr != nil {
				log.Printf("Failed to save config: %v", saveErr)
			}
		}

		newAutoRun := outAutoRun == 1
		if newAutoRun != initialAutoRun {
			if newAutoRun {
				if err := SaveConfigAndSetupAutoRun(); err != nil {
					log.Printf("Failed to enable autostart: %v", err)
				}
			} else {
				if err := RemoveAutoRun(); err != nil {
					log.Printf("Failed to disable autostart: %v", err)
				}
			}
		}
	}
}

func smokeTestGTKSettingsWindow() int {
	var outJSON *C.char
	var outAutoRun C.int
	item := C.CSubscription{
		server: C.CString("https://ntfy.sh"),
		topic:  C.CString("smoke-test"),
	}
	defer func() {
		C.free(unsafe.Pointer(item.server))
		C.free(unsafe.Pointer(item.topic))
	}()
	var iconPtr unsafe.Pointer
	if len(iconBytes) > 0 {
		iconPtr = unsafe.Pointer(&iconBytes[0])
	}
	res := C.run_gtk_settings_dialog(&item, 1, 0, iconPtr, C.int(len(iconBytes)), 50, &outJSON, &outAutoRun)
	if outJSON != nil {
		C.free(unsafe.Pointer(outJSON))
	}
	return int(res)
}
