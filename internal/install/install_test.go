package install

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dicapower/rubio-ia/internal/assets"
	"github.com/dicapower/rubio-ia/internal/backup"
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

func get(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func TestSetupKeepsUserTextAndIsIdempotent(t *testing.T) {
	home := t.TempDir()
	claude := filepath.Join(home, ".claude", "CLAUDE.md")
	put(t, claude, "# My rules\n\nBe kind.\n")

	var out bytes.Buffer
	o := Options{Lang: "es-ES", Skills: true}
	if err := Setup(home, o, &out); err != nil {
		t.Fatal(err)
	}
	got := get(t, claude)
	if !strings.Contains(got, "Be kind.") || !strings.Contains(got, "<!-- rubio-ia:core -->") {
		t.Fatalf("unexpected file:\n%s", got)
	}
	if !strings.Contains(got, "Spain") {
		t.Error("the language rule was not applied")
	}
	for _, name := range []string{"sdd-plan", "sdd-explore", "sdd-propose", "sdd-spec", "sdd-apply", "sdd-verify"} {
		if !exists(filepath.Join(home, ".claude", "skills", name, "SKILL.md")) {
			t.Errorf("skill %s not installed", name)
		}
	}
	if exists(filepath.Join(home, ".cursor")) {
		t.Error("an agent that is not installed must be left alone")
	}

	out.Reset()
	if err := Setup(home, o, &out); err != nil {
		t.Fatal(err)
	}
	if get(t, claude) != got || !strings.Contains(out.String(), "already up to date") {
		t.Errorf("second setup changed things:\n%s", out.String())
	}
	if all, _ := backup.List(home); len(all) != 1 {
		t.Errorf("a no-op setup must not create a backup, have %d", len(all))
	}
}

func TestRemoveRestoresOriginalAndRestoreUndoes(t *testing.T) {
	home := t.TempDir()
	claude := filepath.Join(home, ".claude", "CLAUDE.md")
	orig := "# My rules\n\nBe kind.\n"
	put(t, claude, orig)
	var out bytes.Buffer
	if err := Setup(home, Options{Skills: true}, &out); err != nil {
		t.Fatal(err)
	}
	installed := get(t, claude)

	if err := Remove(home, nil, false, &out); err != nil {
		t.Fatal(err)
	}
	if get(t, claude) != orig {
		t.Errorf("remove did not restore the original:\n%q", get(t, claude))
	}
	for _, name := range []string{"sdd-plan", "sdd-explore", "sdd-verify"} {
		if exists(filepath.Join(home, ".claude", "skills", name)) {
			t.Errorf("skill %s not removed", name)
		}
	}

	if _, err := backup.Restore(home, ""); err != nil { // undo the remove
		t.Fatal(err)
	}
	if get(t, claude) != installed {
		t.Error("restore did not bring back the installed state")
	}
}

func TestCursorFileIsCreatedAndDeleted(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".cursor"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Setup(home, Options{Agents: []string{"cursor"}}, &out); err != nil {
		t.Fatal(err)
	}
	rule := filepath.Join(home, ".cursor", "rules", "rubio-ia.mdc")
	if got := get(t, rule); !strings.HasPrefix(got, "---\n") || !strings.Contains(got, "alwaysApply: true") {
		t.Errorf("missing cursor frontmatter:\n%s", got)
	}
	if err := Remove(home, []string{"cursor"}, false, &out); err != nil {
		t.Fatal(err)
	}
	if exists(rule) {
		t.Error("a rule file that only held our block must be deleted")
	}
}

func TestDryRunWritesNothing(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Setup(home, Options{Skills: true, DryRun: true}, &out); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(home, ".claude", "CLAUDE.md")) || exists(filepath.Join(home, ".rubio-ia")) {
		t.Error("dry run touched the disk")
	}
	if !strings.Contains(out.String(), "would write") {
		t.Errorf("output: %s", out.String())
	}
}

func TestUserSkillWithSameNameIsNotOverwritten(t *testing.T) {
	home := t.TempDir()
	skill := filepath.Join(home, ".claude", "skills", "sdd-plan", "SKILL.md")
	put(t, skill, "my own skill")
	var out bytes.Buffer
	if err := Setup(home, Options{Skills: true}, &out); err != nil {
		t.Fatal(err)
	}
	if get(t, skill) != "my own skill" || !strings.Contains(out.String(), "not from Rubio-IA") {
		t.Errorf("a user skill was touched: %s", out.String())
	}
	if err := Remove(home, nil, false, &out); err != nil {
		t.Fatal(err)
	}
	if get(t, skill) != "my own skill" {
		t.Error("remove deleted a user skill")
	}
}

func TestErrors(t *testing.T) {
	home := t.TempDir()
	var out bytes.Buffer
	if err := Setup(home, Options{}, &out); err == nil {
		t.Error("expected an error when no agent is installed")
	}
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Setup(home, Options{Agents: []string{"cursor"}}, &out); err == nil {
		t.Error("expected an error for an agent that is not installed")
	}
	if err := Setup(home, Options{Agents: []string{"vim"}}, &out); err == nil {
		t.Error("expected an error for an unknown agent")
	}
	if err := Setup(home, Options{Lang: "klingon"}, &out); err == nil {
		t.Error("expected an error for an unknown language")
	}
}

// Updating the binary and running setup again must not undo the language the
// user picked the first time.
func TestSetupKeepsInstalledLanguage(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Setup(home, Options{Lang: "es-ES", Skills: true}, &out); err != nil {
		t.Fatal(err)
	}
	first := get(t, filepath.Join(home, ".claude", "CLAUDE.md"))
	out.Reset()
	if err := Setup(home, Options{Skills: true}, &out); err != nil {
		t.Fatal(err)
	}
	if get(t, filepath.Join(home, ".claude", "CLAUDE.md")) != first || !strings.Contains(out.String(), "already up to date") {
		t.Errorf("a plain setup changed the language: %s", out.String())
	}
	out.Reset()
	if err := Setup(home, Options{Lang: "en", Skills: true}, &out); err != nil {
		t.Fatal(err)
	}
	if get(t, filepath.Join(home, ".claude", "CLAUDE.md")) == first {
		t.Error("an explicit --lang must still win")
	}
}

// Version 0.2 installed rubio-* skills. Setup replaces them by the sdd-* ones
// without leaving two copies, and never touches a skill the user wrote.
func TestSetupRemovesOldRubioSkills(t *testing.T) {
	home := t.TempDir()
	skills := filepath.Join(home, ".claude", "skills")
	put(t, filepath.Join(skills, "rubio-plan", "SKILL.md"), "old\n"+assets.SkillMarker+"\n")
	put(t, filepath.Join(skills, "rubio-verify", "SKILL.md"), "old\n"+assets.SkillMarker+"\n")
	put(t, filepath.Join(skills, "rubio-spec", "SKILL.md"), "my own skill")
	var out bytes.Buffer
	if err := Setup(home, Options{Skills: true}, &out); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(skills, "rubio-plan")) || exists(filepath.Join(skills, "rubio-verify")) {
		t.Errorf("old skills were left behind: %s", out.String())
	}
	if get(t, filepath.Join(skills, "rubio-spec", "SKILL.md")) != "my own skill" {
		t.Error("a user skill with an old name was touched")
	}
	if !exists(filepath.Join(skills, "sdd-plan", "SKILL.md")) {
		t.Error("the new skills were not installed")
	}
	if _, err := backup.Restore(home, ""); err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(skills, "rubio-plan", "SKILL.md")) {
		t.Error("restore did not bring the old skill back")
	}
}

// The agents that keep plain-markdown instructions get the core and the
// skills in the folders their docs name, keep the user's text on remove, and
// are skipped when not installed.
func TestSetupCodexOpenCodeGemini(t *testing.T) {
	home := t.TempDir()
	files := map[string]string{
		"codex":    filepath.Join(home, ".codex", "AGENTS.md"),
		"opencode": filepath.Join(home, ".config", "opencode", "AGENTS.md"),
		"gemini":   filepath.Join(home, ".gemini", "GEMINI.md"),
	}
	skills := map[string]string{
		"codex":    filepath.Join(home, ".agents", "skills", "sdd-plan", "SKILL.md"),
		"opencode": filepath.Join(home, ".config", "opencode", "skills", "sdd-plan", "SKILL.md"),
		"gemini":   filepath.Join(home, ".gemini", "skills", "sdd-plan", "SKILL.md"),
	}
	for _, f := range files {
		put(t, f, "# Mine\n\nKeep this.\n")
	}
	var out bytes.Buffer
	if err := Setup(home, Options{Lang: "en", Skills: true}, &out); err != nil {
		t.Fatal(err)
	}
	for name, f := range files {
		if got := get(t, f); !strings.Contains(got, "Keep this.") || !strings.Contains(got, "<!-- rubio-ia:core -->") {
			t.Errorf("%s: core missing or user text lost:\n%s", name, got)
		}
		if !exists(skills[name]) {
			t.Errorf("%s: skill not written at %s", name, skills[name])
		}
	}
	if err := Remove(home, nil, false, &out); err != nil {
		t.Fatal(err)
	}
	for name, f := range files {
		if got := get(t, f); got != "# Mine\n\nKeep this.\n" {
			t.Errorf("%s: not restored byte for byte:\n%s", name, got)
		}
		if exists(skills[name]) {
			t.Errorf("%s: skill left behind", name)
		}
	}
}
