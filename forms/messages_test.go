package forms_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/validation"
	"golang.org/x/text/language"
)

type messageCase struct {
	Kind, Input           string
	Code                  validation.Code
	Limit, Digits, Places int
}

func messageTestField(c messageCase) (forms.Field, error) {
	const name = "value"
	switch c.Kind {
	case "integer":
		return forms.IntegerField(name)
	case "minimum", "maximum":
		return forms.IntegerField(name, forms.WithValidators(forms.FieldValidatorFunc(func(v forms.Value) validation.Errors {
			n, _ := v.AsInteger()
			if n < 0 {
				return validation.NewErrors(validation.New(name, "min_value", validation.NewParam("limit_value", "0")))
			}
			if n > 10 {
				return validation.NewErrors(validation.New(name, "max_value", validation.NewParam("limit_value", "10")))
			}
			return validation.Errors{}
		})))
	case "float":
		return forms.FloatField(name)
	case "decimal":
		return forms.DecimalField(name, 10, 2)
	case "digits", "places", "whole":
		return forms.DecimalField(name, c.Digits, c.Places)
	case "date":
		return forms.DateField(name)
	case "datetime":
		return forms.DateTimeField(name)
	case "time":
		return forms.TimeField(name)
	case "duration":
		return forms.DurationField(name)
	case "json":
		return forms.JSONField(name)
	case "uuid":
		return forms.UUIDField(name)
	case "email":
		return forms.EmailField(name)
	case "url":
		return forms.URLField(name)
	case "slug", "unicode_slug":
		return forms.SlugField(name, forms.WithAllowUnicode(c.Kind == "unicode_slug"))
	case "length":
		return forms.CharField(name, forms.WithMaxLength(c.Limit))
	case "required", "char", "too_many", "too_few":
		return forms.CharField(name)
	}
	return forms.Field{}, fmt.Errorf("unknown reference field %s", c.Kind)
}

func messageTestViolation(t *testing.T, c messageCase) (forms.Spec, validation.Violation) {
	t.Helper()
	field, err := messageTestField(c)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := forms.NewSpec([]forms.Field{field})
	if err != nil {
		t.Fatal(err)
	}
	var failures validation.Errors
	if c.Kind == "too_many" || c.Kind == "too_few" {
		config := forms.DefaultSetConfig()
		config.ValidateMin, config.ValidateMax = true, true
		count := 0
		if c.Kind == "too_many" {
			config.MaxForms = c.Limit
			count = c.Limit + 1
		} else {
			config.MinForms = c.Limit
		}
		setSpec, err := forms.NewSetSpec(spec, config)
		if err != nil {
			t.Fatal(err)
		}
		set, err := setSpec.Bind(t.Context(), forms.NewData(map[string][]string{"form-TOTAL_FORMS": {strconv.Itoa(count)}, "form-INITIAL_FORMS": {"0"}}), nil)
		if err != nil {
			t.Fatal(err)
		}
		failures = set.NonFormErrors()
	} else {
		form, err := spec.Bind(t.Context(), forms.NewData(map[string][]string{"value": {c.Input}}), nil)
		if err != nil {
			t.Fatal(err)
		}
		failures = form.Errors()
	}
	v, ok := failures.At(0)
	if !ok || failures.Len() != 1 || v.Code() != c.Code {
		t.Fatalf("field %s %q: got %+v, want %s", c.Kind, c.Input, failures.All(), c.Code)
	}
	return spec, v
}

func TestValidationMessagesMatchBoundDjangoFieldsAndFormsets(t *testing.T) {
	raw, err := os.ReadFile("testdata/validation-messages-django61.json")
	if err != nil {
		t.Fatal(err)
	}
	var ref struct {
		Django  string
		Cases   []messageCase
		Digests map[string]string `json:"sha256_by_language"`
	}
	if err := json.Unmarshal(raw, &ref); err != nil {
		t.Fatal(err)
	}
	if ref.Django != "6.1" || len(ref.Digests) != 112 || len(ref.Cases) != 54 {
		t.Fatal("incomplete Django reference")
	}
	catalog, err := forms.LoadErrorCatalog(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	type rejected struct {
		spec      forms.Spec
		violation validation.Violation
	}
	cases := make([]rejected, len(ref.Cases))
	for i, c := range ref.Cases {
		cases[i].spec, cases[i].violation = messageTestViolation(t, c)
	}
	for tag, want := range ref.Digests {
		m := catalog.For(language.MustParse(tag))
		h := sha256.New()
		for _, c := range cases {
			text := c.spec.ErrorMessage(m, c.violation)
			fmt.Fprintln(h, c.violation.Code())
			fmt.Fprintln(h, text.Text)
			if text.Language == language.Und {
				t.Fatalf("%s/%s missing language", tag, c.violation.Code())
			}
		}
		if got := fmt.Sprintf("%x", h.Sum(nil)); got != want {
			t.Errorf("Django validation messages %s: got %s, want %s", tag, got, want)
		}
	}
}

func TestValidationMessagesKeepDiagnosticsPrivateAndFieldOverridesLocal(t *testing.T) {
	catalog, err := forms.LoadErrorCatalog(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	ko := catalog.For(language.Korean)
	field, err := forms.CharField("quantity", forms.WithErrorMessage("required", func(m i18n.Messages) i18n.Translation {
		return i18n.Translate(m, "Enter a whole number.")
	}))
	if err != nil {
		t.Fatal(err)
	}
	password, err := forms.CharField("password", forms.WithWidget(forms.PasswordInput))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := forms.NewSpec([]forms.Field{field, password})
	if err != nil {
		t.Fatal(err)
	}
	v := validation.New("quantity", "required", validation.NewParam("value", "private detail"))
	if got := spec.ErrorMessage(ko, v); got.Text != "정수를 입력하세요." || got.Language.String() != "ko" {
		t.Fatal(got)
	}
	if got := password.ErrorMessage(ko, v).Text; got != "필수 항목입니다." {
		t.Fatal("unrelated field's override selected", got)
	}
	for _, tc := range []struct {
		v    validation.Violation
		want string
	}{
		{validation.New("password", "max_length", validation.NewParam("limit", "2"), validation.NewParam("actual", "845")), "입력값이 너무 깁니다."},
		{validation.New("quantity", "max_length", validation.NewParam("actual", "9"), validation.NewParam("limit", "private detail")), "입력값이 너무 깁니다."},
		{validation.New("quantity", "unknown_project_code", validation.NewParam("value", "private detail")), "올바른 값을 입력하세요."},
		{validation.New(validation.NonField, "project_code", validation.NewParam("value", "private detail")), "입력한 내용을 확인하고 다시 시도해 주세요."},
	} {
		got := spec.ErrorMessage(ko, tc.v)
		if got.Text != tc.want || strings.Contains(got.Text, "private detail") || got.Language.String() != "ko" {
			t.Fatalf("%s: %+v", tc.v.Code(), got)
		}
	}
	if p := v.Params(); len(p) != 1 || p[0].Value() != "private detail" || v.Code() != "required" {
		t.Fatal("localization changed machine diagnostics")
	}
	if _, err := forms.CharField("bad", forms.WithErrorMessage("required", nil)); err == nil {
		t.Fatal("nil message accepted")
	}
	if _, err := forms.LoadErrorCatalog(t.Context(), nil, fstest.MapFS{"fr/LC_MESSAGES/validation.mo": {Data: []byte("unreadable catalog")}}); err == nil {
		t.Fatal("bad project catalog silently fell back")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := forms.LoadErrorCatalog(ctx, nil, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

// Each root is consulted at the actual language before trying its parents or
// the project default. A private project language may have no calendar data.
func TestValidationCatalogLanguageLayersAndNumericMessages(t *testing.T) {
	project := fstest.MapFS{}
	for _, lang := range []string{"en", "fr_CA", "qaa"} {
		name := lang + "/LC_MESSAGES/validation.mo"
		data, err := os.ReadFile("testdata/validation-project/" + name)
		if err != nil {
			t.Fatal(err)
		}
		project[name] = &fstest.MapFile{Data: data}
	}
	policy, err := i18n.NewLanguages(i18n.Config{Default: "en", Supported: []string{"en", "fr-CA", "qaa"}})
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := forms.LoadErrorCatalog(t.Context(), policy, project)
	if err != nil {
		t.Fatal(err)
	}
	clear(project) // The published catalogs own their data.
	f, err := forms.CharField("title", forms.WithMaxLength(2))
	if err != nil {
		t.Fatal(err)
	}
	fr := catalog.For(language.MustParse("fr-CA"))
	required := validation.New("title", "required")
	selected := i18n.FormatsFor(language.MustParse("qaa"), i18n.FormatOptions{})
	if selected.DisplayLanguage() != "en" || selected.Language().String() != "qaa" {
		t.Fatal("requested translation language lost to calendar fallback")
	}
	tests := []struct {
		messages   i18n.Messages
		v          validation.Violation
		text, lang string
	}{
		{fr, required, "Ce champ est obligatoire.", "fr"},
		{catalog.For(selected.Language()), required, "Project wording.", "qaa"},
		{catalog.For(language.English), required, "Provide a value.", "en"},
		{fr, validation.New("title", "max_length", validation.NewParam("limit", "2"), validation.NewParam("actual", "3")), "3 pour 2 (100%)", "fr-CA"},
		{fr, validation.New("title", "max_value", validation.NewParam("limit_value", "2")), "Saisissez une valeur valide.", "fr"},
		{fr, validation.New("title", "blank"), "Ce champ ne peut pas être vide.", "fr"},
		{fr, validation.New("title", "null"), "Ce champ ne peut pas contenir la valeur nulle.", "fr"},
	}
	for _, tc := range tests {
		text := f.ErrorMessage(tc.messages, tc.v)
		if text.Text != tc.text || text.Language.String() != tc.lang {
			t.Fatalf("%s: got %q in %s, want %q in %s", tc.v.Code(), text.Text, text.Language, tc.text, tc.lang)
		}
	}
}
