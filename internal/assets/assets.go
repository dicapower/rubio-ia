// Package assets holds the instructions Rubio-IA installs. They are embedded
// so the binary needs no network and no files next to it.
package assets

import (
	"embed"
	"fmt"
	"sort"
	"strings"
)

//go:embed core.md skills/*/SKILL.md
var files embed.FS

// SkillMarker is written inside every installed skill. Remove and migrate use
// it to tell a skill they installed from one the user wrote.
const SkillMarker = "<!-- rubio-ia:skill -->"

// LegacySkills are the names this program used before the sdd-* commands. A
// skill under one of them is removed on setup if, and only if, it carries
// SkillMarker, so nobody ends up with two copies of the workflow.
var LegacySkills = []string{
	"rubio-plan", "rubio-explore", "rubio-propose", "rubio-spec", "rubio-apply", "rubio-verify",
}

var langRules = map[string]string{
	"auto":  "Reply in the language the user writes in, keeping their regional variety.",
	"es-ES": "Reply in Spanish from Spain (tuteo and vosotros; never voseo or Latin American regionalisms) unless the user asks for another language.",
	"en":    "Reply in English unless the user writes in another language.",
}

// Languages returns the values --lang accepts, sorted.
func Languages() []string {
	out := make([]string, 0, len(langRules))
	for k := range langRules {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// DetectLang finds which language rule an installed core carries. An update
// uses it to keep the language the user chose instead of resetting to auto.
func DetectLang(installed string) (string, bool) {
	for _, lang := range Languages() {
		if strings.Contains(installed, langRules[lang]) {
			return lang, true
		}
	}
	return "", false
}

// Core returns the always-loaded instructions for a language rule.
func Core(lang string) (string, error) {
	if lang == "" {
		lang = "auto"
	}
	rule, ok := langRules[lang]
	if !ok {
		return "", fmt.Errorf("unknown language %q (choose one of: %s)", lang, strings.Join(Languages(), ", "))
	}
	raw, err := files.ReadFile("core.md")
	if err != nil {
		return "", fmt.Errorf("read core: %w", err)
	}
	return strings.TrimSpace(strings.ReplaceAll(string(raw), "{{LANG}}", rule)) + "\n", nil
}

// Skills returns the optional skills, keyed by the directory name they are
// installed under (and by the slash command they answer to).
func Skills() (map[string]string, error) {
	dirs, err := files.ReadDir("skills")
	if err != nil {
		return nil, fmt.Errorf("read skills: %w", err)
	}
	out := make(map[string]string, len(dirs))
	for _, d := range dirs {
		raw, err := files.ReadFile("skills/" + d.Name() + "/SKILL.md")
		if err != nil {
			return nil, fmt.Errorf("read skill %s: %w", d.Name(), err)
		}
		out[d.Name()] = string(raw)
	}
	return out, nil
}
