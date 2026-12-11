package admin

import (
	"io"
	"net/url"
	"strings"
	"testing"

	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/validation"
	"golang.org/x/net/html"
)

// controlAttributes reads the named native control without depending on the
// order in which templ serialized its HTML attributes.
func controlAttributes(t *testing.T, body, element, name string) map[string]string {
	t.Helper()
	tokens := html.NewTokenizer(strings.NewReader(body))
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			if err := tokens.Err(); err != io.EOF {
				t.Fatal(err)
			}
			t.Fatalf("missing %s control %q", element, name)
		case html.StartTagToken, html.SelfClosingTagToken:
			tag := tokens.Token()
			if tag.Data != element {
				continue
			}
			attrs := make(map[string]string, len(tag.Attr))
			for _, a := range tag.Attr {
				attrs[a.Key] = a.Val
			}
			if attrs["name"] == name {
				return attrs
			}
		}
	}
}

func TestChoiceSearchRenderingKeepsSelectionSeparateFromSearchMembership(t *testing.T) {
	const large = int64(9007199254740993)
	field, err := forms.ModelMultipleChoiceField("members", forms.WithRequired(false), forms.WithChoices(
		forms.Choice{Value: forms.Integer(large), Label: "Selected <member>"},
		forms.Choice{Value: forms.Integer(88), Label: "Resolved but not selected"},
	))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := forms.NewSpec([]forms.Field{field})
	if err != nil {
		t.Fatal(err)
	}
	form, err := spec.Unbound(map[string]forms.Value{"members": forms.Integers(large)})
	if err != nil {
		t.Fatal(err)
	}
	view := choiceFieldView{URL: "/admin/team/change/choices/members/?id=1", Limit: 2, More: true, Items: []forms.Choice{
		{Value: forms.Integer(0), Label: "Zero"},
		{Value: forms.Integer(-4), Label: `<img src=x onerror="alert(1)">`},
	}}
	fields := formFieldContext(i18n.Messages{}, spec.Fields(), form, nil, "rows-2-", false, map[string]choiceFieldView{"members": view})
	site := newSiteApplicationHarness(t, 2).site
	var rendered strings.Builder
	if err := adminField(fields[0], site.widgets).Render(t.Context(), &rendered); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	control := controlAttributes(t, body, "select", "rows-2-members")
	if _, multiple := control["multiple"]; !multiple || control["id"] != "rows-2-members-choices" || control["aria-describedby"] != "rows-2-members-choice-status" {
		t.Fatalf("searchable multiple control: %v", control)
	}
	for _, expected := range []string{
		`<option value="9007199254740993" selected>Selected &lt;member&gt;</option>`,
		`<option value="0" data-choice-page>Zero</option>`,
		`<option value="-4" data-choice-page>&lt;img`,
		`data-choice-url="/admin/team/change/choices/members/?id=1"`,
		`data-choice-controls hidden`, `data-choice-clear`, `aria-live="polite"`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("missing %q in %s", expected, body)
		}
	}
	for _, forbidden := range []string{`<img`, `value="88"`, `name="rows-2-members-choice-query"`} {
		if strings.Contains(body, forbidden) {
			t.Errorf("unexpected %q in %s", forbidden, body)
		}
	}
	// A searched choice is visible but cannot become a valid submitted member
	// until the caller resolves it for this request's server-side form.
	bound, err := spec.Bind(t.Context(), forms.NewData(map[string][]string{"members": {"0"}}), nil)
	if err != nil {
		t.Fatal(err)
	}
	if bound.Valid() || len(field.Choices()) != 2 || len(spec.Fields()[0].Choices()) != 2 {
		t.Fatal("rendering widened or changed resolved membership")
	}
}

func TestChoiceSearchRenderingRetainsRejectedValuesAndReadOnlyIdentifiers(t *testing.T) {
	field, err := forms.ModelChoiceField("owner", forms.WithRequired(false), forms.WithNullable())
	if err != nil {
		t.Fatal(err)
	}
	spec, err := forms.NewSpec([]forms.Field{field})
	if err != nil {
		t.Fatal(err)
	}
	site := newSiteApplicationHarness(t, 2).site
	for _, readonly := range []bool{false, true} {
		name := "rejected"
		if readonly {
			name = "readonly"
		}
		t.Run(name, func(t *testing.T) {
			raw := url.Values{"owner": {`<bad & "key">`}}
			form, err := spec.Bind(t.Context(), forms.NewData(raw), nil)
			if readonly {
				form, err = spec.Unbound(map[string]forms.Value{"owner": forms.Integer(-7)})
			}
			if err != nil {
				t.Fatal(err)
			}
			view := choiceFieldView{Limit: 25, Disabled: readonly}
			if !readonly {
				view.URL = "/admin/team/add/choices/owner/"
			}
			fields := formFieldContext(i18n.Messages{}, spec.Fields(), form, raw, "", true, map[string]choiceFieldView{"owner": view})
			var rendered strings.Builder
			if err := adminField(fields[0], site.widgets).Render(t.Context(), &rendered); err != nil {
				t.Fatal(err)
			}
			body := rendered.String()
			if strings.Contains(body, "<bad") {
				t.Fatal("unescaped rejected value", body)
			}
			control := controlAttributes(t, body, "select", "owner")
			if !readonly && (control["aria-invalid"] != "true" || control["aria-describedby"] != "owner-choice-status owner-errors" || !strings.Contains(body, `id="owner-errors"`)) {
				t.Fatal("rejected choice missing error and search status", control)
			}
			if readonly {
				if !strings.Contains(body, `<option value="-7" selected>-7</option>`) || !strings.Contains(body, `data-choice-disabled`) || !strings.Contains(body, `data-choice-url=""`) || strings.Contains(body, "not a current choice") {
					t.Fatal("readonly identity or search state lost", body)
				}
			} else if !strings.Contains(body, `&lt;bad &amp; &#34;key&#34;&gt;`) || !strings.Contains(body, `data-error-code="invalid_choice"`) {
				t.Fatal("rejected selection was not preserved", body)
			}
		})
	}
}

// A writer rejection happens after the original form was valid. Rendering must
// not reuse either the original resolved label or a prior search-page label.
func TestChoiceSearchRenderingDiscardsLabelsAfterLateMembershipRejection(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		for _, searchable := range []bool{false, true} {
			field, err := forms.ModelChoiceField("target", forms.WithChoices(forms.Choice{Value: forms.Integer(7), Label: "Revoked resolved label"}))
			if multiple {
				field, err = forms.ModelMultipleChoiceField("target", forms.WithChoices(forms.Choice{Value: forms.Integer(7), Label: "Revoked resolved label"}))
			}
			if err != nil {
				t.Fatal(err)
			}
			spec, err := forms.NewSpec([]forms.Field{field})
			if err != nil {
				t.Fatal(err)
			}
			raw := url.Values{"target": {"7"}}
			form, err := spec.Bind(t.Context(), forms.NewData(raw), nil)
			if err != nil || !form.Valid() {
				t.Fatal("initial resolve should permit key", err)
			}
			form, err = form.WithErrors(validation.NewErrors(validation.New("target", "invalid_choice")))
			if err != nil {
				t.Fatal(err)
			}
			var views map[string]choiceFieldView
			if searchable {
				views = map[string]choiceFieldView{"target": {URL: "/admin/target/add/choices/target/", Limit: 20, More: true, Items: []forms.Choice{{Value: forms.Integer(7), Label: "Revoked page label"}, {Value: forms.Integer(9), Label: "Prior page row"}}}}
			}
			fields := formFieldContext(i18n.Messages{}, spec.Fields(), form, raw, "", true, views)
			var rendered strings.Builder
			if err := adminField(fields[0], newSiteApplicationHarness(t, 2).site.widgets).Render(t.Context(), &rendered); err != nil {
				t.Fatal(err)
			}
			body := rendered.String()
			if !strings.Contains(body, `<option value="7" selected>7</option>`) || !strings.Contains(body, `data-error-code="invalid_choice"`) || strings.Contains(body, "Revoked") || strings.Contains(body, "Prior page row") || strings.Contains(body, `value="9"`) {
				t.Fatal("late rejection reused stale choice labels", body)
			}
			if got := spec.Fields()[0].Choices(); len(got) != 1 || got[0].Label != "Revoked resolved label" {
				t.Fatal("rendering mutated declared choices")
			}
		}
	}
}
