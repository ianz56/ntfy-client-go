//go:build windows

package main

import (
	"fmt"
	"strings"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

// SubscriptionTableModel implements walk.TableModel to back the subscriptions TableView.
type SubscriptionTableModel struct {
	walk.TableModelBase
	items []SubscriptionConfig
}

// NewSubscriptionTableModel creates a new model from existing configs.
func NewSubscriptionTableModel(items []SubscriptionConfig) *SubscriptionTableModel {
	return &SubscriptionTableModel{items: items}
}

func (m *SubscriptionTableModel) RowCount() int {
	return len(m.items)
}

func (m *SubscriptionTableModel) Value(row, col int) interface{} {
	if row < 0 || row >= len(m.items) {
		return nil
	}
	switch col {
	case 0:
		return m.items[row].Server
	case 1:
		return m.items[row].Topic
	}
	return nil
}

// Add appends a subscription and refreshes the table view.
func (m *SubscriptionTableModel) Add(cfg SubscriptionConfig) {
	m.items = append(m.items, cfg)
	m.PublishRowsReset()
}

// Remove deletes the subscription at index and refreshes the table view.
func (m *SubscriptionTableModel) Remove(index int) {
	if index < 0 || index >= len(m.items) {
		return
	}
	m.items = append(m.items[:index], m.items[index+1:]...)
	m.PublishRowsReset()
}

// Items returns a copy of the current subscription list.
func (m *SubscriptionTableModel) Items() []SubscriptionConfig {
	result := make([]SubscriptionConfig, len(m.items))
	copy(result, m.items)
	return result
}

// HasDuplicate checks if a normalized server+topic combination already exists.
func (m *SubscriptionTableModel) HasDuplicate(server, topic string) bool {
	normServer, err := NormalizeServerURL(server)
	if err != nil {
		normServer = strings.TrimRight(strings.TrimSpace(server), "/")
	}
	normTopic := strings.TrimSpace(topic)

	for _, item := range m.items {
		itemServer, err := NormalizeServerURL(item.Server)
		if err != nil {
			itemServer = strings.TrimRight(strings.TrimSpace(item.Server), "/")
		}
		if itemServer == normServer && strings.TrimSpace(item.Topic) == normTopic {
			return true
		}
	}
	return false
}

// openSettingsWindow creates and runs the native Walk settings dialog.
// This is called when the process is started with the -ui-mode flag.
func openSettingsWindow() {
	cfgPath, _ := getConfigPath()
	configs, err := loadConfig()
	if err != nil {
		walk.MsgBox(nil, "Configuration Error",
			fmt.Sprintf("Failed to load configuration from:\n%s\n\nError: %v\n\nYour existing file was NOT modified. Please fix or back up the file before opening Settings again.",
				cfgPath, err),
			walk.MsgBoxIconError)
		return
	}

	model := NewSubscriptionTableModel(configs)

	var dlg *walk.MainWindow
	var tableView *walk.TableView
	var serverEdit *walk.LineEdit
	var topicEdit *walk.LineEdit
	var autoRunCB *walk.CheckBox

	// suppressAutoRunHandler prevents the OnCheckedChanged callback from firing
	// during programmatic initialization of the checkbox state.
	suppressAutoRunHandler := true

	if _, err := (MainWindow{
		AssignTo: &dlg,
		Title:    "ntfy Client Settings",
		Size:     Size{Width: 450, Height: 400},
		MinSize:  Size{Width: 400, Height: 350},
		Layout:   VBox{},
		OnBoundsChanged: func() {
			// Initialize autorun checkbox on first layout pass.
			// We use this event because it fires after all widgets are created
			// but before the window is interactive, unlike Run() which blocks.
			if autoRunCB != nil && suppressAutoRunHandler {
				autoRunCB.SetChecked(IsAutoRunRegistered())
				// Re-enable handler after initial state is set
				suppressAutoRunHandler = false
			}
		},
		Children: []Widget{
			// --- Subscriptions table ---
			Label{Text: "Subscriptions:"},
			TableView{
				AssignTo:         &tableView,
				AlternatingRowBG: true,
				ColumnsOrderable: false,
				Model:            model,
				Columns: []TableViewColumn{
					{Title: "Server", Width: 220},
					{Title: "Topic", Width: 180},
				},
			},

			// --- Input: Server URL ---
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					Label{Text: "Server URL:", MinSize: Size{Width: 75}},
					LineEdit{
						AssignTo: &serverEdit,
						Text:     "https://ntfy.sh",
					},
				},
			},

			// --- Input: Topic ---
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					Label{Text: "Topic:", MinSize: Size{Width: 75}},
					LineEdit{
						AssignTo:  &topicEdit,
						CueBanner: "e.g. my-topic",
					},
				},
			},

			// --- Add / Remove buttons ---
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					PushButton{
						Text: "Add",
						OnClicked: func() {
							normServer, err := NormalizeServerURL(serverEdit.Text())
							if err != nil {
								walk.MsgBox(dlg, "Validation", err.Error(), walk.MsgBoxIconWarning)
								return
							}
							normTopic, err := ValidateTopic(topicEdit.Text())
							if err != nil {
								walk.MsgBox(dlg, "Validation", err.Error(), walk.MsgBoxIconWarning)
								return
							}
							if model.HasDuplicate(normServer, normTopic) {
								walk.MsgBox(dlg, "Duplicate",
									fmt.Sprintf("Subscription to %s/%s already exists.", normServer, normTopic),
									walk.MsgBoxIconWarning)
								return
							}

							model.Add(SubscriptionConfig{Server: normServer, Topic: normTopic})
							_ = topicEdit.SetText("")
						},
					},
					PushButton{
						Text: "Remove",
						OnClicked: func() {
							idx := tableView.CurrentIndex()
							if idx < 0 {
								walk.MsgBox(dlg, "Selection", "Please select a subscription to remove.", walk.MsgBoxIconInformation)
								return
							}
							model.Remove(idx)
						},
					},
					HSpacer{},
				},
			},

			// --- Autorun checkbox ---
			CheckBox{
				AssignTo: &autoRunCB,
				Text:     "Run automatically when Windows starts",
				OnCheckedChanged: func() {
					if suppressAutoRunHandler {
						return
					}
					if autoRunCB.Checked() {
						if err := SaveConfigAndSetupAutoRun(); err != nil {
							walk.MsgBox(dlg, "Error", "Failed to enable auto-start:\n"+err.Error(), walk.MsgBoxIconError)
							suppressAutoRunHandler = true
							autoRunCB.SetChecked(false)
							suppressAutoRunHandler = false
						}
					} else {
						if err := RemoveAutoRun(); err != nil {
							walk.MsgBox(dlg, "Error", "Failed to disable auto-start:\n"+err.Error(), walk.MsgBoxIconError)
							suppressAutoRunHandler = true
							autoRunCB.SetChecked(true)
							suppressAutoRunHandler = false
						}
					}
				},
			},

			VSpacer{},

			// --- Save & Apply button ---
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					HSpacer{},
					PushButton{
						Text:    "Save && Apply",
						MinSize: Size{Width: 100},
						OnClicked: func() {
							if err := saveConfig(model.Items()); err != nil {
								walk.MsgBox(dlg, "Error",
									"Failed to save configuration:\n"+err.Error(),
									walk.MsgBoxIconError)
								return
							}
							walk.MsgBox(dlg, "Saved", "Configuration saved successfully.", walk.MsgBoxIconInformation)
							dlg.Close()
						},
					},
				},
			},
		},
	}).Run(); err != nil {
		// If the window fails to create (e.g. missing manifest), show a system error
		walk.MsgBox(nil, "Fatal Error",
			"Failed to create settings window:\n"+err.Error()+
				"\n\nMake sure the application manifest is embedded.",
			walk.MsgBoxIconError)
	}
}
