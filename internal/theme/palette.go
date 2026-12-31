// Package theme provides the semantic 16-token [Palette], 6 built-in presets,
// automatic light/dark resolution, custom JSON loading, and Lip Gloss v2
// [Styles] generation.
package theme

// Appearance indicates whether a [Theme] is designed for dark or light terminals.
type Appearance string

const (
	// AppearanceDark marks a dark terminal theme.
	AppearanceDark Appearance = "dark"
	// AppearanceLight marks a light terminal theme.
	AppearanceLight Appearance = "light"
)

// Palette defines the 16 semantic color tokens used across all TUI widgets.
type Palette struct {
	Background      string `json:"background"`
	Surface         string `json:"surface"`
	SurfaceAlt      string `json:"surface_alt"`
	Border          string `json:"border"`
	BorderFocused   string `json:"border_focused"`
	Text            string `json:"text"`
	TextMuted       string `json:"text_muted"`
	TextInverse     string `json:"text_inverse"`
	Accent          string `json:"accent"`
	AccentSecondary string `json:"accent_secondary"`
	Success         string `json:"success"`
	Warning         string `json:"warning"`
	Error           string `json:"error"`
	Info            string `json:"info"`
	SelectionBg     string `json:"selection_bg"`
	SelectionFg     string `json:"selection_fg"`
}

// MergeDefaults fills any empty color token in p from base and returns the
// resulting [Palette].
func (p Palette) MergeDefaults(base Palette) Palette {
	fill := func(dst *string, def string) {
		if *dst == "" {
			*dst = def
		}
	}
	fill(&p.Background, base.Background)
	fill(&p.Surface, base.Surface)
	fill(&p.SurfaceAlt, base.SurfaceAlt)
	fill(&p.Border, base.Border)
	fill(&p.BorderFocused, base.BorderFocused)
	fill(&p.Text, base.Text)
	fill(&p.TextMuted, base.TextMuted)
	fill(&p.TextInverse, base.TextInverse)
	fill(&p.Accent, base.Accent)
	fill(&p.AccentSecondary, base.AccentSecondary)
	fill(&p.Success, base.Success)
	fill(&p.Warning, base.Warning)
	fill(&p.Error, base.Error)
	fill(&p.Info, base.Info)
	fill(&p.SelectionBg, base.SelectionBg)
	fill(&p.SelectionFg, base.SelectionFg)
	return p
}

// Theme pairs metadata with a resolved 16-token [Palette].
type Theme struct {
	Name        string     `json:"name"`
	DisplayName string     `json:"display_name"`
	Appearance  Appearance `json:"appearance"`
	Palette     Palette    `json:"palette"`
}
