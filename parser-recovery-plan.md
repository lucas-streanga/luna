# parser-recovery-plan

The work plan for recovery, parser-implementation.md §10 step 6: layers 2 to 4 of §7.2, the
diagnostics they unlock, and the harness that grades them. `parser-implementation.md` §7 owns the
ruled design and stays authoritative; this file owns the order of the work and the concrete shape
of the mechanisms, the way `lexer-testing-plan.md` did for Phase 0. Decisions made at the keyboard
are recorded in parser-implementation.md as they land; this file is consumed by the work and can
be deleted when step 6 closes.

---

## 0. Where recovery lives

**Inside the parse, distributed across the sites that already exist. There is no repair pass, and
there cannot be one: at the moment recovery runs, no tree exists.** The parser emits events;
splice and build come two stages later. By the time anything tree-shaped is available, every
recovery decision has already been taken. This is not incidental but the reason §4 chose an event
stream: "close everything down to a synchronisation point" is an operation on a stack of open
events, and §7.8 already requires recovery to be expressed as *pop to a depth* so the stream
balances by construction. A post-hoc repair pass was considered once, for trivia placement, and
rejected (§2.2): it leaves the invariant true of trees and false of streams.

Concretely, recovery is:

- **The existing layer-1 sites, unchanged.** `expect`/`missing` (P0001), `missingConstruct`
  (P0002), `report`'s one-per-position rule, `errorToken`. Frozen: the probe evidence below shows
  they already recover most damage shapes optimally, and every clean parse is pinned by the
  goldens and the corpus.
- **Two new pieces of state on the `parser` struct**: an anchor stack (§2.1) and the bracket
  scaffold table (§2.3), the second computed once in `newParser` before parsing begins. The
  scaffold is the only "separate" part of recovery, and it is read-only data, not a pass.
- **One new recovery helper set** in a new `recovery.go`: `errorRun` and the anchor push/pop
  pair, so that every call site stays a one-liner and layers 2 to 4 live in one place, which is
  the same argument that put layer 1 inside `expect`.
- **A sweep over the loop and dispatch defaults** (the item loops, `commaList`, the closer
  expects) routing them through the helper.

No new pipeline stage, no mode, no second parser. `Parse` stays three lines.

## 1. The inherited floor, measured

Probed before planning (2026-08-26, six shapes): layer 1 plus the code's existing declination
structure already recovers four of six optimally, including §7's own flagship
`const f = fn (a, b => a;` — one diagnostic at the `=>`, ideal tree, zero-width `RPAREN`. The
statement-level LSP case (`let y = ;` between healthy declarations) is already perfect, because
`;` re-synchronizes `BindingDecl` at every nesting level (§7.1) and every loop I wrote declines
tokens it does not own. **Layer 2's "close to the nearest ancestor that accepts the token" is
already implemented implicitly, by returning.**

The two failures are the two mechanisms this plan builds:

- `const f = fn (a, @@ b) => a;` — a token *nobody* wants, mid-construct. The param list gives
  up, the unwind synthesizes `RPAREN` and `FAT_ARROW` at zero width, `@@ b` becomes the
  function's body, and the real `)` and `=>` land as top-level Error nodes. One typo, whole
  declaration misattributed. Fix: layer 2's other half, consume the alien token *inside* the
  construct that owns the position and retry there (§2.1, §2.2).
- `const a = 1; ) const b = 2;` — perfect tree, **zero diagnostics**. `errorToken` is silent
  until "Unexpected token" allocates. The reject-set invariant is currently violated silently on
  the excess side (§5).

## 2. The mechanisms

### 2.1 The anchor stack: layer 2's decision, one membership test

At a default with an unplaceable token T, the decision is: **consume T here iff no enclosing
construct wants it.** "Wants" needs state, and threading follow-sets as parameters is ruled out
by §4.8 (every nonterminal function is `func (p *parser) x()`; a parameter is a signal). So the
state is a field: a stack of anchor tokens on the parser, mirroring the marker stack, with the
pop asserting pairing exactly as `complete` does, so a mis-paired site panics at the mistake.

Who pushes:

- **`commaList` pushes its own closer**, for the duration of the list. This one line covers all
  fifteen list positions at once, which is the same argument that made `commaList` exist.
- **The delimited non-list constructs push theirs**: `block` RBRACE, `subscript`/`tableLit`
  RBRACKET, the paren carriers RPAREN, `matchExpr`/`enumLit`/`protoLit`/`errorLit` RBRACE,
  `splice` INTERP_CLOSE, the interpolating literals their closers.
- **Standing members, never pushed**: SEMICOLON, which terminates almost everything at every
  nesting level (§7.1), and at the very bottom the declaration keywords as the panic-floor set,
  with §7.1's caveat carried in a comment: privileging them is a heuristic about real files, not
  a fact about the grammar.

The loop defaults then read: token mine → handle; token anchored by an ancestor → return
(declination, today's behavior); anchored by nobody → `errorRun` and retry here. Representation
(a small slice scanned, or a count-per-kind array for O(1) membership) is a keyboard decision.

### 2.2 `errorRun`: one Error node over a maximal run

`errorToken` stays the primitive and the progress guarantee. On top of it, `errorRun` consumes a
*maximal* run of unanchored tokens into **one** Error node rather than one per token, which is
the shape §6.6 already shows (`Error 12..15` with its tokens beneath) and the shape an LSP wants
to fold. It stops at: any anchor, the bracket bound (§2.3), end of input. It raises "Unexpected
token" once, at the run's start, subject to §7.6's dedup; and per §6.5 an INVALID token in the
run raises nothing, the lexer having already raised its L.

### 2.3 The bracket scaffold: layer 3, a table not a pass

`newParser` gains a linear pre-pass matching `()[]{}` over the token stream into a partner
table: `match[i]` = the index of token i's partner bracket, or none. It encodes the one prior
more trustworthy than local parsing — bracket structure — and has exactly two consumers:

- **`expectClosing(k, opener)`**, a cursor helper the closer-expect sites move to (the construct
  just bumped its opener, so the index is in hand). On a mismatch it consults the table: the
  opener has a partner ahead → the damage is internal, ordinary P0001/skip territory; the opener
  has **no** partner → raise **Unclosed delimiter**, primary at the discovery point, the opener
  as the secondary Label (§11.1: only the parser knows which `(` is unclosed), and close the
  construct immediately rather than eating the rest of the file into it.
- **The bound on every multi-token skip**: `errorRun` may never consume a closer whose partner
  lies outside the current construct, so damage inside a nested construct stays inside it even
  where the anchor sets alone would let it leak.

What `([)]` means stays the recorded open question (§11); it is answered from real
`error_producing/` cases, not decided here.

### 2.4 End of input: when P0001 becomes "Unexpected end of input"

The dedup already collapses every EOF report to one. The proposed rule for which code that one
carries: **if any delimited construct is still open at the moment of an EOF report (the anchor
stack is non-empty), raise Unexpected end of input**, description naming the innermost open
construct (the marker stack has its kind: `events[m].node`), Label on its opening token;
otherwise the report keeps the code the site passed, so `let x = 1` at EOF stays the better
"missing `;`". Flagged as a proposal to validate against the truncation goldens, not a ruling.

## 3. The decision procedure, unified

What happens at an error point, in order, replacing nothing that exists:

1. **Expect-site** (single terminal known): synthesize + P0001. Unchanged.
2. **Construct absence** (dispatch default, nothing can begin): zero-width Error + P0002.
   Unchanged.
3. **Unplaceable token at a loop default**: ancestor-anchored → return; else `errorRun` +
   "Unexpected token", retry the loop. New.
4. **Failed closer expect**: `expectClosing` consults the scaffold; unclosed → "Unclosed
   delimiter" + close now. New.
5. **EOF report**: §2.4's rule picks the code. New.

Panic mode (§7.2 layer 4) is deliberately **not** a separate mechanism in this plan: the
outermost item loops plus `errorRun`-to-anchor already implement skip-to-`;`/`}`/keyword. The
hypothesis is that loop-retry subsumes it; the perturbation number (§4, S0) confirms or refutes,
and a dedicated `skipUntilAnchor` is added only if a measured gap demands it.

## 4. Stages, each with an observable gate

**S0 — the perturbation harness, before any parser change.** §7.7's instrument:
`ebnf.Enumerate` every sentence to a length, delete/insert/replace one token, assert per case
that the parser reports **exactly one** diagnostic and the tree covers most tokens as non-Error
structure; log the two percentages. Two modes, following `--ambiguity`'s precedent: a bounded
sample on the gate (seconds), the full sweep behind `check.sh --perturb`. The gate asserts
ratcheting floors set at the measured baseline, so every later stage must move the number or
explain itself. Also the invariant run: every perturbed case still passes splice/tree batteries
(they should already, FuzzParse being strictly wilder; the harness makes it per-case
attributable).

**S1 — anchors, `errorRun`, and "Unexpected token".** `recovery.go`, the `commaList` push, the
delimited pushes, the loop-default sweep, the allocation with §6.5's INVALID suppression, spec
tests for push/pop pairing and `errorRun` bounds. Acceptance example, committed as an error
golden: `const f = fn (a, @@ b) => a;` yields one diagnostic and a tree whose only damage is one
Error inside the ParamList. The orphan-closer case gains its report. Gate: perturbation number
up, corpus still zero-diagnostic, **all existing goldens byte-identical** (anchors are
bookkeeping on clean input; no default is reached).

**S2 — the scaffold and "Unclosed delimiter".** The pre-pass in `newParser`, `expectClosing`,
the closer-site sweep, the allocation (first use of diagnostic Labels), truncated and mismatched
bracket goldens. Gate: unchanged clean behavior, perturbation deletions of closers now attribute
to the opener.

**S3 — "Unexpected end of input".** §2.4's rule, truncation goldens (`const f = fn () =>` and
friends), the allocation.

**S4 — the five named rules, one at a time, in landing order.** Each is a recognition peek at
an expect site already identified (bindingDecl's terminators, deferStmt's, statement's
post-modifier position, `grants`); each lands with its golden and takes its number. The
disposition of the recognized tokens — what the tree holds — is decided per rule when its golden
is written, under one constraint: contained, no cascade. §6.3's boundary stands: these are
message selections, not tree shapes, so no new Kind.

**S5 — cascade suppressors, or the decision not to.** The quiet period's N and the other two
§7.6 devices, tuned against the accumulated goldens and the perturbation number. "Not needed;
dedup plus containment suffice" is an acceptable and recordable outcome.

Cadence: `./check.sh` green at every stage boundary; `--fuzz 30` at every stage (recovery states
are FuzzParse's reason to exist); `--mutate` at S1, S2, and close; new mutants added for the
anchor pairing and the scaffold bound if the existing battery does not already bite them.

## 5. Allocations and their sweeps

Codes land in stage order — Unexpected token, Unclosed delimiter, Unexpected end of input, then
the named rules as S4 orders them — each with: the constant and title in `codes_parse.go`, the
`parseCodes` pin, the grammar.md §11.2 cell and preamble count, error goldens pinning code +
primary span, and a bite-proof before trusting the harness. No CHANGES.md entries: allocation is
R267's standing rule (P0001/P0002 precedent). Implementation decisions taken during the work
(anchor representation, `([)]`, the EOF rule's fate) are recorded in parser-implementation.md §7
as they are made.

## 6. What must not move

- **Clean parses are byte-identical throughout.** Structural, not aspirational: every new
  mechanism is consulted only at defaults clean input never reaches. The 36 goldens and the
  431-block corpus enforce it continuously.
- **The reject-set boundary.** Recovery operates strictly on inputs the grammar rejects; it
  never widens acceptance and never suppresses the sole diagnostic of a rejected input.
- **No backtracking (§7.3), no new Kind (§6.3), Bugf-templated panics (§7.8), progress on every
  error path (§6.4).** The anchor stack must preserve the pop-to-a-depth balance argument.
- **Golden discipline**: error trees are hand-written against §6 and read against it in review;
  `-update` never touches `error_producing/`.
- **Scope**: no driver changes, no AST view, no `luna explain`. The batch driver's abort at the
  phase boundary already makes recovery quality invisible to compilation outcomes; nothing here
  changes that.

## 7. Carried open, deliberately

- `([)]` and every mismatched-interleave shape: decided from real cases at S2.
- Whether the scaffold and `assignTargetAhead`'s scan unify: revisit at S2 with both in view;
  the expectation is they stay separate (exact postfix-shape matching versus pure bracket
  matching), but §11 said deciding early would be designing recovery from the expression
  grammar's side, and that still holds.
- Whether a distinct panic-mode helper is needed at all (§3's hypothesis).
- The quiet period's N (S5).
- The `-update`/bridge question: **resolved since this plan was written**
  (parser-implementation.md §4.10): the bridge stays as the derivation oracle, and the corpus
  differential is a permanent test. S0 is unchanged by it and still skips derivable
  perturbations, now on cost and division-of-labor grounds rather than dependency avoidance:
  deriving hundreds of thousands of perturbed sentences is Earley work the differential already
  spends once per corpus block, and derivable-input behavior is the corpus tests' job.
