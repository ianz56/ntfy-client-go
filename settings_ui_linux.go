//go:build linux

package main

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>
#include <stdlib.h>
#include <string.h>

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

static void on_add_clicked(GtkWidget *widget, gpointer data) {
    SettingsUI *ui = (SettingsUI*)data;
    const char *raw_server = gtk_entry_get_text(GTK_ENTRY(ui->server_entry));
    const char *raw_topic = gtk_entry_get_text(GTK_ENTRY(ui->topic_entry));

    gchar *server = g_strstrip(g_strdup(raw_server ? raw_server : ""));
    gchar *topic = g_strstrip(g_strdup(raw_topic ? raw_topic : ""));

    if (strlen(server) == 0) {
        show_message(GTK_WINDOW(ui->window), GTK_MESSAGE_WARNING, "Validation", "Server URL cannot be empty.");
        g_free(server);
        g_free(topic);
        return;
    }
    if (strlen(topic) == 0) {
        show_message(GTK_WINDOW(ui->window), GTK_MESSAGE_WARNING, "Validation", "Topic cannot be empty.");
        g_free(server);
        g_free(topic);
        return;
    }

    // Check duplicate
    GtkTreeIter iter;
    gboolean valid = gtk_tree_model_get_iter_first(GTK_TREE_MODEL(ui->store), &iter);
    while (valid) {
        gchar *s = NULL;
        gchar *t = NULL;
        gtk_tree_model_get(GTK_TREE_MODEL(ui->store), &iter, 0, &s, 1, &t, -1);
        if (s && t && g_strcmp0(s, server) == 0 && g_strcmp0(t, topic) == 0) {
            char warn[512];
            snprintf(warn, sizeof(warn), "Subscription to %s/%s already exists.", server, topic);
            show_message(GTK_WINDOW(ui->window), GTK_MESSAGE_WARNING, "Duplicate", warn);
            g_free(s);
            g_free(t);
            g_free(server);
            g_free(topic);
            return;
        }
        if (s) g_free(s);
        if (t) g_free(t);
        valid = gtk_tree_model_iter_next(GTK_TREE_MODEL(ui->store), &iter);
    }

    gtk_list_store_append(ui->store, &iter);
    gtk_list_store_set(ui->store, &iter, 0, server, 1, topic, -1);
    gtk_entry_set_text(GTK_ENTRY(ui->topic_entry), "");

    g_free(server);
    g_free(topic);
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
    gboolean first = TRUE;
    GtkTreeIter iter;
    gboolean valid = gtk_tree_model_get_iter_first(GTK_TREE_MODEL(ui->store), &iter);

    while (valid) {
        gchar *server = NULL;
        gchar *topic = NULL;
        gtk_tree_model_get(GTK_TREE_MODEL(ui->store), &iter, 0, &server, 1, &topic, -1);
        if (server && topic) {
            if (!first) {
                g_string_append_c(json, ',');
            }
            first = FALSE;
            g_string_append(json, "{\"server\":");
            append_json_escaped(json, server);
            g_string_append(json, ",\"topic\":");
            append_json_escaped(json, topic);
            g_string_append_c(json, '}');
        }
        if (server) g_free(server);
        if (topic) g_free(topic);
        valid = gtk_tree_model_iter_next(GTK_TREE_MODEL(ui->store), &iter);
    }
    g_string_append_c(json, ']');

    ui->result_json = g_string_free(json, FALSE);
    ui->result_autorun = gtk_toggle_button_get_active(GTK_TOGGLE_BUTTON(ui->autorun_check)) ? 1 : 0;
    ui->saved = 1;

    show_message(GTK_WINDOW(ui->window), GTK_MESSAGE_INFO, "Saved", "Configuration saved successfully.");
    gtk_widget_destroy(ui->window);
}

static int run_gtk_settings_dialog(const CSubscription *items, int item_count, int initial_autorun,
                                   const void *icon_bytes, int icon_len,
                                   char **out_json, int *out_autorun) {
    int argc = 0;
    char **argv = NULL;
    if (!gtk_init_check(&argc, &argv)) {
        return -1;
    }

    SettingsUI ui = {0};
    ui.window = gtk_window_new(GTK_WINDOW_TOPLEVEL);
    gtk_window_set_title(GTK_WINDOW(ui.window), "ntfy Client Settings");
    gtk_window_set_default_size(GTK_WINDOW(ui.window), 450, 420);
    gtk_widget_set_size_request(ui.window, 400, 350);
    gtk_container_set_border_width(GTK_CONTAINER(ui.window), 10);

    // Set window icon if provided
    if (icon_bytes && icon_len > 0) {
        GdkPixbufLoader *loader = gdk_pixbuf_loader_new();
        if (gdk_pixbuf_loader_write(loader, (const guchar*)icon_bytes, icon_len, NULL)) {
            gdk_pixbuf_loader_close(loader, NULL);
            GdkPixbuf *pixbuf = gdk_pixbuf_loader_get_pixbuf(loader);
            if (pixbuf) {
                gtk_window_set_icon(GTK_WINDOW(ui.window), pixbuf);
            }
        }
        g_object_unref(loader);
    }

    g_signal_connect(ui.window, "destroy", G_CALLBACK(gtk_main_quit), NULL);

    GtkWidget *main_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
    gtk_container_add(GTK_CONTAINER(ui.window), main_box);

    // Section label
    GtkWidget *lbl_subs = gtk_label_new("Subscriptions:");
    gtk_widget_set_halign(lbl_subs, GTK_ALIGN_START);
    gtk_box_pack_start(GTK_BOX(main_box), lbl_subs, FALSE, FALSE, 0);

    // Subscriptions Table (TreeView + ListStore)
    ui.store = gtk_list_store_new(2, G_TYPE_STRING, G_TYPE_STRING);
    for (int i = 0; i < item_count; i++) {
        GtkTreeIter iter;
        gtk_list_store_append(ui.store, &iter);
        gtk_list_store_set(ui.store, &iter, 0, items[i].server, 1, items[i].topic, -1);
    }

    ui.treeview = gtk_tree_view_new_with_model(GTK_TREE_MODEL(ui.store));
    gtk_tree_view_set_headers_visible(GTK_TREE_VIEW(ui.treeview), TRUE);

    GtkCellRenderer *renderer0 = gtk_cell_renderer_text_new();
    GtkTreeViewColumn *col_server = gtk_tree_view_column_new_with_attributes("Server", renderer0, "text", 0, NULL);
    gtk_tree_view_column_set_min_width(col_server, 220);
    gtk_tree_view_column_set_resizable(col_server, TRUE);
    gtk_tree_view_append_column(GTK_TREE_VIEW(ui.treeview), col_server);

    GtkCellRenderer *renderer1 = gtk_cell_renderer_text_new();
    GtkTreeViewColumn *col_topic = gtk_tree_view_column_new_with_attributes("Topic", renderer1, "text", 1, NULL);
    gtk_tree_view_column_set_min_width(col_topic, 180);
    gtk_tree_view_column_set_resizable(col_topic, TRUE);
    gtk_tree_view_append_column(GTK_TREE_VIEW(ui.treeview), col_topic);

    GtkWidget *scrolled_window = gtk_scrolled_window_new(NULL, NULL);
    gtk_scrolled_window_set_policy(GTK_SCROLLED_WINDOW(scrolled_window), GTK_POLICY_AUTOMATIC, GTK_POLICY_AUTOMATIC);
    gtk_container_add(GTK_CONTAINER(scrolled_window), ui.treeview);
    gtk_box_pack_start(GTK_BOX(main_box), scrolled_window, TRUE, TRUE, 0);

    // Server input row
    GtkWidget *server_box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    GtkWidget *server_lbl = gtk_label_new("Server URL:");
    gtk_widget_set_size_request(server_lbl, 75, -1);
    gtk_widget_set_halign(server_lbl, GTK_ALIGN_START);
    ui.server_entry = gtk_entry_new();
    gtk_entry_set_text(GTK_ENTRY(ui.server_entry), "https://ntfy.sh");
    gtk_box_pack_start(GTK_BOX(server_box), server_lbl, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(server_box), ui.server_entry, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(main_box), server_box, FALSE, FALSE, 0);

    // Topic input row
    GtkWidget *topic_box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    GtkWidget *topic_lbl = gtk_label_new("Topic:");
    gtk_widget_set_size_request(topic_lbl, 75, -1);
    gtk_widget_set_halign(topic_lbl, GTK_ALIGN_START);
    ui.topic_entry = gtk_entry_new();
    gtk_entry_set_placeholder_text(GTK_ENTRY(ui.topic_entry), "e.g. my-topic");
    gtk_box_pack_start(GTK_BOX(topic_box), topic_lbl, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(topic_box), ui.topic_entry, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(main_box), topic_box, FALSE, FALSE, 0);

    // Add / Remove buttons row
    GtkWidget *btn_box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    GtkWidget *add_btn = gtk_button_new_with_label("Add");
    GtkWidget *rem_btn = gtk_button_new_with_label("Remove");
    g_signal_connect(add_btn, "clicked", G_CALLBACK(on_add_clicked), &ui);
    g_signal_connect(rem_btn, "clicked", G_CALLBACK(on_remove_clicked), &ui);
    gtk_box_pack_start(GTK_BOX(btn_box), add_btn, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(btn_box), rem_btn, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(main_box), btn_box, FALSE, FALSE, 0);

    // Autorun checkbox
    ui.autorun_check = gtk_check_button_new_with_label("Run automatically when system starts");
    gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(ui.autorun_check), initial_autorun ? TRUE : FALSE);
    gtk_box_pack_start(GTK_BOX(main_box), ui.autorun_check, FALSE, FALSE, 0);

    // Save & Apply button row
    GtkWidget *bottom_box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    GtkWidget *save_btn = gtk_button_new_with_label("Save & Apply");
    gtk_widget_set_size_request(save_btn, 110, -1);
    g_signal_connect(save_btn, "clicked", G_CALLBACK(on_save_clicked), &ui);
    gtk_box_pack_end(GTK_BOX(bottom_box), save_btn, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(main_box), bottom_box, FALSE, FALSE, 0);

    gtk_widget_show_all(ui.window);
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
	"log"
	"unsafe"
)

// openSettingsWindow creates and runs the native Linux GTK-3 settings dialog.
// This is called when the process is started with the -ui-mode flag.
func openSettingsWindow() {
	configs, err := loadConfig()
	if err != nil {
		configs = []SubscriptionConfig{}
	}

	initialAutoRun := IsAutoRunRegistered()
	var cAutoRun C.int
	if initialAutoRun {
		cAutoRun = 1
	}

	// Prepare C array of subscriptions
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
		&outJSON,
		&outAutoRun,
	)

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

