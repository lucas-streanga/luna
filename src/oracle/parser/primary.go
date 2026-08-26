package parser

import "luna/oracle/token"

// grammar.md **§0.4: Primary expressions**.
//
// `FnBody`, `ArmBody` and `MatchKw` are pure alternations and never reach a tree (§5): a block
// body shows a `Block`, an expression body shows the expression, and `match` against `match!` is
// the token. `Primary` is a tier, kept only when it fires, for `LPAREN Expr RPAREN`.
//
// **Patterns land before match**: a `MatchArm` begins with a `Pattern`, so `matchExpr` has
// nothing to parse until pattern.go exists.

// primary is the spine's widest dispatch, and one junction needs a token of lookahead: **`error`
// has three roles**: a `Primary`, a `PrimaryType`, and the head of an `ErrorLit`. In expression
// position `LBRACE` or `COLON` after it opens the literal, anything else is the root error type
// as a value or callee (`error-three-roles.parse`). Nothing collides, a named argument's head
// being an `IDENT` and `KW_ERROR` not being one.
func (p *parser) primary() {
	switch p.nth(0) {
	case token.Ident, token.Wildcard, token.KwSelf, token.KwError:
		p.bump()
	case token.LParen:
		m := p.open(Primary)
		p.bump()
		p.expr()
		p.expect(token.RParen)
		p.complete(m)
	case token.LBracket:
		p.tableLit()
	case token.Dot:
		p.variantLit()
	case token.KwGen:
		p.genLit()
	case token.KwMatch, token.KwMatchBang:
		p.matchExpr()
	case token.KwTry:
		p.tryCatchExpr()
	default:
		if p.atLiteralStart() {
			p.literal()
			return
		}
		p.missingConstruct("an expression")
	}
}

// tableLit decides an entry's key form by scanning for the `FAT_ARROW`, not by the key's shape: a
// key that is not a string or an int is admitted here and rejected by semantics (§9).
func (p *parser) tableLit() {
	m := p.open(TableLit)
	p.bump() // LBRACKET
	if !p.at(token.RBracket) && !p.atEnd() {
		p.commaList(TableEntries, token.RBracket, p.tableEntry)
	}
	p.expect(token.RBracket)
	p.complete(m)
}

// tableEntry's key form needs no scan after all: an entry's first Expr consumes any FAT_ARROW of
// its own (a fn literal's, a nested table's), so one at the top level can only be the key
// separator.
func (p *parser) tableEntry() {
	m := p.open(TableEntry)
	if p.at(token.Spread) {
		p.bump()
		p.expr()
		p.complete(m)
		return
	}
	for p.at(token.AttrOpen) {
		p.attribute()
	}
	p.expr()
	if p.eat(token.FatArrow) {
		p.expr()
	}
	p.complete(m)
}

// variantLit opens `DOT LBRACE`, and that leading dot is the whole of R272: sharing no first token
// with `Block`, it needs no parentheses in a body position and no guard anywhere. It took three
// rulings. `FnBody ::= Block | Expr` was prose-annotated as an ordered choice a CFG cannot
// express, R268 ruled for the block and parenthesized the literal, R270 stated that in §0 with a
// guard, and R272 removed the collision instead.
func (p *parser) variantLit() {
	m := p.open(VariantLit)
	p.bump() // DOT
	p.expect(token.LBrace)
	p.variantName()
	if p.atExprStart() {
		p.expr()
	}
	p.expect(token.RBrace)
	p.complete(m)
}

// variantName eats a qualifying dot only ahead of an IDENT, so `.{a .{b}}` reads the second
// literal as the payload rather than a malformed qualification.
func (p *parser) variantName() {
	m := p.open(VariantName)
	p.expect(token.Ident)
	if p.at(token.Dot) && p.nth(1) == token.Ident {
		p.bump()
		p.bump()
	}
	p.complete(m)
}

// fnLit is reached from `WordPrefix`, not `Primary`: it binds looser than every operator below the
// word prefixes, so `fn () => a + b` takes the whole sum as its body. `KW_FN` also begins a
// `FnType` in type position, which has no `FAT_ARROW`.
func (p *parser) fnLit() {
	m := p.open(FnLit)
	p.bump() // KW_FN
	p.expect(token.LParen)
	if !p.at(token.RParen) && !p.atEnd() {
		p.commaList(ParamList, token.RParen, p.param)
	}
	p.expect(token.RParen)
	if p.at(token.KwUse) {
		p.useClause()
	}
	if p.eat(token.Colon) {
		p.typ()
	}
	p.expect(token.FatArrow)
	if p.at(token.LBrace) {
		p.block()
	} else {
		p.expr()
	}
	p.complete(m)
}

func (p *parser) param() {
	m := p.open(Param)
	if p.at(token.Spread) {
		p.bump()
		p.expect(token.Ident)
		if p.eat(token.Colon) {
			p.typ()
		}
		p.complete(m)
		return
	}
	p.eat(token.Amp)
	p.bindTarget()
	p.eat(token.Question)
	if p.eat(token.Colon) {
		p.typ()
	}
	if p.eat(token.Assign) {
		p.expr()
	}
	p.complete(m)
}

func (p *parser) genLit() {
	m := p.open(GenLit)
	p.bump() // KW_GEN
	if p.at(token.KwUse) {
		p.useClause()
	}
	p.block()
	p.complete(m)
}

// matchExpr is left-factored on the keyword and decided by the token after it: `LPAREN` is the
// scrutinee form, whose arms are patterns, and `LBRACE` the guard form, whose arms are
// expressions (`match-forms.parse`).
func (p *parser) matchExpr() {
	m := p.open(MatchExpr)
	p.bump() // KW_MATCH or KW_MATCH_BANG
	if p.eat(token.LParen) {
		p.expr()
		p.expect(token.RParen)
		p.expect(token.LBrace)
		if !p.at(token.RBrace) && !p.atEnd() {
			p.commaList(MatchArms, token.RBrace, p.matchArm)
		}
	} else {
		p.expect(token.LBrace)
		if !p.at(token.RBrace) && !p.atEnd() {
			p.commaList(GuardArms, token.RBrace, p.guardArm)
		}
	}
	p.expect(token.RBrace)
	p.complete(m)
}

func (p *parser) matchArm() {
	m := p.open(MatchArm)
	p.pattern()
	if p.eat(token.KwWhere) {
		p.expr()
	}
	p.expect(token.FatArrow)
	p.armBody()
	p.complete(m)
}

func (p *parser) guardArm() {
	m := p.open(GuardArm)
	p.expr()
	p.expect(token.FatArrow)
	p.armBody()
	p.complete(m)
}

// armBody is FnBody's twin, `Block | Expr`, one token deciding since R272.
func (p *parser) armBody() {
	if p.at(token.LBrace) {
		p.block()
	} else {
		p.expr()
	}
}

// tryCatchExpr shares `KW_TRY` with a `WordOp`, separated by the token after it: `LBRACE` is this,
// anything else is the word prefix over an expression.
func (p *parser) tryCatchExpr() {
	m := p.open(TryCatchExpr)
	p.bump() // KW_TRY
	p.block()
	for first := true; first || p.at(token.KwCatch); first = false {
		p.catchClause()
	}
	p.complete(m)
}

// catchClause expects its own keyword so that CatchClause+ can force the first clause: a `try`
// block with none gets one made of synthesised leaves rather than none at all.
func (p *parser) catchClause() {
	m := p.open(CatchClause)
	p.expect(token.KwCatch)
	p.expect(token.LParen)
	p.catchBinder()
	p.expect(token.RParen)
	p.block()
	p.complete(m)
}

func (p *parser) catchBinder() {
	m := p.open(CatchBinder)
	if p.at(token.Ident) || p.at(token.Wildcard) {
		p.bump()
	} else {
		p.expect(token.Ident)
	}
	if p.eat(token.Colon) {
		p.typ()
	}
	p.complete(m)
}
