package parser

import (
	"luna/oracle/diagnostic"
	"luna/oracle/token"
)

// The cursor over the trivia-filtered stream (§4.5). It is a full-stream index that never rests
// on trivia, so splice's "no trivia index" precondition holds by construction rather than by
// care, and a token event is the cursor's own index with no table to map it. Lookahead is a
// forward scan rather than a buffer; §4.7 bounds its depth at five.
//
// Terminals are token.Kind, not the tree's Kind, so a call site reads as §0 writes it. The one
// conversion that matters, expect's synthesised leaf, is a no-op by §5's alignment.
//
// **Three of these panic, and §7.8 is why**: no input may reach a panic, so each names a question
// no production asks and therefore a bug in the asking.

// atEnd is what stops an `Item*` loop on truncated input. Keyed only on a closing terminal it
// would spin, which is §6.4 in its simplest form.
func (p *parser) atEnd() bool {
	return p.pos >= len(p.tokens)
}

// at panics on token.Unset. Nothing in §0 names it, so asking is a bug and not a query, and the
// natural implementation would answer *true* at the end of input.
func (p *parser) at(k token.Kind) bool {
	if k == token.Unset {
		panic(diagnostic.Bugf("parser: at(UNSET): no production names Unset, so asking is a bug"))
	}
	return !p.atEnd() && p.tokens[p.pos].Kind == k
}

// nthIndex is the full-stream index of the n'th non-trivia token from the cursor, or
// len(tokens). The scan starts at pos, which is never trivia, so nth(0) is one comparison.
func (p *parser) nthIndex(n int) int {
	if n < 0 {
		panic(diagnostic.Bugf("parser: nth(%d): the parser never looks backwards", n))
	}
	for i := p.pos; i < len(p.tokens); i++ {
		if p.tokens[i].IsTrivia() {
			continue
		}
		if n == 0 {
			return i
		}
		n--
	}
	return len(p.tokens)
}

// nth returns token.Unset past the end. No production names Unset, so every production fails
// there in the ordinary way and no EOF kind has to exist; "unexpected end of input" is a §11.2
// diagnostic rather than a terminal. A negative offset panics: looking backwards is a bug.
func (p *parser) nth(n int) token.Kind {
	if i := p.nthIndex(n); i < len(p.tokens) {
		return p.tokens[i].Kind
	}
	return token.Unset
}

// lexeme serves grammar.md's spelling-matched terminals, and is the whole reason Parse is handed
// a *source.File it never lexes with (§4.4). It takes an offset because `COLON IDENT("type")
// ASSIGN` decides one token early (§4.7).
func (p *parser) lexeme(n int) string {
	i := p.nthIndex(n)
	if i == len(p.tokens) {
		return ""
	}
	return p.f.Slice(p.tokens[i].Offset, p.tokens[i].Len)
}

func (p *parser) atWord(text string) bool {
	return p.at(token.Ident) && p.lexeme(0) == text
}

// bump panics at the end of input. There is no token to consume there, so §7.2 layer 2's "consume
// one token into an Error" is unavailable and the only move is to unwind; a recovery loop wants
// atEnd in its condition. A bump that no-oped instead would turn a recovery bug into a **spin**,
// and a hang is a worse failure for a language server than a crash (§7.8).
func (p *parser) bump() {
	if p.atEnd() {
		panic(diagnostic.Bugf("parser: bump at the end of input: there is no token to consume, and the only move there is to unwind"))
	}
	p.events = append(p.events, event{kind: evToken, tok: p.pos})
	for p.pos++; p.pos < len(p.tokens) && p.tokens[p.pos].IsTrivia(); p.pos++ {
	}
}

func (p *parser) eat(k token.Kind) bool {
	if !p.at(k) {
		return false
	}
	p.bump()
	return true
}

func (p *parser) eatWord(text string) bool {
	if !p.atWord(text) {
		return false
	}
	p.bump()
	return true
}

// expect is §7.2 layer 1, the only recovery needing no judgement: on a mismatch it synthesises a
// zero-width leaf of kind k (§6.1), raises **P0001, Missing token** subject to §7.6, and
// **consumes nothing**.
//
// Consuming nothing is what makes it safe to call anywhere and unsafe to loop on: a loop whose
// body reaches only an expect makes no progress (§6.4), which is why errorToken exists. It
// returns nothing so that call sites cannot invent their own repair; layers 2 to 4 live in one
// place.
func (p *parser) expect(k token.Kind) {
	if p.eat(k) {
		return
	}
	p.missing(Kind(k), k.String())
}

// expectWord covers the one required spelling-matched terminal, `IDENT("from")`. The synthesised
// leaf spans no bytes, so the spelling is not recoverable from the tree and does not need to be.
func (p *parser) expectWord(text string) {
	if p.eatWord(text) {
		return
	}
	p.missing(Kind(token.Ident), "'"+text+"'")
}

// missing is layer 1's tail: the zero-width leaf of the expected kind, and P0001.
func (p *parser) missing(k Kind, what string) {
	p.events = append(p.events, event{kind: evMissing, node: k})
	p.report(diagnostic.MissingToken, "expected %s", what)
}

// missingConstruct is §6.1's other absence: a nonterminal was predicted and nothing can begin
// it, so a zero-width Error marks the insertion point and P0002 names the construct. Like
// expect it consumes nothing, and like expect that is safe only because no loop bottoms out in
// it alone (§6.4).
func (p *parser) missingConstruct(what string) {
	p.events = append(p.events, event{kind: evMissing, node: Error})
	p.report(diagnostic.ExpectedConstruct, "expected %s", what)
}

// report raises subject to §7.6's settled rule: never two diagnostics at one token position,
// two findings at one token being one finding twice. The key is 1+the position so the zero
// value means none. It dampers reports alone, never events, so the tree keeps every marker.
func (p *parser) report(code diagnostic.Code, format string, args ...any) {
	if p.reported == p.pos+1 {
		return
	}
	p.reported = p.pos + 1
	p.diags = append(p.diags, *diagnostic.New(code, p.here(), format, args...))
}

// here is the span a missing token reports: zero width at the start of the token found instead,
// or at the end of the file. §6.4 leaves the caret convention to the diagnostic layer; this is
// that layer's floor, revisited when the error_producing goldens pin it.
func (p *parser) here() diagnostic.Span {
	offset := len(p.f.Text())
	if !p.atEnd() {
		offset = p.tokens[p.pos].Offset
	}
	return diagnostic.Span{Filename: p.f.Name(), Offset: offset, Length: 0}
}

// errorToken is the floor at a recursion site, where §7.2 layer 2 declines to guess. Layers 2 to
// 4 are Phase 3's; what is not deferred is **progress**: every error path consumes a real token,
// so no loop can spin on input it cannot parse (§6.4), and FuzzParse rests on it.
//
// A token nobody can place goes into an Error node and never past one: splice panics on a token
// that reached no event.
func (p *parser) errorToken() {
	m := p.open(Error)
	p.bump()
	p.complete(m)
}
