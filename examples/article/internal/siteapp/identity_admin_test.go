package siteapp

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/auth/passwordpolicy"
	"github.com/progresshans/godj/examples/article/internal/accounttest"
	accountmodel "github.com/progresshans/godj/identity/model"
	"github.com/progresshans/godj/identity/models"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/validation"
	"github.com/progresshans/godj/web/sessionauth"
)

func TestArticleCompositionPublishesIdentityAdminWithDurableUserCreation(t *testing.T) {
	backend := openSiteAppStateBackend(t, "identity-admin-composition")
	migrateSiteAppState(t, t.Context(), backend)
	bootstrap, err := accounttest.Provision(t.Context(), backend, "admin", "admin-secret-password")
	if err != nil {
		t.Fatal(err)
	}
	minimum, err := passwordpolicy.NewMinimumLengthValidator(8)
	if err != nil {
		t.Fatal(err)
	}
	validators := []accountmodel.PasswordValidator[models.User]{func(_ context.Context, raw string, _ orm.ModelView[models.User]) (validation.Errors, error) {
		return minimum.ValidatePassword(raw, nil), nil
	}}
	config := NewConfig(backend).WithLoopbackAuthentication().WithPasswordValidators(validators...)
	validators[0] = nil // Configuration must own its policy slice.
	application, err := New(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(application)
	defer server.Close()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	call := func(method, path string, data url.Values, status int) string {
		t.Helper()
		var body io.Reader
		if data != nil {
			body = strings.NewReader(data.Encode())
		}
		request, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, body)
		if err != nil {
			t.Fatal(err)
		}
		if data != nil {
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(response.Body)
		closed := response.Body.Close()
		if err != nil || closed != nil {
			t.Fatal(err, closed)
		}
		if response.StatusCode != status {
			t.Fatalf("%s %s = %d: %s", method, path, response.StatusCode, content)
		}
		for _, secret := range []string{"encoded_password", "admin-secret-password", "new-member-password"} {
			if strings.Contains(string(content), secret) {
				t.Fatal("composition exposed private input")
			}
		}
		return string(content)
	}
	token := func(body string) string {
		match := regexp.MustCompile(`name="csrfmiddlewaretoken" value="([A-Za-z0-9_-]{128})"`).FindStringSubmatch(body)
		if len(match) != 2 {
			t.Fatal("composition lost CSRF")
		}
		return match[1]
	}
	login := call("GET", "/admin/login/", nil, 200)
	if !strings.Contains(login, "<title>Article administration login</title>") {
		t.Fatal("the embedded login form did not include the Article site title")
	}
	call("POST", "/admin/login/", url.Values{"csrfmiddlewaretoken": {token(login)}, "username": {"admin"}, "password": {"admin-secret-password"}, "next": {"/admin/"}}, 302)
	root, err := models.UserObjects.Using(backend).Filter(models.UserFields.ID.Exact(bootstrap.Account.ID)).Get(t.Context())
	if err != nil || root.LastLogin == nil {
		t.Fatal("Article Admin login did not persist the selected observation", err)
	}
	rootPage := call("GET", "/admin/users/change/?id="+strconv.FormatInt(root.ID, 10), nil, 200)
	if !strings.Contains(rootPage, `data-field-name="last_login">`+root.LastLogin.UTC().Format(time.RFC3339Nano)) || strings.Contains(rootPage, ` name="last_login"`) {
		t.Fatal("Article policy lost the read-only login timestamp")
	}
	index := call("GET", "/admin/", nil, 200)
	document, err := html.Parse(strings.NewReader(index))
	if err != nil {
		t.Fatal(err)
	}
	var title, heading []string
	for node := range document.Descendants() {
		if node.Type != html.ElementNode || (node.Data != "title" && node.Data != "h1") {
			continue
		}
		var content strings.Builder
		for child := range node.Descendants() {
			if child.Type == html.TextNode {
				content.WriteString(child.Data)
			}
		}
		if node.Data == "title" {
			title = append(title, strings.TrimSpace(content.String()))
		} else {
			if !slices.Contains(node.Attr, html.Attribute{Key: "data-site", Val: "article"}) {
				t.Fatal("Article heading component was not used")
			}
			heading = append(heading, strings.TrimSpace(content.String()))
		}
	}
	wantTitle := []string{"Article administration"}
	if !slices.Equal(title, wantTitle) || !slices.Equal(heading, wantTitle) {
		t.Fatalf("authenticated Admin title = %q, heading = %q", title, heading)
	}
	for _, path := range []string{"/admin/users/", "/admin/groups/", "/admin/permissions/", "/admin/articles/"} {
		if !strings.Contains(index, path) {
			t.Fatal("composition did not register model", path)
		}
		call("GET", path, nil, 200)
	}
	add := call("GET", "/admin/users/add/", nil, 200)
	if strings.Contains(add, `data-field-name="last_login"`) || strings.Contains(add, ` name="last_login"`) {
		t.Fatal("Article creation exposed server-owned login observation")
	}
	rejected := call("POST", "/admin/users/add/", url.Values{"csrfmiddlewaretoken": {token(add)}, "username": {"Rejected"}, "password1": {"¹²³⁴⁵⁶⁷⁸"}, "password2": {"¹²³⁴⁵⁶⁷⁸"}}, 200)
	if !strings.Contains(rejected, `data-error-code="password_entirely_numeric"`) || strings.Contains(rejected, "¹²³⁴⁵⁶⁷⁸") {
		t.Fatal("Article Admin lost built-in policy or exposed password")
	}
	request, err := http.NewRequestWithContext(t.Context(), "POST", server.URL+"/api/identity/accounts/", strings.NewReader(`{"fields":{"username":"Rejected"},"credential":{"password":"¹²³⁴⁵⁶⁷⁸"}}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(sessionauth.DefaultCSRFHeader, token(rejected))
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	content, err := io.ReadAll(response.Body)
	closed := response.Body.Close()
	if err != nil || closed != nil || response.StatusCode != 400 || !strings.Contains(string(content), `"code":"password_entirely_numeric"`) || strings.Contains(string(content), "¹²³⁴⁵⁶⁷⁸") {
		t.Fatal("Article JSON API differs from Admin password policy", response.StatusCode, string(content), err, closed)
	}
	if count, err := models.UserObjects.Using(backend).Count(t.Context()); err != nil || count != 1 {
		t.Fatal("rejected Article password wrote user", err)
	}
	add = call("GET", "/admin/users/add/", nil, 200)
	call("POST", "/admin/users/add/", url.Values{"csrfmiddlewaretoken": {token(add)}, "username": {" Ｆｒｅｄ "}, "active": {"true"}, "password1": {"new-member-password"}, "password2": {"new-member-password"}}, 302)
	row, found, err := models.UserObjects.Using(backend).Filter(models.UserFields.Username.Exact("Fred")).OrderBy(models.UserFields.ID.Asc()).First(t.Context())
	if err != nil || !found || row.ID == bootstrap.Account.ID || row.PrincipalID == "" || !row.Active || row.Staff || row.Superuser {
		t.Fatal("composition did not persist safe new user", err)
	}
	path := "/admin/users/change/?id=" + strconv.FormatInt(row.ID, 10)
	page := call("GET", path, nil, 200)
	if row.LastLogin != nil || !strings.Contains(page, `data-field-name="last_login">Never`) {
		t.Fatal("new Article account fabricated a login observation")
	}
	call("POST", path, url.Values{"csrfmiddlewaretoken": {token(page)}, "expected_revision": {strconv.FormatInt(row.Revision, 10)}, "last_login": {"2000-01-01T00:00:00Z"}}, 400)
	after, err := models.UserObjects.Using(backend).Filter(models.UserFields.ID.Exact(row.ID)).Get(t.Context())
	if err != nil || !reflect.DeepEqual(after, row) {
		t.Fatal("Article Admin accepted a forged login observation", err)
	}
	hasher, err := auth.NewDefaultPBKDF2()
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := hasher.Verify(t.Context(), "new-member-password", row.EncodedPassword); err != nil || !ok {
		t.Fatal("composition did not persist valid password", err)
	}
}
