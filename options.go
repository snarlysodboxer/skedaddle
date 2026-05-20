package skedaddle

// ColorScheme controls colors for dark or light terminal backgrounds.
type ColorScheme int

const (
	ColorSchemeDark ColorScheme = iota
	ColorSchemeLight
)

// LongLineMode controls how lines that exceed the panel width are handled.
type LongLineMode int

const (
	LongLineTruncate LongLineMode = iota // Truncate with "…" (default)
	LongLineWrap                         // Wrap to next line (not yet implemented)
)

// Option configures rendering behavior.
type Option func(*config)

type config struct {
	contextLines      int
	colorScheme       ColorScheme
	fontSize          float64
	collapseUnchanged bool
	maxImageWidth     int
	forceProtocol     string
	longLineMode      LongLineMode
}

func defaultConfig() config {
	return config{
		contextLines:      3,
		colorScheme:       ColorSchemeDark,
		fontSize:          0, // 0 means auto-compute from terminal width
		collapseUnchanged: true,
		longLineMode:      LongLineTruncate,
	}
}

// WithContextLines sets the number of unchanged lines to show around moves.
func WithContextLines(n int) Option {
	return func(c *config) { c.contextLines = n }
}

// WithColorScheme sets the color scheme for dark or light backgrounds.
func WithColorScheme(cs ColorScheme) Option {
	return func(c *config) { c.colorScheme = cs }
}

// WithFontSize sets the font size in points for image rendering.
func WithFontSize(size float64) Option {
	return func(c *config) { c.fontSize = size }
}

// WithCollapseUnchanged controls whether long unchanged sections are collapsed.
func WithCollapseUnchanged(b bool) Option {
	return func(c *config) { c.collapseUnchanged = b }
}

// WithMaxImageWidth sets the maximum image width in pixels. 0 means auto-detect from terminal.
func WithMaxImageWidth(px int) Option {
	return func(c *config) { c.maxImageWidth = px }
}

// WithForceProtocol forces a specific terminal graphics protocol ("kitty", "sixel", "iterm2").
func WithForceProtocol(protocol string) Option {
	return func(c *config) { c.forceProtocol = protocol }
}

// WithLongLineMode sets how lines that exceed the panel width are handled.
func WithLongLineMode(mode LongLineMode) Option {
	return func(c *config) { c.longLineMode = mode }
}
