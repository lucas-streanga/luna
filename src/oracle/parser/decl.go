package parser

import (
	"luna/oracle/diagnostic"
	"luna/oracle/token"
)

// grammar.md **§0.1: File and declarations**.
//
// `TopLevelItem`, `PathSegment` and `BindingKw` are pure alternations that never reach a tree
// (§5), so they dispatch rather than open; the last two are token tests inside their callers.

// file is the parse's only unconditional open: a file of nothing but comments derives no tokens
// at all, and `File` still has to be there for splice to fill (§6.1). It is also the one node
// whose span is the whole file, its outer trivia having nowhere further to go (§2.1).
func (p *parser) file() {
	m := p.open(File)
	p.prelude()
	for !p.atEnd() {
		p.topLevelItem()
	}
	p.complete(m)
}

// prelude is a node rather than a filter, because an import after any other top-level item does
// not derive and a misplaced one is therefore a syntax error by construction (grammar §1). A file
// with no imports opens it empty and splice deletes it, which is why `empty-forms.parse` has no
// `Prelude` line and `import-forms.parse` does.
func (p *parser) prelude() {
	m := p.open(Prelude)
	for {
		switch {
		case p.at(token.KwImport):
			p.preludeImport()
		case p.assignedImportAhead():
			p.preludeAssigned()
		default:
			p.complete(m)
			return
		}
	}
}

func (p *parser) preludeImport() {
	m := p.open(PreludeItem)
	p.bump() // KW_IMPORT
	p.importSpec()
	p.expect(token.Semicolon)
	p.complete(m)
}

// preludeAssigned's first five tokens were verified by the predicate, so the bumps cannot miss.
func (p *parser) preludeAssigned() {
	m := p.open(PreludeItem)
	p.eat(token.KwExport)
	p.bump() // KW_CONST
	p.bump() // IDENT
	p.bump() // ASSIGN
	p.bump() // KW_IMPORT
	p.importSpec()
	p.expect(token.Semicolon)
	p.complete(m)
}

// assignedImportAhead decides grammar.md's flagged prelude junction with a predicate that peeks at
// most five tokens and consumes nothing, rather than by left-factoring `PreludeItem` against
// `BindingDecl`. §4.7 has the argument; the short version is that the two are not
// prefix-identical in the *tree*, a bare `IDENT` against a `Binder`, so factoring costs a seam
// inside `BindingDecl` and fails worse at end of input.
func (p *parser) assignedImportAhead() bool {
	i := 0
	if p.nth(0) == token.KwExport {
		i = 1
	}
	return p.nth(i) == token.KwConst && p.nth(i+1) == token.Ident &&
		p.nth(i+2) == token.Assign && p.nth(i+3) == token.KwImport
}

func (p *parser) importSpec() {
	m := p.open(ImportSpec)
	if p.eat(token.LBrace) {
		p.commaList(ImportNames, token.RBrace, p.importName)
		p.expect(token.RBrace)
		p.expectWord("from")
	}
	p.modulePath()
	p.complete(m)
}

func (p *parser) importName() {
	m := p.open(ImportName)
	p.expect(token.Ident)
	if p.eat(token.KwAs) {
		p.expect(token.Ident)
	}
	p.complete(m)
}

func (p *parser) modulePath() {
	m := p.open(ModulePath)
	p.pathSegment()
	for p.at(token.Dot) {
		p.bump()
		p.pathSegment()
	}
	p.complete(m)
}

func (p *parser) pathSegment() {
	if isPathSegment(p.nth(0)) {
		p.bump()
		return
	}
	p.expect(token.Ident)
}

// topLevelItem dispatches on what can begin a `Declaration`; everything else is a statement. A
// bare `Statement` derives here and semantic analysis rejects it (§9, R257).
func (p *parser) topLevelItem() {
	switch {
	case p.atDeclHead():
		p.declaration()
	case p.atStmtHead():
		p.statement()
	default:
		p.errorToken()
	}
}

func (p *parser) atDeclHead() bool {
	switch p.nth(0) {
	case token.AttrOpen, token.KwTest, token.KwExport, token.KwConst, token.KwLet, token.KwVar:
		return true
	}
	return false
}

// declaration selects `BindingDecl`'s type-alias form at the **annotation** and nowhere else
// (R269): `COLON IDENT("type") ASSIGN`, three fixed tokens, with the `!IDENT("type")` guard on the
// other production making the choice exclusive. The right-hand side is never consulted.
func (p *parser) declaration() {
	m := p.open(Declaration)
	if p.at(token.KwTest) {
		p.testDecl()
	} else {
		for p.at(token.AttrOpen) {
			p.attribute()
		}
		p.bindingDecl()
	}
	p.complete(m)
}

func (p *parser) bindingDecl() {
	m := p.open(BindingDecl)
	p.eat(token.KwExport)
	switch p.nth(0) {
	case token.KwConst, token.KwLet, token.KwVar:
		p.bump()
	default:
		p.expect(token.KwConst)
	}
	p.binder()
	if p.at(token.Colon) && p.nth(1) == token.Ident && p.lexeme(1) == "type" && p.nth(2) == token.Assign {
		p.bump() // COLON
		p.bump() // IDENT("type")
		p.bump() // ASSIGN
		p.typ()
		p.expect(token.Semicolon)
		p.complete(m)
		return
	}
	if p.eat(token.Colon) {
		// R270's guard, !IDENT("type") on the value form: with the alias triple already failed,
		// no production derives a bare `type` head here, and the annotation wants parentheses
		// (R269). Report, then take the natural reading anyway — the tree is the one the
		// parenthesized spelling yields, so nothing downstream cascades.
		if p.atWord("type") {
			p.report(diagnostic.ExpectedConstruct,
				"expected a type: an annotation beginning with `type` must be parenthesized")
		}
		p.typ()
	}
	p.expect(token.Assign)
	p.initializer()
	p.expect(token.Semicolon)
	p.complete(m)
}

func (p *parser) binder() {
	m := p.open(Binder)
	if p.at(token.LBracket) {
		p.destructurePattern()
	} else {
		p.expect(token.Ident)
		if p.at(token.Question) || p.at(token.Bang) {
			p.bump()
		}
	}
	p.complete(m)
}

func (p *parser) initializer() {
	m := p.open(Initializer)
	switch {
	case p.at(token.KwComptime) && p.declLitAfter(1):
		p.bump()
		p.declLit()
	case p.declLitAfter(0):
		p.declLit()
	case p.atExprStart():
		p.expr()
	default:
		p.missingConstruct("an initializer")
	}
	p.complete(m)
}

// declLitAfter reports whether a DeclLit begins n tokens ahead. KW_ERROR needs its second token:
// `error {` and `error :` open the literal, anything else is the root error type as a value or a
// callee (Flagged; `error-three-roles.parse`).
func (p *parser) declLitAfter(n int) bool {
	switch p.nth(n) {
	case token.KwProto, token.KwEnum, token.KwConstraint, token.KwCapability, token.KwAttribute:
		return true
	case token.KwError:
		next := p.nth(n + 1)
		return next == token.LBrace || next == token.Colon
	}
	return false
}

func (p *parser) testDecl() {
	m := p.open(TestDecl)
	p.bump() // KW_TEST
	p.expect(token.StringSq)
	if p.at(token.KwUse) {
		p.useClause()
	}
	p.block()
	p.complete(m)
}

// attribute takes a **table-shaped** payload, not an argument-shaped one (attributes §3), which
// is why `TableEntry` can carry one too.
func (p *parser) attribute() {
	m := p.open(Attribute)
	p.bump() // ATTR_OPEN
	p.expect(token.Ident)
	if p.eat(token.LParen) {
		if !p.at(token.RParen) && !p.atEnd() {
			p.commaList(AttrArgs, token.RParen, p.attrArg)
		}
		p.expect(token.RParen)
	}
	p.expect(token.RBracket)
	p.complete(m)
}

func (p *parser) attrArg() {
	m := p.open(AttrArg)
	p.expr()
	if p.eat(token.FatArrow) {
		p.expr()
	}
	p.complete(m)
}
