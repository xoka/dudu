package dudu

import (
	"fmt"
	"strings"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

const (
	// AnalyzerName is the golangci-lint linter name used in configuration.
	AnalyzerName = "dudu"

	modeStructured = "structured"
	modeAll        = "all"
)

// Settings are decoded from linters.settings.custom.dudu.settings.
type Settings struct {
	// Mode controls which TODO markers are reported.
	// "structured" reports TODO(...) markers only.
	// "all" reports every TODO token in comments.
	Mode string `json:"mode"`

	// CaseSensitive controls matching of the TODO token and required terms.
	// The default is true, matching only uppercase TODO.
	CaseSensitive *bool `json:"case-sensitive"`

	// MinContentLength is the minimum trimmed rune length required inside TODO(...).
	// The default is 1.
	MinContentLength *int `json:"min-content-length"`

	// RequiredTerms lists substrings that must be present inside TODO(...).
	// Example: ["summary:", "reason:", "fix:"].
	RequiredTerms []string `json:"required-terms"`
}

type config struct {
	mode             string
	caseSensitive    bool
	minContentLength int
	requiredTerms    []string
}

// Plugin is the golangci-lint module plugin entry point.
type Plugin struct {
	cfg config
}

func init() {
	register.Plugin(AnalyzerName, New)
}

// New builds the module plugin from golangci-lint settings.
func New(settings any) (register.LinterPlugin, error) {
	raw, err := register.DecodeSettings[Settings](settings)
	if err != nil {
		return nil, err
	}

	cfg, err := normalizeSettings(raw)
	if err != nil {
		return nil, err
	}

	return &Plugin{cfg: cfg}, nil
}

// BuildAnalyzers returns the analyzer used by golangci-lint.
func (p *Plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{newAnalyzer(p.cfg)}, nil
}

// GetLoadMode tells golangci-lint this linter only needs syntax.
func (p *Plugin) GetLoadMode() string {
	return register.LoadModeSyntax
}

// Analyzer returns a directly usable analyzer for tests or standalone embedding.
func Analyzer(settings Settings) (*analysis.Analyzer, error) {
	cfg, err := normalizeSettings(settings)
	if err != nil {
		return nil, err
	}

	return newAnalyzer(cfg), nil
}

func normalizeSettings(settings Settings) (config, error) {
	cfg := config{
		mode:             modeStructured,
		caseSensitive:    true,
		minContentLength: 1,
		requiredTerms:    append([]string(nil), settings.RequiredTerms...),
	}

	if strings.TrimSpace(settings.Mode) != "" {
		cfg.mode = strings.ToLower(strings.TrimSpace(settings.Mode))
	}
	if cfg.mode != modeStructured && cfg.mode != modeAll {
		return config{}, fmt.Errorf("invalid dudu mode %q: expected %q or %q", cfg.mode, modeStructured, modeAll)
	}

	if settings.CaseSensitive != nil {
		cfg.caseSensitive = *settings.CaseSensitive
	}

	if settings.MinContentLength != nil {
		if *settings.MinContentLength < 0 {
			return config{}, fmt.Errorf("min-content-length must be >= 0")
		}
		cfg.minContentLength = *settings.MinContentLength
	}

	for idx, term := range cfg.requiredTerms {
		cfg.requiredTerms[idx] = strings.TrimSpace(term)
		if cfg.requiredTerms[idx] == "" {
			return config{}, fmt.Errorf("required-terms cannot contain an empty term")
		}
	}

	return cfg, nil
}
