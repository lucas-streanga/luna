package parser

import "luna/oracle/token"

// grammar.md **§0.5: Declaration literals and the closed sub-grammars**.
//
// `DeclLit` and `VariantPayload` are pure alternations and never reach a tree (§5), so an
// `Initializer` shows the `ProtoLit` or `EnumLit` directly.
//
// A declaration literal outside a `const` initializer derives and semantics rejects it (§9, R126,
// R137): the check needs the binding keyword, which the grammar does not have.

func (p *parser) declLit() {
	switch p.nth(0) {
	case token.KwProto:
		p.protoLit()
	case token.KwEnum:
		p.enumLit()
	case token.KwError:
		p.errorLit()
	case token.KwConstraint:
		p.constraintLit()
	case token.KwCapability:
		p.capabilityLit()
	case token.KwAttribute:
		p.attributeLit()
	default:
		p.missingConstruct("a declaration literal")
	}
}

func (p *parser) protoLit() {
	m := p.open(ProtoLit)
	p.bump() // KW_PROTO
	p.expect(token.LBrace)
	for !p.atEnd() && !p.at(token.RBrace) {
		switch p.nth(0) {
		case token.KwApply, token.Ident, token.KwConst, token.KwLet, token.KwVar:
			p.protoItem()
		default:
			p.errorToken()
		}
	}
	p.expect(token.RBrace)
	p.complete(m)
}

func (p *parser) protoItem() {
	m := p.open(ProtoItem)
	switch {
	case p.at(token.KwApply):
		p.bump()
		p.expect(token.Ident)
		p.expect(token.Semicolon)
	case p.at(token.Ident): // IDENT("identityEquality"), the only bare-IDENT item
		p.bump()
		p.expect(token.Semicolon)
	default:
		p.memberDecl()
	}
	p.complete(m)
}

func (p *parser) memberDecl() {
	m := p.open(MemberDecl)
	switch p.nth(0) {
	case token.KwConst, token.KwLet, token.KwVar:
		p.bump()
	default:
		p.expect(token.KwConst)
	}
	p.grants()
	p.expect(token.Ident)
	p.eat(token.Question)
	if p.eat(token.Colon) {
		p.typ()
		if p.eat(token.Assign) {
			p.expr()
		}
	} else {
		p.expect(token.Assign)
		p.expr()
	}
	p.expect(token.Semicolon)
	p.complete(m)
}

// grants takes a word as a grant only when an IDENT follows it, so the member's own name can be
// `get` or `set`: `const get = 5;` has no grants, and `const get set = 5;` grants `get` to a
// member named `set`. Both derive exactly once and this is the reading that derives.
func (p *parser) grants() {
	if !p.atWord("get") && !p.atWord("set") {
		return
	}
	if p.nth(1) != token.Ident {
		return
	}
	m := p.open(Grants)
	p.eatWord("get")
	if p.atWord("set") && p.nth(1) == token.Ident {
		p.bump()
	}
	p.complete(m)
}

func (p *parser) errorLit() {
	m := p.open(ErrorLit)
	p.bump() // KW_ERROR
	if p.eat(token.Colon) {
		p.expect(token.Ident)
	}
	p.expect(token.LBrace)
	for !p.atEnd() && !p.at(token.RBrace) {
		if p.at(token.Ident) {
			p.errorField()
		} else {
			p.errorToken()
		}
	}
	p.expect(token.RBrace)
	p.complete(m)
}

func (p *parser) errorField() {
	m := p.open(ErrorField)
	p.bump() // IDENT
	p.eat(token.Question)
	p.expect(token.Colon)
	p.typ()
	p.expect(token.Semicolon)
	p.complete(m)
}

func (p *parser) constraintLit() {
	m := p.open(ConstraintLit)
	p.bump() // KW_CONSTRAINT
	p.expect(token.Ident)
	p.expect(token.Colon)
	p.typ()
	p.expect(token.KwWhere)
	p.expr()
	for p.eat(token.KwWhere) {
		p.expr()
	}
	p.complete(m)
}

func (p *parser) capabilityLit() {
	m := p.open(CapabilityLit)
	p.bump() // KW_CAPABILITY
	if p.eat(token.LBrace) {
		p.commaList(CapList, token.RBrace, p.capName)
		p.expect(token.RBrace)
	}
	p.complete(m)
}

func (p *parser) attributeLit() {
	m := p.open(AttributeLit)
	p.bump() // KW_ATTRIBUTE
	p.expect(token.LBracket)
	if !p.at(token.RBracket) && !p.atEnd() {
		p.commaList(AttrParams, token.RBracket, p.attrParam)
	}
	p.expect(token.RBracket)
	p.complete(m)
}

func (p *parser) attrParam() {
	m := p.open(AttrParam)
	if p.atStringStart() {
		p.stringLit()
	} else {
		p.expect(token.StringSq)
	}
	p.expect(token.FatArrow)
	p.typ()
	if p.eat(token.Assign) {
		p.expr()
	}
	p.complete(m)
}

// enumLit is reached from `DeclLit` and from `PrimaryType`, an enum being a type literal as well
// as a declaration literal. Its payload shape is scoped to `VariantDecl` rather than living in
// `Type`, or a bracketed form would be granted across the whole language and undo a deferral by
// accident (§4's cross-reference notes).
func (p *parser) enumLit() {
	m := p.open(EnumLit)
	p.bump() // KW_ENUM
	p.expect(token.LBrace)
	if !p.at(token.RBrace) && !p.atEnd() {
		p.commaList(VariantDecls, token.RBrace, p.variantDecl)
	}
	p.expect(token.RBrace)
	p.complete(m)
}

func (p *parser) variantDecl() {
	m := p.open(VariantDecl)
	p.expect(token.Ident)
	if p.eat(token.Colon) {
		// VariantPayload dispatches on its bracket: no Type begins with one, which is what keeps
		// the shape scoped here rather than granted across the whole type grammar.
		if p.at(token.LBracket) {
			p.payloadShape()
		} else {
			p.typ()
		}
	}
	p.complete(m)
}

func (p *parser) payloadShape() {
	m := p.open(PayloadShape)
	p.bump() // LBRACKET
	if !p.at(token.RBracket) && !p.atEnd() {
		p.commaList(PayloadFields, token.RBracket, p.payloadField)
	}
	p.expect(token.RBracket)
	p.complete(m)
}

func (p *parser) payloadField() {
	m := p.open(PayloadField)
	if p.atStringStart() {
		p.stringLit()
	} else {
		p.expect(token.StringSq)
	}
	p.expect(token.FatArrow)
	p.typ()
	p.complete(m)
}

// useClause has two meanings for one production: the declaration.s own capabilities on a `FnLit`,
// `GenLit` or `TestDecl`, and the call-site delegation clause on a `PostfixExpr` (R112).
func (p *parser) useClause() {
	m := p.open(UseClause)
	p.bump() // KW_USE
	p.expect(token.LParen)
	p.commaList(CapList, token.RParen, p.capName)
	p.expect(token.RParen)
	p.complete(m)
}

// capName is CapList's item. The list is one of the two §0 never marks optional, so it takes no
// guard and an empty one reports here.
func (p *parser) capName() {
	p.expect(token.Ident)
}

// protoInit is the `apply` operator's own closed grammar: a proto name and an optional
// initializer list, never an expression (protocols §4.2).
func (p *parser) protoInit() {
	m := p.open(ProtoInit)
	p.expect(token.Ident)
	if p.eat(token.LParen) {
		if !p.at(token.RParen) && !p.atEnd() {
			p.commaList(InitList, token.RParen, p.initEntry)
		}
		p.expect(token.RParen)
	}
	p.complete(m)
}

// initEntry is `IDENT COLON Expr`, flat in the list: §0 gives InitList no per-entry nonterminal.
func (p *parser) initEntry() {
	p.expect(token.Ident)
	p.expect(token.Colon)
	p.expr()
}
