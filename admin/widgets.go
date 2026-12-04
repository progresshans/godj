package admin

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"
	"github.com/progresshans/godj/forms"
)

const MaximumWidgetControls = 64

// WidgetControl supplies the input markup for fields that explicitly select this name and kind.
// The site renders labels, error messages, file replacement policy and relation-search controls.
type WidgetControl struct {
	Name   string
	Widget forms.Widget
	Render func(FieldView) templ.Component
}

type WidgetConfig struct{ Entries []WidgetControl }
type widgetRegistry struct{ byName map[string]WidgetControl }

func prepareWidgets(config WidgetConfig, registry Registry) (widgetRegistry, error) {
	result := widgetRegistry{byName: make(map[string]WidgetControl, len(config.Entries))}
	if len(config.Entries) > MaximumWidgetControls {
		return widgetRegistry{}, &ConfigError{Path: "site.widgets", Code: "invalid_configuration"}
	}
	for index, entry := range config.Entries {
		path := fmt.Sprintf("site.widgets.entries[%d]", index)
		if _, err := forms.CharField("probe", forms.WithWidgetControl(entry.Name)); err != nil {
			return widgetRegistry{}, &ConfigError{Path: path + ".name", Code: "invalid", Cause: err}
		}
		if _, duplicate := result.byName[entry.Name]; duplicate {
			return widgetRegistry{}, &ConfigError{Path: path + ".name", Code: "duplicate"}
		}
		if entry.Widget < forms.TextInput || entry.Widget > forms.ClearableFileInput || entry.Widget == forms.PasswordInput || entry.Widget == forms.HiddenInput {
			return widgetRegistry{}, &ConfigError{Path: path + ".widget", Code: "invalid_or_protected"}
		}
		if entry.Render == nil {
			return widgetRegistry{}, &ConfigError{Path: path + ".render", Code: "missing"}
		}
		result.byName[entry.Name] = entry
	}
	check := func(path string, fields []forms.Field) error {
		for _, field := range fields {
			if field.WidgetControl() == "" {
				continue
			}
			entry, found := result.byName[field.WidgetControl()]
			if !found || entry.Widget != field.Widget() {
				return &ConfigError{Path: path + "." + field.Name() + ".widget_control", Code: "missing_or_incompatible"}
			}
		}
		return nil
	}
	for _, model := range registry.models {
		path := "site.models." + model.slug
		type fieldGroup struct {
			path   string
			fields []forms.Field
		}
		groups := []fieldGroup{{path + ".form", model.form.Fields()}, {path + ".create_form", model.createForm.Fields()}}
		for _, command := range model.commands {
			groups = append(groups, fieldGroup{path + ".commands." + command.name, command.form.Fields()})
		}
		for _, command := range model.collectionCommands {
			groups = append(groups, fieldGroup{path + ".collection_commands." + command.name, command.form.Fields()})
		}
		for _, inline := range model.inlines {
			groups = append(groups, fieldGroup{path + ".inlines." + inline.prefix, inline.fields})
		}
		for _, collection := range model.collectionFormSets {
			groups = append(groups, fieldGroup{path + ".collection_sets." + collection.name, collection.fields})
		}
		for _, group := range groups {
			if err := check(group.path, group.fields); err != nil {
				return widgetRegistry{}, err
			}
		}
	}
	return result, nil
}

func (registry widgetRegistry) control(field FieldView) templ.Component {
	if field.WidgetControl == "" {
		return DefaultControl(field)
	}
	if widget, ok := registry.byName[field.WidgetControl]; ok && widget.Widget == field.WidgetKind {
		if component := widget.Render(field); component != nil {
			return component
		}
	}
	return templ.ComponentFunc(func(context.Context, io.Writer) error {
		return &ConfigError{Path: "site.widgets.render", Code: "missing_or_incompatible"}
	})
}
