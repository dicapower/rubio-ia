package doctor

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dicapower/rubio-ia/internal/install"
)

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func has(fs []Finding, l Level, sub string) bool {
	for _, f := range fs {
		if f.Level == l && strings.Contains(f.Msg, sub) {
			return true
		}
	}
	return false
}

func TestNoAgent(t *testing.T) {
	if !has(Run(t.TempDir()), Warn, "no supported agent") {
		t.Error("expected a warning when no agent is installed")
	}
}

func TestInstalledCoreIsReported(t *testing.T) {
	home := t.TempDir()
	put(t, filepath.Join(home, ".claude", "CLAUDE.md"), "x\n\n<!-- rubio-ia:core -->\nhello\n<!-- /rubio-ia:core -->\n")
	fs := Run(home)
	if !has(fs, OK, "core installed") || has(fs, Warn, "not installed") {
		t.Errorf("findings: %v", fs)
	}
}

func TestMissingCoreAndConflicts(t *testing.T) {
	home := t.TempDir()
	put(t, filepath.Join(home, ".claude", "CLAUDE.md"), "<!-- gentle-ai:persona -->\nx\n<!-- /gentle-ai:persona -->\n")
	put(t, filepath.Join(home, ".claude", "settings.json"),
		`{"outputStyle":"Gentleman","enabledPlugins":{"engram@engram":true},"permissions":{"defaultMode":"bypassPermissions"}}`)
	put(t, filepath.Join(home, ".cursor", "rules", "gentle-ai.mdc"), "r")
	fs := Run(home)
	for _, want := range []struct {
		l   Level
		sub string
	}{
		{Warn, "not installed"},
		{Warn, "Gentle-AI blocks present"},
		{Warn, "output style"},
		{Info, "Engram plugin"},
		{Warn, "bypassPermissions"},
		{Warn, "Gentle-AI rule file"},
	} {
		if !has(fs, want.l, want.sub) {
			t.Errorf("missing %s finding containing %q in %v", want.l, want.sub, fs)
		}
	}
}

func TestHeavyInstructionsAreFlagged(t *testing.T) {
	home := t.TempDir()
	put(t, filepath.Join(home, ".claude", "CLAUDE.md"), strings.Repeat("a", heavyTokens*4+100))
	if !has(Run(home), Warn, "sent with every request") {
		t.Error("expected a heavy-instructions warning")
	}
}

func TestInvalidSettingsJSON(t *testing.T) {
	home := t.TempDir()
	put(t, filepath.Join(home, ".claude", "settings.json"), "{ nope")
	if !has(Run(home), Warn, "not valid JSON") {
		t.Error("expected an invalid JSON warning")
	}
}

// After a new rubio is installed, the files written by the old one are stale.
// doctor must say so, and say nothing once setup has been run again.
func TestOutdatedInstallIsReported(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := install.Setup(home, install.Options{Lang: "es-ES", Skills: true}, &out); err != nil {
		t.Fatal(err)
	}
	if has(Run(home), Warn, "older than this rubio") {
		t.Fatal("a fresh install must not be reported as outdated")
	}

	// A skill that the new version ships but the old one did not.
	if err := os.RemoveAll(filepath.Join(home, ".claude", "skills", "sdd-verify")); err != nil {
		t.Fatal(err)
	}
	if !has(Run(home), Warn, "older than this rubio") {
		t.Error("a missing phase command should be reported")
	}
	if err := install.Setup(home, install.Options{Skills: true}, &out); err != nil {
		t.Fatal(err)
	}
	if has(Run(home), Warn, "older than this rubio") {
		t.Error("setup should clear the warning")
	}

	// An old core, same language.
	path := filepath.Join(home, ".claude", "CLAUDE.md")
	raw, _ := os.ReadFile(path)
	put(t, path, strings.Replace(string(raw), "Short by default", "Long by default", 1))
	if !has(Run(home), Warn, "older than this rubio") {
		t.Error("a changed core should be reported")
	}
}

func TestNoSkillsInstallIsNotOutdated(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := install.Setup(home, install.Options{Skills: false}, &out); err != nil {
		t.Fatal(err)
	}
	if has(Run(home), Warn, "older than this rubio") {
		t.Error("someone who skipped the skills must not be told to install them")
	}
}

func TestOldRubioSkillsAreReportedAsOutdated(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := install.Setup(home, install.Options{Skills: true}, &out); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(home, ".claude", "skills", "rubio-plan", "SKILL.md"), "old\n<!-- rubio-ia:skill -->\n")
	if !has(Run(home), Warn, "older than this rubio") {
		t.Error("a skill under a pre-sdd name should be reported")
	}
}

func TestAlwaysLoadedCostIsShown(t *testing.T) {
	home := t.TempDir()
	put(t, filepath.Join(home, ".claude", "CLAUDE.md"), strings.Repeat("a", 4000)) // ~1000 tokens
	big := "---\nname: big\ndescription: " + strings.Repeat("d", 5000) + "\n---\nbody that is not counted " + strings.Repeat("b", 40000) + "\n"
	put(t, filepath.Join(home, ".claude", "skills", "big", "SKILL.md"), big)
	put(t, filepath.Join(home, ".claude", "skills", "small", "SKILL.md"), "---\nname: small\ndescription: tiny\n---\nbody\n")
	put(t, filepath.Join(home, ".claude", "skills", "nofront", "SKILL.md"), "no header here")
	fs := Run(home)
	if !has(fs, Info, "always loaded ~") || !has(fs, Info, "2 skill descriptions") {
		t.Fatalf("expected a total with two skill descriptions (bodies and header-less files are not counted): %v", fs)
	}
	if has(fs, Warn, "always loaded") {
		t.Errorf("~2000 tokens is not heavy: %v", fs)
	}
	if !has(fs, Info, "largest skill descriptions: big") {
		t.Errorf("the biggest skill should be named: %v", fs)
	}
}

func TestAlwaysLoadedCostWarnsWhenHeavy(t *testing.T) {
	home := t.TempDir()
	put(t, filepath.Join(home, ".claude", "CLAUDE.md"), strings.Repeat("a", 4*(heavyTokens+10)))
	if !has(Run(home), Warn, "always loaded ~") {
		t.Error("a heavy total must warn")
	}
}
