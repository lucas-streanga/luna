package parser

import "luna/oracle/token"

// grammar.md **§0.3: Expressions**, and the tier spine (§4.8).
//
// **A tier opens its node only when its operator fires**, which is the single rule that makes the
// tree literally equal a golden's tree section: `1` is many tiers deep in the grammar and one
// leaf in the tree. Infix and postfix tiers reach that with mark/precede (§4.6); the prefix tiers,
// `WordPrefix` and `PrefixExpr`, are decided by their own first token and so open eagerly.
// `PostfixExpr` is both: `AMP` decides it up front, a `Postfix` or `UseClause` afterwards.
//
// `AssignOp`, `WordOp`, `CoalesceOp` and `CompOp` get **no function**: they are pure alternations
// over terminals, so a tier tests a token set and bumps, and the operator token is what carries
// the distinction downstream (§8.2).
//
// §0.3's heading and the tier count it actually defines disagree; §4.9 has the arithmetic and
// why nothing here corrects it.
//
// **The spine is not self-contained.** `Assignment` reaches `DestructurePattern`, `WordPrefix`
// reaches `FnLit`, `Comparison` a `Type`, `ApplyExpr` a `ProtoInit`, `PostfixExpr` a `UseClause`,
// and `Primary` the literals and the delimited forms: the seams later groups fill.

func (p *parser) expr() {
	p.assignment()
}

// assignment is the junction no fixed lookahead decides: `WordPrefix` and `AssignTarget` both
// begin with `IDENT` or `WILDCARD` and stay identical until the token past the whole target:
// `a.b[c](d).e = 1` against `a.b[c](d).e + 1`. Not a defect in §0 but the ordinary LL/LR gap,
// recorded in Flagged by R271; §4.7.1 has the reasoning and the rejected cover grammar.
func (p *parser) assignment() {
	switch p.nth(0) {
	case token.Ident, token.Wildcard, token.LBracket:
		if p.assignTargetAhead() {
			m := p.open(Assignment)
			p.assignTarget()
			if isAssignOp(p.nth(0)) {
				p.bump()
			} else {
				p.expect(token.Assign)
			}
			p.assignment()
			p.complete(m)
			return
		}
	}
	p.wordPrefix()
}

// assignTargetAhead scans `(IDENT | WILDCARD) Postfix*` or a bracketed pattern over token kinds
// alone, counting brackets, and consumes nothing, so the two productions stay whole and §7.3's
// "no backtracking anywhere" holds. It is exact in both directions, `AssignOp` appearing in no
// other production. Whether it and §7.2 layer 3's bracket scaffold are one thing is Phase 3's.
//
// It walks full-stream indices directly rather than through nth, whose per-call rescan would
// square the one lookahead §4.7.1 bounds by the statement instead of a constant.
func (p *parser) assignTargetAhead() bool {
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
	// balanced steps past the bracket run opening at j, all three pairs counted as one class,
	// or reports -1 when the input ends first.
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

	i := p.pos
	switch kindAt(i) {
	case token.LBracket: // a destructuring target takes no postfixes
		if i = balanced(i); i < 0 {
			return false
		}
		return isAssignOp(kindAt(i))
	case token.Ident, token.Wildcard:
		i = skip(i + 1)
	default:
		return false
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
		default:
			return isAssignOp(kindAt(i))
		}
	}
}

func isAssignOp(k token.Kind) bool {
	switch k {
	case token.Assign, token.PlusAssign, token.MinusAssign, token.StarAssign, token.SlashAssign,
		token.PercentAssign, token.CoalesceAssign, token.NullCoalesceAssign:
		return true
	}
	return false
}

// assignTarget is not a pure alternation, so it prints even over a single child: `AssignTarget`
// over a bare `WILDCARD` is what all three of the spine's goldens begin with.
func (p *parser) assignTarget() {
	m := p.open(AssignTarget)
	if p.at(token.LBracket) {
		p.destructurePattern()
	} else {
		if p.at(token.Ident) || p.at(token.Wildcard) {
			p.bump()
		} else {
			p.expect(token.Ident)
		}
		for p.atPostfixStart() {
			p.postfix()
		}
	}
	p.complete(m)
}

// wordPrefix recurses on itself for `await try f()`. `declared` and `moduleof` are the degenerate
// members (R158, R261): one binding name each, never an expression. `try` splits on the token
// after it, a `LBRACE` meaning the try/catch expression down in `Primary`.
func (p *parser) wordPrefix() {
	switch p.nth(0) {
	case token.KwDeclared, token.KwModuleof:
		m := p.open(WordPrefix)
		p.bump()
		p.expect(token.Ident)
		p.complete(m)
	case token.KwCopy, token.KwSpawn, token.KwAwait, token.KwComptime, token.KwComptype, token.KwThrow:
		m := p.open(WordPrefix)
		p.bump()
		p.wordPrefix()
		p.complete(m)
	case token.KwTry:
		if p.nth(1) == token.LBrace {
			p.conditional()
			return
		}
		m := p.open(WordPrefix)
		p.bump()
		p.wordPrefix()
		p.complete(m)
	case token.KwFn:
		p.fnLit()
	default:
		p.conditional()
	}
}

// conditional is non-chainable by production shape, `a ? b : c ? d : e` not deriving (R254), so
// there is no loop and no associativity to choose.
//
// It also owns the ternary junction's context (§4.7.4): condLive is true exactly while the
// condition is being parsed, so a QUESTION ending an `is`/`as` type there may be this node's.
// The arms clear it, non-chainability meaning nothing inside them can claim one, and a nested
// expression's own conditional re-establishes it.
func (p *parser) conditional() {
	m := p.mark()
	outer := p.condLive
	p.condLive = true
	p.coalesce()
	p.condLive = outer
	if !p.at(token.Question) {
		return
	}
	w := p.precede(m, Conditional)
	p.bump()
	p.condLive = false
	p.coalesce()
	p.expect(token.Colon)
	p.coalesce()
	p.condLive = outer
	p.complete(w)
}

// coalesce is right-associative through its own recursion rather than a loop.
func (p *parser) coalesce() {
	m := p.mark()
	p.disjunction()
	if !p.at(token.Coalesce) && !p.at(token.NullCoalesce) {
		return
	}
	w := p.precede(m, Coalesce)
	p.bump()
	p.coalesce()
	p.complete(w)
}

func (p *parser) disjunction() {
	m := p.mark()
	p.conjunction()
	if !p.at(token.Or) {
		return
	}
	w := p.precede(m, Disjunction)
	for p.eat(token.Or) {
		p.conjunction()
	}
	p.complete(w)
}

// conjunction is where `x is int && y` splits, `AND` being one token that cannot extend a type
// where `x is int & y` stays an intersection (`is-intersection-vs-and.parse`).
func (p *parser) conjunction() {
	m := p.mark()
	p.equality()
	if !p.at(token.And) {
		return
	}
	w := p.precede(m, Conjunction)
	for p.eat(token.And) {
		p.equality()
	}
	p.complete(w)
}

func (p *parser) equality() {
	m := p.mark()
	p.comparison()
	if !p.at(token.Eq) && !p.at(token.Neq) {
		return
	}
	w := p.precede(m, Equality)
	p.bump()
	p.comparison()
	p.complete(w)
}

// comparison is the spine's entry into the type grammar: `is` and `as` take a whole `Type`, which
// is why `v is int | string` needs no parentheses.
func (p *parser) comparison() {
	m := p.mark()
	p.rangeExpr()
	switch p.nth(0) {
	case token.Lt, token.Le, token.Gt, token.Ge:
		w := p.precede(m, Comparison)
		p.bump()
		p.rangeExpr()
		p.complete(w)
	case token.KwIs, token.KwAs:
		w := p.precede(m, Comparison)
		p.bump()
		p.typ()
		p.complete(w)
	}
}

// rangeExpr has both tails optional, so `a..`, `a..b`, `a..b by c` and `a.. by c` all derive
// (`range-by.parse`).
func (p *parser) rangeExpr() {
	m := p.mark()
	p.additive()
	if !p.at(token.Range) && !p.at(token.RangeExcl) {
		return
	}
	w := p.precede(m, RangeExpr)
	p.bump()
	if p.atOperandStart() {
		p.additive()
	}
	if p.eat(token.KwBy) {
		p.additive()
	}
	p.complete(w)
}

func (p *parser) additive() {
	m := p.mark()
	p.multiplicative()
	if !p.at(token.Plus) && !p.at(token.Minus) {
		return
	}
	w := p.precede(m, Additive)
	for p.at(token.Plus) || p.at(token.Minus) {
		p.bump()
		p.multiplicative()
	}
	p.complete(w)
}

func (p *parser) multiplicative() {
	m := p.mark()
	p.prefixExpr()
	if !p.at(token.Star) && !p.at(token.Slash) && !p.at(token.Percent) {
		return
	}
	w := p.precede(m, Multiplicative)
	for p.at(token.Star) || p.at(token.Slash) || p.at(token.Percent) {
		p.bump()
		p.prefixExpr()
	}
	p.complete(w)
}

// prefixExpr stacks right, and its `!` is logical not; the postfix `T!` is type.go's, separated
// by position alone.
func (p *parser) prefixExpr() {
	switch p.nth(0) {
	case token.Bang, token.Minus, token.At, token.AtAt:
		m := p.open(PrefixExpr)
		p.bump()
		p.prefixExpr()
		p.complete(m)
	default:
		p.applyExpr()
	}
}

// applyExpr takes the operator's own closed grammar on the right, never an expression (protocols
// §4.2), so only its left edge is a tier.
func (p *parser) applyExpr() {
	m := p.mark()
	p.postfixExpr()
	if !p.at(token.KwApply) {
		return
	}
	w := p.precede(m, ApplyExpr)
	for p.eat(token.KwApply) {
		p.protoInit()
	}
	p.complete(w)
}

// postfixExpr binds `AMP` to the **base** rather than the postfix chain: over the chain it would
// yield a reference to the chain's result (`amp-binds-the-base.parse`, §4's cross-reference notes).
func (p *parser) postfixExpr() {
	if p.at(token.Amp) {
		m := p.open(PostfixExpr)
		p.bump()
		p.primary()
		p.postfixTail()
		p.complete(m)
		return
	}
	m := p.mark()
	p.primary()
	if !p.atPostfixStart() && !p.at(token.KwUse) {
		return
	}
	w := p.precede(m, PostfixExpr)
	p.postfixTail()
	p.complete(w)
}

// postfixTail is `Postfix* UseClause?`, shared by the two ways PostfixExpr fires.
func (p *parser) postfixTail() {
	for p.atPostfixStart() {
		p.postfix()
	}
	if p.at(token.KwUse) {
		p.useClause()
	}
}

// postfix is one kind for six access forms, told apart by the leading token alone, which is why
// punctuation cannot be filtered out of the AST view (§8.2). `x->P.m` is **two** postfixes, since
// whether `P` names a proto is symbol knowledge (§9).
func (p *parser) postfix() {
	m := p.open(Postfix)
	switch p.nth(0) {
	case token.LParen:
		p.bump()
		if !p.at(token.RParen) && !p.atEnd() {
			p.argList()
		}
		p.expect(token.RParen)
	case token.LBracket:
		p.subscript()
	default:
		p.bump() // DOT, OPT_ACCESS, ARROW, OPT_PROTO_ACCESS
		p.expect(token.Ident)
	}
	p.complete(m)
}

func (p *parser) atPostfixStart() bool {
	switch p.nth(0) {
	case token.LParen, token.LBracket, token.Dot, token.OptAccess, token.Arrow, token.OptProtoAccess:
		return true
	}
	return false
}

// subscript's empty form is the bytes append target `b[] = 65` (bytes §3).
func (p *parser) subscript() {
	m := p.open(Subscript)
	p.bump() // LBRACKET
	switch {
	case p.at(token.RBracket):
	case p.eat(token.Colon):
		if p.atExprStart() {
			p.expr()
		}
	default:
		p.expr()
		if p.eat(token.Colon) && p.atExprStart() {
			p.expr()
		}
	}
	p.expect(token.RBracket)
	p.complete(m)
}

// argList carries the separator on the list, never on the item, or `f(a b)` derives (R263).
func (p *parser) argList() {
	p.commaList(ArgList, token.RParen, p.arg)
}

// arg decides its named form at one token, `IDENT` then `COLON`, which is what keeps named
// arguments out of the expression grammar (functions §3.3.2).
func (p *parser) arg() {
	m := p.open(Arg)
	switch {
	case p.at(token.Spread):
		p.bump()
		p.expr()
	case p.at(token.Ident) && p.nth(1) == token.Colon:
		p.bump()
		p.bump()
		p.expr()
	default:
		p.expr()
	}
	p.complete(m)
}

// atExprStart is FIRST(Expr): FIRST(WordPrefix), every AssignTarget head already being a
// Primary head.
func (p *parser) atExprStart() bool {
	switch p.nth(0) {
	case token.KwCopy, token.KwSpawn, token.KwAwait, token.KwComptime, token.KwComptype,
		token.KwThrow, token.KwDeclared, token.KwModuleof, token.KwFn:
		return true
	}
	return p.atOperandStart()
}

// atOperandStart is FIRST of the operator tiers, Conditional down through Primary: what an
// operand can begin with once the word prefixes are past. It is what decides RangeExpr's
// optional tail, so `a..;` ends at the range.
func (p *parser) atOperandStart() bool {
	return isOperandStart(p.nth(0))
}

// isOperandStart is the kind-level form, for the sites that ask about a token other than the
// cursor's: the ternary junction reads it one token past a type's QUESTION (§4.7.4).
func isOperandStart(k token.Kind) bool {
	switch k {
	case token.Bang, token.Minus, token.At, token.AtAt, token.Amp,
		token.Ident, token.Wildcard, token.KwSelf, token.KwError,
		token.LBracket, token.Dot, token.LParen,
		token.KwGen, token.KwMatch, token.KwMatchBang, token.KwTry:
		return true
	}
	return isLiteralStart(k)
}
