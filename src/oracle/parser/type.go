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
	if !p.at(token.Bang) && !p.typeQuestion() {
		return
	}
	w := p.precede(m, PostfixType)
	for p.at(token.Bang) || p.typeQuestion() {
		p.bump()
	}
	p.complete(w)
}

// typeQuestion is the ternary junction (§4.7.4, R273): a QUESTION here may extend the type or
// open an enclosing Conditional, and `x is int ? a : b` derives only as the ternary. Where no
// conditional can claim one the greedy reading is exact and kept; where one can, the token
// after the QUESTION decides, an operand meaning the ternary's arm, except for AMP, which both
// readings admit and ampArmAhead splits by shape. BANG never competes, nothing above a
// comparison consuming one, so the loop stays greedy for it.
func (p *parser) typeQuestion() bool {
	if !p.at(token.Question) {
		return false
	}
	if !p.condLive {
		return true
	}
	k := p.nth(1)
	if k == token.Amp {
		return !p.ampArmAhead()
	}
	return !isOperandStart(k)
}

// ampArmAhead decides the one overlap typeQuestion's window cannot: after `T ? &`, an
// intersection (`x is int? & y`) against a reference-taking arm (`x is int ? &y : z`). The arm
// is `AMP Primary Postfix* UseClause?` and must reach the ternary's COLON, so the scan mirrors
// assignTargetAhead, walks the chain, and reports whether that colon follows. It consumes
// nothing, keeping §7.3.
func (p *parser) ampArmAhead() bool {
	toks := p.tokens
	skip := func(j int) int {
		for j < len(toks) && toks[j].IsTrivia() {
			j++
		}
		return j
	}
	kindAt := func(j int) token.Kind {
		if j >= len(toks) {
			return token.Unset
		}
		return toks[j].Kind
	}
	balanced := func(j int) int {
		for depth := 0; j < len(toks); j++ {
			switch toks[j].Kind {
			case token.LParen, token.LBracket, token.LBrace:
				depth++
			case token.RParen, token.RBracket, token.RBrace:
				depth--
				if depth == 0 {
					return skip(j + 1)
				}
			}
		}
		return -1
	}

	i := skip(p.nthIndex(1) + 1) // past the AMP
	switch kindAt(i) {
	case token.At, token.KwFn, token.KwComptype, token.KwProto, token.KwEnum:
		return false // only a type reads on from these
	case token.Ident, token.KwSelf, token.KwError, token.KwNull, token.KwUndefined:
		i = skip(i + 1) // heads both readings admit; the chain decides
	case token.LParen:
		if i = balanced(i); i < 0 {
			return false
		}
	default:
		// A literal, a variant dot, a wildcard: no type continues from them, so any operand
		// head settles it for the arm even when neither reading survives to a colon.
		return isOperandStart(kindAt(i))
	}
	for {
		switch kindAt(i) {
		case token.Dot, token.OptAccess, token.Arrow, token.OptProtoAccess:
			j := skip(i + 1)
			if kindAt(j) != token.Ident {
				return false
			}
			i = skip(j + 1)
		case token.LParen, token.LBracket:
			if i = balanced(i); i < 0 {
				return false
			}
		case token.KwUse:
			j := skip(i + 1)
			if kindAt(j) != token.LParen {
				return false
			}
			if i = balanced(j); i < 0 {
				return false
			}
		default:
			return kindAt(i) == token.Colon
		}
	}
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
