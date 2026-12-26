package chroma

import (
	"unicode/utf8"

	"github.com/dlclark/regexp2/v2/syntax"
)

type firstChars [utf8.RuneSelf]bool

// regexp2 exposes the possible first characters on its compiled code.
// A nil prefix means we must try the full pattern, e.g. if it can match "".
func possibleStarts(pattern string) *firstChars {
	tree, err := syntax.Parse(pattern, syntax.ParseOptions{})
	if err != nil {
		return nil
	}
	code, err := syntax.Write(tree)
	if err != nil || code.FcPrefix == nil {
		return nil
	}
	var first firstChars
	for ch := range rune(utf8.RuneSelf) {
		first[ch] = code.FcPrefix.PrefixSet.Contains(ch)
	}
	return &first
}

// Each state's entries follow its rules in matching order.
type stateStarts []*firstChars

func (s stateStarts) rejects(i int, ch rune) bool {
	if s == nil || ch >= utf8.RuneSelf {
		return false
	}
	first := s[i]
	return first != nil && !first[ch]
}

// Building the index costs a second compile. Delay it until we've seen as
// many input bytes as there are bytes of patterns and ASCII tables.
func (r *RegexLexer) ruleStarts(size int) map[string]stateStarts {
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
	r.starts = indexRuleStarts(r.rules)
	return r.starts
}

func indexRuleStarts(states CompiledRules) map[string]stateStarts {
	index := make(map[string]stateStarts, len(states))
	// Includes can put the same rule in several states.
	seen := map[*CompiledRule]*firstChars{}
	for state, rules := range states {
		starts := make(stateStarts, len(rules))
		for i, rule := range rules {
			if rule.words != nil {
				continue
			}
			if _, ok := seen[rule]; !ok {
				seen[rule] = possibleStarts(rule.Regexp.String())
			}
			starts[i] = seen[rule]
		}
		index[state] = starts
	}
	return index
}
