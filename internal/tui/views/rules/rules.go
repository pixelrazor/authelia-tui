// Package rules adapts ordered [authelia.AccessRule] records into
// [directory.Item] entries.
package rules

import (
	"fmt"
	"strings"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/directory"
)

// BuildItems converts ordered access control rules into [directory.Item] rows.
func BuildItems(rules []authelia.AccessRule) []directory.Item {
	items := make([]directory.Item, 0, len(rules))
	for i, r := range rules {
		dom := strings.Join(r.Domains, ", ")
		label := fmt.Sprintf("#%d [%s] %s", i+1, shortPolicy(r.Policy), dom)
		items = append(items, directory.Item{
			ID:    r.ID,
			Label: label,
			Title: fmt.Sprintf("Rule #%d — %s", i+1, r.Policy),
			Fields: []directory.Field{
				{Key: "order", Value: fmt.Sprintf("%d", i+1)},
				{Key: "policy", Value: r.Policy},
				{Key: "domains", Value: dom},
				{Key: "subjects", Value: joinOrAny(r.Subjects)},
				{Key: "networks", Value: joinOrAny(r.Networks)},
				{Key: "resources", Value: joinOrAny(r.Resources)},
				{Key: "methods", Value: joinOrAny(r.Methods)},
				{Key: "note", Value: dashIfEmpty(r.Note)},
			},
		})
	}
	return items
}

func shortPolicy(p string) string {
	switch p {
	case "two_factor":
		return "2FA"
	case "one_factor":
		return "1FA"
	case "bypass":
		return "BYP"
	case "deny":
		return "DEN"
	default:
		return strings.ToUpper(p)
	}
}

func joinOrAny(vals []string) string {
	if len(vals) == 0 {
		return "(any)"
	}
	return strings.Join(vals, ", ")
}

func dashIfEmpty(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}
