package identityaccount

import (
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/validation"
	"github.com/progresshans/godj/web"
)

type accountPageData struct {
	Language, ChangePassword, SignIn, SignOut, RequestReset string
	Title, Kind, Message, Action, Submit, Next, Token       string
	LoginPath, PasswordPath, LogoutPath, ResetPath          string
	PreferencesPath, PreferencesLabel                       string
	Login, Done, SignedIn, ResetEnabled                     bool
	Fields                                                  []accountField
	Errors                                                  []accountError
}

type accountField struct {
	Name, Label, Value, Autocomplete string
	Password, Email, Required        bool
	Errors                           []accountError
}

type accountError struct{ Field, Code, Message string }

func (a *Application) render(request *web.Request, kind string, spec forms.Spec, data url.Values, failures validation.Errors, next string) (web.Response, error) {
	token, err := a.auth.CSRFToken(request)
	if err != nil {
		return web.Response{}, err
	}
	locale := a.pageLanguage(request.HTTP())
	text := a.catalogs.text(locale.Tag())
	var fields []accountField
	for _, field := range spec.Fields() {
		value := ""
		if field.Widget() != forms.PasswordInput {
			value = safeText(data.Get(field.Name()))
		}
		autocomplete := "new-password"
		if field.Name() == "username" {
			autocomplete = "username"
		} else if field.Name() == "email" {
			autocomplete = "email"
		} else if field.Name() == "old_password" || field.Name() == "password" {
			autocomplete = "current-password"
		}
		fields = append(fields, accountField{Name: field.Name(), Label: text(field.Label()), Value: value, Autocomplete: autocomplete,
			Password: field.Widget() == forms.PasswordInput, Email: field.Widget() == forms.EmailInput, Required: field.Required(), Errors: errorValues(failures.ByField(validation.Field(field.Name())), text)})
	}
	title, action, submit := "Change password", a.basePath+"/password/", "Change password"
	if kind == "login" {
		title, action, submit = "Sign in", a.basePath+"/login/", "Sign in"
	}
	done, signedIn := kind == "done", kind == "password" || kind == "done"
	message := "Your password has been changed."
	switch kind {
	case "done":
		title = "Password changed"
	case "reset-request":
		title, action, submit = "Reset password", a.basePath+"/reset/", "Send reset link"
	case "reset-sent":
		title, message, done = "Check your email", "If an eligible account uses that email address, you will receive a password reset link.", true
	case "reset-complete":
		title, message, done = "Password reset", "Your password has been reset. You can now sign in with your new password.", true
	case "reset-invalid":
		title, message, done = "Reset link unavailable", "This reset link is invalid or has expired. Request a new link to continue.", true
	case "reset-confirm":
		title, submit = "Choose a new password", "Reset password"
		uid, _ := request.StringParameter("uid")
		action, err = request.ReverseWith(a.namespace+":account-reset-link", web.StringArgument("uid", uid), web.StringArgument("token", resetTokenMarker))
		if err != nil {
			return web.Response{}, err
		}
	}
	page := accountPageData{Language: locale.Tag().String(), ChangePassword: text("Change password"), SignIn: text("Sign in"), SignOut: text("Sign out"), RequestReset: text("Request a password reset"),
		Title: text(title), Kind: kind, Login: kind == "login", Done: done, SignedIn: signedIn, Message: text(message), ResetEnabled: a.resetMailer != nil,
		ResetPath: a.basePath + "/reset/", LoginPath: a.basePath + "/login/", PasswordPath: a.basePath + "/password/", LogoutPath: a.basePath + "/logout/",
		Action: action, Submit: text(submit), Next: next, Token: token.Value(), Fields: fields, Errors: errorValues(failures.ByField(validation.NonField), text)}
	if a.preferences != nil && signedIn {
		page.PreferencesPath, page.PreferencesLabel = a.basePath+"/preferences/", text("Language and time zone")
	}
	response, err := request.RenderHTML(http.StatusOK, accountPage(page).Render)
	if err != nil {
		return web.Response{}, err
	}
	header := locale.Headers(securityHeaders())
	header.Set("Content-Type", "text/html; charset=utf-8")
	response, err = response.WithHeaders(header)
	if err != nil {
		return web.Response{}, err
	}
	return token.Apply(response)
}

func safeText(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(value, "\uFFFD"))
}

func errorValues(failures validation.Errors, text func(string) string) []accountError {
	var result []accountError
	for _, failure := range failures.All() {
		message := "Check this value."
		switch failure.Code() {
		case "invalid":
			message = "Enter a valid value."
		case "required":
			message = "This field is required."
		case "multiple":
			message = "Submit this field once."
		case "max_length":
			message = "This value is too long."
		case "unsupported_language":
			message = "Choose a language supported by this site."
		case "invalid_timezone":
			message = "Choose a time zone from the list."
		case "revision_conflict":
			message = "Your account changed. Review the current settings and save again."
		case "invalid_login":
			message = "Please enter a correct username and password."
		case "password_incorrect":
			message = "Your old password was entered incorrectly. Please enter it again."
		case "password_mismatch":
			message = "The two passwords do not match."
		case "password_too_short":
			message = "This password is too short."
		case "password_too_common":
			message = "This password is too common."
		case "password_entirely_numeric":
			message = "This password is entirely numeric."
		case "password_too_similar":
			message = "This password is too similar to your account information."
		}
		result = append(result, accountError{Field: string(failure.Field()), Code: string(failure.Code()), Message: text(message)})
	}
	return result
}
