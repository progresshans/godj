package identityaccount

import (
	"encoding/json"
	"os"
	"testing"

	"golang.org/x/text/language"
)

func TestAccountMessagesMatchGettextReference(t *testing.T) {
	raw, err := os.ReadFile("../../i18n/testdata/django61-language.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Cases []struct {
			Language, Required, Missing string
			SignIn                      string `json:"sign_in"`
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil || len(reference.Cases) == 0 {
		t.Fatal("missing account message observations", err)
	}
	catalogs, err := loadAccountCatalogs()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range reference.Cases {
		tag, err := language.Parse(c.Language)
		if err != nil {
			t.Fatal(err)
		}
		text := catalogs.text(tag)
		if text("Sign in") != c.SignIn || text("This field is required.") != c.Required ||
			text("Project label 100%") != c.Missing || text("") != "" {
			t.Fatalf("account catalog differs from Python gettext for %s", tag)
		}
	}
}
