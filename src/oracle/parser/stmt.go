package parser

import "luna/oracle/token"

// grammar.md **§0.2: Statements**.
//
// `BlockItem`, `CompoundStmt` and `BindTarget` are pure alternations and never reach a tree (§5),
// so a `Block` prints a `Statement` over an `IfStmt` with nothing between. `Statement` and
// `SimpleStmt` are **not** in that set and print even over a single child.
//
// This group carried two of R268's four `!LBRACE` guards. R272 deleted all four by giving the
// variant literal its own opener, so `LBRACE` here means `Block` and nothing else.

// block's loop needs `atEnd` beside the closing brace, or a file ending inside a block does not
// terminate (§6.4). The opener is an expect rather than a bump because `GenLit` and `FnBody`
// reach here without dispatching on it.
func (p *parser) block() {
	m := p.open(Block)
	p.expect(token.LBrace)
	for !p.atEnd() && !p.at(token.RBrace) {
		// BlockItem's alternatives are TopLevelItem's, so the dispatch is one function.
		p.topLevelItem()
	}
	p.expect(token.RBrace)
	p.complete(m)
}

// statement keeps the postfix `Modifier` as sugar (§9); §11.2's named rules (a declaration or a
// `defer` carrying one, an `else` on one, two chained) are messages Phase 3 selects, not shapes
// in the tree (§6.3).
func (p *parser) statement() {
	m := p.open(Statement)
	switch p.nth(0) {
	case token.LBrace:
		p.block()
	case token.KwIf:
		p.ifStmt()
	case token.KwWhile:
		p.whileStmt()
	case token.KwForeach:
		p.foreachStmt()
	case token.KwDefer:
		p.deferStmt()
	default:
		p.simpleStmt()
		switch p.nth(0) {
		case token.KwIf, token.KwWhile, token.KwForeach:
			p.modifier()
		}
		p.expect(token.Semicolon)
	}
	p.complete(m)
}

func (p *parser) simpleStmt() {
	m := p.open(SimpleStmt)
	switch p.nth(0) {
	case token.KwReturn:
		p.bump()
		if p.atExprStart() {
			p.expr()
		}
	case token.KwBreak, token.KwContinue:
		p.bump()
	case token.KwYield:
		p.bump()
		p.expr()
		if p.eat(token.FatArrow) {
			p.expr()
		}
	case token.KwYieldFrom:
		p.bump()
		p.expr()
	default:
		p.expr()
	}
	p.complete(m)
}

func (p *parser) ifStmt() {
	m := p.open(IfStmt)
	p.bump() // KW_IF
	p.expect(token.LParen)
	p.expr()
	p.expect(token.RParen)
	p.block()
	if p.eat(token.KwElse) {
		if p.at(token.KwIf) {
			p.ifStmt()
		} else {
			p.block()
		}
	}
	p.complete(m)
}

func (p *parser) whileStmt() {
	m := p.open(WhileStmt)
	p.bump() // KW_WHILE
	p.expect(token.LParen)
	p.expr()
	p.expect(token.RParen)
	p.block()
	p.complete(m)
}

func (p *parser) foreachStmt() {
	m := p.open(ForeachStmt)
	p.bump() // KW_FOREACH
	p.expect(token.LParen)
	p.foreachBinder()
	p.expect(token.KwIn)
	p.expr()
	p.expect(token.RParen)
	p.block()
	p.complete(m)
}

func (p *parser) foreachBinder() {
	m := p.open(ForeachBinder)
	p.bindTarget()
	if p.eat(token.FatArrow) {
		p.bindTarget()
	}
	p.complete(m)
}

// deferStmt owns its terminator, unlike the compound statements: §0.2 puts the SEMICOLON inside
// DeferStmt, so a Statement holding one adds nothing after it.
func (p *parser) deferStmt() {
	m := p.open(DeferStmt)
	p.bump() // KW_DEFER
	if p.at(token.LBrace) {
		p.block()
	} else {
		p.simpleStmt()
	}
	p.expect(token.Semicolon)
	p.complete(m)
}

func (p *parser) modifier() {
	m := p.open(Modifier)
	switch p.nth(0) {
	case token.KwForeach:
		p.bump()
		p.expect(token.LParen)
		p.foreachBinder()
		p.expect(token.KwIn)
		p.expr()
		p.expect(token.RParen)
	default:
		p.bump() // KW_IF or KW_WHILE
		p.expect(token.LParen)
		p.expr()
		p.expect(token.RParen)
	}
	p.complete(m)
}

func (p *parser) bindTarget() {
	switch {
	case p.at(token.LBracket):
		p.destructurePattern()
	case p.at(token.Ident) || p.at(token.Wildcard):
		p.bump()
	default:
		p.expect(token.Ident)
	}
}

// atStmtHead is FIRST(Statement): the compound and simple keywords, plus everything an
// expression can begin with. What it excludes decides layer 2's floor: a token outside it is
// excess at the item loops, consumed by errorToken.
func (p *parser) atStmtHead() bool {
	switch p.nth(0) {
	case token.LBrace, token.KwIf, token.KwWhile, token.KwForeach, token.KwDefer,
		token.KwReturn, token.KwBreak, token.KwContinue, token.KwYield, token.KwYieldFrom:
		return true
	}
	return p.atExprStart()
}
