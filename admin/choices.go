package admin

import (
	"github.com/progresshans/godj/calendar"
	"github.com/progresshans/godj/clock"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/internal/temporal"
	"github.com/progresshans/godj/schema/ir"
	"strconv"
	"strings"
)

func modelChoiceLabels(model ir.Model, selected []string) map[string]map[ir.Scalar]string {
	labels := make(map[string]map[ir.Scalar]string)
	for _, name := range selected {
		for _, field := range model.Fields {
			if field.Name != name || len(field.Choices) == 0 {
				continue
			}
			values := make(map[ir.Scalar]string, len(field.Choices))
			for _, choice := range field.Choices {
				values[choice.Value] = choice.Label
			}
			labels[name] = values
		}
	}
	return labels
}

// Snapshots have already been validated in their model wire representation.
// Keep keys, choice labels, and application-provided display text intact.
func (model registeredModel) displayValue(formats i18n.Formats, name string, value forms.Value) string {
	field := model.storedFields[name]
	if formats.Enabled() && !value.IsNull() && !field.PrimaryKey && len(field.Choices) == 0 {
		text, _ := value.AsString()
		switch field.Kind {
		case ir.FieldInteger:
			if n, ok := value.AsInteger(); ok {
				return formats.Number(strconv.FormatInt(n, 10))
			}
		case ir.FieldFloat:
			if n, err := strconv.ParseFloat(text, 64); err == nil {
				if formatted, ok := formats.Float(n); ok {
					return formatted
				}
			}
		case ir.FieldDecimal:
			return formats.Number(text)
		case ir.FieldDate:
			if d, err := calendar.Parse(text); err == nil {
				return formats.Date(d)
			}
		case ir.FieldTime:
			if c, err := clock.Parse(text); err == nil {
				return formats.Time(c)
			}
		case ir.FieldDateTime:
			if t, err := temporal.ParseCanonical(text); err == nil {
				return formats.Civil(t) + " UTC"
			}
		}
	}
	return choiceDisplayValue(model.choiceLabels[name], value)
}

func choiceDisplayValue(labels map[ir.Scalar]string, value forms.Value) string {
	if text, ok := value.AsString(); ok {
		if label, ok := labels[ir.Scalar{Kind: ir.ScalarString, String: text}]; ok {
			return label
		}
		return text
	}
	if n, ok := value.AsInteger(); ok {
		if label, ok := labels[ir.Scalar{Kind: ir.ScalarInteger, Integer: n}]; ok {
			return label
		}
		return strconv.FormatInt(n, 10)
	}
	if b, ok := value.AsBoolean(); ok {
		if b {
			return "True"
		}
		return "False"
	}
	if ids, ok := value.AsIntegers(); ok {
		keys := make([]string, len(ids))
		for i, id := range ids {
			keys[i] = strconv.FormatInt(id, 10)
		}
		return strings.Join(keys, ", ")
	}
	return ""
}

func choiceOptionValues(field forms.Field, selections ...string) []FieldOption {
	if field.Widget() == forms.SelectMultiple {
		return multipleChoiceOptionValues(field, selections)
	}
	selected := ""
	if len(selections) > 0 {
		selected = selections[0]
	}
	if field.Widget() != forms.Select && field.Widget() != forms.NullBooleanSelect {
		return nil
	}
	choices := field.Choices()
	options := make([]FieldOption, 0, len(choices)+2)
	appendOption := func(value, label string) {
		options = append(options, FieldOption{
			Value:    value,
			Label:    label,
			Selected: value == selected,
		})
	}
	if field.Widget() == forms.NullBooleanSelect {
		for _, option := range [][2]string{{"unknown", "Unknown"}, {"true", "Yes"}, {"false", "No"}} {
			appendOption(option[0], option[1])
		}
		return options
	}
	hasEmpty, hasSelected := false, selected == ""
	for _, choice := range choices {
		hasEmpty = hasEmpty || choice.InputValue() == ""
		hasSelected = hasSelected || choice.InputValue() == selected
	}
	if !hasEmpty {
		appendOption("", "---------")
	}
	// Preserve an old or rejected value visibly. Opening a change form must not
	// silently select the first allowed value; normal binding still rejects it.
	if !hasSelected {
		appendOption(selected, selected+" (not a current choice)")
	}
	for _, choice := range choices {
		appendOption(choice.InputValue(), choice.Label)
	}
	return options
}

func multipleChoiceOptionValues(field forms.Field, selected []string) []FieldOption {
	chosen := make(map[string]bool, len(selected))
	for _, value := range selected {
		chosen[value] = true
	}
	choices := field.Choices()
	known := make(map[string]bool, len(choices))
	for _, choice := range choices {
		known[choice.InputValue()] = true
	}
	result := make([]FieldOption, 0, len(choices)+len(selected))
	appendOption := func(value, label string, chosen bool) {
		result = append(result, FieldOption{
			Value:    value,
			Label:    label,
			Selected: chosen,
		})
	}
	for _, value := range selected {
		if !known[value] {
			appendOption(value, value+" (not a current choice)", true)
			known[value] = true
		}
	}
	for _, choice := range choices {
		appendOption(choice.InputValue(), choice.Label, chosen[choice.InputValue()])
	}
	return result
}
