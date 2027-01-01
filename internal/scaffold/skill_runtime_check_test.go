package scaffold

import (
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// skillTrees are the four trees that hold a copy of each skill, as
// skill_explain_test.go says, whose helpers this file uses. The first is the
// source.
var skillTrees = []string{
	".claude/skills",
	".agents/skills",
	"templates/base/.claude/skills",
	"templates/base/.agents/skills",
}

// runtimeCheckSkillDirs are the copies of the runtime-check skill. Each holds
// SKILL.md and the samples a check is made from.
var runtimeCheckSkillDirs = []string{
	skillTrees[0] + "/runtime-check",
	skillTrees[1] + "/runtime-check",
	skillTrees[2] + "/runtime-check",
	skillTrees[3] + "/runtime-check",
}

// runtimeCheckSamples are the files of samples/.
var runtimeCheckSamples = []string{
	"cli.sh",
	"drive-terminal",
	"playwright-config",
	"playwright-feature",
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
			if !strings.Contains(description, "when an approved plan has a slice that builds or extends one") {
				t.Error("the description leaves out the approved plan, which is where a check gets built")
			}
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
		if ext := filepath.Ext(sample); ext != "" && ext != ".sh" {
			t.Errorf("samples/%s: the extension %s may pick a language, or a tool of the project; use .sh or none", sample, ext)
		}
	}
	slices.Sort(samples)
	if !slices.Equal(samples, runtimeCheckSamples) {
		t.Errorf("samples = %q, want %q", samples, runtimeCheckSamples)
	}
}

// TestTemplates_HoldNoJavaScript: every project gets the files of templates/base
// with ralph init or ralph upgrade. Its test runner takes a *.spec.mjs for a test
// of its own, and its linter checks every file with one of these extensions.
// Neither skips .claude/ or .agents/, so the project's own tests would fail.
func TestTemplates_HoldNoJavaScript(t *testing.T) {
	extensions := []string{".js", ".cjs", ".mjs", ".jsx", ".ts", ".cts", ".mts", ".tsx"}
	for _, name := range slices.Sorted(maps.Keys(filesBelow(t, "templates/base"))) {
		if slices.Contains(extensions, strings.ToLower(filepath.Ext(name))) {
			t.Errorf("templates/base/%s: a project's own test runner or linter may pick it up; give it a name without an extension", name)
		}
	}
}

// TestTemplates_ShebangMeansExecutable: ralph init gives the executable bit by the
// name of a file (FilePerm). A file that starts with "#!" and does not get it
// fails the check-shebang-scripts-are-executable of pre-commit in the project.
func TestTemplates_ShebangMeansExecutable(t *testing.T) {
	for _, dir := range []string{"templates/base", "templates/packs"} {
		files := filesBelow(t, dir)
		for _, name := range slices.Sorted(maps.Keys(files)) {
			if strings.HasPrefix(files[name], "#!") && FilePerm(name)&0o111 == 0 {
				t.Errorf("%s/%s starts with #!, but ralph init does not make it executable; drop that line, or end the name in .sh", dir, name)
			}
		}
	}
}

// TestRuntimeCheckSkill_DriveTerminalRunsThroughPython: drive-terminal has no
// first line that names its interpreter, so whoever runs it has to.
func TestRuntimeCheckSkill_DriveTerminalRunsThroughPython(t *testing.T) {
	sample := runtimeCheckSkillDirs[0] + "/samples/"
	for _, check := range []string{sample + "cli.sh", ".ralph/local/test.d/runtime-check-cli.sh"} {
		text := readRepoText(t, check)
		calls := strings.Count(text, "$helpers/drive-terminal")
		if calls == 0 || strings.Count(text, `"$python" "$helpers/drive-terminal"`) != calls {
			t.Errorf("%s does not run drive-terminal through $python each time", check)
		}
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on PATH")
	}
	for _, copied := range []string{sample + "drive-terminal", ".ralph/local/runtime-check/drive-terminal"} {
		if strings.HasPrefix(readRepoText(t, copied), "#!") {
			t.Errorf("%s starts with #!, but it is not executable", copied)
		}
		cmd := exec.Command(python, filepath.Join(explainRepoRoot(t), copied), "echo", "it runs")
		cmd.Stdin = strings.NewReader("wait it runs\n")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("python3 %s: %v\n%s", copied, err, out)
		}
	}
}

// TestRuntimeCheckSkill_SamplesSayWhereTheyGo: the name of a sample is not always
// the name of its copy, and the text leaves that to the sample.
func TestRuntimeCheckSkill_SamplesSayWhereTheyGo(t *testing.T) {
	dir := runtimeCheckSkillDirs[0]
	for sample, want := range map[string]string{
		"cli.sh":             "Copy it to .ralph/local/test.d/runtime-check-cli.sh,",
		"server.sh":          "Copy it to .ralph/local/test.d/runtime-check-web.sh, or runtime-check-api.sh,",
		"playwright-config":  "Copy this file to .ralph/local/runtime-check/playwright.config.mjs,",
		"playwright-feature": "Copy this file to .ralph/local/runtime-check/<feature>.check.mjs.",
	} {
		text := regexp.MustCompile(`(?m)^(#|//) ?`).ReplaceAllString(readRepoText(t, dir+"/samples/"+sample), "")
		if !strings.Contains(strings.Join(strings.Fields(text), " "), want) {
			t.Errorf("samples/%s does not say %q", sample, want)
		}
	}
	wantInOrder(t, spacedText(t, dir+"/SKILL.md"),
		" ## Build ",
		"copy its other files to `.ralph/local/runtime-check/`, each under the name that its first lines give",
		"never under one with `.spec` or `.test`",
		" 2. Write the part \"yours\"",
	)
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
		"`./scripts/runtime-check.sh answer <name>... none`",
		"`./scripts/runtime-check.sh answer <name>... chosen` for those with a picked feature, and `./scripts/runtime-check.sh answer <name>... none` for the others. Then `/plan`",
		"run neither `proposed` nor `answer`",
		"`check-plan` does not see the check of such an app",
		"Undo the break, and look at `git diff`",
		"Read the log that the output names",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the text does not say %q", want)
		}
	}
}

// TestRuntimeCheckSkill_NotesAProposalBeforeItWritesIt: the agent's turn ends
// with the proposal. A note that comes after it is never made, and the next
// session proposes the same again. A note between the table and the question
// hides the table: a trial saw the agent ask about "the table above" that it had
// never written to the user.
func TestRuntimeCheckSkill_NotesAProposalBeforeItWritesIt(t *testing.T) {
	wantInOrder(t, spacedText(t, runtimeCheckSkillDirs[0]+"/SKILL.md"),
		" ## Propose ",
		" 3. Work out one table",
		"but do not write it to the user yet",
		" 4. Run `./scripts/runtime-check.sh proposed <name>...`",
		"the last command before the proposal",
		" 5. End your turn with the proposal",
		" 6. Record the answer",
		"`./scripts/runtime-check.sh answer <name>... none`",
		" ## Tools ",
	)
}

// TestRuntimeCheckSkill_ProposesInTheMessageThatEndsTheTurn: both CLIs ask with
// numbers. A trial saw Claude Code ask with AskUserQuestion and write neither the
// table nor the answer to what the user had asked first.
func TestRuntimeCheckSkill_ProposesInTheMessageThatEndsTheTurn(t *testing.T) {
	text := spacedText(t, runtimeCheckSkillDirs[0]+"/SKILL.md")
	wantInOrder(t, text,
		" 5. End your turn with the proposal, as one message in this order:",
		"the full answer to what the user asked for, when that was something else (in `/plan`, that the plan goes on once they have answered)",
		"the whole table",
		"the question which rows to build",
		"Then wait for the numbers",
		"Do not use `AskUserQuestion` for it, in Claude Code or in the middle of `/plan` either",
		"may hide what you wrote before it",
		" 6. Record the answer",
		"| Structured prompts | The row numbers of the table, and 0 for \"build nothing\", in the message that ends the turn, not `AskUserQuestion` | The row numbers of the table, and 0 for \"build nothing\", in the message that ends the turn |",
	)
	if n := strings.Count(text, "AskUserQuestion"); n != 2 {
		t.Errorf("the text names AskUserQuestion %d times, want 2: where it says not to use it", n)
	}
}

// TestRuntimeCheckSkill_ANumberMeansARowOfTheTable: trials saw a table whose row 4
// was a feature, and below it a list of choices whose number 4 was "build
// nothing". Whoever means the row and answers 4 gets the opposite recorded, and
// the clone never asks again.
func TestRuntimeCheckSkill_ANumberMeansARowOfTheTable(t *testing.T) {
	text := spacedText(t, runtimeCheckSkillDirs[0]+"/SKILL.md")
	wantInOrder(t, text,
		" 3. Work out one table with a row per feature, numbered from 1: the number, the feature,",
		" 5. End your turn with the proposal",
		"The number of a row is the choice, and 0 is always \"build nothing\"; say so",
		"Write no second list of choices with numbers of its own",
		"give no number to a choice such as \"all of them\": the user says that in words",
		" 6. Record the answer",
		"When a number is neither 0 nor a row of the table, or you cannot tell which rows they mean, ask again before you record anything",
		"They want nothing:",
	)
	if strings.Contains(text, "numbered choices") {
		t.Error("the text asks for numbered choices next to the numbers of the table")
	}
}

// spacedText returns a file with each run of white space as one blank, so a line
// break does not hide a sentence.
func spacedText(t *testing.T, rel string) string {
	t.Helper()
	return strings.Join(strings.Fields(readRepoText(t, rel)), " ")
}

// wantInOrder fails when text does not hold the parts one after the other.
func wantInOrder(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		_, after, ok := strings.Cut(text, part)
		if !ok {
			t.Errorf("the text does not say %q, or says it too early", part)
			return
		}
		text = after
	}
}

// TestRuntimeCheck_PlanReadsTheStateAndAsksForTheLine: /plan is where an answer
// reaches the repository, and where a plan for a feature has to say what the
// runtime check gains.
func TestRuntimeCheck_PlanReadsTheStateAndAsksForTheLine(t *testing.T) {
	for _, tree := range skillTrees {
		t.Run(tree, func(t *testing.T) {
			text := spacedText(t, tree+"/plan/SKILL.md")
			checkRuntimeCheckVerbs(t, tree+"/plan/SKILL.md", text)
			wantInOrder(t, text,
				" 6. Create one active plan file",
				"`./scripts/runtime-check.sh status`",
				"[runtime-check](../runtime-check/SKILL.md)",
				"`pending` has names",
				"`./scripts/runtime-check.sh answer <name>... none`",
				"propose a check now",
				"or you have just recorded the answer `none`",
				"`./scripts/runtime-check.sh save`",
				// Whoever implements the slice may not have the skill at hand.
				"follow \"Build\" in `.claude/skills/runtime-check/SKILL.md`",
				" 7. Fill in:",
				"`- Runtime check: <what to add to the check>`",
				"`- Runtime check: none, because <reason>`",
				"The first one needs a slice",
				" 12. **Approval gate**",
				"`./scripts/runtime-check.sh check-plan <plan-path>`",
				`"Approve this plan?"`,
			)
		})
	}
}

// TestRuntimeCheck_PrShowsAnOpenProposal: the body of a PR says that a proposal
// has no answer, and /pr proposes only once the PR is there.
func TestRuntimeCheck_PrShowsAnOpenProposal(t *testing.T) {
	for _, tree := range skillTrees {
		t.Run(tree, func(t *testing.T) {
			text := spacedText(t, tree+"/pr/SKILL.md")
			checkRuntimeCheckVerbs(t, tree+"/pr/SKILL.md", text)
			wantInOrder(t, text,
				" 5. Create a ready-for-review PR",
				"`./scripts/runtime-check.sh pr-line`",
				"when it prints nothing, add nothing",
				"Propose nothing and record no answer before the PR exists",
				" 10. **Cleanup task worktree",
				" 11. **Propose a runtime check**",
				"[runtime-check](../runtime-check/SKILL.md)",
				" ## Completion gate ",
				"`./scripts/runtime-check.sh pr-line` printed, or no `動作の確認` line when it printed nothing",
			)
			template := readRepoText(t, tree+"/pr/template.md")
			wantInOrder(t, template,
				"\n## Verification\n",
				"`./scripts/runtime-check.sh pr-line` が行を出したら、",
				"出なければ何も足さない",
				"\n## Risks\n",
			)
			// A line to delete would stay in the body when someone forgets it, and
			// say that an answered proposal is open.
			if strings.Contains(template, "未整備") {
				t.Error("the template holds the line that only pr-line may give")
			}
		})
	}
}

// TestRuntimeCheck_WorkflowRuleHoldsThePlanLine: the leader of a feature org
// writes its plan without /plan, and reads this rule.
func TestRuntimeCheck_WorkflowRuleHoldsThePlanLine(t *testing.T) {
	skills := regexp.MustCompile(`All skills \([^)]*\) are auto-invoked\.`)
	for _, root := range []string{"", "templates/base/"} {
		rel := root + ".claude/rules/ralph/ralph-workflow.md"
		text := spacedText(t, rel)
		checkRuntimeCheckVerbs(t, rel, text)
		if !strings.Contains(skills.FindString(text), "`/runtime-check`") {
			t.Errorf("%s: the list of auto-invoked skills leaves out `/runtime-check`", rel)
		}
		for _, want := range []string{
			"`- Runtime check: <what to add to the check>`",
			"`- Runtime check: none, because <reason>`",
			"`./scripts/runtime-check.sh check-plan <plan>`",
			"The leader of a feature org does the same with its plan.",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q", rel, want)
			}
		}
	}
}

// TestRuntimeCheck_RecipeTellsTheResultsApart keeps the recipe's table of
// results in step with what a check prints, and looks for the one case in which
// no script asks for the line of a plan.
func TestRuntimeCheck_RecipeTellsTheResultsApart(t *testing.T) {
	for _, root := range []string{"", "templates/base/"} {
		rel := root + "docs/recipes/runtime-check.md"
		text := readRepoText(t, rel)
		checkRuntimeCheckVerbs(t, rel, text)
		for _, want := range []string{
			"| `runtime-check: passed in <n>s` | 0 |",
			"| `runtime-check: broken: <feature>: <reason>` | 1 |",
			"| `runtime-check: app did not start: <reason>` | 3 |",
			"| `runtime-check: cannot run: <tool, and how to get it>` | 4 |",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s has no row that starts with %q", rel, want)
			}
		}
		if want := "`check-plan` does not see the check of an app that ralph does not recognize"; !strings.Contains(spacedText(t, rel), want) {
			t.Errorf("%s does not say %q", rel, want)
		}
	}
}
