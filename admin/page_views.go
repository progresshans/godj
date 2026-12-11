package admin

import (
	"github.com/a-h/templ"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/web"
)

type siteNavigation struct {
	IndexPath, LogoutPath, InlineScriptURL, ChoiceScriptURL, Token string
	HasChoiceSearch                                                bool
	Widgets                                                        widgetRegistry
}

func renderSitePage[P any](site *Site, request *web.Request, view P, screen func(P, siteNavigation) templ.Component) (web.Response, error) {
	return site.componentPage(request, func(token string, _ pageLocale) templ.Component {
		return screen(view, siteNavigation{IndexPath: site.basePath + "/", LogoutPath: site.basePath + "/logout/",
			InlineScriptURL: site.inlineScriptPath(), ChoiceScriptURL: site.choiceScriptPath(), Token: token, HasChoiceSearch: site.hasChoiceSearch(), Widgets: site.widgets})
	})
}

type formSections struct {
	Inlines   []inlineGroupView
	Multipart bool
}
type listRowView struct {
	ID            string
	Label         string
	Cells         []displayCell
	ChangeURL     string
	DeleteURL     string
	HistoryURL    string
	CanChange     bool
	CanViewDetail bool
	CanDelete     bool
	HasHistory    bool
}
type actionView struct {
	Name  string
	Label string
	Path  string
}
type listView struct {
	ModelName          string
	ListPath           string
	AddPath            string
	CanAdd             bool
	Search             string
	HasSearch          bool
	Fields             []string
	Objects            []listRowView
	Actions            []actionView
	HasActions         bool
	CollectionCommands []actionView
	Page               string
	PageCount          string
	Total              string
	PreviousURL        string
	HasPrevious        bool
	NextURL            string
	HasNext            bool
	Notice             string
	NoticeTag          string
	HasNotice          bool
	Affected           string
	InvalidPage        bool
}
type formView struct {
	formSections
	Title          string
	Action         string
	SubmitLabel    string
	ListPath       string
	Fields         []FieldView
	NonFieldErrors []FieldError
	Bound          bool
	ReadOnlyFields []readOnlyFieldView
	Commands       []actionView
	HasRevision    bool
	Revision       string
}

// FieldView contains only display data for one form control. Its options and errors belong to this request.
type FieldView struct {
	Name            string
	WidgetControl   string
	WidgetKind      forms.Widget
	ControlID       string
	ErrorID         string
	Invalid         bool
	ReadOnly        bool
	Label           string
	Char            bool
	Password        bool
	File            bool
	Image           bool
	FileInitial     bool
	FileName        string
	FileClear       bool
	ClearName       string
	ClearChecked    bool
	FileReselect    bool
	Hidden          bool
	Email           bool
	URL             bool
	Textarea        bool
	Integer         bool
	Select          bool
	Options         []FieldOption
	Multiple        bool
	ChoiceSearch    bool
	ChoiceURL       string
	ChoiceOffset    string
	ChoiceLimit     string
	ChoiceMore      bool
	ChoiceDisabled  bool
	DateTime        bool
	DateTimeZone    string
	InputHint       string
	Time            bool
	Duration        bool
	Number          bool
	NumberStep      string
	NumberText      bool
	Date            bool
	Boolean         bool
	Required        bool
	BinaryMaxLength int
	Value           string
	Checked         bool
	Errors          []FieldError
}

// The searchable select already describes its choice status. Keep both references
// when that same control also has a validation error.
func (f FieldView) validationAttributes() templ.Attributes {
	description := ""
	if f.ChoiceSearch {
		description = f.Name + "-choice-status"
	}
	if !f.Invalid {
		if description == "" {
			return nil
		}
		return templ.Attributes{"aria-describedby": description}
	}
	if description != "" {
		description += " "
	}
	return templ.Attributes{"aria-invalid": "true", "aria-describedby": description + f.ErrorID}
}

type FieldOption struct {
	Value    string
	Label    string
	Selected bool
	Page     bool
}
type FieldError struct {
	Language string
	Code     string
	Message  string
}
type displayCell struct {
	Text, DateTime, Canonical, Language, Zone, Offset string
}

type readOnlyFieldView struct {
	Name  string
	Label string
	Value displayCell
}
type detailView struct {
	formSections
	Title          string
	ReadOnlyFields []readOnlyFieldView
	ListPath       string
}
type deleteView struct {
	HasRevision bool
	Revision    string
	ModelName   string
	Label       string
	Action      string
	ListPath    string
	Protected   bool
}
type historyEntryView struct {
	Sequence string
	Actor    string
	Action   string
	Label    string
	Changed  string
}
type historyView struct {
	ModelName string
	ObjectID  string
	Entries   []historyEntryView
	ListPath  string
}
type inlineGroupView struct {
	Prefix  string
	Label   string
	Total   string
	Initial string
	Rows    []inlineRowView
	Errors  []FieldError
	CanAdd  bool
	Empty   []inlineRowView
	Minimum string
	Maximum string
}
type inlineRowView struct {
	Index        string
	Number       string
	Prefix       string
	IdentityName string
	Identity     string
	HasRevision  bool
	Revision     string
	ReadOnly     bool
	Fields       []FieldView
	Errors       []FieldError
	CanRemove    bool
	CanOrder     bool
	Order        string
	CanDelete    bool
	Deleted      bool
}
