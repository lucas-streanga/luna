package parser

import "luna/oracle/token"

// grammar.md **§0.7: Patterns**.
//
// `Pattern` is a pure alternation and `AltPattern` and `PrimaryPattern` are tiers, so only
// `AltPattern` survives, and only when a `BAR` fires it.
//
// **This group lands before match**, which cannot parse an arm without it.
//
// Two sub-grammars, not one, and they are not interchangeable: `DestructurePattern` is a
// **binding** form reached from `Binder`, `BindTarget` and `AssignTarget`, while `TablePattern` is
// a **matching** form under `PrimaryPattern`. They share a bracket and nothing else, which is why
// an expression already parsed as a `TableLit` cannot be renamed into either (§4.7.1).

func (p *parser) pattern() {
	m := p.mark()
	p.primaryPattern()
	if !p.at(token.Bar) {
		return
	}
	w := p.precede(m, AltPattern)
	for p.eat(token.Bar) {
		p.primaryPattern()
	}
	p.complete(w)
}

func (p *parser) primaryPattern() {
	switch p.nth(0) {
	case token.Ident, token.Wildcard:
		if p.nth(1) == token.Colon {
			m := p.open(PrimaryPattern)
			p.bump()
			p.bump()
			p.typ()
			p.complete(m)
			return
		}
		p.bump()
	case token.LParen:
		m := p.open(PrimaryPattern)
		p.bump()
		p.pattern()
		p.expect(token.RParen)
		p.complete(m)
	case token.LBracket:
		p.tablePattern()
	case token.Dot:
		p.variantPattern()
	default:
		if !p.atPatternLiteralStart() {
			p.missingConstruct("a pattern")
			return
		}
		m := p.mark()
		p.literalPattern()
		p.rangeTailAfter(m)
	}
}

func (p *parser) atPatternLiteralStart() bool {
	switch p.nth(0) {
	case token.Minus, token.IntDec, token.IntHex, token.IntBin, token.IntOct, token.Double,
		token.KwInf, token.KwTrue, token.KwFalse, token.KwNull, token.KwUndefined, token.KwNan:
		return true
	}
	return p.atStringStart()
}

// literalPattern always prints, even over one token: the node is what says the token is being
// matched rather than evaluated.
func (p *parser) literalPattern() {
	m := p.open(LiteralPattern)
	switch {
	case p.eat(token.Minus):
		p.numericTail()
	case p.atStringStart():
		p.stringLit()
	default:
		switch p.nth(0) {
		case token.IntDec, token.IntHex, token.IntBin, token.IntOct, token.Double,
			token.KwInf, token.KwTrue, token.KwFalse, token.KwNull, token.KwUndefined, token.KwNan:
			p.bump()
		default:
			p.expect(token.IntDec)
		}
	}
	p.complete(m)
}

// numericTail is the token a MINUS must be followed by, in a literal pattern or a key.
func (p *parser) numericTail() {
	switch p.nth(0) {
	case token.IntDec, token.IntHex, token.IntBin, token.IntOct, token.Double, token.KwInf:
		p.bump()
	default:
		p.expect(token.IntDec)
	}
}

// rangeTailAfter wraps a RangePattern around the LiteralPattern at m when `..` or `..<` follows.
func (p *parser) rangeTailAfter(m marker) {
	if !p.at(token.Range) && !p.at(token.RangeExcl) {
		return
	}
	w := p.precede(m, RangePattern)
	p.bump()
	p.literalPattern()
	p.complete(w)
}

func (p *parser) tablePattern() {
	m := p.open(TablePattern)
	p.bump() // LBRACKET
	if !p.at(token.RBracket) && !p.atEnd() {
		p.commaList(TablePatEntries, token.RBracket, p.tablePatEntry)
	}
	p.expect(token.RBracket)
	p.complete(m)
}

// tablePatEntry meets the one junction KeyLit poses: a leading string or integer is a key or a
// literal pattern, and only the FAT_ARROW after it says which. The raw literal is parsed once and
// wrapped retroactively, so the junction needs no lookahead past an arbitrary string literal.
func (p *parser) tablePatEntry() {
	m := p.open(TablePatEntry)
	switch {
	case p.at(token.Spread):
		p.bump()
		if p.at(token.Ident) || p.at(token.Wildcard) {
			p.bump()
		} else {
			p.expect(token.Ident)
		}
	case p.atKeyStart():
		km := p.mark()
		p.rawKey()
		if p.at(token.FatArrow) {
			p.complete(p.precede(km, KeyLit))
			p.bump()
			p.pattern()
		} else {
			p.complete(p.precede(km, LiteralPattern))
			p.rangeTailAfter(km)
			if p.at(token.Bar) {
				w := p.precede(km, AltPattern)
				for p.eat(token.Bar) {
					p.primaryPattern()
				}
				p.complete(w)
			}
		}
	default:
		p.pattern()
	}
	p.complete(m)
}

func (p *parser) atKeyStart() bool {
	switch p.nth(0) {
	case token.Minus, token.IntDec, token.IntHex, token.IntBin, token.IntOct:
		return true
	}
	return p.atStringStart()
}

// rawKey is KeyLit's content without its wrapper, `MINUS? IntLit | StringLit`: the caller wraps
// it once FAT_ARROW has decided what it was.
func (p *parser) rawKey() {
	switch {
	case p.eat(token.Minus):
		p.numericTail()
	case p.atStringStart():
		p.stringLit()
	default:
		switch p.nth(0) {
		case token.IntDec, token.IntHex, token.IntBin, token.IntOct:
			p.bump()
		default:
			p.expect(token.IntDec)
		}
	}
}

func (p *parser) variantPattern() {
	m := p.open(VariantPattern)
	p.bump() // DOT
	p.expect(token.LBrace)
	p.variantName()
	if !p.at(token.RBrace) && !p.atEnd() {
		p.pattern()
	}
	p.expect(token.RBrace)
	p.complete(m)
}

func (p *parser) destructurePattern() {
	m := p.open(DestructurePattern)
	p.bump() // LBRACKET
	if !p.at(token.RBracket) && !p.atEnd() {
		p.commaList(DestrEntries, token.RBracket, p.destrEntry)
	}
	p.expect(token.RBracket)
	p.complete(m)
}

// destrEntry has no key junction: a leading literal can only be a KeyLit, a BindTarget never
// being one, which is half of why the two bracket sub-grammars are not interchangeable.
func (p *parser) destrEntry() {
	m := p.open(DestrEntry)
	switch {
	case p.at(token.Spread):
		p.bump()
		if p.at(token.Ident) || p.at(token.Wildcard) {
			p.bump()
		} else {
			p.expect(token.Ident)
		}
	case p.atKeyStart():
		p.keyLit()
		p.expect(token.FatArrow)
		p.bindTarget()
	default:
		p.bindTarget()
	}
	p.complete(m)
}

func (p *parser) keyLit() {
	m := p.open(KeyLit)
	p.rawKey()
	p.complete(m)
}
