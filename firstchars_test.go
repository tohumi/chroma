package chroma

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	assert "github.com/alecthomas/assert/v2"
	"github.com/dlclark/regexp2/v2"
)

func TestFirstASCIIAdmitsEveryMatch(t *testing.T) {
	patterns := []string{
		// Character classes and subtraction.
		`\w+`, `[^a-c]`, `[^\W\d]x*`, `[a-z-[aeiou]]`, `\p{Lu}`, `.`, `\n`,
		// Optional and zero-width matches.
		`a?b`, `a*`, `(?:a|b*)c`, `(?=a)\w`, `(?!a)\w`, `(?<=^)a`, `^\s*#`, `$`, `\bif\b`,
		// Branches, backreferences and repetitions.
		`(a)?(?(1)b|c)`, `(?(a)a|b)`, `(?(?=a)a)b`, `(a)?(?(1)b)`, `(?:x{0}|y)z?`,
		`(a|())\2b`, `(?>a|ab)`, `a{2,}`, `.*?a`,
		// Case folding can bring non-ASCII characters into the ASCII set.
		`(?i:k)`, `(?i:[a-f])`, `(?i:straße)`, "(?i:\u212a)", "(?i:\u017f)",
	}
	for _, pattern := range patterns {
		for _, flags := range []string{"m", "mi", "mis"} {
			expr := `(?` + flags + `)(?:` + pattern + `)`
			anchored := `\G` + expr
			re := regexp2.MustCompile(anchored)
			first := possibleStarts(anchored)
			for r := range rune(utf8.RuneSelf) {
				for _, suffix := range []string{"", "a", "bc", "z", "f ", "TRASSE", "b"} {
					match, err := re.FindRunesMatchStartingAt([]rune(string(r)+suffix), 0)
					assert.NoError(t, err)
					assert.True(t, match == nil || first == nil || first[r], "%s rejects %q", anchored, r)
				}
			}
		}
	}
}

func TestPossibleStarts(t *testing.T) {
	first := possibleStarts(`\G(?m)(?:[a-z]+)`)
	assert.NotZero(t, first)
	assert.True(t, first['a'])
	assert.False(t, first['0'])
}

func TestFirstCharsAfterRuleChange(t *testing.T) {
	for _, test := range []struct {
		name   string
		change MutatorFunc
	}{
		{"Replace", func(state *LexerState) error {
			state.Rules["root"][0].Regexp = regexp2.MustCompile("\\Gx")
			return nil
		}},
		{"Unmarshal", func(state *LexerState) error {
			return state.Rules["root"][0].Regexp.UnmarshalText([]byte("\\Gx"))
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			lexer := mustNewLexer(t, nil, Rules{"root": {
				{"a", Name, nil},
				{"!", Ignore, test.change},
				{".", Text, nil},
			}})
			it, err := lexer.Tokenise(strings.Repeat("x", 2048) + "!x")
			assert.NoError(t, err)
			tokens := slices.Collect(it)
			assert.Equal(t, Token{Text, "x"}, tokens[0])
			assert.Equal(t, Token{Name, "x"}, tokens[len(tokens)-1])
		})
	}
}

func TestConcurrentFirstChars(t *testing.T) {
	lexer := xmlLexerFromString(t, "", `
		<rule pattern="[0-9]+"><token type="LiteralNumber"/></rule>
		<rule pattern="[a-z]"><token type="Name"/></rule>
		<rule pattern="."><token type="Text"/></rule>`)
	input := strings.Repeat("a", 256) + "42€"
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			it, err := lexer.Tokenise(input)
			if err != nil {
				t.Error(err)
				return
			}
			tokens := slices.Collect(it)
			if len(tokens) != 258 || !slices.Equal(tokens[256:], []Token{{LiteralNumber, "42"}, {Text, "€"}}) {
				t.Errorf("unexpected tokens: %v", tokens)
			}
		})
	}
	wg.Wait()
}
