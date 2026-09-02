package parser

import "luna/oracle/token"

// grammar.md **§0.8: Literals**.
//
// `Literal`, `IntLit`, `BytesLit`, `DqPiece`, `RegexPiece` and `CmdPiece` are pure alternations
// and never reach a tree (§5): a decimal integer is an `INT_DEC` leaf with nothing over it.
//
// **This is where the grammar becomes one connected component**: a `Splice` holds an `Expr`, so a
// string reaches the whole expression language and it reaches back. The lexer has already done the
// hard half (R236's modes), so the parser only loops over pieces.

func (p *parser) literal() {
	switch {
	case p.atStringStart():
		p.stringLit()
	case p.at(token.Regex) || p.at(token.RegexOpen):
		p.regexLit()
	case p.at(token.Command) || p.at(token.CmdOpen):
		p.commandLit()
	default:
		switch p.nth(0) {
		case token.IntDec, token.IntHex, token.IntBin, token.IntOct, token.Double, token.Bytes,
			token.KwTrue, token.KwFalse, token.KwNull, token.KwUndefined, token.KwNan, token.KwInf:
			p.bump()
		default:
			p.missingConstruct("a literal")
		}
	}
}

// stringLit survives even over a single `STRING_SQ`, and has to: `KeyLit` and `PayloadField` name
// it positionally, so the node is what says a string is in key position rather than value
// position.
func (p *parser) stringLit() {
	m := p.open(StringLit)
	switch p.nth(0) {
	case token.StringSq, token.StringDq:
		p.bump()
	case token.DqOpen:
		p.bump()
		p.stringPieces()
		p.expect(token.DqClose)
	case token.TripleDqOpen:
		p.bump()
		p.stringPieces()
		p.expect(token.TripleDqClose)
	case token.TripleSqOpen:
		p.bump()
		for p.at(token.RawText) {
			p.bump()
		}
		p.expect(token.TripleSqClose)
	default:
		p.expect(token.StringSq)
	}
	p.complete(m)
}

// stringPieces is DqPiece*, shared by the two interpolating string forms: the closer stops it,
// and so does anything alien, which the caller's expect then names.
func (p *parser) stringPieces() {
	for {
		switch p.nth(0) {
		case token.DqText, token.EscapePair, token.DollarText, token.InterpIdent:
			p.bump()
		case token.InterpOpen:
			p.splice()
		default:
			return
		}
	}
}

func (p *parser) splice() {
	m := p.open(Splice)
	p.bump() // INTERP_OPEN
	p.eat(token.Spread)
	p.expr()
	p.expect(token.InterpClose)
	p.complete(m)
}

func (p *parser) regexLit() {
	m := p.open(RegexLit)
	if p.eat(token.Regex) {
		p.complete(m)
		return
	}
	p.bump() // REGEX_OPEN
	for {
		switch p.nth(0) {
		case token.RegexText, token.EscapePair, token.DollarText:
			p.bump()
		case token.InterpOpen:
			p.splice()
		default:
			p.expect(token.RegexClose)
			p.complete(m)
			return
		}
	}
}

func (p *parser) commandLit() {
	m := p.open(CommandLit)
	if p.eat(token.Command) {
		p.complete(m)
		return
	}
	p.bump() // CMD_OPEN
	for {
		switch p.nth(0) {
		case token.CmdText, token.EscapePair, token.DollarText:
			p.bump()
		case token.InterpOpen:
			p.splice()
		default:
			p.expect(token.CmdClose)
			p.complete(m)
			return
		}
	}
}

func (p *parser) atLiteralStart() bool {
	return isLiteralStart(p.nth(0))
}

func isLiteralStart(k token.Kind) bool {
	switch k {
	case token.IntDec, token.IntHex, token.IntBin, token.IntOct, token.Double, token.Bytes,
		token.Regex, token.RegexOpen, token.Command, token.CmdOpen,
		token.KwTrue, token.KwFalse, token.KwNull, token.KwUndefined, token.KwNan, token.KwInf:
		return true
	}
	return isStringStart(k)
}

func (p *parser) atStringStart() bool {
	return isStringStart(p.nth(0))
}

func isStringStart(k token.Kind) bool {
	switch k {
	case token.StringSq, token.StringDq, token.DqOpen, token.TripleDqOpen, token.TripleSqOpen:
		return true
	}
	return false
}
