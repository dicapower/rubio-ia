// Package doctor reports the state of the installation. It only reads.
package doctor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dicapower/rubio-ia/internal/agent"
	"github.com/dicapower/rubio-ia/internal/assets"
	"github.com/dicapower/rubio-ia/internal/block"
	"github.com/dicapower/rubio-ia/internal/tokens"
)

// Level classifies a finding.
type Level string

const (
	OK   Level = "ok"
	Warn Level = "warn"
	Info Level = "info"
)

// Finding is one line of the report.
type Finding struct {
	Level Level
	Msg   string
}

const (
	// heavyTokens is where global instructions start to cost real money: they
	// are sent with every request of every session.
	heavyTokens  = 6000
	bigBackupDir = 500 << 20 // 500 MB
)

// Run inspects the home directory.
func Run(home string) []Finding {
	var out []Finding
	add := func(l Level, format string, a ...any) {
		out = append(out, Finding{l, fmt.Sprintf(format, a...)})
	}

	detected := 0
	for _, a := range agent.All(home) {
		if !a.Detected() {
			continue
		}
		detected++
		path := a.Instructions()
		raw, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			add(Warn, "%s: cannot read %s: %v", a.Name, path, err)
			continue
		}
		text := string(raw)
		if s, e, ok := block.Find(text, agent.Prefix, agent.BlockName); ok {
			add(OK, "%s: Rubio-IA core installed in %s (~%d tokens)", a.Name, path, tokens.Estimate(text[s:e]))
			if outdated(a, text, s, e) {
				add(Warn, "%s: the installed instructions are older than this rubio (run: rubio setup)", a.Name)
			}
		} else {
			add(Warn, "%s: Rubio-IA core is not installed (run: rubio setup)", a.Name)
		}
		if n := tokens.Estimate(text); n > heavyTokens {
			add(Warn, "%s: %s is ~%d tokens, sent with every request", a.Name, path, n)
		}
		resident(a, text, add)
		if names := block.Names(text, "gentle-ai"); len(names) > 0 {
			add(Warn, "%s: Gentle-AI blocks present (%s); run: rubio migrate gentle-ai", a.Name, strings.Join(names, ", "))
		}
	}
	if detected == 0 {
		add(Warn, "no supported agent found (looked for ~/.claude, ~/.cursor, ~/.codex, ~/.config/opencode and ~/.gemini)")
	}

	claudeSettings(home, add)

	if _, err := os.Stat(filepath.Join(home, ".cursor", "rules", "gentle-ai.mdc")); err == nil {
		add(Warn, "cursor: the Gentle-AI rule file is still present (run: rubio migrate gentle-ai)")
	}
	if _, err := exec.LookPath("noah"); err != nil {
		add(Info, "noah is not on PATH: the memory section of the core will be ignored until it is installed")
	} else {
		add(OK, "noah found on PATH")
	}
	if size := dirSize(filepath.Join(home, ".gentle-ai", "backups")); size > bigBackupDir {
		add(Info, "~/.gentle-ai/backups uses %s and may contain chat history; delete it by hand if you no longer need it", human(size))
	}
	return out
}

// resident reports what the agent loads into every request before you type
// anything: the whole instructions file plus the name and description of each
// installed skill (a skill's body is read only when it is used). It is an
// estimate, and it leaves out what rubio cannot see: the agent's own prompt,
// tool definitions from MCP servers and plugins, and other rule files.
func resident(a agent.Agent, instructions string, add func(Level, string, ...any)) {
	type sk struct {
		name string
		n    int
	}
	var skills []sk
	total := 0
	entries, _ := os.ReadDir(a.SkillsDir())
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(a.SkillsDir(), e.Name(), "SKILL.md"))
		if err != nil {
			continue
		}
		if n := tokens.Estimate(frontmatter(string(raw))); n > 0 {
			skills = append(skills, sk{e.Name(), n})
			total += n
		}
	}
	file := tokens.Estimate(instructions)
	all := file + total
	level := Info
	if all > heavyTokens {
		level = Warn
	}
	add(level, "%s: always loaded ~%d tokens = instructions file ~%d + %d skill descriptions ~%d (estimate; MCP tools, plugins and the agent's own prompt are not counted)",
		a.Name, all, file, len(skills), total)
	if total > 1000 {
		sort.Slice(skills, func(i, j int) bool { return skills[i].n > skills[j].n })
		var top []string
		for i := 0; i < len(skills) && i < 3; i++ {
			top = append(top, fmt.Sprintf("%s ~%d", skills[i].name, skills[i].n))
		}
		add(Info, "%s: largest skill descriptions: %s", a.Name, strings.Join(top, ", "))
	}
}

// frontmatter returns the "---" header of a skill file, where its name and
// description live, or "" when there is none.
func frontmatter(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if !strings.HasPrefix(s, "---\n") {
		return ""
	}
	end := strings.Index(s[4:], "\n---")
	if end < 0 {
		return ""
	}
	return s[:4+end+4]
}

// outdated reports whether what is installed differs from what this binary
// would write. A block the user edited by hand is left alone: if its language
// cannot be recognised there is nothing to compare.
func outdated(a agent.Agent, text string, s, e int) bool {
	if lang, ok := assets.DetectLang(text[s:e]); ok {
		if core, err := assets.Core(lang); err == nil && a.Compose(text, core) != text {
			return true
		}
	}
	skills, err := assets.Skills()
	if err != nil {
		return false
	}
	// A skill left under a name from before the sdd-* commands is out of date.
	for _, name := range assets.LegacySkills {
		if raw, err := os.ReadFile(filepath.Join(a.SkillsDir(), name, "SKILL.md")); err == nil && strings.Contains(string(raw), assets.SkillMarker) {
			return true
		}
	}
	// Only judge the rest for someone who installed the skills at all
	// (sdd-plan is the one every install has; --no-skills leaves it out).
	plan, err := os.ReadFile(filepath.Join(a.SkillsDir(), "sdd-plan", "SKILL.md"))
	if err != nil || !strings.Contains(string(plan), assets.SkillMarker) {
		return false
	}
	for name, want := range skills {
		got, err := os.ReadFile(filepath.Join(a.SkillsDir(), name, "SKILL.md"))
		if errors.Is(err, fs.ErrNotExist) || (err == nil && strings.Contains(string(got), assets.SkillMarker) && string(got) != want) {
			return true
		}
	}
	return false
}

func claudeSettings(home string, add func(Level, string, ...any)) {
	path := filepath.Join(home, ".claude", "settings.json")
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err != nil {
		add(Warn, "claude: cannot read %s: %v", path, err)
		return
	}
	var s struct {
		OutputStyle string          `json:"outputStyle"`
		Plugins     map[string]bool `json:"enabledPlugins"`
		Permissions struct {
			DefaultMode string `json:"defaultMode"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		add(Warn, "claude: %s is not valid JSON: %v", path, err)
		return
	}
	if strings.EqualFold(s.OutputStyle, "gentleman") {
		add(Warn, "claude: output style %q is set and forces its own tone (run: rubio migrate gentle-ai)", s.OutputStyle)
	} else if s.OutputStyle != "" {
		add(Info, "claude: output style %q is set", s.OutputStyle)
	}
	if s.Plugins["engram@engram"] {
		add(Info, "claude: the Engram plugin is enabled; its memory instructions can clash with noah's")
	}
	if s.Permissions.DefaultMode == "bypassPermissions" {
		add(Warn, "claude: permission prompts are off (bypassPermissions); keep a deny list for destructive commands")
	}
}

// Print writes the report.
func Print(w io.Writer, fs []Finding) {
	for _, f := range fs {
		fmt.Fprintf(w, "[%s] %s\n", f.Level, f.Msg)
	}
}

func dirSize(root string) int64 {
	var n int64
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			n += info.Size()
		}
		return nil
	})
	return n
}

func human(n int64) string {
	const mb = 1 << 20
	if n >= 1<<30 {
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	}
	return fmt.Sprintf("%d MB", n/mb)
}
