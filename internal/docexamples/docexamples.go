// Package docexamples executes the complete Go programs in README.md.
//
// Not every fenced Go block is a standalone program: some snippets refer to
// types defined in a preceding block, some are one file of a multi-file
// example, and the generator guides need a whole module. The allowlist in the
// test names those blocks and why they cannot run alone; every other
// `package main` block must compile, run, and (when the README states one)
// match its documented output.
package docexamples

import (
	"fmt"
	"regexp"
	"strings"
)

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

var headingRE = regexp.MustCompile(`^(#{2,3}) (.+)$`)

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
			if m := headingRE.FindStringSubmatch(line); m != nil {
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
