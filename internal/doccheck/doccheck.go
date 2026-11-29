// Package doccheck verifies that README.md and AGENTS.md match the repository.
//
// The checks are mechanical so that documentation drift fails CI instead of
// surviving until a user hits it:
//
//   - every internal link (](#anchor)) resolves to a heading;
//   - every package.Symbol mentioned in either file is exported by that package
//     (looked up with go doc);
//   - README section and subsection numbers are sequential, and the table of
//     contents lists exactly those headings, in order;
//   - every "README §N" reference in AGENTS.md names an existing section;
//   - none of the retired names in retiredNames appears.
//
// The test in this package runs it through "make doc-check"; the Docs CI job
// and the normal test suite run the same test.
package doccheck

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// aliases maps the import aliases the documentation uses to package directories.
var aliases = map[string]string{
	"binco":    ".",
	"varnum":   "varnum",
	"scalar":   "scalar",
	"values":   "values",
	"direct":   "direct",
	"pointer":  "pointer",
	"typeid":   "typeid",
	"stream":   "stream",
	"wvalues":  "stream/values",
	"wscalar":  "stream/scalar",
	"wvarnum":  "stream/varnum",
	"wdirect":  "stream/direct",
	"wpointer": "stream/pointer",
	"wtypeid":  "stream/typeid",
	"genopts":  "emitter/config/gen",
	"tpopts":   "emitter/config/type",
	"stopts":   "emitter/config/struct",
	"fldopts":  "emitter/config/field",
	"veropts":  "emitter/config/versioned",
	"intropts": "emitter/config/interface",
	"arropts":  "config/array",
	"bslopts":  "config/byte_slice",
	"mapopts":  "config/map",
	"slopts":   "config/slice",
	"stropts":  "config/string",
	"emitter":  "emitter",
}

// retiredNames must not come back: they describe removed API or old spellings.
var retiredNames = map[string]string{
	"codegen":              "the generator package is called emitter",
	"wirefmt":              "the streaming packages live under stream",
	"zerocopy":             "the package is called direct",
	"composite":            "the package is called value",
	"compose":              "the package is called value",
	"wireio":               "the internal package is called streamio",
	"zerocpy":              "the package is called direct",
	"NewValid":             "every constructor honours validators; there is no NewValid* family",
	"ErrTooSmallByteSlice": "split into ErrTruncated and ErrBufferTooSmall",
	"UintMaxVarintLen":     "int and uint use the uint64 limits",
	"UintMaxLastByte":      "int and uint use the uint64 limits",
}

var (
	symbolRE    = mustSymbolRE()
	headingRE   = regexp.MustCompile(`^(#{2,3}) (.+)$`)
	anchorRE    = regexp.MustCompile(`\]\(#([^)]+)\)`)
	slugDropRE  = regexp.MustCompile(`[^\w\- ]`)
	sectionRE   = regexp.MustCompile(`^(\d+)\. `)
	subsectionR = regexp.MustCompile(`^(\d+)\.(\d+) `)
	contentsRE  = regexp.MustCompile(`^(\s*)\* \[(.+)\]\(#([^)]+)\)$`)
	readmeRefRE = regexp.MustCompile(`README §(\d+)`)
	constBlock  = regexp.MustCompile(`^(const|var) \($`)
	constName   = regexp.MustCompile(`^([A-Z]\w*)`)
	exportedRE  = regexp.MustCompile(`^(?:func|type|var|const)\s+(?:\([^)]*\)\s*)?([A-Z]\w*)`)
)

// retiredPatterns matches each retired name as a whole word, so "decomposes"
// is not reported for the retired "compose".
var retiredPatterns = func() map[string]*regexp.Regexp {
	out := make(map[string]*regexp.Regexp, len(retiredNames))
	for term := range retiredNames {
		out[term] = regexp.MustCompile(`\b` + regexp.QuoteMeta(term) + `\b`)
	}
	return out
}()

// mustSymbolRE builds the alias.Symbol matcher from the alias names.
func mustSymbolRE() *regexp.Regexp {
	names := make([]string, 0, len(aliases))
	for name := range aliases {
		names = append(names, regexp.QuoteMeta(name))
	}
	sort.Strings(names)
	return regexp.MustCompile(`\b(` + strings.Join(names, "|") + `)\.([A-Z]\w*)`)
}

// Check verifies README.md and AGENTS.md under root.
//
// It returns the problems it found and the number of packages it looked up. An
// error means the check could not run, not that the documentation is wrong.
func Check(root string) (problems []string, packages int, err error) {
	readmeBytes, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		return nil, 0, err
	}
	agentsBytes, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		return nil, 0, err
	}
	readme := string(readmeBytes)
	agents := string(agentsBytes)

	api := make(map[string]map[string]bool, len(aliases))
	for alias, dir := range aliases {
		names, docErr := exported(root, dir)
		if docErr != nil {
			return nil, 0, docErr
		}
		api[alias] = names
	}

	problems = append(problems, checkAnchors(readme, "README.md")...)
	problems = append(problems, checkSymbols(readme, "README.md", api)...)
	problems = append(problems, checkSymbols(agents, "AGENTS.md", api)...)
	problems = append(problems, checkNumbering(readme)...)
	problems = append(problems, checkContents(readme)...)
	problems = append(problems, checkReadmeRefs(agents, readme)...)
	problems = append(problems, checkRetired(readme, "README.md")...)
	problems = append(problems, checkRetired(agents, "AGENTS.md")...)
	return problems, len(api), nil
}

// FindRoot walks up from the working directory to the repository root.
func FindRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if fileExists(filepath.Join(dir, "README.md")) &&
			fileExists(filepath.Join(dir, "AGENTS.md")) &&
			fileExists(filepath.Join(dir, "go.mod")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("not inside the binco repository")
		}
		dir = parent
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// exported returns the exported package-level identifiers of one package.
func exported(root, dirname string) (map[string]bool, error) {
	cmd := exec.Command("go", "doc", "-all", "./"+dirname)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		msg := err.Error()
		if exitErr, ok := err.(*exec.ExitError); ok {
			msg = string(exitErr.Stderr)
		}
		return nil, fmt.Errorf("go doc ./%s failed: %s", dirname, strings.TrimSpace(msg))
	}
	names := make(map[string]bool)
	inBlock := false
	for _, raw := range strings.Split(string(out), "\n") {
		line := strings.TrimSpace(raw)
		if constBlock.MatchString(line) {
			inBlock = true
			continue
		}
		if inBlock && line == ")" {
			inBlock = false
			continue
		}
		if inBlock {
			if match := constName.FindStringSubmatch(line); match != nil {
				names[match[1]] = true
			}
			continue
		}
		if match := exportedRE.FindStringSubmatch(line); match != nil {
			names[match[1]] = true
		}
	}
	return names, nil
}

// heading is one level-2 or level-3 heading.
type heading struct {
	level int
	title string
}

// headings returns every level-2 and level-3 heading of text.
func headings(text string) []heading {
	var found []heading
	for _, line := range strings.Split(text, "\n") {
		match := headingRE.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		found = append(found, heading{level: len(match[1]), title: match[2]})
	}
	return found
}

// slug returns the GitHub anchor a heading generates.
func slug(text string) string {
	text = strings.ToLower(text)
	text = slugDropRE.ReplaceAllString(text, "")
	return strings.ReplaceAll(text, " ", "-")
}

func checkAnchors(text, name string) []string {
	known := make(map[string]bool)
	for _, h := range headings(text) {
		known[slug(h.title)] = true
	}
	var problems []string
	for _, match := range anchorRE.FindAllStringSubmatch(text, -1) {
		if !known[match[1]] {
			problems = append(problems, fmt.Sprintf("%s: link #%s has no matching heading", name, match[1]))
		}
	}
	return problems
}

func checkSymbols(text, name string, api map[string]map[string]bool) []string {
	var problems []string
	for _, match := range symbolRE.FindAllStringSubmatch(text, -1) {
		alias, symbol := match[1], match[2]
		if !api[alias][symbol] {
			problems = append(problems, fmt.Sprintf("%s: %s.%s is not exported by ./%s",
				name, alias, symbol, aliases[alias]))
		}
	}
	return problems
}

func checkNumbering(text string) []string {
	var problems []string
	current, section := -1, 0
	subsections := make(map[int]int)
	for _, h := range headings(text) {
		if h.level == 2 {
			match := sectionRE.FindStringSubmatch(h.title)
			if match == nil {
				current = -1
				continue
			}
			current = atoi(match[1])
			section++
			if current != section {
				problems = append(problems, fmt.Sprintf("README.md: %s is section %d, want %d",
					h.title, current, section))
			}
			continue
		}
		match := subsectionR.FindStringSubmatch(h.title)
		if match == nil {
			continue
		}
		parent, sub := atoi(match[1]), atoi(match[2])
		if current == -1 || parent != current {
			problems = append(problems, fmt.Sprintf("README.md: %s is numbered under section %d, not %d",
				h.title, current, parent))
		}
		want := subsections[parent] + 1
		if sub != want {
			problems = append(problems, fmt.Sprintf("README.md: %s is subsection %d, want %d",
				h.title, sub, want))
		}
		subsections[parent] = sub
	}
	return problems
}

// contentsEntry is one entry of the table of contents: its nesting level and
// target anchor.
type contentsEntry struct {
	level  int
	anchor string
}

func checkContents(text string) []string {
	lines := strings.Split(text, "\n")
	start := -1
	for i, line := range lines {
		if line == "## Contents" {
			start = i + 1
			break
		}
	}
	if start == -1 {
		return []string{"README.md: no '## Contents' heading"}
	}
	end := len(lines)
	for i := start; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "## ") {
			end = i
			break
		}
	}

	var listed []contentsEntry
	for _, line := range lines[start:end] {
		match := contentsRE.FindStringSubmatch(line)
		if match != nil {
			listed = append(listed, contentsEntry{
				level:  len(match[1]) / 2,
				anchor: match[3],
			})
		}
	}

	var expected []contentsEntry
	for _, h := range headings(text) {
		switch {
		case h.level == 2 && sectionRE.MatchString(h.title):
			expected = append(expected, contentsEntry{level: 0, anchor: slug(h.title)})
		case h.level == 3 && subsectionR.MatchString(h.title):
			expected = append(expected, contentsEntry{level: 1, anchor: slug(h.title)})
		}
	}

	var problems []string
	if len(listed) == len(expected) {
		same := true
		for i := range listed {
			if listed[i] != expected[i] {
				same = false
				break
			}
		}
		if same {
			return nil
		}
	}
	problems = append(problems, "README.md: the table of contents does not match the headings")
	for i := 0; i < len(listed) && i < len(expected); i++ {
		if listed[i] != expected[i] {
			problems = append(problems, fmt.Sprintf("  entry %d: contents has %v, headings have %v",
				i, listed[i], expected[i]))
			break
		}
	}
	if len(listed) != len(expected) {
		problems = append(problems, fmt.Sprintf("  contents lists %d entries, the headings need %d",
			len(listed), len(expected)))
	}
	return problems
}

func checkReadmeRefs(agents, readme string) []string {
	numbers := make(map[int]bool)
	lines := strings.Split(readme, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "## ") {
			if match := sectionRE.FindStringSubmatch(strings.TrimPrefix(line, "## ")); match != nil {
				numbers[atoi(match[1])] = true
			}
		}
	}
	var problems []string
	for _, match := range readmeRefRE.FindAllStringSubmatch(agents, -1) {
		if !numbers[atoi(match[1])] {
			problems = append(problems, fmt.Sprintf(
				"AGENTS.md: README §%s does not name an existing section", match[1]))
		}
	}
	return problems
}

func checkRetired(text, name string) []string {
	var problems []string
	terms := make([]string, 0, len(retiredNames))
	for term := range retiredNames {
		terms = append(terms, term)
	}
	sort.Strings(terms)
	for _, term := range terms {
		if retiredPatterns[term].MatchString(text) {
			problems = append(problems, fmt.Sprintf("%s: retired name %q (%s)",
				name, term, retiredNames[term]))
		}
	}
	return problems
}

// atoi parses a decimal number matched by the regular expressions above.
func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
