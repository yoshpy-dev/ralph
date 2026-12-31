package scaffold

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// The four copies of the explain skill (issue #383): one per CLI, for this
// repository and for the projects `ralph init` and `ralph upgrade` write to.
// The .claude/ copy is the source; scripts/sync-skills.sh makes the .agents/
// copy of it without the keys only Claude Code reads.
const (
	explainRootClaude     = ".claude/skills/explain/SKILL.md"
	explainRootCodex      = ".agents/skills/explain/SKILL.md"
	explainTemplateClaude = "templates/base/.claude/skills/explain/SKILL.md"
	explainTemplateCodex  = "templates/base/.agents/skills/explain/SKILL.md"
)

var explainSkillCopies = []string{
	explainRootClaude,
	explainRootCodex,
	explainTemplateClaude,
	explainTemplateCodex,
}

// maxSkillDescription is the number of characters a description may have.
const maxSkillDescription = 1024

var (
	// lineReference matches a reference to a line of a file, such as
	// "root.go:42", and the line anchor of a GitHub URL. The extension starts
	// with a letter, so an address such as 127.0.0.1:8080 is no match.
	lineReference = regexp.MustCompile(`[\w-]+\.[A-Za-z]\w*:\d+|#L\d+`)

	// readOnlyTool matches the tools the skill may pre-approve: the ones that
	// read files, and the gh commands that only read. No git command is a
	// match: Claude Code runs the reading ones without a prompt anyway, and a
	// rule such as Bash(git grep *) also approves `git grep -O<command>`, which
	// starts a program, as Bash(git log *) approves --output=<file>.
	readOnlyTool = regexp.MustCompile(`^(Read|Grep|Glob|Bash\(gh (pr|issue) (view|list) \*\))$`)

	// plainScalar matches a value that YAML reads as a string without quotes, as
	// far as its two ends go: it starts with a letter and does not end in ":".
	plainScalar = regexp.MustCompile(`^[A-Za-z].*[^:]$`)

	markdownLink = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	scriptName   = regexp.MustCompile(`scripts/([\w.-]+\.sh)`)
)

func explainRepoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot determine test file location")
	}
	return filepath.Join(filepath.Dir(thisFile), "..", "..")
}

func readRepoText(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(explainRepoRoot(t), rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

// readSkill splits a SKILL.md into its frontmatter and its body. Every line of
// the frontmatter must be a "key: value" pair, so a value that runs over
// several lines fails here.
func readSkill(t *testing.T, rel string) (map[string]string, string) {
	t.Helper()
	rest, ok := strings.CutPrefix(readRepoText(t, rel), "---\n")
	if !ok {
		t.Fatalf("%s does not start with a frontmatter", rel)
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		t.Fatalf("%s: the frontmatter is not closed", rel)
	}

	keys := map[string]string{}
	for line := range strings.SplitSeq(head, "\n") {
		key, value, ok := strings.Cut(line, ": ")
		if !ok || strings.TrimLeft(key, " \t") != key {
			t.Fatalf("%s: frontmatter line %q is not `key: value` on one line", rel, line)
		}
		if _, dup := keys[key]; dup {
			t.Fatalf("%s: frontmatter key %q is written twice", rel, key)
		}
		keys[key] = value
	}
	return keys, body
}

func TestExplainSkill_RootAndTemplateCopiesAreIdentical(t *testing.T) {
	for _, pair := range [][2]string{
		{explainRootClaude, explainTemplateClaude},
		{explainRootCodex, explainTemplateCodex},
	} {
		if readRepoText(t, pair[0]) != readRepoText(t, pair[1]) {
			t.Errorf("%s and %s differ", pair[0], pair[1])
		}
	}
}

// TestExplainSkill_FrontmatterIsPlainYAML keeps the description readable as an
// unquoted YAML value: with a ": " or a " #" in it, Codex cannot load the
// skill or cuts the text there.
func TestExplainSkill_FrontmatterIsPlainYAML(t *testing.T) {
	for _, rel := range explainSkillCopies {
		t.Run(rel, func(t *testing.T) {
			keys, _ := readSkill(t, rel)
			if keys["name"] != "explain" {
				t.Errorf("name = %q, want explain", keys["name"])
			}
			description := keys["description"]
			if strings.TrimSpace(description) == "" {
				t.Fatal("description is empty")
			}
			if n := utf8.RuneCountInString(description); n > maxSkillDescription {
				t.Errorf("description has %d characters, want at most %d", n, maxSkillDescription)
			}
			for _, bad := range []string{": ", " #"} {
				if strings.Contains(description, bad) {
					t.Errorf("description contains %q, which ends an unquoted YAML value", bad)
				}
			}
			if !plainScalar.MatchString(description) {
				t.Error("description does not start with a letter, or ends in a colon, so YAML may not read it as a string")
			}
		})
	}
}

// TestExplainSkill_StartsOnItsOwn looks for each setting that would keep a CLI
// from starting the skill on a question that does not name it.
func TestExplainSkill_StartsOnItsOwn(t *testing.T) {
	for _, rel := range explainSkillCopies {
		t.Run(rel, func(t *testing.T) {
			keys, _ := readSkill(t, rel)
			for _, key := range []string{"disable-model-invocation", "user-invocable"} {
				if value, ok := keys[key]; ok {
					t.Errorf("frontmatter sets %s: %s, want the key left out", key, value)
				}
			}

			policy := filepath.Join(filepath.Dir(rel), "agents", "openai.yaml")
			if _, err := os.Stat(filepath.Join(explainRepoRoot(t), policy)); err != nil {
				if os.IsNotExist(err) {
					return
				}
				t.Fatalf("stat %s: %v", policy, err)
			}
			if regexp.MustCompile(`allow_implicit_invocation:\s*false`).MatchString(readRepoText(t, policy)) {
				t.Errorf("%s turns the implicit invocation off", policy)
			}
		})
	}
}

func TestExplainSkill_PreapprovesReadingOnly(t *testing.T) {
	for _, rel := range []string{explainRootClaude, explainTemplateClaude} {
		t.Run(rel, func(t *testing.T) {
			keys, _ := readSkill(t, rel)
			tools, ok := keys["allowed-tools"]
			if !ok {
				t.Fatal("frontmatter has no allowed-tools")
			}
			for tool := range strings.SplitSeq(tools, ",") {
				if tool = strings.TrimSpace(tool); !readOnlyTool.MatchString(tool) {
					t.Errorf("allowed-tools has %q, which does more than read", tool)
				}
			}
		})
	}
}

func TestExplainSkill_PreapprovesReadingOnly_RefusesWritingTools(t *testing.T) {
	for _, tool := range []string{
		"Edit", "Write", "NotebookEdit", "Bash", "Bash(*)", "Bash(git *)",
		"Bash(git log *)", "Bash(git grep *)", "Bash(git checkout *)",
		"Bash(gh pr merge *)", "Bash(gh issue *)",
	} {
		if readOnlyTool.MatchString(tool) {
			t.Errorf("%s passes as a tool that only reads", tool)
		}
	}
}

// TestExplainSkill_LinksResolve follows the relative links from each copy: a
// link that leaves the skill's directory must find its file in all four trees.
func TestExplainSkill_LinksResolve(t *testing.T) {
	const figures = "../drawio-figures/SKILL.md"
	for _, rel := range explainSkillCopies {
		t.Run(rel, func(t *testing.T) {
			_, body := readSkill(t, rel)
			var targets []string
			for _, match := range markdownLink.FindAllStringSubmatch(body, -1) {
				target, _, _ := strings.Cut(match[1], "#")
				if target == "" || strings.Contains(target, "://") {
					continue
				}
				targets = append(targets, target)
				path := filepath.Join(filepath.Dir(rel), target)
				if _, err := os.Stat(filepath.Join(explainRepoRoot(t), path)); err != nil {
					t.Errorf("link %s finds no file: %v", target, err)
				}
			}
			if !slices.Contains(targets, figures) {
				t.Errorf("no link to %s, which the figure step reads", figures)
			}
		})
	}
}

// TestExplainSkill_KeepsTheRulesAnAnswerIsCheckedBy looks for the lines whose
// loss no other test would show: the rule against line references, and the
// three ways the search for a reason ends.
func TestExplainSkill_KeepsTheRulesAnAnswerIsCheckedBy(t *testing.T) {
	_, body := readSkill(t, explainRootClaude)
	for _, line := range []string{
		"- **Write no line references.** ",
		"| A record gives the reason | ",
		"| You read every place the project has, and no record gives it | ",
		"| No record gives it, but you could not read every place | ",
	} {
		if !strings.Contains(body, "\n"+line) {
			t.Errorf("no line starts with %q", line)
		}
	}
}

// TestExplainSkill_ShowsNoLineReference keeps examples of a line reference out
// of the text, since the skill tells the agent to write none.
func TestExplainSkill_ShowsNoLineReference(t *testing.T) {
	for _, rel := range explainSkillCopies {
		if found := lineReference.FindAllString(readRepoText(t, rel), -1); len(found) > 0 {
			t.Errorf("%s has line references: %q", rel, found)
		}
	}
}

func TestExplainSkill_ShowsNoLineReference_Pattern(t *testing.T) {
	for text, want := range map[string]bool{
		"internal/cli/root.go:42":                   true,
		"see SKILL.md:7-9":                          true,
		"https://example.com/blob/main/root.go#L10": true,
		"path:line":                                 false,
		"root.go":                                   false,
		"127.0.0.1:8080":                            false,
		"PR #383, 2026-12-31":                       false,
	} {
		if got := lineReference.MatchString(text); got != want {
			t.Errorf("lineReference on %q = %v, want %v", text, got, want)
		}
	}
}

// TestExplainSkill_ScriptsAreShipped checks each script the text names in this
// repository and in the template, so a scaffolded project has it too.
func TestExplainSkill_ScriptsAreShipped(t *testing.T) {
	_, body := readSkill(t, explainRootClaude)
	matches := scriptName.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		t.Fatal("the text names no script; the figure step needs scripts/drawio-figures.sh")
	}
	for _, match := range matches {
		for _, dir := range []string{"scripts", "templates/base/scripts"} {
			rel := filepath.Join(dir, match[1])
			if _, err := os.Stat(filepath.Join(explainRepoRoot(t), rel)); err != nil {
				t.Errorf("the text names scripts/%s, but %s is missing: %v", match[1], rel, err)
			}
		}
	}
}

// TestExplainSkill_WorkflowRuleNamesIt reads the always-on workflow rule. Its
// list of skills must hold /explain, and the sentence that says what
// /drawio-figures is for must hold the figure of an explanation; without it,
// the rule tells the agent not to draw that figure.
func TestExplainSkill_WorkflowRuleNamesIt(t *testing.T) {
	sentences := map[string]*regexp.Regexp{
		"the list of auto-invoked skills": regexp.MustCompile(`All skills \([^)]*\) are auto-invoked\.`),
		"the uses of /drawio-figures":     regexp.MustCompile("`/drawio-figures` is only for .*? other requests for a diagram\\."),
	}
	for _, rel := range []string{
		".claude/rules/ralph/ralph-workflow.md",
		"templates/base/.claude/rules/ralph/ralph-workflow.md",
	} {
		text := strings.Join(strings.Fields(readRepoText(t, rel)), " ")
		for what, pattern := range sentences {
			sentence := pattern.FindString(text)
			if sentence == "" {
				t.Errorf("%s: %s not found; its wording may have changed", rel, what)
				continue
			}
			if !strings.Contains(sentence, "`/explain`") {
				t.Errorf("%s: %s leaves out `/explain`: %s", rel, what, sentence)
			}
		}
	}
}
