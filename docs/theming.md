# Theming

`authelia-tui` uses a semantic **16-token palette** rendered through **Lip Gloss v2**. Every row, bar, panel, and modal explicitly sets background colors so light themes repaint every padded terminal cell cleanly.

## Built-in Presets

| Name | Display Name | Appearance |
| --- | --- | --- |
| `catppuccin-mocha` | Catppuccin Mocha *(dark default)* | dark |
| `catppuccin-latte` | Catppuccin Latte *(light default)* | light |
| `tokyo-night` | Tokyo Night | dark |
| `nord` | Nord | dark |
| `gruvbox-dark` | Gruvbox Dark | dark |
| `dracula` | Dracula | dark |

Set `"theme": "auto"` in `config.json` (the default) to detect the terminal background automatically via `tea.RequestBackgroundColor`. Press `T` (or click the theme pill in the top bar) to open the **live-preview Theme Picker**, or `t` to cycle.

## Custom JSON Theme

Point `custom_theme_path` (or `AUTHELIA_TUI_CUSTOM_THEME`) at a JSON file. Any omitted tokens are filled automatically from the default dark or light palette via `Palette.MergeDefaults`:

```json
{
  "name": "ocean",
  "display_name": "Ocean",
  "appearance": "dark",
  "palette": {
    "background": "#0f172a",
    "surface": "#0b1120",
    "surface_alt": "#1e293b",
    "border": "#334155",
    "border_focused": "#38bdf8",
    "text": "#e2e8f0",
    "text_muted": "#94a3b8",
    "text_inverse": "#0f172a",
    "accent": "#38bdf8",
    "accent_secondary": "#2dd4bf",
    "success": "#4ade80",
    "warning": "#facc15",
    "error": "#f87171",
    "info": "#60a5fa",
    "selection_bg": "#1e293b",
    "selection_fg": "#f8fafc"
  }
}
```
