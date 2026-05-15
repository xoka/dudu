package dudu

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestPluginRegistration(t *testing.T) {
	newPlugin, err := register.GetPlugin(AnalyzerName)
	if err != nil {
		t.Fatalf("get plugin: %v", err)
	}

	plugin, err := newPlugin(map[string]any{"mode": modeAll})
	if err != nil {
		t.Fatalf("new plugin: %v", err)
	}

	analyzers, err := plugin.BuildAnalyzers()
	if err != nil {
		t.Fatalf("build analyzers: %v", err)
	}
	if len(analyzers) != 1 {
		t.Fatalf("expected one analyzer, got %d", len(analyzers))
	}
	if analyzers[0].Name != AnalyzerName {
		t.Fatalf("expected analyzer name %q, got %q", AnalyzerName, analyzers[0].Name)
	}
	if plugin.GetLoadMode() != register.LoadModeSyntax {
		t.Fatalf("expected syntax load mode, got %q", plugin.GetLoadMode())
	}
}

func TestAnalyzerStructuredMode(t *testing.T) {
	analyzer, err := Analyzer(Settings{})
	if err != nil {
		t.Fatalf("new analyzer: %v", err)
	}

	analysistest.Run(t, testdataDir(t), analyzer, "structured")
}

func TestAnalyzerAllMode(t *testing.T) {
	analyzer, err := Analyzer(Settings{Mode: modeAll})
	if err != nil {
		t.Fatalf("new analyzer: %v", err)
	}

	analysistest.Run(t, testdataDir(t), analyzer, "allmode")
}

func TestAnalyzerRequiredTerms(t *testing.T) {
	analyzer, err := Analyzer(Settings{
		Mode:          modeStructured,
		RequiredTerms: []string{"summary:", "reason:", "fix:"},
	})
	if err != nil {
		t.Fatalf("new analyzer: %v", err)
	}

	analysistest.Run(t, testdataDir(t), analyzer, "required")
}

func TestScanComment(t *testing.T) {
	cfg, err := normalizeSettings(Settings{Mode: modeAll})
	if err != nil {
		t.Fatalf("normalize settings: %v", err)
	}

	findings := scanComment("/* TODO(summary: call f(x) before retrying) and TODO: legacy */", cfg)
	if len(findings) != 2 {
		t.Fatalf("expected two findings, got %d: %#v", len(findings), findings)
	}
	if findings[0].category != "dudu/structured" {
		t.Fatalf("expected first finding to be structured, got %q", findings[0].category)
	}
	if findings[1].category != "dudu/invalid" {
		t.Fatalf("expected second finding to be invalid, got %q", findings[1].category)
	}
}

func TestCaseInsensitiveMode(t *testing.T) {
	caseSensitive := false
	cfg, err := normalizeSettings(Settings{
		Mode:          modeAll,
		CaseSensitive: &caseSensitive,
	})
	if err != nil {
		t.Fatalf("normalize settings: %v", err)
	}

	findings := scanComment("// todo(summary: lower case marker)", cfg)
	if len(findings) != 1 {
		t.Fatalf("expected one finding, got %d", len(findings))
	}
	if findings[0].category != "dudu/structured" {
		t.Fatalf("expected structured finding, got %q", findings[0].category)
	}
}

func TestDefaultModeIgnoresUnstructuredMarkers(t *testing.T) {
	cfg, err := normalizeSettings(Settings{})
	if err != nil {
		t.Fatalf("normalize settings: %v", err)
	}

	findings := scanComment("// TODO: plain note", cfg)
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %d", len(findings))
	}
}

func TestDefaultModeIsCaseSensitive(t *testing.T) {
	cfg, err := normalizeSettings(Settings{})
	if err != nil {
		t.Fatalf("normalize settings: %v", err)
	}

	findings := scanComment("// todo(summary: lower case marker)", cfg)
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %d", len(findings))
	}
}

func TestWordBoundaries(t *testing.T) {
	cfg, err := normalizeSettings(Settings{Mode: modeAll})
	if err != nil {
		t.Fatalf("normalize settings: %v", err)
	}

	findings := scanComment("// METHODODO TODOS _TODO TODO_ TODO(summary: real marker)", cfg)
	if len(findings) != 1 {
		t.Fatalf("expected one finding, got %d: %#v", len(findings), findings)
	}
	if findings[0].category != "dudu/structured" {
		t.Fatalf("expected structured finding, got %q", findings[0].category)
	}
}

func TestMinContentLengthZeroAllowsEmptyBody(t *testing.T) {
	minContentLength := 0
	cfg, err := normalizeSettings(Settings{MinContentLength: &minContentLength})
	if err != nil {
		t.Fatalf("normalize settings: %v", err)
	}

	findings := scanComment("// TODO()", cfg)
	if len(findings) != 1 {
		t.Fatalf("expected one finding, got %d", len(findings))
	}
	if findings[0].category != "dudu/structured" {
		t.Fatalf("expected structured finding, got %q", findings[0].category)
	}
}

func TestInvalidSettings(t *testing.T) {
	negativeMinContentLength := -1
	tests := []struct {
		name     string
		settings Settings
	}{
		{name: "mode", settings: Settings{Mode: "everything"}},
		{name: "negative min content", settings: Settings{MinContentLength: &negativeMinContentLength}},
		{name: "empty required term", settings: Settings{RequiredTerms: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Analyzer(tt.settings); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func testdataDir(t *testing.T) string {
	t.Helper()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("unable to resolve test filename")
	}

	return filepath.Join(filepath.Dir(filename), "testdata")
}
