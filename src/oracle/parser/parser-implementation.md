# Parser implementation

The decisions taken before the parser was written, and why. compiler §1.3 and tooling §2 fix
**what** it must produce; this file fixes **how**. Nothing here is a language decision, so nothing
here is a `CHANGES.md` ruling — it sits beside its code as `testdata/golden.md` does.

Fixed elsewhere, and assumed throughout:

- **A lossless CST** from which the exact source bytes are reconstructable, retaining all trivia
  and original spelling; the AST the compiler analyses is a **view** over it, and the CST is the
  shared root (tooling §2). A "now, not later" decision there: a lossy parser cannot be made
  lossless without being rewritten.
- **Error tolerance is a property of the pass, aborting is a property of the driver** (tooling
  §3): the parser always produces a best-effort partial tree, the batch driver discards it at the
  phase boundary, the LSP driver consumes it.
- **The grammar is grammar.md §0**, and the diagnostics are its §11 — an engine of five plus six
  named rules, titles fixed, numbers allocated as checks land (R267).

---

## 1. The tree is kind-tagged, not a struct per construct

One node type carrying a `Kind` tag, rather than 130 typed structs with an interface over them.

**The decisive argument is this repository's own.** The node kinds already exist and are already
pinned: grammar.md §0's nonterminals plus lexer §0's token kinds. A `Kind` enum can be asserted
against §0 **both ways** — every surviving nonterminal has a kind, every kind has a nonterminal —
exactly as `token.Kind` is asserted against lexer §0 and `TestNonterminalCount` already asserts
§0's own arithmetic. A hand-written struct per production cannot be pinned that way: nothing
would catch a production added to §0 with no struct behind it, which is the R232 defect class
one level up.

Three supporting reasons:

- **Error tolerance destroys the guarantee typed structs are bought for.** Their selling point is
  that `fnLit.Body` is a real body. But tooling §3 requires a tree for `const f = fn () =>` with
  nothing after it, so `Body` must be optional — and then so must every field everywhere. The
  types are paid for and the guarantee is exactly the one error tolerance forbids.
- **Everything generic would have to know all 130 types.** The formatter, the LSP's folding,
  selection ranges and node-under-cursor, and this package's own golden renderer all walk the
  tree without caring what is in it.
- **Go has no sum types.** The typed encoding is an interface plus a type switch, with no
  exhaustiveness check — so the safety is nominal. And the cautionary example is the backend
  itself: `go/ast` is typed structs, and comment handling is its most-complained-about corner,
  `go/printer` reattaching comments by position heuristics.

**The cost, accepted:** no static shape. Mitigated by typed accessors over the untyped tree —
written **where the compiler needs them**, not upfront for all 130.

## 2. Trivia are nodes in the tree, not attachments on tokens

Whitespace, comments and the shebang are ordinary children, not leading/trailing baggage carried
by the token beside them.

- **It makes losslessness structural rather than a discipline.** R236 already made trivia emitted
  tokens whose spans tile the source with no gaps; keeping them as nodes carries that property
  into the tree, so "concatenate the leaves and you get the file back" is a one-line invariant and
  the same check the `.lex` goldens already run. Attachment would make losslessness a rule every
  node type has to remember.
- **It defers the attachment question rather than answering it early.** Which node owns a comment
  becomes a *query over the tree* instead of a fact frozen at parse time, so the formatter can
  change its mind without a reparse, and the rules can be written when the formatting rules are
  (tooling §2 defers those deliberately).

**Rejected: Roslyn's leading/trailing attachment.** It answers ownership at parse time, which is
useful when you have already decided the answer. We have not, and this design does not require us
to.

### 2.1 Placement: the builder's rule, and why that closes the question

§4 does most of the work. The parser runs on the **trivia-filtered** stream, because that is what
grammar.md §0 is defined over, so the parser never sees trivia at all; the builder re-inserts it
by walking the full stream. What is left is where trivia goes when an `open` or a `close` falls in
the same gap — given `foo(); // c` then `bar();`, the comment could land before the `close`,
between the two statements, or after the next `open`. One rule settles it:

> **`close` happens before pending trivia is flushed, and `open` is deferred until it has been.**

Both directions push trivia outward, into the innermost node that was *already* open when it
occurred. That yields an invariant worth asserting: **trivia is never the first or last child of
any node except `File`**.

The invariant is the point, not a side effect. If trivia could be a node's first child, that
node's span would start at the preceding comment, and getting a tight span back would need
Roslyn's `Span`/`FullSpan` split — two span accessors on every node, forever. Pushing outward
keeps inner spans tight and leaves the gap covered by the enclosing node, which covers it anyway.

So **attachment as a stored fact is settled**. Attachment as a *semantic* question — which
declaration a comment documents — stays a query over contents and neighbours, which is what
making trivia nodes bought.

### 2.2 The splice pass: where §2.1's rule actually lives

Three stages, not two: **parser → splice → builder**. The parser emits events over the filtered
stream; a small pass fills trivia in; the builder is then uniform, turning open/token/close into a
tree with no idea that trivia is special.

**Token events carry the full-stream index**, not a filtered one. They can: the filtered view is
index-parallel with the full token slice, so each consumed token already knows its real index and
no mapping table is needed.

The pass keeps `next`, the first unemitted full index, and a stack of **held** opens. One rule:

> **An open is held until content arrives, and pending trivia is flushed at the moment it is
> released.** A `close` reaching a still-held open pops it: that node never existed.

Content is a leaf — a real token or a synthesised one — and, at the root, the file's trailing
trivia. Everything else follows from that:

- `token(i)`: release, then emit `token` for every index in `next..i-1`, then `token(i)`; set
  `next = i+1`. The run is trivia by construction — §7.2 skips a token it cannot place *into* an
  `Error` node, never past one — and splice checks it rather than assuming it.
- `open(k)`: hold it.
- `missing(k)`: release, then emit it.
- `close`: pop a held open and emit nothing, or emit the `close`. The root's close flushes what
  remains of the file first, and that trailing trivia is itself content: it releases `File` even
  when the parse put nothing in it, which is what keeps a comment-only file from vanishing.

Releasing flushes **before** emitting the held opens, so the trivia lands in the node enclosing
them — the innermost one already open when it occurred, which is §2.1's rule verbatim. The root is
the exception in the other direction: nothing is open before `File`, so its own open is emitted
first and the file's leading trivia flushes *inside* it, as `File`'s first child. That is the one
place §2.1's invariant permits trivia at an edge, and it is structural rather than carved out.

Trivia needs **no new event kind**: the pass emits ordinary `token` events for trivia indices, and
the builder makes them leaves like anything else. **A synthesised leaf does need one**, and it is
the only other member: §7.2's layer 1 emits a zero-width leaf of the kind it expected (§6.1), and
that cannot be a `token` event because there is no entry in the lexer's stream for it to index. It
carries the kind alone; its position is the builder's cursor, the end of the last leaf emitted.
Where no open intervenes, that puts it before trivia pending at the same moment — and where one
does, the release flushes first and the leaf follows those bytes.

**Why "released by content" rather than "flushed before every open".** The pass first said: flush
pending trivia before each `open`, never at a `close`, both halves pushing trivia outward. That is
correct for every open which produces a node, and §6.1 does not promise one — an `open` followed
immediately by its `close` produces nothing. Flushing on behalf of a node that then vanishes
leaves the trivia as the *enclosing* node's last child, with that node's span widened over bytes
it does not own: §2.1's invariant broken, and the tight span it exists to protect lost. The parse
fuzzer found it in three shapes on its first run. No golden could have, the corpus being
grammar-derived and never opening an empty node. Holding the open moves the decision to the point
where the node is known to survive, and the invariant stops depending on a promise §6.1 can break.

**§6.1's elision therefore lives here**, not in the builder: an empty node never reaches it, and
one that did would be a contract violation rather than something to clean up. The same rule at the
root is "no tree for the empty file" — nothing releases `File`, so nothing is emitted at all.

**Rejected: flushing lazily, at the next token instead of at the open.** It fixes the last-child
half by never committing trivia to a node that vanishes, and breaks the first-child half in the
same motion: the flush would then fire after the next `open`, landing the trivia as that node's
first child. The two halves want the flush on opposite sides of the same event, which is why no
rule keyed to `open` at all can hold both.

**Rejected: repairing it in the builder**, re-parenting trailing trivia when a node closes. A
third of the code, and it leaves the *event stream* still placing trivia wrongly: the invariant
would be true of trees and false of streams, and §4's flattest seam could no longer state it.

**Rejected: the parser emits trivia events.** It would have to *see* trivia, contradicting the
basis of §2.1 — that the parser is the filtered stream, which is what makes it exactly
grammar.md §0. Auto-emitting at `bump()` inside the event emitter does not save it: that fires
*after* the `open`, so trivia lands as a first child, which is precisely what the invariant
forbids.

**Rejected: the builder does it inline.** One fewer concept, and the test seam decides against it:
as a pass, §2.1's rule is the entire content of one function whose test is **events in, events
out**, the flattest comparison available and exactly what §4.2 committed to. Inside the builder it
becomes conditions to reconstruct from reading, tested only through tree shape — and the empty-node
interaction above would have been invisible there.

### 2.3 How the rule is pinned

Neither golden format can see this rule. The tree section drops trivia (`golden.md` §1, and it
should keep doing so — an indented tree stays readable against §0), and no *event* the parser
emits mentions trivia at all. So §2.1 is asserted directly, in the two places the two halves live:

- **Index coverage, on the spliced events.** After splicing, the multiset of token indices is
  exactly `{0..n-1}`, each once, in order. One line, no tree required, and it *is* the
  reconstruction invariant — available a stage earlier than the tree and far easier to diagnose
  when it fails.
- **The structural invariant, on the tree**: trivia is never the first or last child of any node
  except `File`. This is the half index coverage cannot see, because a comment placed in the
  wrong node still preserves order and still reconstructs.

Both run over every golden and over the whole corpus, not over a chosen sample.

## 3. Positions are absolute offsets

Every node stores its own `[offset, end)` in bytes.

- Span queries are O(1) and context-free: a node can say where it is without a path from the
  root, which is what diagnostics, the golden renderer, and every LSP request want.
- The code is markedly simpler, and nothing in it is subtle.

**Rejected: widths plus a cursor — the green/red split (Roslyn, rowan).** Storing a *width*
instead of a position makes a subtree position-independent, which is what allows identical
subtrees to be shared and an edit to reuse most of the previous tree; the "red" layer is a cursor
created on demand that adds parent pointers and absolute offsets as it descends. Roslyn and
rust-analyzer need this because their files are large and the IDE reparses per keystroke.

**Nothing in Luna's specs asks for sub-file incrementality.** The build cache is module-granular
(incremental-compilation-build-cache.md), and a full reparse of one Luna file is microseconds.

**What that forecloses, stated plainly:** cheap edit-time reuse. Retrofitting means touching every
node construction — contained in one package, but real work. The asymmetry that makes this
acceptable is tooling §2's own: *losslessness* is the property that cannot be retrofitted, and it
is being paid for now. Incrementality is not in that category, and buying an option nobody has
asked to exercise is how a frontend gets complicated.

### 3.1 Storage is an arena, not linked nodes

Nodes live in one slice and refer to each other by index. A `NodeID` is an integer.

- **Stable, cheap keys.** §8's typed AST is this tree plus side tables of resolved symbols and
  types, keyed by node. An integer key makes those a slice or a compact map; a pointer key makes
  them a `map[*Node]T`, which is heavier and cannot be written to disk.
- **Trivial serialization**, which the module-granular build cache
  (incremental-compilation-build-cache.md) may well want: an arena is already a flat buffer, and
  a tree of pointers is not.
- **Locality, and no GC pressure** from a few million individually allocated nodes — the ordinary
  reason compilers reach for this.

**The internal indexing is deliberately not fixed here.** Nodes plus a child-index array, or
pre-order storage where a subtree is a contiguous range and each node carries its subtree size,
are both arenas; the choice belongs at the keyboard, not in this file.

**The cost, accepted:** a `NodeID` means nothing without its `*Tree`, so the two travel together.
That is the API's problem to hide — a cursor carrying both reads exactly like a node pointer —
and hiding it is cheap, which is why the cost is acceptable rather than merely tolerated.

**IDs are stable within one parse, not across parses.** §3 reparses whole files, so there is no
edit-to-edit identity to preserve and side tables are per-tree. Anything wanting cross-parse
identity — an LSP holding a symbol across a keystroke — needs its own stable name, not a
`NodeID`.

## 4. The parser emits events; a builder constructs the tree

The parser produces a flat stream — `open(Kind)`, `token`, `close` — and a separate builder turns
it into a tree. (The shape rust-analyzer uses.)

- **The parser reads like §0.** A function per nonterminal that opens, consumes, and closes, with
  no tree-building interleaved.
- **Recovery becomes a stream operation.** "Close everything down to a synchronisation point" is
  something you can do to a stack of open events; doing it to a half-built tree is surgery.
- **It decouples the representation.** §3 could be revisited later without the parser changing at
  all, which is most of what made §3's rejection affordable.
- **It is the better test surface**, which is why it was ruled. An event stream is flat, ordered
  and directly comparable — the builder can be tested against hand-written event sequences with no
  parser, and the parser against expected events with no tree, so a failure names which of the two
  is wrong instead of leaving one diff over a nested structure.

### 4.1 The events are internal

The stream is **not** exported. It exists so the parser can be written and tested as a separate
thing from the builder, and for nothing else.

**No consumer wants it.** Every candidate turns out to want something else: the formatter and the
LSP want the CST, which is already full-fidelity (tooling §2); syntax highlighting runs off the
**lexer** and does today (`internal/highlight`); incremental reparse does not exist (§3);
serialization belongs to the arena (§3.1); lowering starts from the AST (§1.5).

**And exporting it would freeze decisions §10 deliberately leaves open.** Recovery *is* an
event-stream behaviour by §7.2's own design — "close everything down to a synchronisation point"
is a statement about a stack of open events. The quiet period's *N* and the mismatched-bracket
heuristic both change which events are emitted, so a supported stream would make tuning recovery a
breaking change, which is exactly backwards for the two things we said we would tune against
goldens once they exist. A public surface here does not cost nothing; it costs option value on a
decision still in flight.

### 4.2 Events are tested by unit tests, not by goldens

The seam §4 wanted is a **unit-test** seam, and internal is enough for it: hand-written event
sequences drive the builder with no parser, and expected event sequences check the parser with no
tree, both in-package. A failure names which of the two is wrong without either being exported.

**There is no event golden corpus**, and the reason is that events cannot see the half of the
system most in need of pinning:

- **Trivia placement is builder-only and invisible to events.** The parser runs on the
  trivia-filtered stream — that is what makes it exactly grammar.md §0 — so *no event mentions
  trivia at all*. §2.1's whole rule, the subtlest in this document and the one the formatter
  depends on, is executed by the builder while walking the full stream. An event golden could
  not observe it.
- **Node spans are the builder's arithmetic.** Events carry token spans; a node's span is its
  children's extent. An off-by-one there is exactly what a golden is for, and would not appear in
  an event dump.
- **§6.1's zero-width leaves and the no-empty-interior-nodes rule** are builder behaviour too.

There is a real argument the other way, and it loses on a detail worth recording. A flat stream
diffs better: adding a wrapper node re-indents a whole subtree in the tree format but is two lines
in an event stream. Against that — golden.md §3's discipline is that **the diff is read against
grammar.md §0**, which an indented tree supports and a flat open/close stream does not; and the
reindentation only happens when a wrapper is added or removed, which means a grammar change, which
is exactly when you want to look hard. The noise is aligned with the significance.

**A debug dump exists, and is not API**: a `String()` over the event slice, used in test-failure
output and available behind a flag. Readable when you are diagnosing, with no compatibility
promise attached.

One door left open on purpose: **`error_producing/`**. Recovery is an event behaviour, and when
such a case goes wrong the raw open/close sequence may explain it where the flattened tree does
not. Adding an events section to that directory's cases is a contained change, to be made from
real cases rather than guessed at now.

### 4.3 The tree is immutable once built

There is no mutation API. The builder produces a tree and then nothing changes it.

- **compiler §2 parses modules in parallel** and the LSP reads concurrently. An immutable tree
  needs no synchronisation and can be shared by reference across as many readers as there are.
- Annotations do not need mutability: §8's typed AST puts resolved symbols and types in **side
  tables** keyed by `NodeID`, so the analysing phases add information without touching the tree.
- It is cheap to assert now and expensive to reclaim later. One caller mutating in place makes
  the invariant everyone else was relying on unavailable, and nothing about that failure is local.

### 4.4 What `Parse` consumes

**Tokens, and a `*source.File`. It does not lex.**

The driver owns the phase pipeline (compiler §1), and a pass that lexes is a pass that has
absorbed another phase — the batch driver could no longer accumulate `L` codes and abort at the
lex boundary, and the LSP driver could no longer reuse a token stream it already has. Passes are
reusable (tooling §1) precisely because they do one phase each.

The `*source.File` is still required, and not for lexing: grammar.md has **spelling-matched
terminals** — `IDENT("from")`, `IDENT("get")`, `IDENT("type")`, `IDENT("identityEquality")` — so
the parser compares lexeme text and needs `Slice`.

```go
func Parse(f *source.File, tokens []token.Token) (*Tree, []diagnostic.Diagnostic)
```

`tokens` is the **full** stream, trivia included. The parser walks the filtered view of it; §2.2's
splice pass needs the rest.

### 4.5 The filtered view is a rule about the cursor, not a second slice

The parser must never see trivia — that is what makes it exactly grammar.md §0 (§2.1), and splice
panics on an event naming a trivia index. It is made true structurally rather than by discipline:
**the cursor is an index into the full slice that never rests on trivia**, seeded past the file's
leading run and advanced past each token's trailing one. `bump` therefore emits the cursor's own
index, which is what §2.2 means by the view being index-parallel with the full slice: nothing is
mapped, nothing is allocated per parse, and there is one coordinate system — the one every event,
every diagnostic span and every panic message already speaks.

**Rejected: a filtered `[]token.Token` beside the full one**, with a `filtered → full` index table
of the kind `golden.go` builds for the bridge. That table exists there because a *derivation*
numbers tokens in the filtered stream; the parser inherits none of the problem. It would buy O(1)
`nth` and cost an allocation proportional to the file, a second coordinate system in every
signature, and a translation on every event.

**The cost, accepted:** `nth(n)` is a forward scan over the trivia between here and there. The
bound is the trivia run rather than the file, §4.7 bounds the depth at five, and no cache is worth
the invalidation.

Two smaller consequences worth stating because they are load-bearing at call sites. Terminals are
`token.Kind` throughout the cursor, so `p.at(token.KwFn)` reads as §0 writes `KW_FN`, and the one
conversion that matters — `expect`'s synthesised leaf — is a no-op by §5's alignment of the two
ranges. And past the end of the stream `nth` returns `token.Unset`: there is no EOF kind and none
is wanted, since no production names Unset, so every `at` is false there and every production fails
in the ordinary way. "Unexpected end of input" is a §11.2 diagnostic, not a terminal.

### 4.6 Markers: `open`, `mark`/`precede`, `complete` — and no `abandon`

A marker is **an index into the event stream**, which is the flattest thing it could be and is
available only because §4 chose a stream over a tree. Two ways to make one, because §0's
productions come in two shapes:

- **`open(k)`** for a nonterminal whose first symbol commits it — `Block`, `FnLit`, `IfStmt`,
  `Type`, and every production but the tiers. The event is emitted now.
- **`mark()` then `precede(m, k)`** for the precedence tiers, which know their name and not yet
  whether they have a node at all. `mark` emits nothing, so the tier below writes straight into the
  enclosing node; `precede` wraps the run retroactively when the operator fires. That is §5's
  elision written as control flow rather than checked afterwards.

**The kind is given at `open` and `precede`, never at `complete`.** rust-analyzer's shape is the
other one — `start()` emits a placeholder that `complete(kind)` patches — and it does not pay here:
`evOpen` would acquire a transient state naming nothing, which `build` already rejects, so every
reader of a partial stream would have to know that an open may not mean anything yet. What it buys
is naming a node after seeing its children, and no §0 production wants that. A tier knows its name;
it does not know whether it fires.

**There is no `abandon`, and the case for one has no members.** A speculative open either ends up
empty or it does not. Empty, splice already deletes it (§2.2, §6.1) — that is what makes
`open(Prelude)` on a file with no imports free, and it is pinned by the splice fuzzers rather than
by a second implementation of the same rule in the parser. Not empty — the tier that consumed its
operand and then did not fire — is served by `mark`, which never emitted the open there would be to
abandon. Abandoning a *non-empty* open is unwrapping rather than deleting; the stream has no event
for it, and acquiring one means a tombstone kind and a fixup pass, which is the design the paragraph
above declined.

`precede` is an insertion, so it costs the events emitted since the mark — the left operand's
subtree, once, at the moment the operator is seen. Left-associative runs are loops rather than
recursion, so a chain of any length pays it once; only tiers firing inside tiers inside parentheses
make it grow, and the input has to nest to make that happen. rust-analyzer's forward-parent link
buys a real O(1) for a state in the stream and a fourth pass, and that trade is not worth making
before a profile asks. `complete` takes its marker although a close names no node, so that the
parser's stack of open markers can assert the node being closed is the one on top — a misnesting
then panics at the call site that made it rather than in the builder.

### 4.7 Lookahead: one junction ruled, four the grammar does not decide

**Ruled: the prelude junction is a predicate, not a left-factoring.** grammar.md's Flagged list
names `KW_EXPORT? KW_CONST IDENT ASSIGN` needing to see whether `KW_IMPORT` follows, and says it
left-factors cleanly. It does, as a statement about the *grammar*. As a statement about this parser
it costs more than the peek does, so `Prelude`'s loop asks `assignedImportAhead` — at most five
tokens, consuming nothing — and the two productions stay whole:

- **The two shapes are not prefix-identical in the tree.** `PreludeItem` holds a bare `IDENT` where
  `BindingDecl` holds a `Binder` around one, and `KW_IMPORT ImportSpec` where `BindingDecl` holds an
  `Initializer`; `assigned-import-lookahead.parse` prints both. So the factored parser must
  `precede` a `Binder` as well as the item, which is correct only while the decision lands *before*
  `ASSIGN` is consumed and the `IDENT` is still the last event emitted.
- **It puts the seam inside the most-edited production in the file.** `BindingDecl` would no longer
  parse its own beginning, and every other caller of `declaration` would need a second entry point
  or the same split. §4 wants a function per nonterminal that opens, consumes and closes.
- **Its failure mode is worse.** On `export const x =` at end of input the factored parser has
  already committed and must invent a shape; the predicate simply fails, and the input is a
  `BindingDecl` missing its initializer — the more common reading and the better diagnostic.

The peek is a depth, not a buffer: §4.5's `nth` is a scan over a cursor that already exists.

**Three junctions no fixed lookahead decided, and R268–R272 settled all three.** grammar.md used
to say the grammar needs two tokens *in exactly one place*, and that claim was about the one
above. Writing the spine found three more. Every one was **unambiguous** — the Earley recognizer
derived each of the inputs below exactly once, so the corpus gate was never going to find them —
and every one was **undecidable by a recursive-descent parser looking at *k* tokens*.* They were
not the same defect, which is why they got three different answers.

The invariant that made them matter rather than curiosities: what the grammar rejects and what
the parser diagnoses must be the same set (`testdata/golden.md` §0). A parser that resolves a
junction by rule diagnoses inputs §0 derives, and the equality the two-tool corpus exists to buy
is gone. §4.7.2 is where that had already happened.

#### 4.7.1 `Assignment` — an ordinary LL/LR gap, and not a defect

```
Assignment   ::= WordPrefix | AssignTarget AssignOp Assignment
AssignTarget ::= (IDENT | WILDCARD) Postfix* | DestructurePattern
```

Both alternatives begin with `IDENT` or `WILDCARD` and stay identical for as long as the target
runs: `a.b[c](d).e = 1` and `a.b[c](d).e + 1` both derive and differ at the token after the whole
chain, which is unbounded. There is no *k*.

**Decidable, and cheaply.** The prefix language is `(IDENT | WILDCARD) Postfix*` or a bracketed
pattern, and the only unbounded part of it is bracket nesting, so a scan that matches `()[]{}`
recognizes it exactly: consume the head, then loop — `DOT`/`OPT_ACCESS`/`ARROW`/`OPT_PROTO_ACCESS`
take two tokens, `LPAREN` and `LBRACKET` skip to their closer — and report whether an `AssignOp`
follows. It consumes nothing, emits nothing and keeps §7.3's "no backtracking anywhere". About
twenty-five lines, and **exact in both directions**: an `AssignOp` appears in no other production,
so a chain followed by one has no `WordPrefix` derivation; and a scan that mirrors `Postfix` stops
exactly where the target does. `a + b = c` and `&x = 1` are rejected by the grammar and the scan
declines both — it stops at `+` and at `AMP`, neither of which begins a target.

An LR parser needs none of this, which is the whole content of the finding: this is the classic
gap between LL and LR, not a fault in §0. **Nothing changed in grammar.md but the sentence
claiming it does not happen** (R271, Flagged). The cost is a scan bounded by the statement, so a
construct nesting assignments pays it per level — `O(n · depth)` on adversarial input, which is
worth knowing where FuzzParse's per-input budget is concerned and nowhere else.

*Rejected: parse the expression and rename the node* (JavaScript's cover grammar). It looks free
because `_ = x` needs only a wrapper, and breaks on `[a, b] = t`: the expression branch has built
`TableLit → TableEntries → TableEntry` where the target wants
`DestructurePattern → DestrEntries → DestrEntry`. `TableEntry` admits an arbitrary `Expr` key and
value where `DestrEntry` admits a `KeyLit` and a `BindTarget`, so the repair is not a rename but a
re-validation in §1.4 — a second grammar for the same tokens, which is the thing that made ES's
cover grammars famous.

#### 4.7.2 The `{` rule — stated in §0, then made unnecessary

`Block` and `VariantLit` both begin with `LBRACE`, and grammar.md's Flagged list resolves the
collision *once*, after `FAT_ARROW`: "a `{` there always opens a block, so a variant-literal body
is parenthesized". It calls `FnBody ::= Block | Expr` an **ordered choice**, "the only one in this
file".

A CFG has no ordered choice, and the consequence is measurable:

| Input | The recognizer | The rule |
|-|-|-|
| `const m = fn () => {read};` | **derives**, exactly once, as a `VariantLit` | a block, hence an error |
| `_ = match (x) { 1 => {read}, };` | **derives**, exactly once | a block, hence an error |

So §0 accepted two inputs the language rejects, at the site the file flagged, and a parser obeying
the prose would have diagnosed them. **`testdata/golden.md` §0's reject-set invariant was
therefore already false**, and nothing said so because no case in the corpus wrote the
unparenthesized form — every golden used `=> ({read})`, which is the spelling the rule produces.

The statement head was the same collision with no rule at all:

| Input | The recognizer |
|-|-|
| `{}` | derives — a `Block` |
| `{};` | **rejected** — a block takes no `;`, and `{}` is no `VariantLit` |
| `{read};` | derives — a `SimpleStmt` over a `VariantLit` |
| `{read}` | **rejected** — a block needs `read;` |
| `{read}(x);` | derives — the literal, called |

It was decidable by a scan — after `{`, a non-`IDENT` means `Block`, and otherwise a `SEMICOLON` at
brace depth 1 before the matching `}` means `Block`, since every `BlockItem` starting with an
`IDENT` is `SimpleStmt Modifier? SEMICOLON` while a `VariantLit`'s body can hold a `;` only at
depth 2. Fifteen lines and a bracket counter, and **the scan was the wrong answer.**

**First ruled (R268): a `{` opens a block wherever a block may appear** — after `FAT_ARROW` in a
`FnBody` and an `ArmBody`, after `KW_DEFER`, and at the head of a `Statement` — and a variant
literal in any of the four is parenthesized. **R270 is what let §0 say it**: the rule is a
restriction on a nonterminal's first token, which is an intersection with a regular set, so the
metasyntax gained `!TERMINAL`, a zero-width guard, and the grammar stayed context-free.
`FnBody ::= Block | !LBRACE Expr` was the whole of it. That closed the CFG-versus-prose gap rather
than managing it, and it is still what §4.7.3's junction rests on.

**Then ruled again (R272), and this is the one that holds: the syntax changed.** A variant literal
opens `DOT LBRACE` — `.{read}` — so `Block` and `VariantLit` share no first token, `LBRACE` in an
expression position derives nothing, and all four guards were deleted. The parsing arithmetic:
**+4 expect-sites and +4 dot positions** (the `LBRACE` after `DOT` is a required terminal past
position 0, in `VariantLit` and `VariantPattern`) against four guards and one named diagnostic —
§11.2's "variant literal here needs parentheses" no longer names a situation that can occur.

**Why the second ruling, when the first was correct.** Three reasons, and the third is the one
that decided it:

- **The message could not be made good for one shape.** `=> {read}` failed at the `}` and a named
  rule could fire confidently. `=> {circle ['radius' => 5]}` failed at the `=>` **inside the
  payload**, six tokens past the mistake, because `circle [...]` had already committed to a
  subscript — so the diagnostic sat where the information was gone.
- **The rule was positional.** `_ = {read};`, `return {read};`, `f({read})` and `'k' => {read}`
  were all legal while `=> {read}` was not. A rule that depends on where you are rather than what
  you wrote is the shape that generates "why here and not there" indefinitely.
- **It needed an enumerated list.** "Wherever a block may appear" was four places, each with its
  own guard, and a fifth block-bearing form added later would have reintroduced the over-accept by
  omission. `.{}` has no list to maintain.

Verified before adopting, on the grammar built in memory: exhaustive generation from `File` at
four tokens (19,888 sentences with spellings, **0 ambiguous, 0 unrecognized, no truncation**), the
same from `Expr` (308,411), `Statement` (18,988), `Type`, `Pattern` and `Primary`, and 22
hand-written hazards. `x.{read}` does not derive, `Postfix ::= DOT IDENT` wanting an identifier;
`.{read}.field`, `.{read}(x)` and `.{read}[0]` all derive unambiguously, a variant literal being
an ordinary `Primary` with no special-casing anywhere.

**The one cost, and it is lexical rather than grammatical.** `.` gained two maximal-munch
neighbours: `c ?.{on} : .{off}` does not parse (`?.` is `OPT_ACCESS`) and `1...{b}` does not parse
(`...` is `SPREAD`). Both are rejections rather than mis-parses, a space fixes each, and only the
first is plausible to type. grammar.md's Flagged section carries them.

#### 4.7.3 `BindingDecl`'s two forms — the one that cost a design property

The shape R269 retired, which is what the rest of this section is about:

```
BindingDecl ::= … Binder COLON IDENT("type") ASSIGN TypeOnly SEMICOLON
              | … Binder (COLON Type)? ASSIGN Initializer SEMICOLON
TypeOnly    ::= IntersectType (BAR IntersectType)+ | PostfixType (AMP PostfixType)+
              | PrimaryType (BANG | QUESTION)+ | FnType | LPAREN TypeOnly RPAREN
```

`TypeOnly` required **at least one type operator**, and that is what kept the pair unambiguous:
`const t: type = int;` has no operator, so only the second production derived it, and it was a
value binding annotated with a type named `type` rather than an alias. The trick worked. What it
cost is that the discriminator lived in the **right-hand side**, where it can be arbitrarily far
away and arbitrarily deep:

| Input | Derived as | Where the answer was |
|-|-|-|
| `const t: type = int;` | `Initializer` | at the `;` |
| `const t: type = int \| string;` | `TypeOnly` | at the `\|` |
| `const t: type = (a);` | `Initializer` | inside the parens |
| `const t: type = (a\|b);` | `TypeOnly` | inside the parens — **depth 1** |
| `const t: type = enum { a, b };` | `DeclLit` | after the `}` |
| `const t: type = enum { a, b } \| null;` | `TypeOnly` | after the `}` |
| `const t: type = fn (int): bool;` | `TypeOnly`, a `FnType` | at the `;` |
| `const t: type = fn (a): bool => x;` | `Initializer`, a `FnLit` | at the `=>` |

All eight derived exactly once. The last pair is the sharp one: at `fn (` the parser had to begin
either a `TypeList` or a `ParamList`, and learns which at the `=>` or the `;`, past a return
type that is itself unbounded. **No bounded scan decides this**, and the depth-1 case rules out the
cheap approximation of looking for a type operator at depth 0.

Two implementations existed and both were bad. A **token-level `TypeOnly` recognizer** is a mirror
of §0.6 plus `EnumLit` plus skipping interpolation — a second copy of the type grammar that
nothing pins against the first, which is the R232 defect class §1 chose a tagged tree to avoid. Or
a **speculative parse with rollback**, which makes §7.3's "no backtracking is required anywhere"
false — the one design property this junction actually cost.

**And the language's own rule was bounded all along.** type.md §2 (R256) states it outright: the
`: type` annotation "is what makes the right-hand side parse at all", and it "puts the right-hand
side in type position, **decided at one token and before the `=` is even reached**". So §0 did not
implement R256; it implemented a different rule that happened to accept the same inputs. `TypeOnly`
was what the ambiguity gate cost — writing R256's rule as plain BNF makes the two productions
overlap on `const t: type = int;`, because a CFG cannot say "a `Type` other than the bare
identifier `type`".

**Ruled (R269): the annotation decides, and `TypeOnly` is retired.** The discriminator is
`COLON IDENT("type") ASSIGN` — three fixed tokens at the annotation — after which the right-hand
side is a `Type`. R270's guard is what makes the two productions disjoint without a shadow copy of
the type grammar: `(COLON !IDENT("type") Type)?` on the value-binding form. §0 loses a nonterminal
and five alternatives.

Three forms stop deriving, each with a better spelling already in the language: a function literal
under the annotation (`const t: type = fn (a): b => x;` — a literal is not a type, so drop the
annotation), an expression that computes one (`const t: type = comptype x;` — type §2 already said
these need none), and an annotation whose type expression begins with `type`
(`let x: (type | null) = 5;` — parenthesized, the same medicine §4.7.2 takes). The corpus needed no
edit for any of them: all nine `: type =` sites in the specs were already type expressions.

#### 4.7.4 The ternary junction: `?` after an `is`/`as` type, and the first that needs context

The three above were settled by rulings or by predicates over a bounded window. The golden-gap
analysis found a fourth, and it is different in kind: **no token window decides it**, because
the grammar disambiguates by derivation context. Nothing here is a language decision — §0 is
unchanged and was never ambiguous — so this section and Flagged's note are the record, with no
ruling behind them.

After an `is`/`as` type, a `QUESTION` may extend the `PostfixType` or open the enclosing
`Conditional`. The greedy reading was the original code and it was wrong: `_ = x is int ? a : b;`
derives exactly once, as a ternary — `x is int?` followed by `a : b` completes no production —
and the parser rejected it. A reject-set violation invisible to every instrument: eight tokens
sits past the generation ceiling, and the corpus never writes `is T ?`.

Two facts, both probed through the recognizer over the sentence family, shape the fix:

- **One token almost settles it.** What may follow a type in comparison position and what may
  begin a ternary arm are disjoint sets except for `AMP`: an operand after the `?` means the
  ternary, anything else the type. The overlap splits by shape — `x is int ? &y : z` is an arm
  taking a reference, `x is int? & y` an intersection — and a scan of the would-be arm (the
  `assignTargetAhead` shape: head, postfix chain, brackets matched, `use` clause skipped) asks
  whether the ternary's `COLON` follows. `ampArmAhead`, consuming nothing.
- **The window cannot be made enough.** `c ? x is int? & w : y` contains the arm-shaped window
  and reads as the intersection, because the colon it finds is owed to the *enclosing*
  conditional. The CFG decides by whether a `Conditional` may still claim the `?`, which is a
  property of the derivation and of no token span.

So the parser carries the context as one bit, `condLive`: true exactly while a `Conditional`'s
condition is being parsed, cleared in its arms (non-chainability meaning nothing inside them can
claim a `?`), false at every non-expression type root, and re-established by any nested
expression's own conditional — which is what makes `(c ? x is int? & w : y) ? p : q` come out
right at both depths. Where the bit is false the greedy reading is exact and kept; `BANG` never
competes at all, nothing above a comparison consuming one.

**Rejected: deciding from tokens alone** — shown impossible by the middle-arm pair, not merely
awkward. **Rejected: speculative parse with rollback** — §7.3, the same price §4.7.3 declined.
The accepted cost is a field on the parser rather than a parameter, keeping §4.8's uniform
signatures: the first junction whose answer is state, and the field's comment says why.

### 4.8 The nonterminal functions: one file per §0 group, one signature

Nine files named for §0's nine sections — `decl.go`, `stmt.go`, `expr.go`, `primary.go`,
`decllit.go`, `type.go`, `pattern.go`, `literal.go`, `keyword.go` — each opening with the
productions it owns and which of them are pure alternations that never reach a tree. The goldens are
reviewable against §0 (`testdata/golden.md` §1) and so is the code, which is the same principle and
the same payoff: a production added to §0 with no function behind it is visible in a file whose
header lists eighteen names and defines seventeen.

**Every nonterminal function is `func (p *parser) x()`** — no parameters, no return. Nothing needs
one: the tree is built by events rather than returned, and every decision is made from the cursor
rather than from what a callee reported. The two places that looked like exceptions are §4.7's
first two junctions, and both are answered by a predicate over the token stream, which keeps the
uniformity rather than trading it away. A function that acquires a parameter is therefore a signal
worth reading, not a detail.

Four nonterminals in §0.3 and one in §0.9 get **no function at all**: `AssignOp`, `WordOp`,
`CoalesceOp`, `CompOp` and `Keyword` are pure alternations over terminals, so a token-set test
inside the parent is the whole of what they say, and their names reach no tree (§5). `Type` is
spelled `typ` because `type` is a Go keyword — the only §0 name that does not survive
transliteration.

`errorToken` is the one Phase-3-adjacent name declared here, and deliberately: the spine's dispatch
sites need somewhere to send a token they cannot place, and §6.4's progress guarantee — every error
path consumes at least one real token — has to live in one place rather than in each group that
invents its own. Layers 2 to 4 are still Phase 3's, and nothing in the signature anticipates them.

### 4.9 Flagged: the tier count is sixteen, and five files say thirteen

`golden.md` §2 lists **sixteen** expression tiers and is the list the elision rule is computed
against; `golden.md` §4 says thirteen four sections later. The disagreement is older than either
file and is not golden.md's to settle, so it is recorded rather than fixed:

| Site | Says |
|-|-|
| `associativity.md` §1 | thirteen numbered tiers — 1, 1a, 2 … 13, which is **fourteen rows** |
| `associativity.md` intro | "thirteen expression nonterminals" |
| `grammar.md` §0.3 heading | "thirteen tiers, loosest first" |
| `grammar.md` §4 | "thirteen tiers, thirteen nonterminals" |
| `golden.md` §2 | the sixteen, listed |
| `golden.md` §4 | "the thirteen expression tiers" |
| `internal/ebnf` | three comments carrying the same number |

What the numbers are counting is not the same thing. `associativity.md` numbers **operator tiers**
and has fourteen rows under thirteen numbers, `1a` being unnumbered. `grammar.md` §0.3 stratifies
those into **fifteen nonterminals**, and `Primary` in §0.4 is the sixteenth the elision list needs,
`Expr` being an entry alias with no operator of its own. So "thirteen nonterminals" is wrong under
every reading, and "thirteen tiers" is defensible only as a reference to a numbering two files away.

The parser is written against **sixteen**, since that is the set that elides. Correcting the corpus
is a sweep over five files and a `CHANGES.md` ruling, and it is not this file's to make.

### 4.10 The derivation oracle: `golden_bridge.go` stays, and its deletion is retired

The bridge was step-4 scaffolding (§10), written so the tree machinery could be exercised against
the goldens before any parser existed, and scheduled for deletion once the parser emitted its own
events. The parser landed, every golden passes against it, and the file stays anyway: two of its
jobs have no replacement, and a third was worth adding.

- **`-update` regenerates a clean tree section from grammar.md**, which is the only provenance
  `testdata/golden.md` §3 permits — a regenerate flag is blessed exactly when the diff is read
  against §0, and only a derivation gives §0 the pen.
- **`TestGoldens` pins every clean golden from two independent directions**, the derivation's
  tree and the parser's against the committed section, so a grammar change that moves a tree
  fails naming the side that moved. This is what keeps "the trees were derived from §0" a
  checked invariant rather than a remembered provenance: the phase-2 constraint "do not edit a
  golden to make the parser pass" is machine-enforced only while this comparison runs.
- **The corpus differential** (`TestSpecCorpusDifferential`): the oracle's tree against the
  parser's, byte for byte, over every derivable spec block. The goldens pin chosen shapes with
  committed expectations; this pins every block with none, so a future spec example is full-tree
  coverage for free.

**Rejected: `-update` regenerates from the parser.** golden.md §3's whole discipline: the tree
sections are the parser's *target*, and committing the output of the thing under test as its own
expectation asserts only that it still does what it did first, bugs included.

**Rejected: `-update` goes and the trees are only hand-edited.** It forfeits the machine check
above for no principle gained, and it mistakes a local rule for a general one. `error_producing/`
is hand-written because a rejected input *has no derivation*, so its partial tree is this
parser's own design with no external oracle behind it. Derivable inputs have one, and throwing
it away is strictly losing information. The provenance split between the two directories is
principled, not provisional.

The apparent hazard — the bridge's elision tables are a second copy of golden.md §2's rules, the
R232 class — is answered by the pins themselves: the oracle's reading and the parser's are
compared against each other on every run, over the goldens and the whole corpus, so the two
cannot drift silently. Two *independent* readings of one spec is the property the two-tool
corpus exists to buy; the bridge is the second reader.

## 5. The `Kind` enum: what never survives into a tree is not a kind

**What never survives is exactly the pure alternations** — a nonterminal whose every production is
a single symbol the desugar did not mint, so it always passes through with one child and always
collapses (`testdata/golden.md` §2; the set is computed by `ebnf.PureAlternations`, not listed, so
a new operator class joins by being written into §0). There are **25** of §0's 130:

```
ArmBody AssignOp BindTarget BindingKw BlockItem BytesLit CmdPiece CoalesceOp
CompOp CompoundStmt DeclLit DqPiece Expr FnBody IntLit Keyword Literal MatchKw
PathSegment Pattern RegexPiece TopLevelItem Type VariantPayload WordOp
```

**`Prelude` was the twenty-sixth until a tree was built from the goldens.** `Prelude ::=
PreludeItem*` has one symbol on its right, but the *desugar* put it there: `*` becomes an `LHS·n`
helper, so that one symbol stands for any number of children and a three-import file yields three
of them. The corpus had shown it all along — `import-forms.parse` prints a `Prelude` line over
three `PreludeItem`s — while this section said the name never reaches a tree, and nothing caught
the disagreement because the golden renderer printed derivation names and needed no `Kind` behind
them. Building the tree needed one and the pin refused to supply it, which is Phase 1's version
of the R253 pattern: the reading was wrong and only the writing could say so.
`ebnf.PureAlternations` now excludes a production whose single symbol is synthetic, which is the
property its callers actually read the set for — not "one symbol" but "one child".

**`Type` is the one that stays anyway.** It is a pure alternation by shape (`FnType | UnionType`)
and the one place that is wrong: eliding it leaves a bare `IDENT` indistinguishable from an
expression's, which is the distinction R256 exists to make. So **24 drop, and 106 node kinds come
from §0**.

**The precedence tiers stay, and this corrects the ruling as it was put.** They collapse only when
they pass through with a *single* child; they survive whenever they fire — `a + b` is an
`Additive`, `x is T` a `Comparison`, `a ? b : c` a `Conditional`, and the goldens show all three.
Of the 23 tiers only `Expr` and `Pattern` never survive, and both are pure alternations, so the
one rule already catches them. A tree that could not name `Additive` could not represent `a + b`.

**One kind space, not two.** Leaves carry token kinds and interior nodes carry node kinds, and a
homogeneous tree wants one tag: `Kind`'s low range mirrors `token.Kind`'s 134 values so that
converting a token's kind is a no-op, and its high range holds the 106. It should be `uint16`
rather than `uint8` — 240 allocated leaves 15 spare, which is not room to work in.

**There is exactly one parser-only kind, `Error`** — §6 has the reasoning, and the short version
is that a missing token reuses the kind it was missing.

**The pin.** The enum is asserted against §0 in both directions, the same shape as the lexer's
inventory pin: every surviving nonterminal has a kind, every node kind has a surviving
nonterminal. That assertion is the whole reason §1 chose a tag over a type.

**The constants are hand-written, not generated**, and the pin is what makes that safe. It
follows `token.Kind`'s own precedent — a written table checked against the spec — and it keeps
this repository's rule that **the diff is the review surface**: 105 generated constants are a
file nobody reads, where 105 written ones are a file somebody reviewed once against §0. The
typing is the cost and the pin removes the risk, which is the trade the lexer already made.

One alignment the pin must also cover: §5's single kind space only works if `Kind`'s low range
holds the *same numeric values* as `token.Kind`, so that `Kind(tk.Kind)` is a conversion and not
a translation. A test asserts that for every `token.All()`, not merely that both enums have 134
entries.

---

## 6. How a damaged tree is represented

There are **two** failures, not one, and they differ on whether bytes exist:

- **Absence** — a required token is not there. `const f = fn () =>` with nothing after it. There
  is nothing to cover, so a zero-width node is the only honest span.
- **Excess** — the input carries tokens the grammar cannot place. `let x = 1 @@@ ;`. Those bytes
  exist, and if they are not leaves somewhere then reconstruction fails and §2's losslessness is
  gone. So this node has **positive** width and wraps the skipped tokens.

Both are needed. Zero-width alone cannot represent garbage; error nodes alone cannot represent a
missing `;`.

### 6.1 Absence: the expected kind, at zero width

**A missing token is a leaf of the kind that was expected, with width zero** — not a distinct
`Missing` kind. A missing terminator *is* a `SEMICOLON` leaf of width 0, so an accessor looking
for a `SEMICOLON` child finds one and the tree keeps the shape it would have had. That is what
leaves `Error` as the only new kind in §5.

Width alone distinguishes a synthesised leaf from a real one, on one condition, which is therefore
a rule: **no empty interior node reaches the tree** — an `open` immediately followed by its
`close` produces nothing. This costs nothing, because it is the same rule the golden renderer
already applies to absent optionals; but it has to be stated, or a zero-width `Prelude` becomes
indistinguishable from a missing token.

**§2.2 is where it happens.** Splice holds an open until content arrives, so an empty one is
dropped before the builder is reached — which is what keeps §2.1's placement rule from committing
trivia to a node that never existed. For the builder the rule is therefore a *precondition*: an
empty node arriving there is a violation to reject, not a mess to tidy.

Where the absence is a *construct* rather than a token — `let x = ;`, where §11.2's "expected a
construct" fires and no single terminal was wanted — the marker is a zero-width `Error` at the
insertion point.

**A node holding only that marker survives, at zero width**, and the rule above is why rather
than an exception to it. The deletion is of nodes with *no* children, and a node whose one child
was synthesised has one: `let x = ;` yields an `Initializer` of width zero over a zero-width
`Error`, between the `=` and the `;`. Nothing is ambiguous by then — the ambiguity the rule
guards against is between a synthesised leaf and an empty node, and an empty node is already
gone — and what is left is a distinction worth keeping: a node the parser *reached* and found
nothing to put in is not a node it never reached. §6.2's width still says everything a consumer
acts on.

**The rule has no exception, and the root is where that shows.** A file of zero bytes lexes to no
tokens, so nothing ever releases `File`; not one event is emitted and `Parse` returns **no tree**.
That is the honest answer rather than a corner to be carved out: a tree exists so the source can
be reconstructed from it, and no tree reconstructs the empty string exactly. Nothing goes with it
— the file name belongs to the `*source.File` the caller is already holding.

The condition is an *iff*, which is what makes it safe to rely on. Tokens tile the source (R236,
R242), so a file with any bytes in it has at least one token, and §2.3's index coverage puts
every token in the tree as a leaf: **`File` is empty exactly when the file is.** A file of only
whitespace or comments still parses — trailing trivia is content, so it releases `File` and
becomes its children — so the case this deletes is precisely the empty one, and `nil` from
`Parse` has one meaning rather than two.

### 6.2 `Error`'s width is the classification

One kind, two shapes, and the shape is the distinction anything downstream acts on:

| Width | Means |
|-|-|
| `0` | something should be here |
| `n` | this should not be here |

That is enough for the compiler to treat "a subtree missing a piece" differently from "a subtree
with tokens nobody could place", which is the only classification a consumer has asked for.

### 6.3 One `Error` kind, not one per diagnostic

Splitting `Error` into the five engine diagnostics, or the six named rules, of grammar.md §11.2
was considered and rejected.

**It would put a second, unpinned copy of §11.2 in the `Kind` enum.** The diagnostic already
carries the code, the title, the primary span and the secondaries; encoding the class in the kind
as well gives two sources of truth for one taxonomy with nothing holding them together — the R232
defect class exactly. And it is worse than an ordinary duplication here, because the two halves
would be pinned against *different* tables: §1 chose a tag over a type so that `Kind` could be
asserted against grammar.md §0 both ways, and error kinds are already the single exception. One
exception is a footnote. Eleven of them is a second vocabulary inside the pinned one, checkable
only against §11.2 — a table R267 deliberately left provisional, with numbers allocated as the
parser raises them. Baking in a taxonomy that was ruled not to be frozen freezes it.

**The six named rules would produce no distinct shape anyway.** `let x = 5 if (c);` does not
derive, because a `Declaration` has no `Modifier` slot — only `Statement` does — so the parser
meets it as "expected `;`, found `if`". The named diagnostic comes from *recognising the
situation* and choosing a better message; the tree is a `BindingDecl` with a zero-width
`SEMICOLON` either way. The six differ in message selection, which is parser behaviour, not in
representation.

**And the redundancy would show up in the artifact where it matters.** A golden's third section
already lists the diagnostics, so naming the class in the tree section too states the taxonomy
twice in one file with nothing checking that the two agree.

Prior art points the same way: rust-analyzer has a single `ERROR`; Roslyn keeps the taxonomy
wholly in the diagnostic; tree-sitter's `ERROR`/`MISSING` split is **excess versus absence** —
§6.2's axis — and not a classification of causes.

**If a consumer ever needs the class from the tree**, the answer is a *field* holding the
diagnostic code, not a kind: the same value the diagnostic carries rather than a parallel encoding
of it, addable without touching any existing kind. Not now — correlating by span is free and
nothing is asking.

### 6.4 Costs accepted

- **Node-under-cursor is ambiguous at a zero-width node**, which sits inside everything at that
  offset. The LSP needs a tie-break rule.
- **The tiling invariant restates as "concatenate the *non-empty* leaves."** Still one line.
- **A missing token's diagnostic needs a real primary span.** compiler §3.1 mandates exactly one
  and a zero-length caret renders as nothing, so the convention — the end of the previous token,
  or the start of the next — belongs to the diagnostic layer, not the tree.
- **The classic loop hazard**: recovery that synthesises a missing token and retries can spin. The
  guard is that every error consumes at least one real token.

### 6.5 Lexical errors are excess, and are never reported twice

The parser **runs even when lexing produced diagnostics** — tooling §3's error tolerance is a
property of the pass, and the LSP driver never aborts.

`token.Invalid` is a real kind in the lexer's `Error` category, and **no production names it**, so
it can never be scanned. It is therefore always *excess* in §6's sense: §7.2's layer 2 finds no
ancestor that accepts it and falls to "consume one token into an `Error` and retry", which is the
minimal-damage path rather than a concession.

**An `INVALID` token gets no `P` code.** The lexer already raised an `L` for it, and reporting
again is §7.6's double-report across a phase boundary. One conditional, and the kind of rule that
is forgotten exactly once and then reports every bad byte twice.

The cost of all this is bounded in a way worth knowing: **the batch driver never reaches the
parser with lexical errors at all**, since compiler §3 aborts at the phase boundary. Only the LSP
gets here, and there a mostly-`Error` tree is the desired outcome — the valid parts still parse.

### 6.6 The format already carries both

No change is needed to `testdata/golden.md`: a missing terminator renders `SEMICOLON 18..18 ""`
and skipped garbage renders `Error 12..15` with its tokens beneath, both inside the existing three
sections. `error_producing/` becomes writable as soon as the synchronisation points are chosen.

---

## 7. Recovery: synchronisation and cascade

§6 says what a damaged tree *looks* like. This says how it comes to be.

Everything hard here follows from one fact: at the moment of an error the parser is inside a
stack of half-open constructs, and it does not know which of them the author meant to close. In
`const f = fn (a, b => a;` the missing `)` is met while `ParamList`, `FnLit`, `BindingDecl`,
`Declaration` and `File` are all open, and the right answer is to close exactly one. Close too
few and the parse never recovers; close too many and a single mistake swallows the file.

### 7.1 What grammar.md gives us for free

- **`;` terminates almost everything, at every nesting level** — `Statement`, `BindingDecl`,
  `DeferStmt`, `ErrorField`, `MemberDecl`. One anchor works inside a `proto` block, inside an
  `error` declaration, and at file level alike.
- **`}` closes the rest** — `CompoundStmt` and `TestDecl` end there rather than in `;`.
- **Brackets nest**, and can be matched in one linear pass over the tokens.
- **No semicolon insertion, no significant whitespace, and no multi-line command literals**
  (R244), so there are no layout ambiguities to reason about.

One caveat, from §9: a bare `Statement` derives at top level, so the file-level FIRST set is not
merely the declaration keywords. Privileging `import` / `export` / `const` / `let` / `var` /
`test` / `#[` as anchors is a heuristic about real files, not a fact about the grammar, and
should be commented as such where it is written.

### 7.2 The strategy, in four layers

1. **At an expect-site, synthesise.** The parser knows exactly one terminal is required — this is
   §11.1's 274 committed expect-sites — so it emits a zero-width leaf of that kind (§6.1),
   reports a *missing token*, and continues. No search, no heuristic, no frontier computation:
   the call site already holds the answer.
2. **At a recursion site, do not guess.** Nothing single is expected there, and §11.1 measured
   those frontiers at 26–84 tokens wide. Close to the **nearest ancestor that accepts the current
   token**; if no ancestor does, consume one token into an `Error` node and retry.
3. **Bracket scaffold bounds both.** A linear pre-pass matches `()[]{}` over the token stream, and
   recovery may never skip past the closer of the innermost open bracket — so damage inside a
   nested construct stays inside it.
4. **Panic mode is the floor, never the first resort**: skip to `;`, `}`, or a declaration
   keyword, and pop to a frame that accepts it.

### 7.3 Why this is the good outcome at the cheap price

This is local repair's *result* — "missing `)`" rather than "unexpected `=>`", with the insertion
point a code action needs — obtained without local repair's *search*. Burke–Fisher style recovery
tries deleting, inserting and replacing at the error point and keeps whichever advances furthest;
it gets good messages by guessing well. We do not have to guess, because §11.1's measurement
found the line: **the 274 expect-sites are exactly where the repair is unambiguous, and the 429
recursion sites are exactly where guessing would be reckless.** The grammar hands over the safe
repairs and we decline the rest.

The consequence worth stating: **no backtracking is required anywhere.** Layer 1 synthesises
without lookahead, layers 2–4 only ever close frames or consume tokens. The parser stays single
pass over the token stream, which was not the reason for §4's event stream but does mean its
rewind capability goes unused rather than load-bearing.

### 7.4 Rejected

- **Error productions in the grammar.** Structurally foreclosed, not merely disliked: grammar.md
  is the authority and `internal/ebnf` reads it, so a production admitting a mistake would make
  the grammar *derive* invalid programs — breaking the reject-set invariant the parse goldens
  rest on (`testdata/golden.md` §0).
- **Panic mode as the primary mechanism.** Fifty lines and entirely predictable, but it discards
  everything between the error and the anchor: the example above loses the whole signature, and
  every message stays at "unexpected token".
- **Full local-repair search.** Bought nothing over layer 1 for the cases that matter, and its
  furthest-advance heuristic is a source of confidently wrong suggestions.

### 7.5 Structural cascade: minimal

**Synthesise only at expect-sites recovery actually reached.** Nodes may lack children, and that
is the tree telling the truth about the file.

**Rejected: liberal synthesis (Roslyn's).** Filling in every missing child keeps each node
shape-complete, which sounds like it makes accessors total — but §1 already established that error
tolerance forces every accessor to handle absence anyway. So liberal synthesis buys a totality
that was never available, and pays for it in structure the file does not have: an LSP that
cheerfully shows a `;` nobody wrote.

### 7.6 Diagnostic cascade: one rule now, the rest tuned later

One real mistake tends to produce a storm as everything downstream misparses. **Ruled now, being
the cheapest and safest: never report two errors at the same token position.** It kills most
storms and cannot suppress a genuine second finding, since two findings at one token are one
finding twice.

Three further devices are available and deliberately not chosen yet — a quiet period of *N*
tokens after an error, suppression inside an already-errored subtree until the next sync point,
and a per-file cap with a "too many errors" tail. The tension that makes them a later decision:
the LSP genuinely wants several *independent* errors, because a file mid-edit has more than one,
so a quiet period trades real second findings for calm and its *N* should be tuned against the
`error_producing/` goldens rather than picked now.

### 7.7 How we will know it works

Recovery is usually judged by feel. It does not have to be here.

- **The `error_producing/` goldens** pin partial trees exactly, so a change in recovery is a
  reviewable diff rather than an impression.
- **Perturbation, mechanically.** `ebnf.Enumerate` already produces every sentence the grammar
  derives up to a length. Delete, insert or replace one token in each and assert two things: the
  parser reports **exactly one** error, and its tree still covers most of the input. That is a
  quantitative recovery metric over hundreds of thousands of cases, built from machinery that
  exists. It is the harness to build early — it turns "is our recovery good" into a number that
  moves when the sync sets change.
- **The reject-set invariant** (`testdata/golden.md` §0): what the parser diagnoses and what the
  grammar rejects are the same set.


### 7.8 Panics are input-independent, and the driver is where one becomes a diagnostic

**There is no strict-mode/tolerant-mode axis**, and the temptation to build one is what this
section exists to head off. Three different things can go wrong, and two of the three already have
homes:

| Cause | Decided by | Mechanism |
|-|-|-|
| The input is malformed | the pass | a `P` diagnostic and a partial tree. Never a panic, never a mode. |
| Whether malformed input stops the build | the **driver** | batch aborts at the phase boundary, the LSP consumes the partial result (tooling §3) |
| **The parser is wrong** | the parser | a panic — compiler §3.1's `I`, "an invariant violated" |

The middle row is why "a strict parser for production" is not wanted: production wants an *abort*,
which the batch driver already performs, and an abort carrying a code and a span is strictly better
than a panic carrying neither. A second, non-recovering parser would buy nothing and cost
everything.

> **The rule: no input reaches a panic.** Every panic in this package is a statement about the
> parser's own code, so a user's file can never trigger one.

**Where the risk actually is.** `complete`'s marker check and `precede`'s precondition are
input-independent on their face — only a mis-written nonterminal function reaches them. Splice's
four preconditions and the builder's are not: they are checked against the **event stream**, and
recovery is what shapes that stream on damaged input. A recovery bug that only appears on
`let x = ;;;}}}` would panic in `splice`, in production, on a user's file. So the four are made
**structural rather than checked** — the assertion stays, and nothing can reach it:

1. **Ascending, never trivia** — the cursor's own invariant (§4.5). `pos` only advances and never
   rests on trivia, and `bump` emits `pos`.
2. **Coverage** — `bump` is the only way past a token, and it always emits. Recovery's "skip to a
   synchronisation point" is therefore a run of `bump`s *inside* an `Error` node, and coverage
   follows from the API rather than from care. The residual hole is a nonterminal assigning `pos`
   directly, and §2.3's index-coverage assertion is what closes it.
3. **Balance** — recovery is expressed as **pop to a depth**, not as "close some nodes", so it
   calls `complete` per frame and the stream balances by construction. This is what §4 meant by
   recovery being a stream operation: it is a *stack* operation, and stacks do not unbalance.
4. **Progress** — every error path consumes at least one real token (§6.4). That is the loop's
   property, not any single function's.

**Three cursor contracts follow from (4), and each is a panic.** `bump` at end of input panics:
there is no token to consume, so layer 2's "consume one token into an `Error`" is not available
there and the only move at the end is to unwind, which means a recovery loop wants `atEnd` in its
condition. The alternative — a `bump` that no-ops at the end — is the worst option available,
because it turns a recovery bug into a **spin**, and a hang is a worse failure for a language
server than a crash. `nth` with a negative offset panics, and so does `at(token.Unset)`: nothing
in §0 asks either question, so asking is a bug rather than a query.

**The fuzzer is what makes the rule credible rather than hopeful.** Arbitrary bytes drive recovery
into states no corpus contains, so an invariant that is only *conventionally* structural is found
by `FuzzParse` — before a user finds it. §7.7's perturbation harness is the same instrument aimed
at the same property from the other side.

**Every one of them is written `panic(diagnostic.Bugf(…))`**, which keeps the format template a
crash report groups on — the one part that cannot be added at the recover, since rendering
happens where the panic is written. `oracle/diagnostic/panic_test.go` enforces the spelling over the whole
oracle rather than by memory, and its count of remaining `is unimplemented` sentinels is this
phase's progress bar.

**And the net is at the driver, not here.** A panic that escapes anyway is converted to an `I`
diagnostic by whichever driver is running — the LSP survives it, the batch compiler aborts on it
(`oracle/driver/driver-implementation.md`). Putting the `recover` in `Parse` instead would be
worse at both ends: the fuzzer would stop seeing bugs, and a corrupt tree would be handed
downstream. Tests and fuzzers call `Parse` directly, so panics stay loud exactly where they are
wanted.

*(One legitimate use of panic-as-control-flow is left open and is not this: a deliberate
**bailout** for §7.6's per-file error cap, recovered in `Parse` by designated type, which is what
`go/parser` does for the same purpose. It arrives if that cap is ever wanted, and it is
distinguishable from an invariant violation by its own type.)*

---

## 8. The AST view is an API, not a second tree

> **The AST view is the CST traversed with trivia skipped.** It is not a transformation and there
> is no second tree. §1.4's *typed* AST is this same tree plus side tables of resolved symbols and
> types, keyed by `NodeID` (§3.1).

### 8.1 Why the gap is one category wide

A CST normally carries four things a compiler does not want. Three of them are never built here,
so the view has almost nothing to do:

| Normally present | Our status |
|-|-|
| Trivia | present (§2) — **the only remainder** |
| Unit-cascade wrappers (`Expr → Assignment → … → Primary`) | never built: §5 made pure alternations non-kinds, and a tier is opened only when it fires |
| Desugar artifacts (`LHS·n`) | never built: the parser loops where the EBNF→BNF rewrite nests |
| Empty optionals | never built (§6.1) |

A consequence worth having: the parse goldens' tree section is **literally the compiler's view**,
so one corpus tests both consumers.

### 8.2 Trivia only — punctuation cannot be filtered, and §5 is why

"Trivia and punctuation" is the intuitive filter and it is wrong here. Because §5 elided all 26
pure alternations, the **operator tokens became the sole carriers of their distinctions**:

- `=` / `+=` / `??=` — `AssignOp` is gone, the token is the operator
- `match` / `match!` — likewise `MatchKw`
- `.` / `?.` / `->` / `?->` — four access forms, one `Postfix` kind, told apart only by the
  leading token
- `!` / `-` / `@` / `@@` in a prefix; `..` / `..<`; `!` / `?` on a `PostfixType`

Filter punctuation and the tree stops meaning anything. Two decisions interacting: §5 bought a
smaller enum by making punctuation load-bearing, and this is the bill.

### 8.3 Two rules that keep the view honest

- **Error nodes and zero-width missing tokens stay visible.** §1.4 needs to know a subtree is
  damaged so it can skip semantic checks on it rather than emit a cascade of `S` diagnostics —
  §7.6's instinct, one phase up.
- **The view never filters by importance.** Trivia is the only category with a definition;
  everything else is a judgement, and judgements drift. Mechanical and total, or not a view.

### 8.4 Rejected

- **A second tree built by a lowering pass.** The compiler's structure could then be exactly what
  it needs and desugaring could be baked in — control-flow §5's postfix forms are an *exact*
  desugar (R46), so an AST collapsing them would be faithful. But it costs two structures, an
  invariant between them, and a span mapping on every diagnostic; and the desugaring argument is
  answered elsewhere: **compiler §1.5 already exists to lower to IR**, which is where desugaring
  belongs. Doing it at parse time would cost the CST its fidelity and the formatter its job.
- **A projection** — AST nodes each holding a CST reference. The second tree's cost plus an
  indirection, and it only pays when the AST's *shape* differs from the CST's. Ours does not.
- **No view at all**, each pass walking the CST directly. That is this design without the
  discipline: every pass reinvents "skip trivia" slightly differently.

---

## 9. Sugar is normalized by accessors, never by rewriting

Luna has a good deal of syntactic sugar — postfix modifiers, `T?`, `T!`, compound assignment,
UFCS, `else if`, multi-clause `where`. The parser collapses **none** of it.

> **The frontend keeps the syntax the user wrote, through §1.4.** Sugar is normalized by
> *accessors*, never by rewriting the tree. **§1.5 is where sugar dies** — after the last
> user-facing diagnostic has been issued.

### 9.1 Why the parser cannot do it

tooling §2 requires the CST to be full-fidelity: *the exact source bytes are reconstructable*.
Collapse `x = 5 if (c);` into `if (c) { x = 5; }` and that is gone — and since the formatter reads
the CST, it would rewrite every postfix form into a block form. That is not a formatter, it is a
rewriter.

So desugaring needs a **second structure**, which is §8's rejected option A, rejected for exactly
this reason: **compiler §1.5 already exists to lower to IR**.

One precision, because the spec sentence reads like an instruction and is not one. Control-flow §5
says the postfix form **is** an exact desugar (R46) and that "everything follows from that
identity rather than from new rules". That fixes the **meaning**, not the mechanism — the identity
holds whether or not any tree is transformed.

### 9.2 Three cases that break rather than merely cost fidelity

- **Compound assignment cannot be desugared naively.** Associativity §1: `a op= b` is
  `a = a op b` *with the target evaluated once*, so `t[f()] += 1` calls `f` once. A tree-level
  rewrite has to introduce a temporary, and the AST then holds **nodes with no source behind
  them** — §7.5's phantom structure arriving through a different door, with every diagnostic on
  one having to point somewhere plausible.
- **UFCS cannot happen in the parser at all.** `x.map(f)` → `map(x, f)` requires knowing whether
  `map` is a free function or `x.map` is an element access holding one. That is symbol knowledge,
  which grammar.md §9's table exists to keep out of the grammar. §1.4 at the earliest.
- **`T?` → `T | null` costs diagnostics measurably.** "expected `int | null`, got `string`" where
  the author wrote `int?` is worse, and recovering the spelling for the message means keeping it
  anyway.

### 9.3 The benefit is real; accessors deliver it without the cost

The honest argument *for* desugaring is uniformity: a check written once against the collapsed
form cannot diverge between spellings, so you never get the block form reporting well and the
postfix form reporting badly.

That is obtainable from a **normalized accessor** rather than a normalized tree —

```go
// one accessor, both shapes
func IfLike(t *Tree, n NodeID) (cond, body, els NodeID, ok bool)
```

— answered by both `IfStmt` and a `Statement` carrying an `if` `Modifier`, with the checker
written once. It is precisely §8's "typed accessors written where the compiler needs them", so the
mechanism is already chosen: no second tree, no spanless nodes, and the formatter keeps its job.

### 9.4 The principle, and an honest concession

**Desugar only after you have said everything you need to say about the original syntax.** `S`
codes are the last thing a user reads about their own code and they belong to §1.4; lowering
belongs to §1.5. The phase boundary is already in the right place.

The concession: the *diagnostic* cost of desugaring in the frontend would be small — mostly
`T?`-shaped renaming, not lost information. What decides this is not diagnostics. It is that
desugaring reintroduces the second tree §8 spent a decision eliminating, and takes the formatter
with it.

---

## 10. Implementation order

Not a design decision — a sequence chosen so that **each step has a test before the next one
starts**, and so that the API is judged by a real caller before the parser exists.

1. **`Kind`, and its two pins.** Hand-written constants (§5), then the assertions: every surviving
   §0 nonterminal has a kind and the reverse, and `Kind(k)` matches numerically for every
   `token.All()`. Both are real tests that pass before any tree exists — lexer-testing-plan §1's
   "inventory pin, build first", and the cheapest first signal available here.
2. **The arena and the navigation API** (§3.1): `Tree`, `NodeID`, children, spans, kind, immutable
   once built (§4.3).
3. **Events, splice and builder** (§4, §2.2), events unexported. Unit-tested against hand-written
   sequences (§4.2), and §2.3's index-coverage assertion lands here.
4. **Port `golden_render.go` onto the new tree.** The first real caller, and the step that makes
   this a plan rather than a hope: it exercises kinds, traversal, spans and leaf text against
   **thirty goldens that already exist**, so the API is tried by use rather than by inspection.
   The goldens stop testing only the grammar and start testing the tree too. (The plan to then
   drop `internal/ebnf` from the package was retired by §4.10: the bridge stays, as the
   derivation oracle.)
5. **The parser proper**, a production group at a time, goldens going green as they go.
6. **Recovery** (§7), and with it `error_producing/` and the perturbation harness (§7.7) — the
   thing that turns recovery quality from a judgement into a number.

## 11. Still open

- **The quiet period's *N*** (§7.6), and whether the other two cascade suppressors are wanted at
  all. Tuned against the `error_producing/` goldens once they exist, not chosen now.
- **The mismatched-bracket heuristic** (§7.2 layer 3). The scaffold is well defined when brackets
  nest; what it should do with `([)]` is not, and the answer wants real cases.
- **Whether the assignment scan and §7.2 layer 3's bracket scaffold are one thing** — see below;
  §4.7.1's and §4.7.4's junctions are the ones that stay parser problems, both recorded in
  grammar.md's Flagged section rather than changing §0.
- **Whether the assignment junction's scan and §7.2 layer 3's bracket scaffold are one thing.**
  Both are a linear pass matching `()[]{}` over the token stream, and the second does not exist
  yet. Deciding now would be designing recovery from the expression grammar's side.
