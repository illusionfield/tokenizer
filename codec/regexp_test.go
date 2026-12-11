package codec

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/dlclark/regexp2/v2"
)

// TestGeneratedRegexpMatchesInterpreted compares the pieces produced by the generated split
// regular expressions with the pieces produced by the interpreted form of the same pattern.
func TestGeneratedRegexpMatchesInterpreted(t *testing.T) {
	alphabet := []rune("ab AZ19's\n\r\t  　\x7f\x00\x1f!?/.,éÁő日本😀́-_")
	rng := rand.New(rand.NewPCG(1, 2))
	for _, codec := range []*Codec{NewO200kBase(), NewCl100kBase(), NewP50kBase(), NewR50kBase()} {
		// Wrapping the pattern gives it a key with no generated engine.
		interpreted := regexp2.MustCompile("(?:"+codec.splitRegexp.String()+")", regexp2.None)
		for range 20000 {
			runes := make([]rune, rng.IntN(24))
			for i := range runes {
				runes[i] = alphabet[rng.IntN(len(alphabet))]
			}
			text := string(runes)
			if got, want := splitPieces(codec.splitRegexp, text), splitPieces(interpreted, text); !slices.Equal(got, want) {
				t.Fatalf("%s: split mismatch for %q - want: %q got: %q", codec.GetName(), text, want, got)
			}
		}
	}
}

func splitPieces(re *regexp2.Regexp, text string) []string {
	var pieces []string
	match, _ := re.FindStringMatch(text)
	for match != nil {
		pieces = append(pieces, match.String())
		match, _ = re.FindNextMatch(match)
	}
	return pieces
}
