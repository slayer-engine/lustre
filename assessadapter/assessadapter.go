// Package assessadapter bridges scrith/assess.SpecDescriptor schemas into
// lustre.Control items so the root lustre package stays free of scrith deps.
package assessadapter

import (
	"fmt"
	"strings"

	"github.com/slayer-engine/lustre"
	"github.com/slayer-engine/scrith/assess"
)

// FromSpecDescriptor converts an assess.SpecDescriptor and its current values
// into semantic lustre.Control items for schema-driven inspector panes.
func FromSpecDescriptor(
	desc assess.SpecDescriptor,
	values assess.SpecValues,
) []lustre.Control {
	out := make([]lustre.Control, 0, len(desc.Params))
	for _, p := range desc.Params {
		label := p.Label
		if label == "" {
			label = p.Name
		}
		role := lustre.RoleStepper
		valText := ""
		switch p.Kind {
		case assess.ParamFloat:
			v := values.Float(p.Name, 0)
			if p.Unit != "" {
				valText = fmt.Sprintf("%.2f %s", v, p.Unit)
			} else {
				valText = fmt.Sprintf("%.2f", v)
			}
		case assess.ParamInt:
			v := values.Int(p.Name, 0)
			if p.Unit != "" {
				valText = fmt.Sprintf("%d %s", v, p.Unit)
			} else {
				valText = fmt.Sprintf("%d", v)
			}
		case assess.ParamBool:
			role = lustre.RoleToggle
			if values.Bool(p.Name, false) {
				valText = "On"
			} else {
				valText = "Off"
			}
		case assess.ParamEnum:
			role = lustre.RoleChoice
			valText = values.Enum(p.Name, "")
		}
		out = append(out, lustre.Control{
			ID:        p.Name,
			Label:     label,
			Role:      role,
			ValueText: strings.TrimSpace(valText),
			Enabled:   true,
		})
	}
	return out
}
