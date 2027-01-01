// Package groups adapts [authelia.Group] records into [directory.Item] entries.
package groups

import (
	"fmt"
	"strings"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/directory"
)

// BuildItems converts groups and rules into [directory.Item] rows showing
// live membership counts and referencing access control rules.
func BuildItems(groups []authelia.Group, rules []authelia.AccessRule) []directory.Item {
	items := make([]directory.Item, 0, len(groups))
	for _, g := range groups {
		suffix := fmt.Sprintf(" (%d)", len(g.Members))
		if g.Builtin {
			suffix += " ★"
		}
		members := strings.Join(g.Members, ", ")
		if members == "" {
			members = "(none)"
		}
		var refs []string
		for _, r := range rules {
			for _, s := range r.Subjects {
				if s == "group:"+g.Name {
					refs = append(refs, strings.Join(r.Domains, ", "))
					break
				}
			}
		}
		refText := "(none)"
		if len(refs) > 0 {
			refText = strings.Join(refs, "; ")
		}
		kind := "custom"
		if g.Builtin {
			kind = "built-in (protected)"
		}
		desc := g.Description
		if desc == "" {
			desc = "—"
		}
		items = append(items, directory.Item{
			ID:    g.Name,
			Label: g.Name + suffix,
			Title: "group:" + g.Name,
			Fields: []directory.Field{
				{Key: "name", Value: g.Name},
				{Key: "type", Value: kind},
				{Key: "description", Value: desc},
				{Key: "member_count", Value: fmt.Sprintf("%d", len(g.Members))},
				{Key: "members", Value: members},
				{Key: "access_control_rules", Value: refText},
			},
		})
	}
	return items
}
