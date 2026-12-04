package godj

import (
	"fmt"

	"github.com/progresshans/godj/conformance/internal/protocol"
)

// ActiveProductManifest projects the historical mixed template/form manifest onto
// the running product. A reassigned ID or a partial historical set is an error.
func ActiveProductManifest(manifest protocol.Manifest) (protocol.Manifest, error) {
	current := make([]protocol.Contract, 0, len(manifest.Contracts))
	retired := 0
	for _, contract := range manifest.Contracts {
		scenario, historical := historicalTemplateScenarios[contract.ID]
		if !historical {
			current = append(current, contract)
			continue
		}
		if contract.Scenario != scenario {
			return protocol.Manifest{}, fmt.Errorf("historical contract %s has unexpected scenario %q", contract.ID, contract.Scenario)
		}
		retired++
	}
	if retired == 0 {
		return manifest, nil
	}
	if retired != len(historicalTemplateScenarios) {
		return protocol.Manifest{}, fmt.Errorf("incomplete historical template contract set: %d", retired)
	}
	manifest.Contracts = current
	return manifest, nil
}

var historicalTemplateScenarios = map[string]string{
	"WEB-021": "django.template_form.scalar_and_missing",
	"WEB-022": "django.template_form.dotted_lookup_precedence",
	"WEB-023": "django.template_form.autoescape_and_safe",
	"WEB-024": "django.template_form.if_for_and_empty",
	"WEB-025": "django.template_form.closed_filters",
	"WEB-026": "django.template_form.construction_failures",
	"WEB-027": "django.template_form.callable_exposure",
}
