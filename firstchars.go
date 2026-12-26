package chroma

import (
	"strings"
	"unicode/utf8"

	"github.com/dlclark/regexp2/v2/syntax"
)

type firstChars [utf8.RuneSelf]bool

// A NUL alternative asks regexp2 for a leading set instead of a longer literal.
// It can only widen the set of possible starts. Unknown prefixes match as usual.
func possibleStarts(pattern string) *firstChars {
	pattern = strings.TrimPrefix(pattern, `\G`)
	tree, err := syntax.Parse(pattern+`|\x00`, syntax.ParseOptions{})
	if err != nil || tree.FindOptimizations.FindMode != syntax.LeadingSet_LeftToRight {
		return nil
	}
	set := tree.FindOptimizations.FixedDistanceSets[0].Set
	var first firstChars
	for ch := range rune(utf8.RuneSelf) {
		first[ch] = set.Contains(ch)
	}
	return &first
}

// Don't analyse a whole grammar for a short snippet. Wait until the input
// covers the bytes we need to parse and the ASCII tables we need to fill.
func (r *RegexLexer) ruleStarts(size int) map[string][]*firstChars {
	if !r.staticRules {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.starts != nil {
		return r.starts
	}
	if size < r.bytesToIndex {
		r.bytesToIndex -= size
		return nil
	}
	r.starts = make(map[string][]*firstChars, len(r.rules))
	// Includes can put the same rule in several states.
	first := map[*CompiledRule]*firstChars{}
	for state, rules := range r.rules {
		starts := make([]*firstChars, len(rules))
		for i, rule := range rules {
			if _, ok := first[rule]; !ok && rule.words == nil {
				first[rule] = possibleStarts(rule.Regexp.String())
			}
			starts[i] = first[rule]
		}
		r.starts[state] = starts
	}
	return r.starts
}
