//go:build ignore

// Command tooling runs the repository's documentation checks and README
// example programs.
//
// It is a build-ignored tool: run it with `go run main.go doc-check` or
// `go run main.go examples`. Keeping the tooling in one file keeps the library
// packages free of command code while `make doc-check` and `make examples` stay
// the public entry points.
package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// aliases maps the import aliases the documentation uses to package directories.
var aliases = map[string]string{
	"binco":   ".",
	"varint":  "varint",
	"scalar":  "scalar",
	"values":  "values",
	"stream":  "stream",
	"svalues": "stream/values",
	"sscalar": "stream/scalar",
	"svarint": "stream/varint",
	"gen":     "gen",
}

// retiredNames must not come back: they describe removed API or old spellings.
var retiredNames = map[string]string{
	"codegen":                       "the generator package is called gen",
	"binco/pointer":                 "the identity codec lives in values",
	"pointer.Wrap":                  "the wrapper is values.WrapPointer",
	"pointer.NewPtrSerializer":      "the identity codec is values.NewPointerSerializer",
	"wpointer":                      "the identity codec lives in stream/values, as NewPointerSerializer and WrapPointer",
	"direct":                        "the zero-copy codecs are values.StringView and values.ByteSliceView",
	"wdirect":                       "a stream cannot hand out a view; stream/values copies",
	"binco/emitter":                 "the generator package is gen",
	"emitter.":                      "the generator package is gen, as in gen.GeneratorConfig.PkgPath",
	"binco/fixed":                   "the fixed-width package is scalar",
	"fixed.":                        "the fixed-width package is scalar, as in scalar.Int32",
	"binco/value":                   "the value package is called values",
	"value.":                        "the package is called values, as in values.String",
	"wfixed.":                       "the stream alias is sscalar",
	"composite":                     "the package is called values",
	"compose":                       "the package is called values",
	"zerocpy":                       "the zero-copy codecs are values.StringView and values.ByteSliceView",
	"NewValid":                      "every constructor honours validators; there is no NewValid* family",
	"GeneratorOptions":              "the struct is gen.GeneratorConfig",
	"TypeOptions":                   "the struct is gen.TypeConfig",
	"FieldOptions":                  "the struct is gen.FieldConfig",
	"StructOptions":                 "the struct is gen.StructConfig",
	"InterfaceOptions":              "the struct is gen.InterfaceConfig",
	"InterfaceRegisterOptions":      "the struct is gen.InterfaceRegisterConfig",
	"VersionOptions":                "the struct is gen.VersionConfig",
	"UnderlyingTimeOptions":         "the struct is gen.UnderlyingTimeConfig",
	"NewGeneratorOptions":           "the constructor is gen.NewGeneratorConfig",
	"ApplyGeneratorOptions":         "the helper is gen.ApplyGeneratorConfig",
	"NewInterfaceRegisterOptions":   "the constructor is gen.NewInterfaceRegisterConfig",
	"ValidateVersionOptions":        "the helper is gen.ValidateVersionConfig",
	"ApplyTypeOptions":              "the helper is gen.ApplyTypeConfig",
	"ApplyFieldOptions":             "the helper is gen.ApplyFieldConfig",
	"ApplyStructOptions":            "the helper is gen.ApplyStructConfig",
	"ApplyInterfaceOptions":         "the helper is gen.ApplyInterfaceConfig",
	"ApplyInterfaceRegisterOptions": "the helper is gen.ApplyInterfaceRegisterConfig",
	"ApplyVersionOptions":           "the helper is gen.ApplyVersionConfig",
	"ApplyUnderlyingTimeOptions":    "the helper is gen.ApplyUnderlyingTimeConfig",
	"SliceOptions":                  "the options are fields of values.SliceConfig",
	"ArrayOptions":                  "the options are fields of values.ArrayConfig",
	"BytesOptions":                  "the options are fields of values.BytesConfig",
	"MapOptions":                    "the options are fields of values.MapConfig",
	"StringOptions":                 "the options are fields of values.StringConfig",
	"WithSliceLenSerializer":        "the option is a field of values.SliceConfig",
	"WithSliceLenValidator":         "the option is a field of values.SliceConfig",
	"WithSliceElemValidator":        "the option is a field of values.SliceConfig",
	"WithArrayLenSerializer":        "the option is a field of values.ArrayConfig",
	"WithArrayElemValidator":        "the option is a field of values.ArrayConfig",
	"WithBytesLenSerializer":        "the option is a field of values.BytesConfig",
	"WithBytesLenValidator":         "the option is a field of values.BytesConfig",
	"WithMapLenSerializer":          "the option is a field of values.MapConfig",
	"WithMapLenValidator":           "the option is a field of values.MapConfig",
	"WithMapKeyValidator":           "the option is a field of values.MapConfig",
	"WithMapValueValidator":         "the option is a field of values.MapConfig",
	"WithStringLenSerializer":       "the option is a field of values.StringConfig",
	"WithStringLenValidator":        "the option is a field of values.StringConfig",
	"ErrTooSmallByteSlice":          "split into ErrTruncated and ErrBufferTooSmall",
	"UintMaxVarintLen":              "int and uint use the uint64 limits",
	"UintMaxLastByte":               "int and uint use the uint64 limits",
	"DTM":                           "a type identifier is a binco.Type, written Type",
	"DTMs":                          "a type identifier is a binco.Type, written Type",
	"WithDTM":                       "the field is gen.GeneratorConfig.Types",
	"ErrDuplicateDTM":               "the error is binco.ErrDuplicateType",
	"DTMSerializer":                 "the codec is values.TypeID",
	"OptionalDTMSerializer":         "the codec is values.OptionalTypeID",
	"UnexpectedDTMError":            "the error is binco.UnexpectedTypeError",
	"WrongDTMError":                 "the error is binco.WrongTypeError",
	"DTMRegistry":                   "the generator method is TypeRegistry",
	"ErrWrongType":                  "the pointer sentinel is binco.ErrPointerTypeMismatch; WrongTypeError covers payload identifiers",
	"Type uint":                     "binco.Type is a byte slice; the generator derives it from a hash",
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

// Block is one fenced code block in README.md.
type Block struct {
	Heading string
	Lang    string
	Code    string
	Start   int // 1-based line of the first code line
	End     int // 1-based line of the closing fence
	Output  string
	Key     string // heading#index-within-heading
}

// FullProgram reports whether the block is a complete package main.
func (b Block) FullProgram() bool {
	return b.Lang == "go" && strings.Contains(b.Code, "package main") &&
		strings.Contains(b.Code, "func main()")
}

var blockHeadingRE = regexp.MustCompile(`^(#{2,3}) (.+)$`)

// Parse extracts the fenced blocks and their headings from README.md.
func Parse(readme []byte) []Block {
	lines := strings.Split(string(readme), "\n")
	var (
		heading string
		blocks  []Block
		inFence bool
		lang    string
		start   int
		code    []string
	)
	for i, line := range lines {
		if !inFence {
			if m := blockHeadingRE.FindStringSubmatch(line); m != nil {
				heading = m[2]
			}
			if strings.HasPrefix(line, "```") {
				inFence = true
				lang = strings.TrimSpace(line[3:])
				start = i + 2 // 1-based line after the fence
				code = code[:0]
			}
			continue
		}
		if strings.HasPrefix(line, "```") {
			inFence = false
			blocks = append(blocks, Block{
				Heading: heading, Lang: lang, Code: strings.Join(code, "\n"),
				Start: start, End: i + 1,
			})
			continue
		}
		code = append(code, line)
	}
	// Pair each Go block with the text block that follows an "Output:" line.
	for i := 0; i+1 < len(blocks); i++ {
		if blocks[i].Lang != "go" || blocks[i+1].Lang != "text" {
			continue
		}
		between := strings.Join(lines[blocks[i].End:blocks[i+1].Start-1], "\n")
		if strings.Contains(between, "Output:") {
			blocks[i].Output = blocks[i+1].Code
		}
	}
	counts := map[string]int{}
	for i := range blocks {
		key := fmt.Sprintf("%s#%d", blocks[i].Heading, counts[blocks[i].Heading])
		counts[blocks[i].Heading]++
		blocks[i].Key = key
	}
	return blocks
}

// NormalizeOutput trims trailing spaces on every line and the final newlines.
func NormalizeOutput(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

var notStandalone = map[string]string{
	"6.3 Structs by hand#2":                  "uses Foo/FooSerializer defined in preceding snippets",
	"6.5 Collections#0":                      "the block is an expression fragment wrapped in main by the README",
	"6.5 Collections#2":                      "the block is an expression fragment wrapped in main by the README",
	"6.5 Collections#4":                      "the block is an expression fragment wrapped in main by the README",
	"6.7 Shared pointers and identity#3":     "uses the Person type defined in a preceding snippet",
	"6.8 Cycles linked lists trees graphs#3": "uses LinkedList defined in a preceding snippet",
	"6.8 Cycles linked lists trees graphs#9": "uses NewGraph defined in a preceding snippet",
	"6.9 Polymorphism with interfaces#3":     "uses Foo/Bar defined in preceding snippets",
	"6.9 Polymorphism with interfaces#7":     "uses the interface dispatcher generated in a preceding snippet",
	"6.10 Versioning and migration#4":        "uses versioned type declarations defined in preceding snippets",
	"6.11 Stream protocols#1":                "uses the message types defined in preceding snippets",
	"6.15 Custom codecs#7":                   "uses FooTypedSerializer defined in a preceding snippet",
	"7.1 Getting started#2":                  "one file of a multi-file example",
	"7.1 Getting started#4":                  "one file of a multi-file example",
	"7.5 Serialization options#3":            "one file of a multi-file example",
	"7.5 Serialization options#5":            "one file of a multi-file example",
}

// runDocCheck reports every README/AGENTS inconsistency.
func runDocCheck(root string) error {
	problems, packages, err := Check(root)
	if err != nil {
		return err
	}
	for _, problem := range problems {
		fmt.Fprintln(os.Stderr, problem)
	}
	if len(problems) > 0 {
		return fmt.Errorf("%d documentation problem(s)", len(problems))
	}
	fmt.Printf("doccheck: %d packages, README.md and AGENTS.md are consistent\n", packages)
	return nil
}

// runExamples compiles and runs every complete README program.
func runExamples(root string) error {
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		return err
	}
	blocks := Parse(readme)
	seen := map[string]bool{}
	for _, b := range blocks {
		if !b.FullProgram() {
			continue
		}
		if reason, ok := notStandalone[b.Key]; ok {
			seen[b.Key] = true
			if reason == "" {
				return fmt.Errorf("%s: allowlist reason is empty", b.Key)
			}
			continue
		}
		out, err := runProgram(root, b)
		if err != nil {
			return fmt.Errorf("%s: %w", b.Key, err)
		}
		if b.Output != "" {
			if got, want := NormalizeOutput(out), NormalizeOutput(b.Output); got != want {
				return fmt.Errorf("%s: output mismatch\n--- got ---\n%s\n--- want ---\n%s", b.Key, got, want)
			}
		}
		fmt.Printf("example %s: ok\n", b.Key)
	}
	for key := range notStandalone {
		if !seen[key] {
			return fmt.Errorf("allowlist entry %q does not match a full program block", key)
		}
	}
	return nil
}

// runProgram builds and runs one README program in a temporary module.
func runProgram(root string, b Block) (string, error) {
	dir, err := os.MkdirTemp("", "binco-readme-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	gomod := "module example.com/readme\n\ngo 1.27.3\n\n" +
		"require github.com/malivvan/binco v0.0.0\n\n" +
		"replace github.com/malivvan/binco => " + root + "\n"
	if err = os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		return "", err
	}
	if err = os.WriteFile(filepath.Join(dir, "main.go"), []byte(b.Code+"\n"), 0o644); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPROXY=off")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err = cmd.Run(); err != nil {
		return "", fmt.Errorf("did not run: %w\n%s", err, stderr.String())
	}
	return stdout.String(), nil
}

func main() {
	root, err := FindRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "tooling:", err)
		os.Exit(1)
	}
	cmd := "doc-check"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "doc-check", "docs":
		err = runDocCheck(root)
	case "examples":
		err = runExamples(root)
	default:
		err = fmt.Errorf("unknown command %q; use doc-check or examples", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "tooling:", err)
		os.Exit(1)
	}
}
