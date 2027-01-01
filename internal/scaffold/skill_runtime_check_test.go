package scaffold

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// The four copies of the runtime-check skill, as for the explain skill
// (skill_explain_test.go, whose helpers this file uses). The first is the
// source. Each holds SKILL.md and the samples a check is made from.
var runtimeCheckSkillDirs = []string{
	".claude/skills/runtime-check",
	".agents/skills/runtime-check",
	"templates/base/.claude/skills/runtime-check",
	"templates/base/.agents/skills/runtime-check",
}

// runtimeCheckSamples are the files of samples/.
var runtimeCheckSamples = []string{
	"cli.sh",
	"drive-terminal",
	"feature.spec.mjs",
	"playwright.config.mjs",
	"server.sh",
}

// runtimeCheckVerb matches a call of scripts/runtime-check.sh with its verb.
var runtimeCheckVerb = regexp.MustCompile(`scripts/runtime-check\.sh ([a-z][a-z-]*)`)

// filesBelow returns the text of each file below a directory of the repository,
// by its path in that directory.
func filesBelow(t *testing.T, dir string) map[string]string {
	t.Helper()
	root := filepath.Join(explainRepoRoot(t), dir)
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = readRepoText(t, filepath.Join(dir, rel))
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return files
}

// checkRuntimeCheckVerbs fails for a verb in text that scripts/runtime-check.sh
// does not have, and returns the verbs it found.
func checkRuntimeCheckVerbs(t *testing.T, where, text string) []string {
	t.Helper()
	script := readRepoText(t, "scripts/runtime-check.sh")
	var verbs []string
	for _, match := range runtimeCheckVerb.FindAllStringSubmatch(text, -1) {
		if !strings.Contains(script, "\n  "+match[1]+") cmd_") {
			t.Errorf("%s calls scripts/runtime-check.sh %s, which has no such verb", where, match[1])
		}
		verbs = append(verbs, match[1])
	}
	return verbs
}

func TestRuntimeCheckSkill_CopiesAreIdentical(t *testing.T) {
	want := filesBelow(t, runtimeCheckSkillDirs[0])
	for _, dir := range runtimeCheckSkillDirs[1:] {
		got := filesBelow(t, dir)
		if !slices.Equal(slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want))) {
			t.Errorf("%s does not have the files of %s", dir, runtimeCheckSkillDirs[0])
			continue
		}
		for name, text := range want {
			if got[name] != text {
				t.Errorf("%s/%s differs from the one in %s", dir, name, runtimeCheckSkillDirs[0])
			}
		}
	}
}

// TestRuntimeCheckSkill_Frontmatter allows only name and description, for the
// reasons TestExplainSkill_StartsOnItsOwn gives, and keeps the description
// readable as an unquoted YAML value.
func TestRuntimeCheckSkill_Frontmatter(t *testing.T) {
	for _, dir := range runtimeCheckSkillDirs {
		t.Run(dir, func(t *testing.T) {
			keys, _ := readSkill(t, dir+"/SKILL.md")
			if got := slices.Sorted(maps.Keys(keys)); !slices.Equal(got, []string{"description", "name"}) {
				t.Errorf("frontmatter keys = %q, want description and name only", got)
			}
			if keys["name"] != "runtime-check" {
				t.Errorf("name = %q, want runtime-check", keys["name"])
			}
			description := keys["description"]
			if n := utf8.RuneCountInString(description); n > maxSkillDescription {
				t.Errorf("description has %d characters, want at most %d", n, maxSkillDescription)
			}
			if !plainScalar.MatchString(description) || strings.Contains(description, ": ") || strings.Contains(description, " #") {
				t.Errorf("YAML may not read the description as a string without quotes: %q", description)
			}
			if _, err := os.Stat(filepath.Join(explainRepoRoot(t), dir, "agents", "openai.yaml")); !os.IsNotExist(err) {
				t.Errorf("agents/openai.yaml is there, or cannot be looked up (%v); it can keep Codex from starting the skill", err)
			}
		})
	}
}

// TestRuntimeCheckSkill_SamplesPickNoLanguage keeps the samples to names that
// scripts/detect-languages.sh does not look for: it searches the whole
// repository, so a package.json or a *.py here would start the verifier of that
// language in every project that has this skill.
func TestRuntimeCheckSkill_SamplesPickNoLanguage(t *testing.T) {
	var samples []string
	for name := range filesBelow(t, runtimeCheckSkillDirs[0]) {
		sample, ok := strings.CutPrefix(name, "samples/")
		if !ok {
			continue
		}
		samples = append(samples, sample)
		if ext := filepath.Ext(sample); ext != "" && ext != ".sh" && ext != ".mjs" {
			t.Errorf("samples/%s: the extension %s may pick a language; use .sh, .mjs, or none", sample, ext)
		}
	}
	slices.Sort(samples)
	if !slices.Equal(samples, runtimeCheckSamples) {
		t.Errorf("samples = %q, want %q", samples, runtimeCheckSamples)
	}
}

// TestRuntimeCheckSkill_TextNamesWhatExists checks the samples, scripts, and
// verbs that the text tells the agent to use.
func TestRuntimeCheckSkill_TextNamesWhatExists(t *testing.T) {
	_, body := readSkill(t, runtimeCheckSkillDirs[0]+"/SKILL.md")
	for _, sample := range runtimeCheckSamples {
		if !strings.Contains(body, "`"+sample+"`") {
			t.Errorf("the text does not name the sample %s", sample)
		}
	}
	for _, match := range scriptName.FindAllStringSubmatch(body, -1) {
		for _, dir := range []string{"scripts", "templates/base/scripts"} {
			if _, err := os.Stat(filepath.Join(explainRepoRoot(t), dir, match[1])); err != nil {
				t.Errorf("the text names scripts/%s, but it is not in %s: %v", match[1], dir, err)
			}
		}
	}
	verbs := checkRuntimeCheckVerbs(t, "SKILL.md", body)
	for _, verb := range []string{"status", "proposed", "answer", "save", "prove", "built"} {
		if !slices.Contains(verbs, verb) {
			t.Errorf("the text does not call scripts/runtime-check.sh %s", verb)
		}
	}
	for _, match := range markdownLink.FindAllStringSubmatch(body, -1) {
		heading, ok := strings.CutPrefix(match[1], "#")
		if !ok || !strings.Contains(strings.ToLower(body), "\n## "+heading+"\n") {
			t.Errorf("the link to %s has no heading", match[1])
		}
	}
}

// TestRuntimeCheckSkill_KeepsTheRulesOfAProposal looks for the sentences whose
// loss no other test would show.
func TestRuntimeCheckSkill_KeepsTheRulesOfAProposal(t *testing.T) {
	_, body := readSkill(t, runtimeCheckSkillDirs[0]+"/SKILL.md")
	for _, line := range []string{
		"- **Build only what the user picked.** ",
		"- **Propose once, and do not press.** ",
		"- **Ask for everything at once.** ",
		"- **Only a repeatable script decides.** ",
		"- **No user, no proposal.** ",
	} {
		if !strings.Contains(body, "\n"+line) {
			t.Errorf("no line starts with %q", line)
		}
	}
	text := strings.Join(strings.Fields(body), " ")
	for _, want := range []string{
		`pick at most five features`,
		`with "build nothing" always among the choices`,
		"`./scripts/runtime-check.sh answer <name>... none`",
		"`./scripts/runtime-check.sh answer <name>... chosen`, then `/plan`",
		"Undo the break, and look at `git diff`",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the text does not say %q", want)
		}
	}
}
