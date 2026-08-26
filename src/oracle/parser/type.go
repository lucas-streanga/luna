package parser

import "luna/oracle/token"

// grammar.md **§0.6: Types**.
//
// `UnionType`, `IntersectType`, `PostfixType` and `PrimaryType` are tiers and elide when they pass
// through. **`Type` is a pure alternation that survives anyway**, the one override in the elision
// rule (§5): eliding it leaves a bare `IDENT` in type position indistinguishable from an
// expression's, which is the distinction R256 exists to make.

// typ is spelled short because `type` is a Go keyword; it is the only §0 name that does not
// survive transliteration.
//
// What ends a type is what cannot continue one, so `x is int && y` splits where `x is int & y`
// does not. It is also `BindingDecl`'s alias right-hand side since R269, which retired the
// `TypeOnly` this group used to carry. That production required a type operator, which kept the
// two binding forms apart at the cost of putting the deciding token past the whole right-hand
// side, where no bounded lookahead reached it.
func (p *parser) typ() {
	m := p.open(Type)
	if p.at(token.KwFn) && p.nth(1) == token.LParen {
		p.fnType()
	} else {
		p.unionType()
	}
	p.complete(m)
}

// fnType is selected by two tokens: a bare `KW_FN` is a PrimaryType, and only `KW_FN LPAREN`
// opens the arrow-less function type.
func (p *parser) fnType() {
	m := p.open(FnType)
	p.bump() // KW_FN
	p.bump() // LPAREN
	if !p.at(token.RParen) && !p.atEnd() {
		p.commaList(TypeList, token.RParen, p.typ)
	}
	p.expect(token.RParen)
	p.expect(token.Colon)
	p.typ()
	p.complete(m)
}

func (p *parser) unionType() {
	m := p.mark()
	p.intersectType()
	if !p.at(token.Bar) {
		return
	}
	w := p.precede(m, UnionType)
	for p.eat(token.Bar) {
		p.intersectType()
	}
	p.complete(w)
}

func (p *parser) intersectType() {
	m := p.mark()
	p.postfixType()
	if !p.at(token.Amp) {
		return
	}
	w := p.precede(m, IntersectType)
	for p.eat(token.Amp) {
		p.postfixType()
	}
	p.complete(w)
}

func (p *parser) postfixType() {
	m := p.mark()
	p.primaryType()
	if !p.at(token.Bang) && !p.at(token.Question) {
		return
	}
	w := p.precede(m, PostfixType)
	for p.at(token.Bang) || p.at(token.Question) {
		p.bump()
	}
	p.complete(w)
}

func (p *parser) primaryType() {
	switch p.nth(0) {
	case token.At:
		m := p.open(PrimaryType)
		p.bump()
		p.expect(token.Ident)
		p.complete(m)
	case token.LParen:
		m := p.open(PrimaryType)
		p.bump()
		p.typ()
		p.expect(token.RParen)
		p.complete(m)
	case token.KwEnum:
		p.enumLit()
	case token.Ident, token.KwSelf, token.KwError, token.KwComptype, token.KwProto,
		token.KwNull, token.KwUndefined, token.KwFn:
		p.bump()
	default:
		p.missingConstruct("a type")
	}
}
