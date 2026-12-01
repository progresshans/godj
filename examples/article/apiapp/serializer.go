package apiapp

import (
	"github.com/progresshans/godj/api"
	bodyinput "github.com/progresshans/godj/api/input"
	"github.com/progresshans/godj/crud"
	articlemodels "github.com/progresshans/godj/examples/article/models"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/serializers"
	"github.com/progresshans/godj/validation"
)

func articleSpec() (serializers.Spec, error) {
	return serializers.FromModel((articlemodels.ArticleDescriptor{}).Metadata(),
		serializers.ModelField{Name: "id"},
		serializers.ModelField{Name: "title"},
		serializers.ModelField{Name: "published"},
		serializers.ModelField{Name: "summary", Optional: true, AllowEmpty: true},
		serializers.ModelField{Name: "slug", Optional: true, AllowEmpty: true},
	)
}

func prepareArticleInput(resource crud.Resource[articlemodels.Article], spec serializers.Spec, config api.ParserConfig) (bodyinput.Body[orm.ModelInput[articlemodels.Article]], error) {
	return bodyinput.NewResource(resource, spec, config)
}

// The repository's non-text-control policy remains a validation rule before
// writes, after the model Spec's trimming and scalar validation.
func articleTextDiagnostics(value orm.ModelInput[articlemodels.Article]) validation.Errors {
	diagnostics := validation.NewErrors()
	for _, name := range []string{"title", "summary"} {
		if scalar, present := value.Get(name); present && !scalar.IsNull() {
			text, _ := scalar.String()
			if !acceptedRepositoryText(text) {
				diagnostics = diagnostics.Append(validation.NewErrors(validation.New(validation.Field(name), codeInvalid)))
			}
		}
	}
	return diagnostics
}

func acceptedRepositoryText(value string) bool {
	for _, character := range value {
		if character == '\t' || character == '\n' || character == '\r' || character >= 0x20 && character != 0x7f {
			continue
		}
		return false
	}
	return true
}
