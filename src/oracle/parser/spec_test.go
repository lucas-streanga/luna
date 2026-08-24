// Fixtures for the behavioural specs, the part of the Phase 2 scaffold that outlived it: the
// specs were written before the bodies and stay as the pin on each one. The pending machinery
// they ran under (`expects`, the stub table, the sentinel panics) went with the last stub.
package parser

import (
	"strings"
	"testing"

	"luna/oracle/source"
	"luna/oracle/token"
)

// parserFor builds a parse in progress **without** newParser, computing pos the way §4.5 states
// the invariant rather than the way newParser does, which is what makes newParser's own spec
// worth having.
func parserFor(t *testing.T, src string) *parser {
	t.Helper()
	f, toks := lexFor(t, src)
	p := &parser{f: f, tokens: toks}
	for p.pos < len(toks) && toks[p.pos].IsTrivia() {
		p.pos++
	}
	return p
}

func lexFor(t *testing.T, src string) (*source.File, []token.Token) {
	t.Helper()
	lexed, err := LexGolden("spec.luna", src)
	if err != nil {
		t.Fatalf("lexing %q: %v", src, err)
	}
	return lexed.File, lexed.Tokens
}

// indexOf is the full-stream index of the n'th non-trivia token, which is what a token event
// carries (§2.2) and therefore what an expectation has to name.
func indexOf(toks []token.Token, n int) int {
	for i, tk := range toks {
		if tk.IsTrivia() {
			continue
		}
		if n == 0 {
			return i
		}
		n--
	}
	return -1
}

// events renders a stream on one line, so an expectation reads as a sentence rather than a slice
// literal. The debug dump §4.2 permits is exactly this.
func events(s eventStream) string {
	out := make([]string, 0, len(s))
	for _, e := range s {
		out = append(out, e.String())
	}
	return strings.Join(out, " ")
}

// expectsPanic asserts a contract the parser enforces by panicking; returning normally is the
// failure.
func expectsPanic(t *testing.T, want string, body func()) {
	t.Helper()
	got, panicked := recovered(body)
	if !panicked {
		t.Fatalf("returned instead of panicking; want a panic naming %q", want)
	}
	if !strings.Contains(got, want) {
		t.Errorf("panicked with %q, want it to name %q", got, want)
	}
}

// recovered runs call and reports the panic value as a string, or ok=false if it returned.
func recovered(call func()) (msg string, ok bool) {
	defer func() {
		if v := recover(); v != nil {
			msg, ok = strings.TrimSpace(toString(v)), true
		}
	}()
	call()
	return "", false
}

func toString(v any) string {
	if s, is := v.(string); is {
		return s
	}
	if e, is := v.(error); is {
		return e.Error()
	}
	return ""
}
