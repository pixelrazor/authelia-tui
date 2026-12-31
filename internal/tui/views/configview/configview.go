// Package configview adapts Authelia configuration sections, health probes,
// and validation results into [directory.Item] entries.
package configview

import (
	"fmt"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/directory"
)

// BuildItems builds the Config tab items covering configuration.yml sections,
// live health/provider readiness probes, and last validation report.
func BuildItems(snap authelia.Snapshot) []directory.Item {
	items := make([]directory.Item, 0, len(snap.ConfigSections)+2)

	healthFields := []directory.Field{
		{Key: "overall_status", Value: snap.Health.Status},
		{Key: "checked_at", Value: snap.Health.CheckedAt.UTC().Format("2006-01-02 15:04:05 UTC")},
		{Key: "cached", Value: fmt.Sprintf("%t", snap.Health.Cached)},
	}
	for _, p := range snap.Health.Providers {
		val := p.Status
		if p.Took != "" {
			val += " (" + p.Took + ")"
		}
		if p.Error != "" {
			val += " — " + p.Error
		}
		healthFields = append(healthFields, directory.Field{Key: "provider." + p.Name, Value: val})
	}
	items = append(items, directory.Item{
		ID:     "health",
		Label:  fmt.Sprintf("health [%s]", snap.Health.Status),
		Title:  "Server Health & Provider Probes",
		Fields: healthFields,
	})

	valStatus := "OK"
	valFields := []directory.Field{
		{Key: "issues_count", Value: fmt.Sprintf("%d", len(snap.LastValidation))},
	}
	if len(snap.LastValidation) == 0 {
		valFields = append(valFields, directory.Field{Key: "result", Value: "No validation errors or warnings."})
	} else {
		for _, iss := range snap.LastValidation {
			if iss.Severity == "error" {
				valStatus = "ERR"
			} else if valStatus == "OK" {
				valStatus = "WARN"
			}
			valFields = append(valFields, directory.Field{
				Key:   iss.Severity + ":" + iss.Section,
				Value: iss.Message,
			})
		}
	}
	items = append(items, directory.Item{
		ID:     "validation",
		Label:  fmt.Sprintf("validation [%s]", valStatus),
		Title:  "Configuration Validation",
		Fields: valFields,
	})

	for _, sec := range snap.ConfigSections {
		fields := make([]directory.Field, 0, len(sec.Fields)+2)
		fields = append(fields, directory.Field{Key: "status", Value: sec.Status})
		if sec.Description != "" {
			fields = append(fields, directory.Field{Key: "description", Value: sec.Description})
		}
		for _, kv := range sec.Fields {
			fields = append(fields, directory.Field{Key: kv.Key, Value: kv.Value})
		}
		items = append(items, directory.Item{
			ID:     "section:" + sec.Name,
			Label:  fmt.Sprintf("%s [%s]", sec.Name, sec.Status),
			Title:  sec.Name + " — " + sec.Summary,
			Fields: fields,
		})
	}
	return items
}
