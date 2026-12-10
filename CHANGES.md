# Changes: capability model, capture model, bare `fn`, and consistency sweep

Four rulings, applied across the corpus. Every edit below traces to one of them.

**R1 — Capabilities live on the value; capability-holding function values are
second-class.** A function value's capability set is fixed at its creation site
(literal's `use` clause ∪ callees' requirements), checked there against the enclosing
scope, and the value can then never be aliased, passed, stored, or returned, only
called directly by its declared name or spawned. All violations are compile errors at
the offending assignment or call (not panics: a capful value never reaches a slot, so
no dynamic case exists). Consequence: every function value in any function-typed slot
is capability-free by construction; indirect calls need no capability reasoning;
capability inference stays one-pass and exact. Principle recorded in functions §3/§7
and capabilities §3.1: an **error is data** (rides the return value, so the type must
carry it or it smuggles); a **capability is authority** (rides nothing, so it is
confined at the value instead of described in the type).

**R2 — Bare `fn` binds any *non-errorable* function; `fn!` is the errorable
wildcard.** Signature erasure no longer erases errorability. Ladder:
`fn (A): R <: fn <: fn!` and `fn (A): !R <: fn!`; `fn (A): !R` into `fn` is never
legal. Reasoning: no laundering errors, a per-call check can restore signature safety
but not a caller's handling obligation.

**R3 — Capture is an implicit deep-`const` binding of the current value.** COW stays
COW (snapshot logically copies, physically shares until the *original* writes), const
stays const (deep, read-only, `const` bindings captured share with no copy). No
reference capture of ordinary bindings exists; `use` names capabilities and nothing
else. Mutation crosses into a function only as a `&` parameter at call time. Stated
non-goals: stateful closures (`once`, `memoize`, counters); the accumulate-into-outer-
binding idiom (use fold shapes, `&` parameters, or `foreach` statements).

**R4 — Streams: pass, or the capture moves them.** A directly captured stream binding
is a compile error (pass it as a parameter). A stream reachable inside a captured
table is handled exactly like the spawn boundary (concurrency §2.1/§2.3): copyable
parts snapshot, the stream referent transfers and is marked moved-from; later access
through any outer alias panics.

---

## File-by-file

**bindings/variables.md** — replaced the mis-saved copy of functions.md with the real
variables spec, then updated three passages to R3: §3.1 (a closure has no mutable
contents at all), §5.1 scalar references (the escaping-`use`-capture boxing case no
longer exists; scalar references never allocate), §5.1 spawn boundary (`&` arguments
are the only forbidden crossing; any closure is spawnable).

**types/functions.md** — §2 rewritten (R3, R4): §2.1 capture = implicit deep-`const`
bind, with the one-law framing (call, closure, spawn cross identically), the
compile-error examples, and the non-goals stated as decisions; §2.2 `use` = capability
channel only, `&` parameters as the mutation manifest; §2.3 the stream rule. §3 gained
the capabilities-are-not-in-the-type paragraph and the errors-vs-authority principle
(R1). §3.1 rewritten for R2 (`fn` non-errorable, `fn!` wildcard, subtype ladder,
no-laundering rationale; capful values need no wildcard, they fit no slot). §5
rationale line updated (`use` is the sole referential capture); §5.6 and §6 wording
aligned; §7 gained the closing principle paragraph; §8 first resolved note re-resolved
(confinement makes type-surfacing vacant); §9 simplified (binding-versus-slot
dissolves for every binding mode). `use (unsafe-ffi)` → `use (caps.unsafe-ffi)`.

**declarations/capabilities.md** — §3 aliasing sentence rewritten (the alias is
impossible, not merely ineffective). §3.1 extended: the never-enters-a-value-slot
doctrine now covers capability-holding function values (the second-class rule, R1),
with the declaration-binding-versus-alias distinction, the `foreach`-statement idiom
for effectful iteration, and the errors asymmetry. New §5.1: the creation-site check,
and why indirect calls contribute the empty requirement exactly. §8: the sandbox also
holds by existence (no non-comptime instance exists before runtime). §10: the
capability-set-polymorphism question resolved by §3.1 (nothing is forwarded); new open
question, comptime-eligibility may leave the typeid once the everything-outside-is-a-
capability audit closes. `use (reveal)` → `use (caps.reveal)`.

**concurrency/concurrency.md** — §2 captures bullet and §2.1 references bullet
rewritten (R3): closure environments are frozen at creation and cross as `const` data;
the `use`-captured-`var` spawn error is deleted because the capture it forbade no
longer exists; every closure is spawnable; `&` arguments remain the only forbidden
crossing; `spawn` noted as a direct-call form, not a value slot (R1).

**type-operations/match.md** — §11 rewritten: match captures `const` snapshots; `use`
on a match names capabilities only; example updated; stream note added (R3, R4).

**types/strings.md** — binding doctrine aligned with variables §1.1: `let` never
rebinds (the "new value, not a mutation" reading removed), `var s: string` is legal
and is how a string binding is reassigned, `let`/`const` coincide for strings
(variables §3.1); `.=` requires `var`. `&` on a `var` string follows the general rule
and can only rebind the slot.

**build/compiler.md, concurrency/exec.md, types/functions.md (§5.6)** — the three
stale "comptime forbids `use`" statements updated to the current rule: comptime
forbids using any **non-comptime** capability (functions §5.5), now also vacuously
true before runtime (capabilities §8). `use (exec)` → `use (caps.exec)`.

**overview/high-level-overview.md, types/never.md, types/undefined.md** — `use (&io)`
→ `use (caps.io)` (canonical spelling per capabilities §4/§5; `&` inside `use` was
always wrong and is now actively misleading, since `use` performs no `var` capture).

---

# Changes, round 2: the `try`/`!` error model (F2)

**R5 — The `try` expression catches the `UserError` subtree only; `try` is not
total.** Panics unwind through a `try` expression to a `try`/`catch` **block** (which
catches everything) or to the task/program boundary. errors.md §8.1 was already the
correct text; the two opposing claims are fixed: value-representation §3.1 no longer
says "`try` is total" (it converts every *UserError* throw; a Panic unwinds through,
and the arm is therefore exactly base `UserError`, neither a subtype nor the root),
and int.md §3 is rewritten, `let sum! = try bigA + bigB` was never an overflow check
under this model, since `OverflowError` is a `Panic`; anticipated overflow is handled
at a `try`/`catch` block (`catch OverflowError e`), with the success path inside the
block (this also removes §3's reliance on flow-narrowing prose). The no-`checkedAdd`
doctrine survives with the block as its mechanism; intended-alternative arithmetic
stays with the wrapping/saturating operations (§4).

**R5a — forced consequence: `!` desugars to `| UserError`, and the throwaway error is
base `UserError`, not base `error`.** With `try` catching only the `UserError`
subtree, a root-typed throwaway (`throw error('msg')`, old §5.2) would have been an
*expected* failure that `!` does not declare and `try` does not catch, and errors.md
§2/§7 disagreed with §8.1 about the `!` arm (`| error` vs `| UserError`). Resolution,
taking §8.1's side throughout: the root `error` is **abstract** (never constructable;
every concrete error value is a `Panic` or a `UserError`, making the two subtree
policies total); the throwaway is **base `UserError`** (`throw UserError('disk
full')`, bare `throw UserError`, `UserError('msg', dataTable)`); `T!` is
`T | UserError` (`string?!` is `string | null | UserError`). Root `error` remains the
widest catch, the widest declared arm, and the static type of a block-caught error;
it is just not what `!` means and not a value's exact type. Swept: errors.md (§2
diagram and abstract-root note, §2.1, §5.2, §7, §8.1 example, §10 ledger),
value-representation §3/§3.1, int.md §2–§3, strings.md (`toInt`/`toDouble` arms),
functions.md §3.1 ladder, operators.md `T!` row, never.md and exec.md `throw error`
sites. If the short throwaway spelling matters more than the subtree-total design,
the alternative is to keep `throw error(...)` and redefine the policies as
"everything outside the Panic subtree," at the cost of an imprecise root-typed `try`
arm; the spec now takes the precise side.

**R6 — the hierarchy is flattened: `UserError` is removed** (supersedes R5a's
throwaway/desugar direction; R5, `try` is not total, stands unchanged). New hierarchy:
`error` (root, constructable, the throwaway) with one distinguished subtree, `Panic`
(sealed, ambient, undeclarable); user errors extend the root directly (the new default
parent, errors §4). Every policy that named the `UserError` subtree now names the
complement of `Panic`, defined once in errors §2 as the **declarable error** category
(a category, not a type): `!` is required iff the body can raise a declarable error;
the `try` expression catches declarable errors only (one negated interval test);
inheritance is open everywhere outside the sealed subtree. This restores
`throw error('disk full')` and the `!` desugar `T!` = `T | error` (which is what §2's
diagram and §7 originally said, §8.1's arm-precision paragraph was the one text that
needed the node).

Accepted costs, recorded in the spec: (1) the `!`/`try` arm is spelled root `error`,
which statically includes `Panic` even though a panic can never dynamically land there
via `try`, so a manually stored block-caught panic can legally sit in an `error`-typed
slot and `is Panic` on a `try` arm is legal-but-always-false (errors §7); (2) there is
no one-word block catch for "declarable errors only", a boundary that handles expected
errors while letting panics unwind spells it by ordering, `catch panic p { throw p; }`
then bare `catch e` (errors §8.3). Files swept (33 sites beyond errors.md): overview
types + high-level, strings, double, bytes, never, functions, bool, int, operators,
exec, concurrency, conversion, as, value-representation. errors.md §10's
root-construction question is re-resolved for the root; base-`Panic`/subtype user
constructability remains open.

**R7 — `Panic` is sealed in both directions: no user inheritance (already so) and no
user origination.** No `Panic` type is constructable in user code (errors §5, §9); the
runtime mints every panic at its own failing operation, so `Panic` means exactly "a
language or runtime error" and cannot be faked. Consequences: every *originating*
`throw` requires `fn!` with no per-throw category test (errors §6, §7; functions §4),
since everything user code can construct is declarable; the sole `Panic`-typed act in
user code is **re-throwing** a caught one (`catch panic p { throw p; }`), which is
propagation, appends a breadcrumb, and does not require `fn!`; a root-`error`-typed
`throw` is conservatively treated as origination (requires `fn!`) even if dynamically a
panic. errors §10's constructing-the-roots question is now fully resolved.

**R8 — `==` erases constraints (F3).** The typeid-first rejection rule made every
constrained value unequal to its base (`someByte == 65` always false, breaking bytes
§6's own filter example and any list-vs-table content comparison). New algorithm
(equality spec, intro and §1): flags; same typeid → fast path unchanged; different
typeids → compare the two types' **`valueBase`** (a new one-word precomputed field on
every `typeinfo`, value-representation §4: constraint types erase transitively to
their plain root, all other types are their own base) — different bases → `false`
(so `1 == 1.0`, `"1" == 1`, `circle == square` all stay false), same base → payload
comparison under the base. Cost: two indexed loads on the mismatch path, and zero in
statically-typed code, where the compiler folds the erasure and emits the base compare
or constant `false` directly. Consistency obligations recorded: hashing for `==`-keyed
structures is over (`valueBase`, payload); type values are exempt (`@someByte ==
@someInt` remains false, erasure applies to tags, never to type-valued payloads);
nominal identity (enum variants, error types) never erases; relational operators
already widened and now agree with `==`. Also: an enum-value row added to equality §6
(same variant, then structural payload; F3's missing-enum note), and error-value
equality logged as a new open question in equality §7.

**R9 — constraints split into two classes; `list` is the built-in shape constraint
(F4).** The contradiction: tables §2.2 said list-breaking writes *drift* the value to
`table`, while constraints §7/§10 said constrained-table mutations *panic*. Resolution
(constraints §7, new §7.1): all constraints share one machinery, minted typeid, value-
carried, mutation interception keyed off the value's typeid so it fires through widened
aliases, but the **outcome** of a breaking write is per-class. **Invariant** constraints
(`byte`, `port`, every user `constraint {}`) panic with the value unchanged, forced for
soundness: under retagging, a `byte`-declared binding reached through `&x: int` would
silently hold 300 against its own declared type. **Shape** constraints (`list`) retag
the value to its base per tables §2.2's operation rules, "a list is a list until it's
not," and are sound because shape is never a maintained invariant: `list` in declared
position (bindings, parameters, returns; tables §2.4) is an **entry assertion** over the
maintained base `table`, re-checked at each constrained entry, legal to drift from
between them. Criterion recorded: panic when the write is wrong, retag when the value
merely changed kind. Swept: constraints §7/§7.1/§9.4/§10/§11 (user shape constraints
logged open), tables §2.2/§2.4 bridges. tables §8.3's panic bullets were already
correctly scoped to general (invariant) table constraints and stand unchanged; R8's
equality erasure is unaffected (`list` erases to `table` in `==` either way).

**R10 — `table` is the union `list | hashmap`; declared `list` is maintained
(supersedes R9's entry-assertion model).** `hashmap` (any non-list shape) is
unreachable, cannot be declared, demanded, or matched, and unreported (`@t.typeName`
stays `"table"` for the non-list member, `"list"` for lists; tables §2.1). The framing
makes drift precise: a shape-breaking mutation is a value moving between union members,
legal exactly because the other member can never be demanded. Outcomes are keyed to the
**write path's declared type** (constraints §7.1, tables §2.2): through `table`-typed
or untyped paths the value retags ("declare table, can break into a table"); through a
`list`-typed path the write is a declaration violation, a compile error where
statically evident (`xs['k'] = 1` on `xs: list`), a panic where index-dependent
("declare list, no silent conversion"). Two supporting rules the design forces, both
adopted: **`&` references are invariant** (variables §5.1, functions §3.2: `&list`
never fits `&table`, `&byte` never fits `&x: int`, the classic mutable-reference
variance unsoundness, closing §9.4's widened-`&` scenario statically; §9.4 and tables
§8.3 re-exampled onto the surviving wider-container-slot path where value-carried panic
still protects invariant constraints), and **inference widens shape constraints**
(variables §1, tables §2.1: `var t = [1,2,3]` infers `table`, or the spec's own
`var myTable = []; myTable['element'] = 1` example would be a compile error; invariant
constraints infer as-is, a validated commitment stays). Enforcement-fact placement
recorded in §7.1: invariant constraints ride the value (same thing everywhere),
shape constraints ride the declaration (the same value legally drifts under one
declaration and not another). Write-back methods (`&tab.sort()`) are unaffected, they
desugar to by-value call plus rebind (variables §2), with tables §2.4's list-typed
returns keeping the rebind legal.

**R11 — `table` is the sole primitive; `list` is an ordinary invariant constraint
(supersedes R10; simplifies R9 to one class).** The union framing and `hashmap` are
removed, the reachable-hashmap variant was rejected because it does not partition
(string keys fit neither member as defined), creates the symmetric violation (filling
the last gap exits a `hashmap` declaration), and required the silent coercion the
language forbids. Instead: list-ness is a **fact** every table maintains as the O(1)
bit, queryable as `isList()`, freely varying on unconstrained tables ("a list is a list
until it's not"); `list` the **type** is the built-in invariant table-level constraint
over that predicate, so a `list`-declared position is a **promise**, breaking writes
panic through every path, value-carried (constraints §9.4), compile error where
statically evident ("no silent conversion"). `list` is special among table constraints
only in cost: its per-mutation predicate reads the maintained bit, O(1) where general
table constraints pay their predicate, which licenses the contiguous-representation
optimizations. Consequences: constraints §7.1 collapses to one outcome (the fact/promise
split delivers both behaviors with one mechanism; the rejected shape class recorded
there); the shape-widening inference exception is deleted (a literal carries no
constraint, so `var t = [1,2,3]` infers `table` with no special rule; constraint-carrying
producers infer as-is, `var xs = t.values()` infers `list`); reference invariance (R10)
is retained, demoted from load-bearing to hardening, it turns §9.4's `&`-path runtime
panic into a compile error; `@` reports `"list"` only on constraint-carrying values,
`"table"` otherwise, type = commitment, method = fact. Equality (R8) unaffected: the
`list` typeid still erases to `table` in `==`. Deltas vs R10, accepted: protection
extends through container paths (consistent with `pair`), and shape is reported by
`isList()` rather than by `typeName` on unconstrained tables.

**R12 — attributes never touch the type: value-representation's contrary bullet
fixed (part of F8).** Ratified: attributes are compile-time-only constructs, erased at
runtime, with no mechanism to add them dynamically, and an attributed `int` *is*
`int`. attributes.md already specified exactly this (§1, §5, citing
value-representation §4.1); the one contradicting text was value-representation §4's
typeinfo bullet ("each distinct combination of base type and attributes is its own
typeinfo, and therefore its own id"), now rewritten to the correct story: attributes
are a compiler-side sidecar on the *declaration*, absent from `typeinfo` and `typeid`,
so same-shape declarations intern to one id and `@a == @b` is never perturbed by tags.
attributes §3.1's "the literal's type records them" phrasing tightened to "the
compiler's record of the declaration" to avoid re-implying type-carriage. Honest
residual logged in attributes §6 rather than papered over: since same-shape
declarations share a typeid, a bare `type` value can key attributes only for named
declarations (typeid ↔ declaration 1:1); how comptime reaches the attributes of an
anonymous table literal (the remaining prong of F8's serializer pipeline) is undecided
and needs its own ruling.

**R13 — `comptimeType(v)`: the comptime/runtime type split, with equality preserved
(resolves R12's residual, a further F8 prong).** Ratified insight: a comptime type
holds strictly more information than the runtime type (attributes), the two are
separate things, and equality semantics must be identical in both phases, for values
and for `type` values. Mechanism (reflection §3.2): the extra information rides the
value during comptime evaluation as a **provenance tag** (originating declaration),
preserved through copies and `comptime fn` parameters (what makes generator pipelines
work), fresh and attribute-free on computed values, erased at runtime lowering, and
**invisible to `==`**. The one bridge is `comptime fn comptimeType(v: any): table`,
returning a **declaration descriptor as an ordinary table** (`type` + `fields` with
attributes + `attributes`), deliberately **not** a `type`: returning `type` would
either leak attributes into type identity (re-admitting `int + attr != int`,
phase-shifted) or make equal `type` values observationally distinguishable. Descriptor
comparison is structural table `==`, attribute-inclusive by construction. Honest cost
stated in-spec: `comptimeType` is not a function of the value alone (two equal values
may differ in provenance), which is exactly why it is comptime-only. `fields(t)` /
`attributes(t)` on a bare `type` re-scoped to named declarations (typeid ↔ declaration
1:1), compile error on anonymous types directing to `comptimeType`. attributes §6 and
value-representation §4 updated to point at the resolution.

**R14 — `comptype` is an operator and a type (supersedes R13's function-returning-
table surface; provenance mechanism unchanged).** `comptype v` is a prefix word
operator in the `copy`/`try` family; `comptype` in type position names the built-in
descriptor type, dual-role like `error` (errors §3), which answers parsability by
existing precedent. A `comptype` value is a nominal record (`.type`, `.fields`,
`.attributes`, ordinary `.` access like error fields), deliberately **not** a subtype
of `table` so it cannot leak into runtime through table-typed slots, with structural,
attribute-inclusive `==` over its three fields, while `type` and value equality remain
phase-identical per R13. **Comptime-confinement rides the type**, not just the
operator: the operator is a compile error outside comptime, and additionally no
`comptype`-typed value may flow into anything that survives lowering (a runtime const
splice, a stored element, an `any` slot outliving comptime), each a compile error at
the offending point — the type-level rule is what makes "no runtime existence"
airtight where an operator-only rule would leak through `any`. Gains over R13's
surface: generators demand their input statically (`comptime fn (ct: comptype):
string`, called `toJson(comptype User)`), giving the F8 pipeline a typed intermediate.
operators.md catalogue row added; reflection §3.2, attributes §6, value-representation
§4 updated.

**R15 — the serializer pipeline types end to end; the F8 dependent-return gap closed
without dependent types.** attributes §4's canonical sketch (`comptime fn (T: type):
fn (v: T): string`, a type-parameterized signature nothing could express) is replaced
by the ratified pattern: `const toJson = comptime fn (ct: comptype): fn (any): string`,
called `toJson(comptype User)`. The specialization lives in **captured plain data**
(field/tag pairs extracted from the descriptor into an ordinary table, const-snapshot
captured per R3), not in the parameter's type, so no staged generics are needed; and
R14's confinement **enforces** the extraction, capturing `ct` itself into the returned
closure is a comptype value surviving lowering, a compile error at the capture. New
supporting rules made explicit because they were implicit and load-bearing: **phase
invariance** (functions §5.5: a comptime-eligible function callable in both phases must
yield phase-independent results, or folding changes behavior; `comptype`-taking
functions are vacuously exempt, being uncallable at runtime) and the **splice rule**
(compiler spec: a comptime-produced `fn` value lowers iff its environment is
confinement-free plain data). The **split API is kept deliberately**: `toJsonDynamic(v:
any)` is the attribute-blind structural walk (trivially implementable, the primitive set
is closed), and the proposed unification `toJson(ct: comptype | any)` is rejected in-spec
with the two reasons: the arms differ in observable output (tags honored vs erased), and
the unified function would be callable in both phases while phase-divergent, exactly
what phase invariance forbids.

**R16 — new spec file `types/json.md`: the `json` constraint and the serialization
surface.** `const json = constraint { string as str where isValidJson(str) }`, an
ordinary invariant constraint over the immutable base `string`, so it is **entry-only**
checked (constraints §7): validated at most once per value, then trusted forever, no
mutation surface exists, which is the precise form of "very cheap because strings are
immutable" (the honest cost, an O(n) parse at entry, once, elidable where provable, is
stated rather than waved away). `toJson` and `toJsonDynamic` return `json`, not bare
`string`: returning `string` discards the fact the serializer just established, forcing
downstream code to re-validate or trust blindly, while `json` keeps the fact in the
type, with `json <: string` making it free for consumers and `input as json` falling
out as the boundary-validation idiom with no new machinery. Dependency flagged in-spec:
the predicate is a function call inside `where`, so constraints §11 must resolve to
admit pure comptime-eligible calls, and `isValidJson` is recorded as the motivating
instance. attributes §4's generator example re-typed to return `json`; index.md row
added; fromJson deliberately out of scope, logged as open.

**R15b — serialization spec added.** New file `declarations/serialization.md`: the
`json` type as an ordinary invariant constraint on `string` (`constraint { string as
str where isValidJson(str) }`), entry-only because the base is immutable, one
validation at the boundary, elided where provable, and the typed-splicing payoff (a
`json` value embeds verbatim, a `string` gets escaped, the type is the escaping
decision). `toJson` and `toJsonDynamic` both return `json`, never bare `string`;
attributes §4's example updated to match; indexed.

**R16 — statement `apply` does not retype (F5).** The architecture was already in
protocols §9 (`@` is types, `@@` is protocols-as-data, `@P` is the static refinement;
wearing is a value property); the defect was one comment in §10's example claiming
`b apply stringBuilder` gives `b` type `@stringBuilder`. Fixed and made normative in
§10: **expression**-position `apply` yields a `@P`-typed value, so declarations get
static checking (`var c: @stringBuilder = [] apply stringBuilder`); **statement**-
position `apply` is a runtime mutation of the worn set with zero static effect and
zero CFA, and protocol access through a non-`@P` binding is resolved against the
value's worn set at runtime, panic if absent, the fact/promise split of constraints
§7.1 applied to protocols. The split is sound with no check on `apply` itself because
application is **monotone**; that condition is now recorded in §12's Removal question:
if `unapply` is ever added, `@P` declarations become breakable promises and removal
needs invariant-panic treatment, it cannot be a free mutation. tables §5.2.1's
no-flow-typing argument stands unchanged and is no longer contradicted. Still open,
adjacent: `@P` typeid canonicalization (F21) and const's reach over meta space /
view-path mutation (F25).

**R17 — `toString` dispatch fixed to the qualified view form (F7).** conversion §3's
dispatch was written as an unqualified meta call (`value->hasMeta('stringify')`,
`value->stringify()`), which the protocol model forbids: bare `->member` reaches only
the built-in pool and cross-protocol unqualified lookup is impossible by design
(protocols §3.3, §12). Resolution: `stringify` is a **well-known protocol**, not a
floating meta-function name, and the dispatch is `value is @stringify ?
value->stringify.toString() : builtinRender(value)`, membership test on the worn set,
then the qualified view form, then a member call, every step already permitted, no
exception to the lookup rules. Two details pinned: the wear-test is `is @stringify`
(never view-truthiness), and the protocol's member is contractually non-errorable
(`toString = meta fn (b: table): string`), enforced at application, so
`toString`-the-conversion keeps its totality guarantee through the extension point
rather than hoping for well-behaved implementations. How a wearer supplies its
rendering is deliberately left to the ordinary protocol mechanism.

**R18 — the two-tier subtype test, and `<:` scratched from source (F9).** The
preorder-interval test is provably tree-only: intervals of one numbering are laminar,
so `int <: int | double` and `int <: int | string` with the two unions incomparable
admits no interval assignment, the multiple-supertype DAG value-representation §4.2's
own parenthetical warned about, arising for every type with two union supertypes.
Resolution, now in §4.2: intervals are **scoped to the nominal tree** (errors,
constraints, single-parent edges), and **unions decide by member decomposition** over
the flat canonicalized member list already in the union's `typeinfo`, `T <: (A|B|…)`
iff `T <:` some member, union-on-the-left distributing; honest cost O(1) for tree
edges, O(members) for unions, foldable at compile time between static pairs. **`is`
keeps exactly one meaning**: a value against a type, running the two-tier check on the
value's current typeid (always concrete, never a union), which is.md §2/§4 already
specified correctly, including the ruling that the type-to-type relation gets no
operator, its answer between statically-known types is a compile-time constant, served
by `isSubtype` in reflection. The corpus review found the offenders and fixed them:
type.md §5 (listed `t <: u` as an operator running "the interval check" for all
tests), reflection §3.1 and its closing summary (called `is`/`<:` "the operator forms
of isSubtype"), is.md's cost sentence (now cites the two-tier rule) and its `:<`
spelling slip, constraints §9.1's ambiguous operator list. `<:` survives everywhere
else as what it was doing real work as: notation for the relation in the documents,
never grammar.

**R19 — `caps.*` axed; `pub` is `export`.** Capabilities are ordinary `const`s that
their defining module exports (`io` from `std.io`, `reveal` from `std.secret`), named
in `use` clauses as imported bindings; no namespace, no registry, audit unchanged
because modules resolve at compile time to one canonical declaration (capabilities §4
rewritten; 33 `caps.*` sites swept; the ambient-`caps` builtin mention removed from
modules.md). `pub` → `export` throughout modules.md (26 sites).

**R20 — `std.io`, the first standard module, and the enum-literal context rule.** New
file `std/io.md`, built entirely from ratified machinery: one exported capability;
`file` is a table wearing `fileDescriptor` on the string-builder precedent
(identityEquality, transferred crossing class, so opened files are race-free by
ownership with no locks); the standard handles are shared `const file` values, the
runtime's sink lock behind them being the module's only lock, buying line-level
atomicity; `openFile` returns `!file` with a small extensible `fileError` family;
print family returns `undefined` (the no-discard rule kept whole); `lines` is
text-only and `seek`/`write` binary-only (symmetric misuse panics); `chunks` added for
binary; `dump` renamed `readAll`; `close`/`flush` with the `defer` idiom and a
GC backstop that is explicitly not a contract; the failure model summarized in one
table (open = declarable, misuse = panic, mid-stream = panic). Call sites name
anonymous-enum variants with the fenced literal (`openFile('x', {read})`), grounded by
a new rule in enum §3.3: **a fenced variant literal takes its enum from the expected
type at its position**, anonymous enums interning structurally so the context always
resolves to one canonical enum; no context, compile error. `platform` stubbed as a
comptime-known `const` table for default parameters.

**R21 — io consistency pass, and F13 closed by fiat.** Four fixes: the never-
returning thrower is **`die`**, not `fail` (never.md, the overview `main` example);
**`file` is defined**, an exported type alias `export const file = @fileDescriptor`
(aliases are pure sugar, type spec), so the module's two names for the type resolve to
one; **`path`** is an invariant constraint over `string` in the `json` pattern
(`constraint { string as p where isValidPath(p) }`), `isValidPath` deferred to
`std.platform` as platform-dependent, the constraint existing now so `openFile`'s
boundary is typed from day one (`fileName: path`, `fileError.path: path`); and the
errorable-type spelling is **postfix `T!`** everywhere, `file!`, `int!`, `self!`,
`result!`, which resolves the F13 prefix/postfix drift on the side operators.md and
errors §7 always documented, 46 prefix sites swept across eleven files including
functions.md's own grammar block and the `fn (A): R! <: fn!` ladder.

**R22 — the format-constraint family and the file-level parsers.** serialization §1
generalized from `json` to the family: `csv`, `yaml`, `xml`, each an exported invariant
constraint over `string`, predicates deferred with the nuance named per format (CSV is
dialect-relative, YAML version-relative, XML means well-formedness only, schema validity
excluded by design). `std.io` §7.1 adds `parseCsv` / `parseJson` / `parseYaml` /
`parseXml`, each `fn (fd: file) use (io): table!`: malformed content is a declarable
error (the canonical expected environmental failure), binary-mode input is a panic
(misuse, the `lines` rule), and the constraint types the seam without doubling work,
the parser is the validator, the entry check elided as provably redundant (constraints
§9.5). Document-shape questions (scalar-rooted JSON vs `table!`, XML attribute mapping,
CSV headers) logged in serialization §4 rather than silently decided.

**R23 — parsers move out of io (supersedes R22's file-level helpers).** Ratified
reasoning: parsing is format knowledge with no io in it, the io-touching part was one
`readAll` line. serialization §3 now owns the `from*` family, `fromJson(j: json):
table!` and siblings, taking the **constraint types** as parameters so the entry *is*
the validation (no double work, nothing checked where the value is already
format-typed), **pure and comptime-eligible** (config literals parse at build time,
impossible for any file-taking signature), and source-agnostic (file, network, argv,
builder). std.io §7.1 replaced by the composition idiom, `try fromJson(readAll(fd) as
json)`, where the `as` narrows the `string | bytes` union and runs the format entry in
one visible step; binary-mode misuse now fails at the `as` naturally. io stays a leaf
with zero format knowledge. Module granularity (one `std.serialization` vs per-format
`std.json` etc., so a JSON import never pulls an XML parser) logged as an open
question, leaning per-format.

**R24 — per-format modules.** `declarations/serialization.md` dissolved into
`std/json.md` (the full worked module: the `json` type and §1.1's the-type-is-the-
escaping-decision rationale, `toJson` / `toJsonDynamic` with the split-API reasoning,
`fromJson`, open questions) plus `std/csv.md`, `std/yaml.md`, `std/xml.md`, thin
modules on the same pattern, each carrying its own deferred-predicate nuance (CSV
dialects, YAML versions, XML well-formedness-only) and per-format open questions
(headers, anchors, attribute mapping). Importing a JSON parser never pulls an XML one.
Cross-references swept (attributes §4, std.io, index).

**R25 — wearer refinements are first-class types, and `&` is the general
intersection (F21).** The definition was stranded at the overview tier (`&` declared
"the intersection operator," `(@P & @Q) | null` shown, then scoped to refinements with
no representational spec below it, while type.md §5 kept `@P` out of the type universe
entirely). Resolution on the pattern R18 established for unions, **identity from
interning, membership not by intervals**: `@P` and canonicalized protocol sets intern
typeids (typeinfo records the sorted set, `@Q & @P` ≡ `@P & @Q`), so refinements sit in
unions, alias (`export const file = @fileDescriptor` now grounded), and compare by
typeid, while membership stays the O(1) worn-set test and `@x` never reports `@P`
(wearing remains a value property; `valueBase` = `table`, so `==` is unperturbed).
type.md §5 rewritten, the two-category split dissolved. New type.md §3.1: **`&` is
general**, total by normalization at interning: distribute over `|`; meet tree atoms
(lower type, or uninhabited and dropped); merge refinements over one base (constraints
conjoin, the type-position spelling of constraints §6's where-composition with the same
base-match and no-implication rules; protocol sets union; the two mix, `list &
@drawable`); a *written* type normalizing to uninhabited is a compile error (`never`
only by writing `never`); **`fn` types never intersect**, that would be overloading in
a costume, compile error. Membership decomposes by conjunction, the dual of R18's union
rule, and `(A & B) <: A` is free structurally (conjunct elimination, not predicate
reasoning, so constraints §6's no-solver stance is untouched). Theorem recorded: in a
single-inheritance tree, meets of ordinary atoms always collapse, so `&` is productive
exactly on the multi-membership axes, which is why the old scoping felt natural and why
lifting it costs nothing. Swept: protocols §9, value-representation §4.2 (the AND rule),
overview, operators catalogue (`A & B`, position-disambiguated from prefix `&`),
constraints §6 cross-ref.

**R26 — the io error hierarchy, the target pin, and the `!` position fix.** Three
items. The operator catalogue's logical-not row spelled itself `a!` while its own
description said prefix; fixed to `!a`, prefix, expression position, the clean split
against postfix type-position `T!` (R21) that makes both parseable by position alone.
compiler §0 (new): the compiler targets **linux-x86-64 only, for now**, a sequencing
decision that lets platform-relative surfaces (std.platform, the `path` predicate, io's
errnos) be specified concretely; widening revisits exactly those named surfaces. New
`std/io-errors.md`, verified against the open(2)/errno man pages: the `ioError`
hierarchy (`fileNotFound`, `notADirectory`, `isADirectory`, `permissionDenied` with
child `readOnlyTarget`, `alreadyExists`, `invalidPath`, `tooManyOpenFiles`,
`outOfSpace`) under `ioError = error { path: path?, errno: int? }`, grouped by
errors §5.2's catch-by-name rule with errno carried for diagnostics never dispatch,
plus the **fates partition** every implementer needs in one view: declarable at open;
`ENOMEM` routed to the existing `OutOfMemory` panic; `EIO` and write-side failures to
the mid-operation panic ruling (revisit flag kept); `EINTR`/`EAGAIN` absorbed by the
runtime; `EFAULT`/`EBADF`/flag-`EINVAL` impossible by construction in a memory-safe,
typed API. `invalidPath` documented as the runtime complement of the static `path`
constraint (symlink loops and per-fs limits no string predicate can see).

**R27 — the parser-blocking rulings: F10, F14, F20 closed; associativity spec
created; F11 resolved.** **F10**: infix `.` concatenation and `.=` are removed as
vestigial (strings §11 rewritten with the two rationales: the whitespace-sensitive
collision with member access, and the one silent `toString` coercion in a no-coercion
language); interpolation, the builder, and `join` are the joining mechanisms; `cString`
redefined via interpolation; seven example sites swept. **F14**: a match type pattern
**is a type expression** (bare `int`, unions, constraints, `@P`), optional trailing
binder, semantics exactly `is` plus narrowing; pattern-type position is type position,
so `@int` errors by the existing `@X`-on-non-protocol rule; match §1's `@T` spelling
was self-refuting (`@string` as an expression is `typeof(string)` = `type`) and the
`match (@x)` dispatch idiom, which never worked under honest semantics, is replaced by
matching the value; or-pattern examples converted; is.md example fixed. **F20**: UFCS
specified as functions §3.4, resolved statically **by shape**: `x.name(` with a call is
UFCS (free-function lookup, one function per name), `x.name` without is element/member
access, stored-fn calls spell `t['f']()` or `(t.f)()`, `->` stays the disjoint protocol
channel; the std-surface consequence fixed as a rule (one name, one signature, receiver
first; union params or distinct names where drafts implied variants, exact signatures
flagged as std work). **F11**: `===`/`!==` do not exist; bool.md's `!==` fixed to `!=`,
exact under erasure equality. New `expressions/associativity.md`: the twelve-tier
expression table (comparisons, equality, and ranges non-chainable; `??` right; `&&`/`||`
short-circuit left), the five-tier type-position table (`&` over `|`; postfix `!`/`?`
order-independent; greedy `fn` results), the word-prefix ruling (`try a + b` is
`try (a + b)`, with the trap the alternative sets), and six flagged open questions
(compound assignments, recommended deferred; unary minus vs `int.min` and ranges; `&`
rejection site; `await`'s missing catalogue row; the `throw ... if` idiom pinned;
or-pattern vs union-pattern grammar split).

**R28 — the parser-freeze rulings: compounds, ranges, `&`, `await`, pattern
grouping.** All six associativity §4 questions closed. **Compound assignments exist**
(`+=` `-=` `*=` `/=` `%=` `??=`), tier 12, sugar with single evaluation of the target
(`t[f()] += 1` calls `f` once), `??=` assigning only on null, `&&=`/`||=` excluded for
now. **Ranges never reverse**: `a..b` with `b < a` is the empty range, decided by the
counterexample `0..n-1` at `n == 0` (implicit descending would silently iterate `0, -1`
in the language's most common loop header); descending is explicit via `reverse`;
companion ruling, unary negation of `int.min` panics, joining `INT_MIN / -1` in int's
overflow list. **`&` outside argument position rejects semantically**, keeping the
grammar regular. **`await` specified** in new concurrency/await.md: word prefix that
parks the green thread (no function coloring, the green-thread dividend stated as
deliberate), result **moved out** as the symmetric half of spawn's copy-in (task done,
no alias can exist, transfer free), promise **consumed** (moved-from on second await,
joining streams/builders/files), task errors surface at the await behind `try`, panics
propagate fail-fast; never-awaited promises run anyway and a dropped declarable error
elevates to a panic at task exit (nothing unhandleable vanishes silently).
**Cancellation deferred by decision, with the shape on record**: never preemptive (the
async-exceptions trap), cooperative and suspension-point-delivered as runtime-minted
`Cancelled` under `Panic`, unwinding through `defer`s, slotting into R7's origination
rules and io-errors §4's EINTR note. **Pattern grouping**: `|` at pattern top level is
always the or-pattern separator; inline union type patterns take parens
(`(int | string) n`), LR(1) with one-token decisions, near-costless since the
or-pattern binding rule already types the idiomatic spelling. Catalogue rows added for
`await` and the compounds; match §5 and int.md updated.

**R29 — the operator audit, and `|>` hardened.** Corpus-wide operator sweep: the
catalogue was fuller than feared (`???` and `???=` were already rowed in the coalescing
family; ranges, `defer`, `spawn` present), and the gaps were `|>` (in neither catalogue
nor precedence table) plus two R28 omissions in the associativity table (`???` joins
`??` at the coalescing tier, `???=` joins the compounds). `|>` now has its catalogue
row and its own precedence tier, left-associative, between coalescing and the word
prefixes (tiers renumbered: word prefixes 12, assignment 13), so `try src() |> stage`
wraps the whole pipe. The soundness challenge found the operator sound in four of five
dimensions, pipeline.md had pre-empted general-application redundancy (UFCS owns
`f(x)`), cross-kind laundering (closed over kind, bridging is explicit `exec`), hidden
effects (inert construction), and unbounded memory (pull-driven), and one real flaw,
created by these rulings: piping was "a discipline, not an enforced move"
while R20/R28/concurrency §2.3 made enforced moved-from the house style for every other
single-owner resource, and the soft version was worse than stale style, the piped-from
handle and the pipeline shared a live cursor, so interleaved pulls made elements
silently vanish between consumers. **Fixed: `a |> t` moves `a`**, moved-from panics,
compile error where static (pipeline §5.1, stream §7.3 rewritten). Two properties
surfaced as consequences of existing rules rather than new ones (pipeline §5.2):
stages are `use`-free by construction (second-class capability closures cannot be
passed, capabilities §3.1), so a pipeline's effects live only at its endpoints; and a
failing stage panics at the pull (streams have no error channel, the mid-stream
ruling). Plain re-iteration of an exhausted stream stays a discipline, with the
distinction argued (deterministic emptiness vs live-cursor aliasing) and the
should-it-also-enforce question flagged in stream §8.

**R30 — commands are immutable values; the pipe move is class-based, not
operator-based (refines R29).** The challenge found the belief underspecified rather
than wrong: command.md never declared command's value class, and R29 made the class
load-bearing. Ratified in command §4: a `command` is an **immutable value**,
argv-and-structure, a description with no cursor, handle, or consumption state; all
modification is construction. Two consequences stated as features: piping does not
move a command (a named stage composes into any number of pipelines and stays valid),
and `exec` does not consume one (running a description twice is two process trees).
pipeline §5.1 reframed accordingly: **`|>` has no move rule of its own**, operands
behave per their class exactly as function arguments do, streams move because
transferred single-owner resources always move, commands share because immutable
values always share, so the apparent asymmetry is the one rule every call site
already follows, and the analysis en route established that even mutable-COW commands
would have been share-safe, immutability was ratified because it matches the spec's
actual surface (no mutators exist) and is the stronger guarantee.

**R31 — terminology standardization: tasks, consumable, taken, application.** Four
verbiage rulings swept corpus-wide (34 files). **Tasks**: the unit of concurrency is
the task, `spawn f()` starts a task and returns its `promise` (the handle type is
unchanged); "green thread" survives as the substrate term in exactly one definitional
sentence (concurrency §1: a task is implemented as a green thread) and in runtime-
internal discussion, never as the prose workhorse ("parks the current task").
**Consumable**: named as the stream property word at stream §2 ("streams are
consumable: consumption is single-pass..."). **Taken**: the state of a value whose
ownership has moved is "taken" everywhere "moved-from" stood (34 sites): a stream
crossing spawn is taken, a promise after await is taken, a piped-from stream is taken,
use of a taken value panics. **Application**: the protocol relation speaks apply-family
vocabulary, matching the operator: a table is "an application of P" / "has P applied,"
the question is "is this protocol applied," `@P` is the **application refinement**
(formerly wearer refinement), the applied set (formerly worn set), the wear metaphor
retired at ~160 sites with grammar-checked rewrites.

**R32 — keywords.md: the reserved-word inventory, with flags.** New top-level
`keywords.md` collecting every keyword with its governing spec, split into declaration
keywords, control flow, word operators, value/contextual keywords (`self`, `panic`, and
`_`-as-identifier), and the deliberate non-keywords (builtin type names are predeclared
identifiers, keeping the lexer's reserved set closed). One drift fixed en route:
stream-api.md's `foreach (s as v)` spelling violated control-flow §1's explicit ruling
that the binder is `in`; swept to `foreach (v in s)` / `foreach (k => v in s)`. Seven
flags raised for rulings: builtin-name shadowing (recommend shadowable via ordinary
scope, Go's answer); the `panic`/`Panic` selector-vs-type pair, used but never
reconciled; **`implicit`'s written form, which no example anywhere shows**, blocking
the implicit capability tier from being declarable in real source; `yield` inside
nested closures (should be illegal, needs the sentence); reserving `by` now against
future stepped ranges; the `unsafe-` hyphen convention vs identifier lexing; and a note
that `in` is spoken for if a membership operator is ever floated.

**R33 — the keyword rulings: implicit scratched, `panic` lowercase, shadowing,
lexical `yield`, `by` reserved, `unsafe` camelCase.** All seven keywords.md flags
ruled. **`implicit` removed entirely** (capabilities §6 rewritten): every capability is
explicit, a required-but-undeclared `use` is a compile error, no inference tier, the
rationale recorded, silent capability appearance is the exact invisibility the system
exists to prevent, purchased to save one `use (io)`. **`panic` is the lowercase type
itself** (91 sites swept), matching root `error`, so `catch panic p` is ordinary
catch-by-type and the contextual-keyword reading dissolves; follow-up flagged, builtin
children casing (`TypeError` vs the std `ioError` style) deserves one ruling.
**Builtin names are shadowable** (modules spec): outermost universe scope, ordinary
scoping, `let int = 5;` legal and locally self-punishing, typeids unaffected.
**Generator classification is lexical, per function literal** (stream §2): a literal is
a generator iff its own body, excluding nested literals, contains `yield`; nested
`yield` makes the nested fn its own generator, the PHP rule, one tree walk, no CFA.
**`by` reserved** for stepped ranges. **`unsafe` is a camelCase prefix**: hyphens in
identifiers would make whitespace load-bearing against infix `-` (the disease removed
with infix `.`), the near-universal answer in infix-minus languages; capability and
module names swept, `unsafeFfi`, `unsafeSystem`, `unsafeShellExec` (functions §5.6,
capabilities §8, exec, command).

**R34 — F16, F18, F22, F25 closed; error-children casing unified.** **Casing**: the
five builtin panic children join the language's one convention, `typeError`,
`outOfMemory`, `reassignmentError`, `incompatibleTypeError`, `cancelled` (20 files),
by the same argument that lowercased `panic`, no PascalCase island. **F16**: the u8
drift located exactly, int.md's table said "constraint on `int`" while numeric-tower
said "constraint on `u64`"; ruled per the ratified u16 semantics, `u8` sits in the
unsigned tower over `u64` (`u8 <: u16 <: u32 <: u64`), and the table row now also
states the byte/u8 division of labor, same range, different bases, `byte` is the
`int`-based bytes-element and IO workhorse, crossing them is a signed/unsigned family
crossing needing explicit conversion. **F18**: the truthiness leaks fixed, table-api's
`some`/`every` predicates are typed `fn (any): bool`, and views §3.2's `if (tab->P)`
example, a view is not a bool, becomes `tab is @P`. **F22**: new types/any.md, the
surgical rule, `any` supports exactly the universal operations (`==`, `is`, `as`,
`match`, `@`, `toString`/interpolation, store/pass/copy) and type-specific operations
(arithmetic, ordering, indexing, typed UFCS, `|>`, `&`) are compile errors requiring
narrowing first; total disallowal analyzed and rejected with the breakage named
(heterogeneous `foreach`, `toJsonDynamic`'s walk, error/log payloads). **F25**: the
forced ruling, `const`'s freeze covers **meta space and the applied set**, mutating
meta calls on const-rooted values are compile errors where static and panics through
dynamic paths, statement `apply` on const is an error (variables §3, protocols §10),
forced because const values cross tasks shared by reference and a mutable meta side
door would be the data race the isolation model exists to prevent; std handles remain
coherent, their buffers are runtime-side (std.io §2.1). En-route fix: std.io's own
`defer close(&fd)` example used `let fd`, but `&` requires `var` (R1); corrected.

**R35 — destructuring rulings.** Four of §7's five questions ruled. **Mixed patterns
are legal** (§3 rewritten), with the justification upgraded from tolerance to
principle: the pattern grammar is the table-literal grammar with targets in value
position, and the literal already mixes, so bare targets consume implicit integer keys
in order while `key =>` entries bind independently, positional part under §1's
exactness rules, keyed part under §2's, what the literal can build, the pattern can
take apart. **Rest is trailing-only**, ruled: `[a, ...mid, z]` is a parse error, a
mid-pattern rest would force length arithmetic with no carried use case. **Patterns
bind in every binding-introducing position**: declarations, function parameters, and
`foreach` heads (the PHP lineage), identical semantics and typing everywhere, with one
guard, a destructured parameter is by-value only, `&` marks whole named parameters,
never patterns. **Nested destructuring deferred by decision**, flat patterns plus a
second statement cover it until real code demands depth. En-route: `...` had been live
in destructuring §1.2 since before the R29 operator audit and had no catalogue row;
added (pattern punctuation, never an expression operator, noted in associativity's
exclusions).

**R36 — spread ruled and its missing spec written.** The corpus cited a "spread
spec" from tables, operators, and command that did not exist; new
`expressions/spread.md` founds it on the four rulings. **Streams spread**: `[...s]` is
the eager materialization, foreach-class consumption to exhaustion, with the two
deliberate costs named (unbounded stream, unbounded memory, bound it with `take`
first; spreading is the chosen opposite of pipeline laziness). **One level, always**:
an entry that is a table arrives as one value, depth is a policy and policies get
functions, the existing `flatten(tab, depth, preserveKeys)` is the explicit API.
**Call-site spread** (`f(...args)`, PHP lineage): list-shaped required (panic
otherwise, string keys have no positional meaning and named arguments do not exist),
fills positionally with defaults covering the tail, runtime arity check where length
is dynamic. **Interpolation spread** (`"$...xs"`, `"${...expr}"`): each element
rendered by `toString` in sequence, total, exactly the loop of `"$x"`s it abbreviates;
the proposed panic-unless-string rule was pushed back on and recorded as rejected, it
would make this the one non-total rendering form and diverge from the scalar
interpolation it abbreviates, strictness is spelled `as` upstream (one-line flip if
overruled). Table-literal spread §1 states the concat/merge unification (list part
reindexes positionally, keyed part merges later-wins) grounding operators §0.1's
no-`+`-on-tables rationale. Command-literal `${...flags}` is the same form, one
element one argv entry, never re-tokenized. The duplicate `...` catalogue rows (R29's
and R35's) consolidated into one position-disambiguated row; command.md's
still-to-be-specified notes resolved.

**R37 — wildcard rulings.** wildcard.md §8's three questions closed. `_` in nested
destructuring is subsumed by R35's deferral of nesting itself (flat rules compose at
each level when depth lands, nothing new to define). Trailing `_` parameters are legal
and kept: behaviorally identical to omission (surplus arguments drop anyway) but
retained because the signature then *documents* the deliberately-ignored argument,
explicitness that costs nothing. Whole-value discard is `_ = expr` and nothing else,
one spelling for one thing, the errors §8.1 form.

**R38 — tests as a language feature.** New `declarations/tests.md` from the ratified
vision, with the semantics assembled from existing rulings rather than new mechanism:
`test 'name' { ... }` declares a zero-parameter function whose return is **implicitly
`undefined!`** (forced: throwing is how a test fails and R7 makes every originating
throw require errorability; no annotation written or permitted), with ordinary `use`
clauses and **the runner as the granting entry point, exactly as `main` is**. Failure
is any throw, declarable or panic, and the runner's collection is `spawn` + `try
await` verbatim, R28's await already delivering both failure kinds at the collection
point; isolation and parallelism are the concurrency model as-is, with R34's
const-meta freeze making "parallel tests cannot race on Luna state" provable. One
soundness catch in the proposal, resolved: a const table of test *closures* would
launder capabilities past `use` propagation (a capability-declaring test is a
second-class function value, capabilities §3.1), so the exposed `tests` table holds
metadata rows, capability-free tests carry a callable `run`, capability-declaring
tests are runner-invocable only, the same posture as `main`, a consequence rather
than a policy. Names are compile-time-unique identities; duplicate names are compile
errors. Runner: `luna -t`/`--test`, per-test report, nonzero exit on failure,
declaration-order reporting, scheduler-order execution; discovery conventions,
fixtures, temp-path helpers, `assert`, and comptime tests logged open. `test` added
to keywords.md.

**R39 — second-class function values repealed; the requirement-set check installed
(revises R4, simplifies R38).** Ratified: capability-holding function values are
**first-class**. The old confinement existed because no dynamic check did; the new
model supplies it, a function value carries its **requirement set** (fixed at creation,
a bitmask over the closed capability universe, one word on the value, not a captured
token, capability tokens themselves remain confined and never enter value slots), and
**calls through fn-typed slots check requirement ⊆ the executing frame's grant**,
panic on shortfall; **direct calls stay statically checked**, unchanged; `spawn` on a
value checks against the spawner. The laundering theorem survives and is now stated in
capabilities §3.1: every actual exercise of a capability occurs under a declared `use`
on the executing path, because the dynamic caller must hold the grant, so possession of
a closure is possession of inert data, never of authority, and the `use (io)` audit is
exactly as true as before. Honest costs stated: value-mediated calls can fail at
runtime rather than compile time (the price of first-classness, paid only on the
dynamic frontier), and pipeline §5.2's "stages effect-free by construction" weakens to
"stage effects ambient-checked at the pull," more honest anyway. Free wins: the
comptime sandbox preserves itself (no grants exist at comptime, requirement-carrying
values fail vacuously), callback APIs need no special cases, and tests §4 simplifies,
**every test gets a callable `run`** with a `requirements` field, invocation checking
the caller's grant, so an io test runs anywhere `use (io)` is held and panics cleanly
anywhere else. functions §3.2 and §5's second-class rationales rewritten to the
value-carried check.

**R40 — test open questions ruled.** Discovery is any-module, no file magic,
conventions are the codebase's business. Zero parameters is final, fixture injection
off the table, fixtures are ordinary bindings. `assert` is ruled out: `throw
error('...') if (cond)` is the one way to fail, and expression-capture niceties do not
buy a second mechanism. "Comptime tests" resolved as pipeline composition, not a
language feature: `luna -t -c someProgram` runs the tests then produces the build,
ordinary runtime programs under the runner's grant, the comptime sandbox uninvolved.
Per-test temp resources deferred by decision pending `std.system`.

**R41 — the `luna` binary's flag table (compiler §0.1).** The suite's known flags in
one table: bare run (via a **content-addressed binary cache**, keyed on the resolved
module set's sources plus compiler version, sound because comptime determinism makes
same-inputs-same-binary a theorem), `-c/--compile` with `-o/--output` (default output
is the program name; an existing path is an error, never a silent overwrite, refined
with a build marker so a Luna-built previous artifact is fair to replace while foreign
files are never clobbered), `-t/--test`, `-f/--format` (formatter spec pending),
`-l/--lsp`, `-d/--debugger`. Composition ruled with a fixed canonical pipeline order
(format → build → test → artifact/run/debug) regardless of flag order: `-t -f -c`
compose freely with the artifact gated on test success; `-d` composes with `-c` (debug
builds compile first anyway, on reconsideration) and excludes `-l`;
**`-l` composes with nothing**, advised: a language server is a long-running JSON-RPC
process owning stdio, editor-launched, so batch-flag combination is incoherent by
nature, not by policy. Debugging a single test (`-d -t 'name'`) flagged as attractive,
deferred with the debugger spec.

**R42 — batch rulings: concurrency, exec, attributes (compiler / incremental /
modules / tooling / await questions skipped by decision).** **Concurrency**: the
result-collecting surface is **`await` over a stream of promises**, a lazy stream of
results (each pull awaits and takes one promise; force with spread; a failed task
panics at the pull since streams have no error channel, per-task error handling awaits
individually where the declarable channel exists), await §1.1; capability scoping at
spawn is **none**, the spawner must hold the spawned function's requirements, one
rule, the call rule; channels, backpressure, and scheduler tuning deferred by
decision. **exec**: streaming output ruled yes (stdout as a `stream`, the natural
`|>` producer); environment variables get a **new capability `env`** with one surface,
`envVars() use (env): table` of `key => secret`, so enumeration and reading are
separately gated (`reveal` extracts values), the double gate falling out of the secret
machinery; the `commandResult`/`commandError` boundary confirmed (ran = result for any
exit code, could-not-start = declarable error); command concurrency and cwd/stdin
attachment deferred. **attributes** §6 restructured into resolved/ruled/open:
attributes **cannot declare targets** (any attribute attaches anywhere, misapplication
cannot exist, consumers read or ignore); payloads may be **arbitrarily nested plain
data** (nothing in the machinery cared about flatness); other declaration forms
deferred; duplicate-application policy the one genuinely open remainder.

**R43 — capabilities open questions ruled; `argv` is a capability; eligibility
leaves the function typeid.** All five of capabilities §10's items closed. **`argv`
reversed from data to capability**: program input is authority, arbitrary dependencies
have no business reading it unbidden; surface mirrors env's (`args() use (argv):
list`), `main` declares `use (argv)`, the overview example updated (which also flushed
two stale spellings there, the old `File.modeRead` enum form and the pre-`path`
signature). The §9 table gains `argv` and `env` rows and **loses its tier column**,
stale since R33 removed `implicit` (the table still said `io | implicit`). Set
declaration confirmed already-defined (§7.1). The polymorphism resolution
**re-grounded**: its old text cited the repealed second-class rule; the standing
resolution is R39's, no annotation can be needed because the requirement set never
appears in a type, higher-order functions are transparently polymorphic over
authorities they never see. **Comptime-eligibility leaves the function typeid**
(functions §3 rewritten): the fn typeid is signature plus errorability and nothing
else; eligibility is a derived value fact, requirement set empty, the same one word
R39 installed, so `@f == @g` no longer distinguishes eligibility and the
comptime-boundary coercion reads the value's set; the standing audit assumption
(every ineligibility source is a capability) recorded with its candidates to keep
honest as std grows.

**R44 — capabilities are never receivers.** Five sites (the overview, never.md,
undefined.md, functions.md) called through the capability token, `io->println(...)`,
treating a zero-data capability as a table wearing a protocol. Wrong on both sides of
the arrow: `->` is protocol meta-navigation on tables (a capability is not a table and
applies no protocol), and the std surface is **free functions** that *declare* the
capability (`println(...)` inside a `use (io)` scope, std.io). All five swept to the
free-function form; never.md's process-exit example additionally rehomed from `io` to
the `system` capability (process control is not stream io), spelled `exitProcess(code)
use (system)`, deferred with std.system.

**R45 — the function-literal header pinned, and the `=> {` rule.** Confirmed sound
and LL(1): `fn` commits the production, each header junction is decided by its next
token (`use`, `:`, `=>`), and the `=>` reuse across lambdas, match arms, table pairs,
`foreach`, and `yield` is harmless because every context is committed before the arrow
arrives. Two findings pinned as grammar (functions §3): the **header order** is
`fn (params) [use (...)] [: returnType] => body`, `use` before the return type, which
22 of 23 corpus sites already followed (the one colon-first straggler, never.md,
swept); and **after `=>`, `{` always opens a block**, in lambdas and match arms alike,
because the fenced variant literal also uses braces and the parser must choose without
types, so a variant-literal expression body is parenthesized (`=> ({read})`), noted in
enum §3.3 beside the literal it disambiguates.

**R46 — postfix modifiers pinned: exact desugar, AST-order resolution, one per
statement.** The question, can the parser handle a postfix-`foreach` body referencing
names the head binds later in the text, splits into a trivial half and a real half:
parsing needs no binding knowledge at all (identifiers parse as identifiers, the
modifier is clean statement grammar behind a non-operator keyword), and resolution is
AST-order, not text-order, head first, body inside the head's scope, the
comprehension precedent. Pinned in control-flow: the postfix form **is** the block
form (`expr foreach (h);` ≡ `foreach (h) { expr; }`), so scoping, shadowing,
evaluate-source-once, and the per-iteration no-discard rule all inherit from the
desugar instead of being restated; head names bind within the body only; and **one
postfix modifier per statement**, chaining is a compile error, the which-nests-which
trap belongs to the block forms that already answer it.

**R47 — ranges desugared explicitly; `by` generalized; a live contradiction
reconciled.** Found en route: range.md §4 still said `10..1` descends, flatly against
R28's ratified empty-range rule (applied to associativity, never swept into range.md).
Reconciled by the ratified generalization, which is better than either old text:
**bounds never determine direction** (`b < a` is empty, the `0..n-1` counterexample
recorded in range §4), and **`by` takes any int expression, evaluated once, whose sign
is the direction**, so `10..0 by -2` is the explicit descending form R28's own note
floated, no loop header descends by accident because writing the sign is the
explicitness; step `0` panics (the infinite-loop guard, checked once). New range §4a:
**the desugaring, explicit**, a range is sugar for an immediately-invoked generator
(evaluate step once, guard zero, `while` with the sign-selected comparison, `yield`,
step), and the desugar *proves* the rules rather than accompanying them, `0..-1` runs
zero iterations, `0..10 by 3` yields `0,3,6,9` (settling §8's alignment question,
removed), `..<` is the strict comparison, `lo..` drops the condition, `restart` is
re-invocation. Non-constant progressions stay generator functions, the step is a
value, never a per-iteration computation. `by` graduated from reserved-for-future to
keyword (keywords.md); the associativity range tier, its R28 resolution note, and the
operator catalogue row updated.

**R48 — bounds-implied descending: the rejection recorded.** The `10..0 → by -1`
desugar was probed a second time (its mechanics were never the issue) and it was
retracted after the consequences analysis; range §4 now carries the full rejection
record so a third probe reads instead of re-derives: the silent, data-dependent return
of the `0..n-1` bug; runtime-opaque direction for non-literal bounds; the
bounds-vs-sign conflict rule the current design never needs; and the frequency
asymmetry (the ubiquitous case must be safe by default, the deliberate case can say
so). The literals-only middle ground rejected on phase-invariance grounds, hoisting a
literal into a `const` must not change loop behavior. `downTo` noted as the future
sugar over the explicit form if `by -1` ever proves heavy. The ruling itself is
unchanged from R47: no implicit descent, `by -1` is the explicit form.

**R49 — idiomatic `main`, the try-idiom corrections, and `examples/`.** The
overview's `main` refined per ruling: errorable (`int!`, sanctioned by errors §5's
fn!-main), bare `openFile` propagating, `var fd` + `defer close(&fd)` per iteration,
the inner line loop postfix, the outer loop block-form; the map-of-errorable-opens
construction (which iterated `file!` values without handling them) is gone. En route,
a real semantic bug in my own R20/R23 texts: `try f()` yields the **union** (errors
§8, `v : string | error`), not propagation, so `var fd = try openFile(...)` bound
`file | error` and every downstream use was ill-typed; io.md's defer example and the
io/json composition idioms corrected to bare propagating calls with the try-recovery
alternative noted. New `examples/` directory, four worked programs verified against
the ruling set: **one-billion-rows** (lazy line fold, `??=` first-sight init,
element-path compound writes, the honest parallelization note about the
binary-chunking/text-lines tension), **log-scan** (pipelines, pull-driven bounding,
`fn (any): bool` predicates, universal interpolation), **serialization** (the
comptype/attributes/toJson flagship, the split API's two documents from one value),
and **testing** (throw-to-fail, try-as-recovery asserted on `is error`, capability
tests under the runner's grant). Indexed.

**R50 — `main`'s return fixed.** `ExitCodes.success` was a dangling reference
(defined nowhere in the corpus) whose implied enum could not satisfy `int!` anyway,
enums are nominal, never ints, no coercion. Fixed per the ruling: **`exitCode`**, a
`const` table of named int codes declared beside `main`
(`const exitCode = ['success' => 0, 'usage' => 64]`), so `exitCode.success` is an
`int` by element access and type-checks against `int!` with zero special machinery,
and the snippet now also teaches the named-constants idiom, a const table is Luna's
enum-of-ints, coercion-free. exec.md's `exitCode` *field* on `commandResult` is
unrelated and untouched.

**R51 — the `main` example moved to the front.** The "A taste" section (the
canonical `main`, its `const exitCode` companion, and the shapes-on-display note)
relocated from the overview to `index.md`, directly under the opening paragraph, first
thing a reader sees; the overview keeps a one-line pointer in its place.

**R59 — the canonical snippet extracted; editor highlighting shipped.** The
canonical `main` snippet was extracted to `tooling/a-taste-of-luna.luna` (its
comment column trimmed and the long postfix line broken so it fits a narrow frame),
the single copy of the front-page example. Syntax highlighting then shipped to
editors as well as static docs: new `tooling/vscode-luna/` extension, no
marketplace, no build, copy the folder into `~/.vscode/extensions/` and reload: it
contributes the language id (so `.luna` files *and* markdown ```luna fences
highlight in the editor, VS Code builds fence patterns from registered ids), a
language configuration (comments, brackets, auto-close), and a tmLanguage
**generated from `shiki-luna.ts`** by a small extraction script, one grammar as
source of truth, docs and editor in lockstep by regeneration rather than discipline.

**R60 — Zed support.** Zed highlights via tree-sitter, not TextMate, so vscode-luna
cannot port; two paths shipped. The 30-second stopgap: Zed's `file_types` mapping
onto JavaScript (const/let, `=>`, `//`, both quote styles, and backticks all read
correctly). The real path: `tooling/tree-sitter-luna/`, a deliberately **lexical,
highlighting-grade** grammar (tokenizes exactly, imposes no structure, cannot
mis-parse half-typed code; keyword classification via `#match?` predicates in
`highlights.scm`, generated from keywords.md's categories), plus
`tooling/zed-luna/`, the extension (extension.toml, language config with brackets
and comments, the queries) and a README walkthrough: `npx tree-sitter-cli generate`,
commit the generated parser to a repo, point extension.toml's repository/rev at it,
`zed: install dev extension`. Scope honestly noted: v0 does not highlight
interpolation inside strings, and the compiler's real parser remains a separate
artifact with a different job.

**R61 — tree-sitter.json.** Generation succeeded with the
CLI's no-manifest warning (ABI 14 fallback, harmless, Zed accepts it);
`tooling/tree-sitter-luna/tree-sitter.json` added (the 0.24+ manifest: grammar name,
scope, file-types, injection regex, metadata) so regeneration produces ABI 15
silently; README updated to say the warning was cosmetic.

**R62 — the grammar-compile triage.** Zed's "failed to compile grammar" is a
generic wrapper; the README gains a troubleshooting section with the three real
causes ranked: `rev` must be a pinned commit sha, not a branch or the scaffold's
placeholder; `src/parser.c` must be committed at that sha, Zed clones and compiles,
never generates; and ABI 15 (which R61's manifest now produces) requires a recent
Zed, with `generate --abi 14` as the compatibility move. `zed: open log` named as
the source of the real error text.

**R63 — the file:// URL fix.** The failure diagnosed from the config
itself: `file://home/...` parses the first path segment as a hostname (three
slashes needed for absolute paths), and the URL pointed at `src/` rather than the
repo root, which Zed clones before resolving `src/parser.c`, so the clone failed and
surfaced as the generic compile error; the rev and committed parser were verified
fine. README's local-path note expanded with both gotchas, a fourth triage entry
added, and the log locations (palette command plus on-disk paths for Linux and
macOS) written in.

**R64 — monorepo grammar option.** Answered: the grammar can live in the main repo
via the grammar config's optional `path` field (the tree-sitter-typescript
monorepo precedent), with the specific trap named: a nested `.git`
makes the outer repo's commits contain no grammar files (gitlink), so the inner
repo must be removed and the grammar committed into the main repo before the
outer sha can serve as `rev`; regeneration becomes a main-repo commit plus rev
bump, and a separate repo stays the recommended shape if the grammar is ever
published. README's install section gains the monorepo block.

**R65 — the stale-clone triage entry.** The log identified the real failure:
Zed clones grammars into the extension's own `grammars/` directory during dev
installs, and a leftover clone from the earlier `file://` attempts blocked the
retry against the new GitHub URL. Fix is `rm -rf tooling/zed-luna/grammars` and
reinstall; a `.gitignore` for that directory added to the scaffold (Zed's scratch
space, never committed) and the README gains triage entry five with the exact
error text quoted for grepability.

**R66 — regen-grammar.sh, the .gitignore, and the keep/delete ruling on tooling
files.** New `tooling/regen-grammar.sh`: clears the stale bits (Zed's clone cache
and the old generated `src/`), regenerates, commits ('regenerated
tree-sitter-luna'), pushes so the rev exists remotely before anything pins it,
derives the repository URL from `origin` (ssh normalized to https, Zed clones
anonymously), regenerates `extension.toml` whole with the fresh sha and the
monorepo `path`, recommits and pushes; runnable from anywhere in the repo, ends by
naming the Zed reload command. Root `.gitignore` added: the Zed scratch dir,
node_modules, wasm/build artifacts (generated `src/` explicitly *is* committed, the
comment says so), the make-archive zip, and environment noise. File retention
ruled: shiki-luna.ts **stays** (source of truth for the tmLanguage extraction and
the canonical machine-readable lexical surface).

**R67 — containerized regeneration.** regen-grammar.sh no longer touches local
npm: generation runs as a one-shot `podman compose run --rm` against a new
`tooling/compose.yaml` (node:22-alpine, the smallest official node image;
working_dir bind-mounted with `:z` for SELinux hosts; a named volume caches
npx's tree-sitter-cli between runs so only the first invocation downloads), with
`podman compose pull --quiet` first, the requested auto-re-compose, so the image
stays current and nothing stays resident. Rootless-podman ownership noted in the
compose comments (container root maps to the invoking user, generated files come
out correctly owned). Host requirements are now podman and git, nothing else.

**R68 — node:22-slim.** The compose image swapped from alpine to Debian-based
node:22-slim per the ruling, avoiding
musl's occasional misbehavior with native tooling; comment updated with the
rationale. First run after the switch re-pulls and re-warms the npm cache volume;
everything else is unchanged.

**R69 — the Containerfile.** The question exposed a real gap, not just a missing
convention: npx-at-runtime floats the tree-sitter-cli version, and the CLI version
shapes the generated parser, so generation was not reproducible from repo state.
New `tooling/Containerfile` (`FROM node:22-slim`, `npm install -g
tree-sitter-cli@0.26.10`, the version a known-good run resolved);
compose.yaml switches from a bare image to `build:` with a named local image, the
npm cache volume deleted (nothing downloads at runtime anymore), and the script's
step 2 becomes `podman compose build` (cached, instant when unchanged, and the
honest meaning of "auto re-compose") followed by the one-shot run calling the
baked-in `tree-sitter generate` directly. The project's same-inputs-same-output
philosophy now applies to its own tooling.

**R70 — the live-artifact fix.** Diagnosed from the log: R66's script carried the
R65 stale-clone nuke (`rm -rf zed-luna/grammars`) into routine regeneration, but
after a dev install that directory holds the **live compiled grammar** Zed loads
in place, so the script deleted the wasm out from under the registered language
("No such file or directory"). The nuke was correct only for its original case, a
repository-URL change invalidating the clone; in the steady state Zed fetches the
new rev into its existing clone and recompiles on reload. Script no longer touches
the directory (comment explains why, pointing at triage §5 for the URL-change
case); README's entry five rewritten to scope the nuke to URL changes with the new
error text quoted; recovery is one `zed: install dev extension`.

**R71 — the template made obviously invalid.** A "failed to fetch
revision main" error (the branch is master) traced to the archive's extension.toml
template still carrying the original `rev = "main"` placeholder, which the
drop-in of updated tooling files copied over the script-generated sha version, a
plausible-looking placeholder failing later and stranger than an invalid one
would. The template is now explicitly generated-file-marked with deliberately
invalid values (an all-zeros rev, a RUN-the-script repository) so any
non-generated copy fails at first contact with an error pointing at the script;
README triage entry one gains the fetch-revision symptom and the
extension.toml-is-generated-never-copied warning. Immediate recovery: run
regen-grammar.sh, reinstall.

**R72 — the glibc fix.** The container failure diagnosed from the error text:
tree-sitter-cli 0.26's prebuilt binary requires GLIBC_2.39, and node:22-slim is
bookworm-based (Debian 12, glibc 2.36); base image switched to
**node:22-trixie-slim** (Debian 13, glibc 2.41), same node major, same slim
variant, rationale committed as a Containerfile comment with the exact error quoted
for grepability. The base-image change busts the build cache automatically, so the
script's `podman compose build` step rebuilds without intervention; note that
`podman compose up` is not part of this flow, the pipeline is build plus one-shot
`run --rm`.

**R73 — the conditional nuke, reconciling R65 and R70.** The stale-clone error
returned legitimately: an install history that crossed a url change (file:// to
the origin-derived GitHub url), the exact case R65's nuke existed for and R70's
removal re-exposed. Both were half-right; the script now holds the synthesis: it
compares the existing clone's `remote get-url origin` against the url it is about
to write and clears the cache **only on mismatch**, announcing the repoint, so
routine regens preserve the live grammar and url changes self-heal, with the
manual command remaining documented for installs outside the script. Immediate
fix, once: manual nuke plus reinstall.

**R74 — the Shiki grammar rederived from the lexer spec.** A
full lexer specification (token inventory, modes, maximal-munch ordering, RE2
targeting, non-regularity flags); shiki-luna.ts regenerated against it as the new
source-of-truth citation, gaining what the approximation lacked: hex, binary, and
exponent numeric forms (the spec's exact patterns, including the
digit-on-both-sides-of-the-point rule that keeps `1..5` clean); `b"…"`/`b'…'`
bytes literals ordered before identifiers; `/…/imsxb` regex literals with the F2
division ambiguity approximated by a lookbehind heuristic (oniguruma affords what
RE2 does not; the caveat is in the header); block comments; `match!` as a unit
(its own pattern, since a trailing `\b` after `!` cannot match); `from`; and the
spec's unrolled-loop span forms adopted verbatim for portability. The vscode
tmLanguage re-extracted in the same pass, so both derived artifacts track the
lexer spec through one file. Separately, build/lexer.md is the natural home
for the spec document itself.

**R75 — canonical tree adopted; grammar promoted to the G-rulings; the script
split.** The canonical zip is the working copy now: specs under `docs/`,
their `make-archive.sh` (git-ls-files-driven, gitignore-respecting) replaces mine,
the root and zed-luna .gitignores restored (zip tools drop dotfiles), CHANGES.md
carried forward. **Grammar**: shiki-luna.ts regenerated against
docs/build/lexer.md's G-rulings revision, with the header now citing rulings
rather than assumptions, `from` reserved (G1), block comments non-nesting so the
begin/end pair is the complete rule (G3), command literals escape-free with the
no-escape fact commented at the pattern it shapes (G5), formal ASCII identifiers
over UTF-8 sources (G6), `match!` one token (G7); G2 stands deferred with the
working assumptions unchanged, G4 affects decoding not spans; the vscode
tmLanguage re-extracted in lockstep. **Scripts**: the monolithic regen script
retired per instruction and split as requested into
`tooling/generate-grammar.sh` (the containerized parser regeneration, no git)
and `tooling/publish-grammar.sh` (commit the grammar, push so the rev exists
remotely, R73's conditional clone-cache reconciliation, regenerate
extension.toml, marked generated-do-not-copy, recommit, push, print the Zed
reload step).

**R76 — the phantom dependency removed.** The spec repo has no node_modules, so
the `import type { LanguageRegistration } from 'shiki'` was a permanent TS2307 in
any editor opening the repo, flagging a dependency that was only ever
documentation. Replaced with a local structural type (TmRule plus LunaGrammar),
Shiki accepts grammars structurally, so the file is now self-contained and
editor-quiet everywhere, and the real type check relocates to wherever shiki is
actually installed, via an optional documented one-liner
(`const _check: LanguageRegistration = lunaGrammar;`). The extraction pipeline is
unaffected, it parses the object literal, not the types.

**R79 — gated secrets: per-capability secret authority, zero new machinery.** The
hole named, one `reveal` capability opening every secret, closed at the
effect site. Ratified signature (the variadic form, corrected):
`secret(raw: string|bytes, ...gates: type): secret`, gates are capability
**typeids** (`@dbCred`, tokens stay confined, the `&capability` params in the
sketch would have violated §3.1), zero gates means the default `[@reveal]` with no
spelling for an empty set, multiple gates are **AND**. The gate set rides the
value, and `reveal`/`revealBytes` drop their static `use (reveal)` for the dynamic
check, gate set ⊆ executing frame's grant, panic on shortfall: the **third
application of the one R39 check** (value-mediated calls, spawn, now secrets),
same bitmask word, same subset test. The laundering theorem extends verbatim;
the audit becomes per-gate (`use (dbCred)` lists exactly who can see the database
password) and `use (reveal)` is demoted to the default gate's key; `gatesOf(s)`
for check-before-reveal; re-gating is reveal-then-rewrap so changing gates
requires authority over the current ones by construction; `as secret` ≡
`secret(raw)`. The original constraint-based proposal (`can` inside
`where`) rejected for the reason now made a stated principle in constraints:
**predicates are functions of the value alone**, frame state is an illegal input,
because checked constraints become facts that ride values across frames and
frame-dependent truth would mint facts that stop being true in transit. The
`can` expression outside constraints deferred on YAGNI; compiler-sandboxing
recorded as latent (restricted root grant + the R39 check binds even
smuggled closures; missing pieces are an embedding API and resource limits).

**R80 — `can` scrapped entirely; sandboxing's mechanical core recorded.** The
`can` expression, left half-open by R79's YAGNI deferral, is now scrapped in every
form: no frame-inspecting operator exists anywhere in the language, grants stay
invisible to programs and are checkable only by exercising them (constraints,
principle paragraph updated). Compiler-driven capability revocation deferred with
its CLI/embedding API undecided, but the mechanical core is on the record in
capabilities: **the compiler modifies `main`'s `use` set and everything falls out
for free**, static propagation refuses what the root never granted, R39's dynamic
check binds smuggled closures, R79's gates cover secrets, no second enforcement
mechanism needed; resource limits remain the genuinely separate missing piece.

**R81 — the front-page example rewritten: fromJson plus match.** "A taste" now
reads a JSON config through the composition idiom (`fromJson(readAll(fd) as
json)`, bare-propagating in the errorable main) and dispatches on the result with
a four-arm `match` demonstrating the ratified semantics, type pattern with binder
(`table t`), `where` guards refining structure, a literal `undefined` arm for the
missing key, and `_` for chosen exhaustiveness, first-match-wins noted in prose.
The shapes-on-display note rewritten to name what the example now shows. En
route, one drift fixed, the old example's postfix `if arguments.empty()` lacked
the parentheses the `if` grammar requires (R46's desugar is `expr if (c);`).
The ask to match on the table structure surfaced a real gap now flagged
in match §12: structural table patterns in arms would slot in syntactically via
the R35 grammar but not semantically, destructuring's absent-key-binds-undefined
rule would make `['host' => h]` match hostless tables, so arms need a presence
rule before it lands, and the guard form is the recorded idiom meanwhile. The
canonical snippet regenerated.

**R82 — the R81 flag retracted; shape patterns were already ruled; the front page
gets them.** A challenge forced the review R81 skipped, and match.md §4
("Table and shape patterns") had ruled everything the flag worried about, all
along: presence semantics for named keys (§4.3's one deliberate difference, with
the extract-vs-test duality stated verbatim), keyed-partial with extras ignored,
unbounded nesting with clean fall-to-next-arm, literals and typed binders in
value position, as-patterns deliberately omitted. Flag retracted in §12 with the
honest reason, raised without reviewing the very spec it flagged. The forced
review paid twice: §4's summary line still said sub-patterns may be "`@T`
(type-tested)", pre-R27 drift (F14 ruled `@int` a compile error, type patterns
are bare types), fixed; and §4.3's "noted in both specs" claim was half-true,
the destructuring side's cross-note now exists. One nuance kept and flagged
rather than silently changed: the "for lists, partial works the same way" reading
diverges from §4's positional-exact rule, where prefix matching is spelled
explicitly (`[a, b, ..._]`), strictly more expressive since exactly-two remains
sayable; standing rule kept pending override. The front page upgraded to the
structural arms the example always wanted (`['host' => string h, 'port' => int
p]`), the shapes note rewritten, the snippet regenerated.

**R83 — publish-grammar.sh survives no-op regeneration.** Diagnosed on a fresh
checkout: `set -e` plus an empty commit, generation reproduced the already-committed
parser byte-for-byte (pinned CLI doing its job), `git commit` exited nonzero on the
empty stage, and the script died **before the extension.toml write**, which is
precisely what a fresh checkout needs even when the grammar is a no-op. Both commit
steps now guard on `git diff --cached --quiet` and announce the no-op; the
extension.toml regeneration is reached unconditionally, which also self-heals the
committed placeholder that full-archive syncs reintroduce (the R71 hazard in sync
form). Secondary note: the retired R75 monolith `regen-grammar.sh` was still being
run; delete it, the pair is `generate-grammar.sh` then `publish-grammar.sh`.

**R84 — the `const` "runtime seal" tension in variables.md resolved.** Three
passages read as a contradiction: §3 called `const` immutability "not a runtime
seal," yet the same section and §7's error table said a mutation "raises a
table-protocol violation at runtime," and §3 also described const-binding as
"sealing the copy." The conflict was wording, not design. `const` is a
**compile-time property of the binding** (tables §5.2, Amendment A); its runtime arm
is not a `const` flag being tested but the value already sitting in its
**permanently-immutable representation** — frozen storage with no mutation machinery
— so a dynamic-path write meets an ordinary table-protocol violation and the value
still never changes. "Not a runtime seal" is sharpened to "not a *revocable*
runtime seal," explicitly separated from the removed `freeze`/`thaw` machinery and
the program-settable `close`/`neverOpen` growth seals; "seals the copy" reworded to
"makes that copy deeply immutable"; §7's arm reworded to "on a dynamic path."
Swept: variables.md §3 (two paragraphs) and §7. The sweep was local — no other file
asserted a const *runtime* seal, and concurrency's "deep-frozen `const`, shared by
reference" and tables' "the const seal" already use freeze/seal in the compile-time
sense.

**R85 — comment syntax stays `//` + `/* */`; the `#`-comment switch rejected; shebang
and empty-regex ruled.** The open question: `//` names both a line comment and an empty
regex literal, indistinguishable in isolation. The proposal weighed was to retire `//` as a
comment in favor of `#` (freeing `//` for the empty regex, and buying `#!` shebang), which
would force attributes off `#[`. Rejected, for three reasons. **First, it targets the wrong
cost.** The genuinely hard part of the `/` overload is regex-vs-division, which needs
previous-significant-token lexer state (lexer F2), and `/*` block comments keep `/`
three-way regardless; dropping `//`-as-comment removes only the cheapest, already-settled
sub-case and leaves the state machine intact. **Second, the stated blocker was false.** `#`
line comments and `#[…]` attributes coexist lexically by the same attempt-order lever §8
already uses for `//` over `/*` (try `#[` before the `#`-comment), so attributes would need
no new spelling; the real objection is aesthetic (no established language pairs `#` comments
with `#[]` attributes, and `#[` becomes a jarring exception to "`#` starts a comment") and
not worth a surface change. **Third, the price is a 59-file, 4-grammar sweep**
(tree-sitter, VSCode, Zed, Shiki all encode `//`) against settled syntax, for a marginal
gain. The `//`-empty-regex clash was already resolved the right way (F2, §8: the comment
wins); this ruling makes the consequence explicit — an **empty pattern is `/(?:)/`** (an
explicit empty group, RE2-accepted, the spelling JavaScript adopted for exactly this
reason) or `regex("")`, never `//`. The two independent wins the proposal bundled are taken
**without** the switch: a **first-line `#!` is a shebang**, recognized only at byte offset 0
and only as `#!` (a bare `#` elsewhere stays a lex error, so `#[` and the shebang are the
sole uses of `#`), giving a directly-executable `.luna` script; and the empty-regex hatch
above. Swept: regex.md §2 (empty-pattern note), lexer.md §2 (shebang token + rule), §5 (the
bare-`#` note now excepts the shebang), §8 (shebang tried first, only at offset 0), and F2
(comment-wins sharpened, `/(?:)/` named, the rejected `#` path cited). **Companion work,
deferred to its own ruling:** the lexer cites a *`lexical-structure §1–§3`* authority for
encoding, identifiers, and comments that **has no file**; a new `comments.md` will become
the comment authority and retire the dead citation, and the **block-comment nesting**
question (currently non-nesting, G3) is reopened there — both out of scope here.

**R86 — `lexical-structure.md` created; the dangling encoding/identifier/comment authority
resolved; block-comment nesting deferred.** R85 deferred the comment authority to "a new
`comments.md`"; on inspection the lexer's dead citations were to *`lexical-structure §1–§3`*
and spanned **three** topics — encoding (§1), identifiers (§2), comments (§3) — so a
comments-only file would have left §1 and §2 dangling. The broader file is the right fix and
is what R85's forward reference should have named. `lexical-structure.md` now exists with
those exact three sections, so every `lexical-structure §N` citation in lexer.md resolves
unchanged (no lexer edits needed). Its content **consolidates already-ruled facts** rather
than inventing: UTF-8 required and checked at ingress (string-representation §8's discipline),
ASCII-only identifiers with no Unicode and hyphen = subtraction (G6, functions §5.6, keywords
§6), `_` the discard (wildcard spec), predeclared ≠ reserved (keywords §5), `//` plus
non-nesting `/* */` with documentation carried by attributes (G3), and the offset-0 `#!`
shebang (R85). Three small decisions were made where the corpus was silent: a **UTF-8 BOM is
forbidden** (a leading U+FEFF is an ordinary codepoint, not stripped, hence a lex error,
which keeps byte offset 0 meaningful for the shebang); **casing carries no semantics** (the
compiler enforces no capitalization, consistent with shadowable predeclared names — the
builtin error-type *convention* stays open, keywords §6); and the **regex/comment invariant**
is stated outright (§3.1): because `//` and `/*` are decided on the two-char prefix before the
regex-vs-division rule (lexer F2), a `regex` literal can never begin with `/` or `*`, so
`/**/` is an empty block comment and the two forms never contend. Block-comment **nesting** is
recorded as **deferred, not rejected** (§3), by decision — cheap to build (a depth counter)
but it changes the failure mode, and the need has not arisen. Swept: `docs/index.md` gained a
*Lexical structure* row and a *Lexer* row (the latter was missing from the map entirely).

**R87 — a type in a pattern is written after `:`; a bare identifier is always a binding.**
The corpus spelled a match arm's typed position prefix, `int n`. Two spellings were argued, and
readability decided neither. Builtin type names are ordinary **shadowable identifiers** (keywords §5,
modules §7), so under the prefix spelling a bare pattern position could be a type test, a binding, or
(via `nan`) a value test, and which one it was depended on **name resolution**: `match (x) { list =>
... }` type-tests while `match (x) { rows => ... }` binds, and exporting a `const cursor = constraint
{...}` upstream silently converts every `cursor =>` binding arm downstream into a type test. That is
Rust's const-pattern hazard without Rust's capitalization convention to survive it, and it is safe by
discipline, which the first commitment forbids. Marking the **type** rather than the binder makes a
pattern's kind decidable by syntax alone with one token of lookahead, and no declaration anywhere can
change what an arm means. Two alternatives were argued and dropped. **(a) Bare identifier = type
test, binders colon'd** (`x: any` to bind anything): it breaks match §4's own claim that "a match
pattern *is* a destructuring pattern with literals and type tests added", since `let ['x' => x] = tab`
binds while `match (tab) { ['x' => x] => ... }` would type-test, the same syntax meaning opposite
things in the two constructs §4.3 exists to reconcile; it is lossy, because a typed binder *supplies*
its type (as §2, §4), so `['name' => n: any]` on a `@person` source binds `any` where `['name' => n]`
binds `string` (destructuring §5); and it taxes the commonest atom (bare binders outnumber anonymous
type tests roughly 9:4 in the spec's own examples) to shorten the rarest. **(b) `is` instead of `:`**
(`_ is int`, `n is int`): it costs four exceptions where `:` costs one. `is`'s left operand is a
**value** in every existing use (is §2) and would become a binder; `x is int` is *already* a legal
open-ended-match arm (match §6), so deleting a scrutinee would silently reinterpret every arm, where
`x: int` is not an expression and fails to parse; the pattern `is` and the guard `is` would then
collide inside one arm (`x is int where x is int`), destroying §3's pedagogy; and it inverts is.md's
headline, "`is` never narrows," restated in six other files. The `:` costs exactly one exception, and
a small one: in a pattern `:` tests where in a declaration it asserts. Nothing is hidden by the reuse,
because a pattern's whole job is to be a predicate, so the arm's selection **is** the check, and the
invariant the annotation protects, *an annotation never lies*, holds in both positions (as §4).

The grammar is now stated, as match **§2.1**: `_`, `_: T`, `name`, `name: T`, literal, range, shape,
`{tag pattern}`, alternation, parentheses. A bare binder **inherits** the value's type; a typed binder
**tests and supplies** one; `_: T` tests and discards, and is `_` in *binding* position carrying an
annotation (wildcard §5's `fn (_, index)`, now typed), not `_` in type position (wildcard §7). The
semantics, match **§2.2**: `name: T` is `value is T` (total, never panics) followed by a fresh binding
of static type `T` (as §7). One emitted check, `is`'s cost per kind (type §7.1), the bind free. Two
consequences fall out of `as`'s existing rules rather than new machinery: a **disjoint** type is a
compile error, not a dead arm (as §5), and a **supertype** is irrefutable with its check elided, so
`n: any` is legal and lossy, which is exactly why the bare binder exists. The `|` collision
**dissolves** rather than being ruled: because a type occurs only after a `:`, `|` is the union
operator inside a type and the alternation separator outside one, and the two never share a position.
`n: int | string` is a union, `1 | 2` an alternation. **R28's pattern-grouping ruling is retracted**,
`(int | string) n` is gone, and parentheses survive only for the inverse, a typed pattern used as an
alternative, `(_: string) | 5`.

Three positions take patterns, two restricted. A **match arm** takes the full grammar. A **`catch`
clause** takes a **parenthesized** binder pattern: `catch (e)` inherits the root `error` and so
catches everything, `catch (e: diskError)` narrows, `catch (_: diskError)` narrows while saying out
loud that the value is discarded, `catch (e: ioError | typeError)` unions, and `catch (p: panic)`
replaces `catch panic p`. `catch error` and `catch someType` are **retired**, a bare name in a binder
position is a binding, never a type. The parentheses are new and required: they make `catch` the same
shape as every other clause head (`if (c)`, `while (c)`, `foreach (…)`, `match (x)`), where it was the
sole exception, and they resolve a real ambiguity the typed binder introduces, since `error` is both
the declaration keyword and the root type (errors §3), so an unparenthesized `catch _: error { ... }`
puts a `{` directly after a type where `error { ... }` is also the error-declaration form. The `)`
closes the type, which is also why `{` is absent from match §2.1's type-terminator set. A
**`constraint` body** takes a typed binder and nothing else:
`constraint { i: int where i >= 0 && i <= 255 }`. `int as i` is retired, which was the one place `as`
was a binder; `as` is now purely checked narrowing and the import alias, and match §4.2's as-pattern
rationale ("`as` is a checked-narrowing operator, not a binder") becomes true as written. A constraint
body is therefore an arm's `pattern where guard` with the pattern narrowed to one typed binder and the
body dropped, diverging in exactly one place: a constraint admits several `where` clauses because it
*reports which one failed*, and an arm takes one because a failing arm has nothing to report.

Prerequisite, and a standing gap it closed: **`nan` and `inf` are now keywords** (lexer §3), joining
`true`/`false`/`null`/`undefined` as the six **value keywords**. They had **no token at all**, absent
from lexer.md, keywords.md, and every declaration, while match §7 was built on
`match (x) { nan => ... }`; under the new rule a bare `IDENT` binds, so that arm would have bound a
fresh `nan`. They are **keywords by lexing and literals by role** (keywords §4): not literal tokens,
which are regexes over open-ended lexeme sets, and not predeclared identifiers, which would bind. The
spelling is lowercase `nan`/`inf` rather than `NaN`/`Infinity`, matching the other five and leaving
the reserved set with no capitalized member; `-inf` is `MINUS KW_INF`, and there being no unary `+`,
positive infinity is `inf`. Of the six, only `undefined` restricts what a program may *do* with it
(compare, never conjure); `nan` and `inf` are ordinary producible doubles. Named constants generally
are **not** patterns: `where c == exitCode.success` is the spelling, Rust's const-pattern rule
deliberately rejected. Type names stay shadowable identifiers, which is now harmless, because they
never appear bare in a pattern.

The forced sweep paid four times. **type.md §7** matched a bare `@stringBuilder` and then claimed it
"narrows `x`", using `x` in the arm body: a type test with no binder narrows nothing (as §7), so the
example was unsound; it is now `b: @stringBuilder => b->stringBuilder.append("!")`, with the general
rule stated, **the binder is what narrows**. **overview/types.md** said applying `@` to something
already a type "is an error", unqualified, contradicting type.md §1.1: it is an error in **type**
position only, and in value position `@int` is reflection yielding `type`, which is precisely why the
retired `@int n` spelling was self-refuting (R27's F14). **reflection.md**'s comptime sketch matched
`kind(t)`, a `TypeKind` **enum**, with bare `table =>` / `enumType =>` arms rather than the `{table}` /
`{enumType}` variant patterns enum §4 requires. **tables.md** called `list` a protocol ("a `@list`
match pattern"); `list` is a type, written bare after the `:`.

Swept: `match.md` (§2 rewritten, §2.1 and §2.2 added, §3, §4, §4.2, §4.3, §5; three internal section
refs were off by one, §6→§7, §7→§8, §8→§9, all consistent with §6 having been inserted after they were
written); `associativity.md` (pattern-grouping retracted, pattern position named as the third grammar,
the two stale "match §1" refs, `where`'s second home); `constraints.md` (§1, §3, §6, §10); `errors.md`
(§2, §5.2, §6, §8.2, §8.3 rewritten, §9); `keywords.md` (`as`, `where`, `panic`, `_`, the value
keywords, "constraints §2"→§1); `lexer.md` (§3, §4); `overview/types.md`; `type.md` (§1, §7, §7.1);
`as.md` (§4, §7); `wildcard.md` (§4, §7); `destructuring.md` (§5); `is.md`; `any.md`; `reflection.md`;
`enum.md`; `tables.md`; `int.md`; `double.md`; `bytes.md`; `json.md`; `serialization.md`;
`protocols.md`; `io-errors.md`; `io.md`, `csv.md`, `yaml.md`, `xml.md` (constraint bodies);
`internal-representation-of-variables.md`; `index.md` and `tooling/a-taste-of-luna.luna` (the
front-page example).

Not changed, deliberately: **function-type patterns.** `_: fn`, `n: fn`, and `n: fn (int): string` are
unspecified, and type §7.1's kind table has no row for them. The signature case is the one `is` that
is not O(1), and it collides with `as`'s per-call deferral, whose rationale in as.md §5.1 and
functions.md §3.2, *"a function's conformance is observable only when it runs"*, is **wrong**: function
types are not erased (overview/types), so the runtime value carries its signature. `as` defers because
it permits a claim that is not a subtype relation, which functions.md §3.2 says out loud ("allowed
*optimistically*"), not because conformance is unobservable. Flagged in type.md §7.1; it is the next
ruling. Also unchanged: the builtin error types' casing (`OverflowError`, `ArityError`, `IOError` vs
`typeError`, `ioError`), already flagged at keywords §6; and the tree-sitter grammar, which is
highlighting-only and carries no pattern rules.

**R88 — function narrowing: obligations eagerly, values per call; `is` on a signature is a
pairwise table.** The rationale the corpus gave for deferring a function `as` to each call was
false. It said a function's conformance to `fn (A): R` is "observable only when it runs" (as §5.1,
functions §3.2), but **function types are not erased**: the typeid is *signature plus errorability
and nothing else* (functions §3), so the real parameters, the real result, and whether the function
throws are all in hand the moment the `as` runs. Deferral was never forced by ignorance. `as` defers
because **`as` is licensed to assert a claim that is not a subtype relation**, which functions §3.2
already said out loud ("allowed *optimistically*") three lines below the false rationale, and such a
claim can only be tested against the calls that occur. The license has exactly one boundary, and it
is the ruling: **`as` may be optimistic about *values*, never about *obligations*.** An argument type
and a result type are beliefs about the calls that will occur, and being wrong is caught at the call.
Errorability is a caller obligation: you cannot believe a function will not throw and be checked
afterwards, because the check would arrive after the throw. A `&` parameter is an obligation too, a
write channel, and the calls that occur bound what a callee reads, never what it writes back. So
**kind, errorability, reference positions, and hopelessness are eager**; **argument and result
conformance are deferred**. Locality tightens with it: hopelessness is detectable at the `as` even
through an erased `fn`, since the typeid knows the real signature, so it panics **there** rather than
at some first call that may never come; the "an optimistic narrowing never called never panics" grace
survives, for optimistic narrowings only.

**Hopelessness is a disjunction, and the old gloss was wrong twice.** functions §3.2 made a
statically-known narrowing a compile error only when parameters *and* results were disjoint. That let
`fn (): int as fn (): string` through (a zero-parameter function has no disjoint parameters at all)
and `fn (int | string): R as fn (double): R` too, both of which panic on every call. **Or**, not
**and**: a narrowing is hopeless when *any* position is, a disjoint parameter, a disjoint result, a
differing `&` position, or a **required** parameter of the real function beyond the claimed arity
(§3.3.1's defaults decide it). The gloss "no function could inhabit both" is separately wrong: a
function value has exactly one signature typeid, so *any* two distinct signatures are value-set
disjoint, including the `fn (int): int` / `fn (int): int | string` pair the optimistic rule exists to
permit. The criterion is "no **call** could satisfy," never "no value could inhabit." New functions
§3.2.1 carries the narrowing table, headed by the fact that inverts most first guesses: **widening a
parameter narrows the function type**, so `fn (int | string): R as fn (int): R` and `... as fn` are
free widenings that can never fail, while the two forms that look harmless, widening a claimed
parameter and narrowing a claimed result, are the real narrowings and are exactly the ones that defer.

**`is` on a signature needs a third shape, and it is the one value-representation §4.2 already
names.** R87 made a pattern's typed binder `is T`, total and non-panicking, so `match (f) { g: fn
(int): string => ... }` must **decide** conformance rather than assert it. The wildcard ladder is a
tree (`fn (A): R <: fn <: fn!`, with `fn (A): R! <: fn!` alone), so function typeids occupy one
contiguous region with the non-errorable signatures as a prefix and `is fn` / `is fn!` stay interval
checks. The **leaves** are a DAG: signature subtyping is structural and contravariant in the
parameters, so `fn (int | string): (int | string)` is a subtype of both `fn (int): (int | string)` and
`fn (int | string): any`, which are incomparable, exactly the multiple-supertype shape §4.2 says
laminar intervals cannot encode. **The resemblance to errors is superficial and is refused outright**:
errors carry subtype rules too, but they are *single inheritance by construction*, a nominal tree
declared node by node, which is why the interval numbering serves them to the leaves; nothing about a
function type is declared, signatures being interned structurally, so there is no tree to number.
Signatures therefore take the other escape §4.2's own parenthetical names, a **pairwise table**: the
type universe is closed, function types are interned, so a program's distinct function typeids are a
finite set `F` enumerable at link time, `S <: T` is folded once structurally, and the runtime test is
one indexed load. `F` counts distinct written signatures, not call sites; a thousand of them is 125 KB.
Rejected: **typeid identity**, O(1) and trivially wrong, since it contradicts is §2's own definition
("is `x`'s current type a subtype of `T`") and would make `match` *weaker* than `as`, failing to match
an `f: fn (int | string): int` genuinely usable as a `fn (int): int`.

**The payoff, and its two boundaries** (new match §2.3). `as` claims and pays per call; `is` decides.
When `g: fn (int): string` matches, `real <: claim` holds, so the argument is within the claimed
parameter which the real parameter accepts by contravariance, the result is within the real result
which is within the claim by covariance, arity and errorability agree, and `&` positions are identical:
**every per-call signature check folds away.** A bare `g: fn` buys nothing, there being no signature in
the type to decide, so calls through it keep all four. And **no pattern discharges the capability
check**: a function's requirement set rides the value, not the typeid, so `is` never inspected it, and
a call through any `fn`-typed slot still verifies *requirement set ⊆ the executing frame's grant*, one
bitmask compare, panicking on shortfall. Narrowing a signature is a claim about **data**; authority is
not data. Capabilities and comptime-eligibility are confirmed **erased from the typeid** and borne on
the value, reflection-visible in principle; the laundering worry closes as capabilities §3.1's
**laundering theorem** already stated, a closure travels through capability-free code as inert data,
never as exercisable authority, and the shortfall panic fires at the **indirect call**, before the
body runs, never at the `use` inside it. Possession of the value is not possession of the grant.

**Two unswept rulings surfaced across four sites, one of them denying the panic this ruling
documents.** **R39** left residue in three places. *functions §3.1* asserted that capability-holding
values "cannot enter a `fn`, `fn!`, or signed slot at all, so every value reaching any function-typed
slot is capability-free": the pre-R39 second-class rule, repealed ninety lines earlier in the same
file. *capabilities §5.1*, which §3.1 **cites** as the authority for "fixed at creation," still said
"after creation, no further check ever runs," "an indirect call needs no check at all, because a
capability-holding value cannot enter a slot," and "no runtime capability state anywhere", all three
false under R39, and the second is precisely the dynamic frontier this ruling relies on. *capabilities
§8* propped the comptime sandbox on the same repealed rule ("a slot could not hold a capability-holding
value even at runtime"); the sandbox conclusion never depended on it, and R39's own argument is
stronger, at comptime the executing frame's grant is empty, so a requirement-carrying value invoked
there fails the dynamic check **vacuously**. The check's ordering is now stated where it belongs
(capabilities §5.1): a shortfall panics **before the callee's body begins**, so it refuses an
unauthorized call at the boundary rather than halting an effect in progress, which is what makes the
laundering theorem a safety property and not merely a detection one. **R43** left residue in one place.
*functions §5.2* was headed "It lives in the function type"
and said "the eligibility bit is part of the `fn` type," contradicting §3's post-R43 "comptime
eligibility left the typeid, joining capabilities on the value." R43 is also the only sound reading:
were eligibility in the typeid, `f as comptime fn (int): int` would be an optimistic claim about an
obligation, which this ruling forbids; being *derived* from the requirement set, which lives on the
value where `as` cannot reach it, it is un-launderable for free, and it needs no place in the type
because a comptime call requires a statically-known `const` callee in any case (§5.2's own next
sentence), so the compiler always holds the function itself.

**A corpus-wide check for the newly-ruled facts paid a sixth time.** Three specs asserted that *the*
subtype test is the interval check, which value-representation §4.2 has never said (unions decompose)
and which R88 makes doubly false (signatures index a table): `reflection.md`'s `isSubtype` was "the
interval check," `compiler.md` said "subtype tests compile to the two integer comparisons of the
interval check," both now dispatch by the shape of the target. Two specs claimed **`is` narrows**,
which is.md §3's headline denies and which R87 §2.2 and as §7 depend on: `exec.md`'s "`is`-narrowing"
and `errors.md` §8.3's "(`is SomeType`, or a following `catch`)" for recovering a concrete subtype;
both now name `as`, a typed `catch` clause, or a match arm as the narrowing form, with `is` as the
boolean gate. `is.md` placed `isSubtype` "in comptime reflection" two lines after citing reflection
**§3.1, the runtime tier**, and reflection.md and type.md both agree it is runtime; is.md is corrected.
And `pipeline.md` §5.2's **heading** still read "Stages are effect-free by construction" while its own
body, swept at R39, said that claim "rested on the repealed second-class rule" and weakened to the
ambient check; the heading is retitled. Nothing in the corpus now contradicts either ruling.

Swept: `functions.md` (§3.1's R39 residue, §3.2 rewritten, §3.2.1 added, §5.2 rewritten);
`as.md` (§5.1 rewritten and retitled); `capabilities.md` (§5.1 and §8, both R39 residue);
`internal-representation-of-variables.md` (§4.2 gains the function-signature shape);
`is.md` (§2's dispatch is by shape, not "two-tier"; §4 and §5's `isSubtype` tier);
`type.md` (§7.1 gains the wildcard-callable and function-signature rows; its R87 "open" flag retired);
`match.md` (§2 wording, new §2.3); `reflection.md` (`isSubtype`'s dispatch); `compiler.md` (typetable
emission); `exec.md` and `errors.md` (`is` does not narrow); `pipeline.md` (§5.2's heading).

Not changed, and flagged: **reflection has no named query for a function's requirement set.**
functions §3 says the fact is "readable at any boundary that needs it" and this ruling leans on that
for the capability story, but reflection §3's runtime tier lists `typeName`, `kind`, `isNullable` and
nothing else. Also unchanged: the builtin error types' casing (keywords §6), still open since R87.

**R89 — spread: one spec, and sequence contexts require a `list`.** R36 opened by saying the
corpus cited "a spread spec that did not exist" and wrote `expressions/spread.md`. The spec
did exist, in `bindings/`, which is why every citation said "spread spec" and none said a
path. So R36 founded a **second** spread spec and swept neither the first nor the two `Spread`
rows in `index.md`'s single table, leaving `bindings/spread.md` still listing as **open** the
three questions R36 had just ruled (streams spread, deep spread, call-site spread) and the two
files disagreeing about what an integer key does. Partial application, the one defect this
process exists to catch, and it hid a semantic contradiction for eighty-odd rulings. One file
now, `expressions/spread.md`; `bindings/spread.md` is deleted, its fold-with-running-index and
worked example, list-ness-as-emergent, and comptime spread merged in (none of it duplicated
elsewhere; its `{...}` gloss corrected to the bracketed table literal). The keeper is the
expressions one because **spread contributes values**: destructuring is the pattern-side
counterpart and keeps `bindings/`. Splitting one token's two halves across two directories is
what let them drift.

**The ruling that organizes the file: a table literal is the only spread context with a key
slot.** Keys survive it, under the fold. **Sequence contexts**, call arguments, command argv,
and interpolation, have no key slot, so they require a `list`. This derives all four contexts
from one distinction and adds no mechanism. **Argument spread therefore requires a `list`, and
spread contributes no rule to enforce it**: `f(...xs)` demands exactly what `someFn(xs)`
demands of a `list` parameter, because narrowing is never implicit (tables §2.3). A static
`table` is a **compile error**, the `someFn(tab)` error tables §2.3 already prints; a value
reached dynamically takes the `as list` check at the call, `typeError` on failure, the same
panic `as list` raises. Rejected: **take the values**, spreading whatever the table holds in
iteration order. It is the simpler sentence and it is what a spread token naively suggests, but
it would make `...` **the one implicit `table → list` narrowing in the language**: `someFn(tab)`
is a compile error while `someFn(...tab)` would silently reindex, so writing the token would
*loosen* the check it looks like it tightens. tables §2.3 has already ruled the two spellings and
each says what it means, `t as list` **asserts** that a non-list here is a bug, `t.values()`
**produces** a list from any table, and its own words are "nothing reindexes silently." Silent
reindexing is the bug class; ergonomics is not the axis. The consequence is recorded rather than
apologized for: `f(...t)` is deliberately stricter than `[...t]`, which reindexes `[5=>50]` to
`[50]` without complaint, because a literal is *building* a table, where integer keys carry no
positional contract, and a parameter list has one.

**Three further defects in R36's own text.** *Arity was wrong in the surplus direction.* §4 said
"panic on mismatch," but functions §3.3 **drops** surplus arguments (the rule that lets a callback
declare fewer parameters than the protocol supplies) and raises `ArityError` only on a deficit. A
spread of ten elements into a two-parameter function is legal, exactly as the written ten-argument
call is; corrected. *The rationale for positional-only spread was false.* §4 justified it with
"named arguments do not exist," while table-api's notation defines a keyword-only tail after a
`*,` marker and `merge`, `diff`, `intersect`, and `replace` all use one. Replaced with the reason
that is true and is this ruling's principle: an argument list has no key slot. *Spread is not the
materialization.* `collect(s)` **preserves** a key-value stream's integer keys (stream-api) while
the fold reindexes them, so the equation was false for exactly the streams it mattered for;
`[...s]` is `[...collect(s)]`, and `values(s)` for a values-only stream. Streams flow into
sequence contexts and into variadics **values-only**, that being the stream analogue of a `list`
(stream §1.1); a key-value stream needs `.values()` first, precisely as a keyed table does.

**`"$...xs"` does not lex, and is deleted.** lexer §6's `INTERP_IDENT` is
`\$[A-Za-z_][A-Za-z0-9_]*`, which `$.` cannot match, and the spread splice is defined only inside
`${ }` (`INTERP_OPEN` + `SPREAD`). `"${...xs}"` is the one spelling and had to be, since bare
`$name` is `DQ_STRING`-only while spread must also work in command literals, where no bare form
exists. R36's rejection of a panic-unless-every-element-is-a-`string` **rendering** rule stands
untouched and is now visibly a different axis from this one: that rule is about elements, the
`list` requirement is about shape.

**Stale citations, two of them R36's own and one inherited.** `operators §0.1` is the `.` token;
the no-`+`-on-tables rationale is `operators §0.4` ("What some tokens deliberately do NOT do"),
twice. `command §4` is the pipeline operator; `${...flags}` is `command §3`, twice, and `lexer.md`
cited §3 correctly, so the corpus disagreed with itself. `variables §5.2` is the `copy` operator;
copy-on-write value semantics are `tables §4`. And `flatten`'s cited signature had shed two of its
five parameters, restored, the fuller signature strengthening the very argument it was cited for:
four policy knobs (`depth`, `preserveKeys`, `onNoGet`, `asStream`) do not fit in a token, which is
why depth is a function and `[......t]` is not a thing.

Swept: `expressions/spread.md` (rewritten, absorbing the deleted file); `bindings/spread.md`
(deleted); `index.md` (its two `Spread` rows, in one table, collapsed to one);
`operators.md` (the `...x` catalogue row, which said "spreads a table/stream" of argument
lists too, and had no note of the third position); `table-api.md` (`merge`, R90). Verified
unmoved by the section renumbering: `command.md`'s and `lexer.md`'s citations of **spread §5**
(interpolation and command literals), and `await.md`'s **spread §2** for
`[...await promises]`, which is a values-only stream and so needs no `.values()`.

**R90 — `merge` appends: `preserveKeys` defaults to `false`.** `table-api.md`'s `merge` was
internally contradictory: its prose, "Appends `tabs` onto `tab` in order," says integer keys
renumber, while its signature defaulted `preserveKeys: bool = true`, which keeps them, so they
collide with `tab`'s and overwrite. Both cannot hold, and under the default the *documented*
behavior was the one you could not get: `[10, 20].merge([30])` was `[0=>30, 1=>20]`, not
`[10, 20, 30]`. The prose is right and the default was the error. Forced independently by R89:
spread §1.3 states `[...a, ...b]` is `a.merge(b)`, and operators §0.4 rests the whole
no-`+`-on-tables ruling on spread "already expressing merge" — under the old default that equation
was false in its integer-key half, and concatenating two lists silently overwrote. Three claims,
one of them with no argument behind it; the default gives way. `preserveKeys: true` survives as
the *other* operation, layering `tabs`' entries at their own integer keys so they collide, it is
simply not what merge means. The generalization is worth naming because it decides the rest of
that audit: **combiners reindex by default; per-element reshapers preserve by default.** `flatten`
already defaults `false`, "since keys collide across levels"; `merge` has the identical collision,
across sources rather than levels, and defaulted the other way.

Deliberately not swept, and now flagged: the **rest of `table-api.md`.** `preserveKeys` is a
per-method flag defined nowhere globally and still defaults `true` on `chunk`, `partition`,
`random`, and others; and the notation section leans on three parameter forms `functions.md` §3.3
does not define — the `...tabs` variadic, the `*,` keyword-only tail, and the `name?` optional
parameter. That is the table-api revision, not this one.

**R91 — the built-in table protocol is retired; the catalogue is built-in free functions.**
The corpus held three incompatible accounts of how a table operation is called: table-api §1
said "you may call `tab.map(...)`" — a dot-reached protocol member, impossible since functions
§3.4 ruled that `x.name(` is UFCS and that "UFCS never searches protocol meta pools"; tables
§3.3 said the catalogue lives in meta space behind bare `->` (`tab->map()`); and tables §4's
own examples write `myTable.sort()` and `&myTable.pop()`. Meanwhile `map` existed twice — a
stream free function and a table protocol member with different signatures — against §3.4's
own rule, "one name, one signature, first parameter is the receiver," whose tail flagged
exactly this std-shaping work. The ruling: **there is no built-in protocol.** Every operation
is a built-in free function, receiver first, reached by call or UFCS — the account the stream
API already followed and the examples already assumed. Free availability: no import, no
module; a local binding shadows the built-in, and a UFCS call through the shadow is a compile
error (not callable) — loud, and accepted. Dead with the protocol: bare `->` (the operator now
reaches only *named* user protocols), views §7.2's special case (nothing left to exclude from
`@@tab`), the "represented virtually" implementation note, and the members-not-assignable
rule. `&`-write-back is untouched: `&` at the call site assigns the return value back (tables
§4), however the call is spelled. Swept: `table-api.md` (stubbed to the successor map plus
deferrals), `iterable-functions.md` / `indexable-functions.md` (created, R92), `index.md`.
The rest of the corpus is a flagged remainder (Still open).

**R92 — one vocabulary over `iterable`; whole-input retention takes a `table`.** `iterable`
is a built-in type, the union `table | stream`, written bare like `list`. The catalogue
splits on one test: an operation whose semantics need only **ordered traversal of
`key => value` pairs** — lazy, short-circuiting, or bounded-memory — takes `iterable`
(`iterable-functions.md`: 47 functions, including `take` / `skip` / `takeWhile` / `dropWhile`,
formerly stream-only, now on tables too); an operation needing keyed access, table state,
positional mutation, **or the entire input at once** takes `table`
(`indexable-functions.md`: 22). The retention rule is the load-bearing half: `sort`,
`reverse`, `shuffle`, `groupBy`, `partition` cannot emit their first element before seeing
their last, so on a stream they would be a *silent* collect — hiding exactly the O(n) the
explicit bridge exists to show — and streams may be infinite, so the type keeps unbounded
input out of unbounded buffering; the stream spelling is `s.collect().sort()`. `random` is
the deliberate exception (reservoir sampling, O(num), single pass) and stays iterable;
`reduce` is the deliberate escape hatch for building retained data by hand. Output kind
follows the primary operand (first operand, for constructor-style `combine`): table in →
table out, stream in → stream out, and the `asStream` flag is retired from every signature.
Rejected alternative: an output-kind parameter for "merge two tables, get a stream" —
unnecessary, because `asStream(tab)` is O(1) and lazy, so bridging the primary
(`a.asStream().merge(b)`) already spells it with no new mechanism; the bridges' costs match
their explicitness (`asStream` free, `collect` the visible O(n), both total on `iterable`
and identity on their own kind). A stream passed as *any* argument is **taken**, extending
the `|>` transfer discipline (stream §7). `onNoGet` / `onNoSet` are dropped from every
signature and deferred — with `TableReadViolationError` / `TableMutationViolationError` and
the `canGet` / `canSet` grant semantics — to the protocol redesign; the deferrals are
recorded in the `table-api.md` stub. R90's audit, `preserveKeys` half: **discharged** — the
surviving defaults follow R90's rule (combiners `merge` / `flatten` reindex; reshapers and
pickers `chunk` / `partition` / `random` / `slice` preserve); its parameter-forms half stays
open below.

**R93 — every stream is keyed; the name mergers.** The values-only / key-value stream
dichotomy (stream spec §1.1) is erased: every iterable yields `key => value` pairs, and a
generator yielding bare values has **implicit keys** `0, 1, 2…` — a stream is to a table
exactly what a list is to a keyed table, and implicit keys behave precisely as list keys
(preserved by per-element functions, hence sparse after `filter`; reindexed by `values`).
The symmetry makes every key-facing function (`keys`, `keyOf`, `flip`, `keyFirst` /
`keyLast`, mode `{keys}`) total over `iterable`, and closes stream-api §9's key-aware
`peek` / `first` question: `peek` / `first` return values, `keyFirst` / `keyLast` return
keys, `foreach (k => v)` gives pairs. The mergers, one name per operation: **`empty` →
`isEmpty`** (joins the `isList` / `isConsumed` predicate family; bare `empty` reads as a
verb, which is `clear`'s job); **`concat` → `merge`** (on streams, merge is lazy
concatenation — duplicate string keys flow through in order and resolve at `collect`, last
wins, the same table `merge` would build); **`enumerate` → nothing** (it only made implicit
keys explicit, and they are always present); **the stream `values` collector → `collect`**
(`values` is everywhere the kind-preserving reindexing transform; a stream with undisturbed
implicit keys collects to a `list`, so the old collector's behavior falls out of the one
bridge instead of being a second one). Retired spellings are tabulated in
iterable-functions §3; do not reintroduce.

**R94 — the table→stream bridge is `toStream`, not `asStream`.** Renamed in-session, before
any sweep landed on the old name. `as` is the narrowing operator (as spec): `x as T`
reinterprets a value the expression already has, producing no new one. The bridge *builds* a
new value — a stream adapting the table's elements — and that is the conversion family's
territory, where every member is spelled `to*` and is an ordinary UFCS-reachable function
(conversion spec: `toInt`, `toDouble`, `toBool`, …). `tab.asStream()` claimed a narrowing
that is not happening; `tab.toStream()` says what it does. Two names deliberately keep their
spelling: the retired `asStream: bool` *flag* (R92) stays `asStream` in the log and the
retired-spellings table, since it names a dead thing; and `collect` does **not** become
`toTable`, because it is a consumer, not a conversion — it exhausts its source and retains
O(n), and its name carries that cost (R92's explicitness rule) where `toTable` would read as
free. Swept: `iterable-functions.md` (§1.3, §2.11, and the §3 retired-spellings table, which
now lists the old name); the Still-open grep list (the old corpus's `asStream` — stream-api
§7's function and every `asStream:` flag — now sweeps to `toStream` / the R92 kind rule).

**R95 — `->` is all protocol member access; protocol space is closed; views are retired.**
The protocol model is rebuilt on one move: a protocol's members live in **protocol space**
— per-protocol namespaced, reached only by `->`, and **closed at compile time** (every
proto block fixes its member set at definition) — and element space (`.` / `[]`) is
protocol-free, pure user data. Everything the old model fought follows from ending the
shared space: declared-element-member collisions (old §6.3), the `@P & @Q` disjointness
constraint (old §7.2), the declared-vs-dynamic install machinery (old §5.1–5.2), and the
built-in-name avoidance rule (old §6.4) are all structurally impossible rather than
checked. `->` resolves statically against in-scope protocols: bare `tab->m` when exactly
one declares `m`, qualified `tab->P.m` otherwise, unknown names a compile error — so
`undefined` never masks a typo. The one runtime question left is application (a dynamic
fact): a bare read of an unapplied protocol's member is `undefined` (two absences, one
rule, matching element space), a hard use — write or call — **panics** (a silent no-op
call is Objective-C nil messaging, the failure mode that parses as success; rejected),
and `?->` is the explicit soft form, short-circuiting argument evaluation like `?.`.
This ruling also settles a live contradiction: old protocols §10 said an unapplied reach
panics while §4.4 and views §3.2 said `undefined` — resolved as above (soft read, hard
panic). **Views are retired with the space they navigated**: `->` yields values directly,
chaining rides return values, `self` is the receiver typed `@CurrentProto`, `tab->P.m` is
pure qualification syntax producing no intermediate value, and `@@` (tables only) moves
into protocols §8. The §5.4.2 widening/`&`-alias hole closes by construction: no `.`
write can touch a protocol member, no `->` write can touch element data, and grants
travel with the member, not the binding. Swept: `protocols.md` (rewritten), `views.md`
(stubbed to a replacement map), `index.md`.

**R96 — the proto block is member declarations only: the ladder plus grants.** A protocol
contributes exactly one kind of thing, members, declared
`<const|let|var> [get] [set] name[?]: type [= default]` — three existing mechanisms
composing with their ordinary meanings (binding keyword = mutability, variables §1
including the §1.2 write-once optional; `?` = type; default presence = apply-time
omissibility, the same rule as function parameters, so there is no `required` marker).
The `meta` keyword is **retired**; its old sense (per-table private state) is an
ungranted member, and protocol-level constants fall out of **`const`'s one-binding
rule**: a `const` with a default is bound at *definition* — uniform across tables, a
protocol fact, reachable off the proto value (`person->species`), excluded from
equality, serialization, and initializers, and never per-table overridable (hence **no
virtual dispatch**: fn-typed members cannot be overridden per table); a `const` without
a default takes its one binding from a required apply initializer — a per-table
immutable, the record field. Mutable protocol-level state is inexpressible; shared
mutable state belongs to a task, per the concurrency commitments. **Functions are
`const` fn-typed members** — no separate category: `get` makes one public, ungranted is
a private helper, receiver first by value with caller-side `&`-write-back (the R91
catalogue convention; no `&` parameters). `P->fn` yields the bare function value
(receiver-first, so it composes with `map` directly); `tab->fn` uncalled is a compile
error (a bound method would be a stale snapshot under capture §2.1 or an alias, both
rejected; bake a receiver with an explicit closure). Grants are external-only (a
protocol's own functions always reach their own members), canonically ordered `get set`,
orthogonal (write-only is legal), and **a grant that can never be exercised is a
definition error** (`const … set`; `let set` on a scalar) — likewise **required ⇒
granted is a theorem** (no default + no grant = unbindable = ill-formed). The surfaces
sharpen to one boundary: **per-table `get` members = the equality surface = the
serialization surface; granted per-table members = the initializer surface**;
definition-fixed members are vacuous everywhere; `identityEquality` is retained for
hidden-state types. And ruled here: **fn values do not serialize** (no representation,
no way back, a security hazard) — `toJson` raises `typeError` on a fn in the
serialization surface, with `skipFunctions: true` to omit fn-valued slots instead.
Swept: `protocols.md`.

**R97 — application is pure machinery; initializers are data; requirements auto-apply.**
Custom `apply` functions are **dead**: application runs no user code, ever — it attaches
the protocol and binds its per-table members from initializers or defaults, atomically
(all-or-nothing, no observable partial state). What `apply` bodies did is covered by
constraints (validation), initializers (population), or ordinary factory functions
returning `@P` (everything else — no constructor concept, hence none of the constructor
failure modes: no init-order semantics, no partially built values, no overloads).
Initializers are a named, typed, compile-checked value list — the **apply operator's own
grammar**, deliberately not function named-arguments (that question stays open,
R89/R90 tail) — supplying required members and overriding `let`/`var` defaults;
definition-fixed and ungranted members may not appear. Two forms with a clean split:
the **operator** (`[] apply person(name: "Lucas")`, onto any table expression) is
**never errorable** — under this model a table's element data is *irrelevant* to
application, so the old shape-dependence (§7.4) and its whole errorability tier system
(§7.5–7.6) collapse; the **free function** (`&tab.apply(p, inits)`, R91-style with
write-back) is the dynamic form and carries the model's **single residual error**,
`ApplyError`: missing required initializer, unknown/unbindable initializer key,
initializer value failing type or constraint, or re-application with initializers. Bare
**re-application is a no-op** (idempotent, state kept — which keeps application monotone
and the fact/promise split sound); re-applying **with initializers is an error** (silent
data loss or broken idempotency otherwise). **Requirements**: a proto block may state
`apply otherProto;` — the same keyword because the semantics *are* auto-application
(transitive, idempotent, safe precisely because application is machinery); `require` as
a new keyword was rejected as both costly and a misnomer. The requirement graph is a
**DAG** (modules §2's argument verbatim), and `@B <: @A` falls out: a `@B` provably has
`A` applied. One restriction keeps initializer lists single-protocol: a requirement with
*required* members cannot be auto-applied — the target must have it applied already
(compile error in the operator form naming the missing requirement). Swept:
`protocols.md`; resolves old §11's apply-reach question (a built-in free function, per
R91) and its applied-check question (the closed space plus the O(1) tag test).

**R98 — the element-permission model is deleted; the R92 deferrals resolve by deletion.**
With protocols out of element space (R95) and grants compile-checked (R96), per-key
element permissions have nothing left to govern: a bare table was always fully
accessible to its holder, and protocol members answer to static grants. Deleted, not
deferred: **`onNoGet` / `onNoSet`** (bulk operations traverse element space, which
carries no permissions — the enums return to no signature, ever),
**`TableReadViolationError` / `TableMutationViolationError`** (grant violations are
compile errors, not runtime events), and **`canGet` / `canSet`** (retired from
indexable-functions; `has` covers presence, and there is no runtime grant to query).
This discharges the deferrals R92 parked in `table-api.md` and empties tables §6's
runtime model (the tables.md sweep itself remains flagged below). Swept: `table-api.md`
(deferral section rewritten as resolved), `indexable-functions.md` (§1, §5),
`iterable-functions.md` (§1.6, §3).

**R99 — the R95–R98 sweep, first pass: tables, the builder, secret, keywords.** Applying
the protocol redesign where it bit deepest, with three consequences the sweep forced into
the open rather than deciding silently. **`tables.md`**: §3.3 rewritten to the two-space
model (element vs. protocol space; `->` now legally appears left of `=` where a member
grants `set`, retiring the old "never assignable" absolute); §6's per-key permission
model deleted bodily (R98) — the section now states the positive rule (element space
carries no permissions; encapsulation lives in protocol space, compile-checked) and
absence collapses from three cases to two (absent → `undefined`, present `null` →
`null`; the denial case is gone); §4's write-back prose de-protocoled (no *built-in or
protocol function* takes a `&` receiver — the R91/R96 convention stated once); §8.1's
constraint examples respelled to free functions (`count(t)`, `values(t)`). **Forced
ruling one, §7 unified: derived tables are born open *and bare*.** A transformer reads
element space only, so it cannot reproduce a protocol's per-table member state, and a
protocol without its state is incoherent — so transformers shed protocols, uniformly.
This also resolves a tension the old text carried (access "propagates by key identity"
in §7.2 while §6.4 said derived values are born protocol-free): the shed side wins,
identity copies keep everything, and re-attaching behavior is an explicit `apply` that
must re-supply what the protocol requires. **`stringBuilder.md`**: rewritten to the
member model — `buf` is an ungranted per-table `var` member (under new-`meta` it would
have been one shared buffer for every builder in the program, the exact hazard R96's
retirement of the keyword was for), the surface is `const get` fn members, chaining is
`&b->append(...)->append(...)`, and `identityEquality` is declared. **Forced ruling two:
`take()` is retired.** It is inexpressible under the pure-receiver convention (one
return channel cannot carry both the string and the reset receiver) and redundant under
COW: `build()` shares the buffer with the produced string and the O(n) copy happens only
if the builder is appended to again — so build-and-drop *is* the zero-copy path, and
interpolation's lowering (build on a dropped temp) gets it by construction. Rejected
alternative: a `[string, @stringBuilder]` pair return, which buys nothing over
`build()` + `&clear()`. **Forced ruling three: protocol members may take catalogue
names.** The builder keeps `isEmpty` — `b->isEmpty()` (buffer) and `b.isEmpty()` (UFCS,
element space, vacuously true) coexist because the spaces are disjoint; the old §6.4
name-avoidance rule died with the built-in protocol, and the doc now demonstrates the
split instead of legislating around it. **`secret.md`**: no protocol content after all —
swept for a latent defect instead: two sections were both numbered §3.1; gated
construction is now §3.2. **`keywords.md`**: the `meta` row deleted (R96); `apply`'s row
rewritten (expression operator + proto-block requirement declaration; the dynamic form
is a free function, not a keyword use); `self`'s row updated (type in return position,
value in bodies — no view); `get` / `set` added as contextual modifiers; and in the
predeclared-name list, `view` removed (R95) and **`iterable` added** — an R92 sweep item
that had no home until now. The `?->` token is deliberately not added yet (deferred by
decision, with the lexer/associativity work). Also swept, discovered by the verification
greps: `indexable-functions.md` §2's stale pointer into old tables §6;
`concurrency.md`'s value-carried-enforcement cite (old tables §6.4 → §6.2, and its
protocol half dropped — grant enforcement is compile-time now, so only constraints
still "follow the value"); `operators.md`'s `->`, `@@`, and `apply` rows plus its
operators-run-no-user-code passage (`->` is protocol-member *access*; the call parens
are what run a protocol function, exactly as with UFCS; the statement-form
`tab apply proto` row respelled to the expression operator, the dynamic form being the
free function per R97); and `spread.md` end to end (its old flatten signature respelled
without `onNoGet` / `asStream`; `table-api` cites → the catalogue files; and every
"values-only stream" translated to its R93 equivalent, a **list-like** stream — one
with implicit, undisturbed integer keys — including the R89 variadic-fill note and the
§2 fold-vs-collect distinction, which now bites only for *explicit* integer keys).

**R100 — the R95–R98 sweep, third pass: coalescing, `toString`, json, functions.** Four
files, and the one genuinely load-bearing translation of the whole sweep.
**`optional-access-and-coalescing.md`**: rewritten to the two-axis model. The R99 flag on
`???` resolves in its favor — its cut (absent-or-null vs. value) is entirely on the
*value* axis, which R98 never touched, so both coalescers survive verbatim; only the
denial axis dies, and the file now says where it went: **not deleted but moved to compile
time** (a forbidden access does not compile, protocols §3.1). The write-side tables lose
their grant rows; a `???=` overwrite is unconditionally legal, so both compound forms
share exactly one failure, the add-path `OpenViolationError`; the read-to-classify
`TableReadViolationError` caveat and the permission-throws-through-coalescers ruling are
deleted (the latter's three-row table is two rows now); a stale `freeze` disclaimer went
with them. Added: a **protocol space** section — the unapplied protocol is one more
absence under the same rules (`undefined` on bare read, coalescable; `?->` for calls,
argument-short-circuiting like `?.`), members of an applied protocol are **never absent**
(application binds every member, so `??=` has no protocol-space role), and a member's
*value* being `null` is the ordinary `???` case. **`conversion.md` — the forced
translation: the interface pattern.** Old `stringify` declared "its one member:
`toString = meta fn`", assuming each applier implements a protocol function — an
*abstract member*, which the member model does not have (protocol functions are
definition-fixed, R96; there is no per-applier override, deliberately). The faithful
translation uses only ruled machinery: **a required fn-typed member**,
`const get toString: fn (any): string;`, bound per application as an apply initializer
(protocols §4.2), immutable after, with non-errorability still contract-not-courtesy
(the initializer is checked against the declared member type, so no `!`-typed renderer
can enter). Dispatch respelled `value->stringify.toString(value)` — a qualified fn-member
read-and-call (protocols §3.4), not a protocol-function call, which is precisely what
lets every application carry a different renderer; the "earlier draft ill-formed" note
rewritten (bare `->toString` is no longer impossible, merely scope-dependent, which is
reason enough to qualify a dispatch entry point). This is the pattern for every
interface-shaped contract under the member model, and the spec now says so. It also
closes conversion §6's first open question ("`stringify` signature and totality
contract", which waited on "the protocol spec's meta-function conventions"): the
conventions arrived, the answer is the declared member type, and the bullet is removed;
the `fromString` question stays open, respelled as the pattern in reverse. One honest
consequence recorded: a renderer is a `get` fn-typed per-table member, so it sits in the
serialization surface and meets the fn rule — `toJson` on a `@stringify` value is a
`typeError` unless `skipFunctions` is set. **`json.md`**: §2.1 added — the serialization
surface stated per R96 (element space + `get`-granted per-table members;
definition-fixed and ungranted members never serialize, with the round-trip argument),
`skipFunctions: bool = false` added to both writers (per-call on `toJsonDynamic`, baked
into the generated writer on `toJson`), fn values raise `typeError`; open questions gain
the protocol-member nesting shape, and the `fromJson`-into-shapes item now names its
mechanism (apply + initializers over the granted surface). **`functions.md`**: §3.3's
arity example respelled (`myTab.filter`, UFCS); §3.4's `->` bullet rewritten (bare or
qualified `->`, no view form, no "meta pools"); §3.4's flagged std-shaping tail marked
**discharged** (the catalogues satisfied it, R91–R92); §4's errorability cross-reference
replaced (the dead custom-`apply` `: self!` and §7.5 cites → an errorable protocol
function and the dynamic `apply()`'s `table!`); §5's capability citation corrected
(protocols spec → capabilities spec).

**R101 — the sweeps completed: equality, the stream family, `?->`, and the tail.** The
final pass; with it, **the R91–R93 and R95–R98 sweeps are complete** — no spec file still
speaks the pre-catalogue or pre-redesign language (the examples were verified already
clean). **`equality.md`**: §4.4's proto example modernized to the member model, and
**§4.5 added** — the R96 equality surface as a numbered rule: applied-protocol sets must
match *as sets* (order not load-bearing), each protocol's `get`-granted per-table members
compare by `==`, ungranted members never do (incidental by declaration —
`identityEquality` is that rule's other half, not an exception), definition-fixed members
are vacuous, fn-typed members compare by identity; §4's opening and the summary table row
carry the addition, and the `view`-equality open question is retired as mooted (R95).
**`stream.md`**: §1.1 rewritten — "values-only vs. key-value" is erased for implicit vs.
explicit keys (R93), with the implicit keys stated to be *real* (key-facing functions see
them, transforms preserve them, `values` reindexes them, undisturbed they collect to a
`list`); §5.1's bridges respelled (`toStream` / `collect`, the retired flags noted); §7.3
extended with the R92 rule that passing a stream to *any* catalogue function takes it.
**`stream-api.md`**: restructured to the stream-only surface it actually owns —
producing, `peek` / `isConsumed`, `foreach`, restart — plus an orientation table over the
shared catalogue; the absorbed transform/collect/bridge sections are gone,
the key-aware-peek question is recorded closed (values via `peek`/`first`, keys via
`keyFirst`/`keyLast`, pairs via `foreach`), and the open questions trim to three, the
infinite-consumer guard staying open (iterable-functions §1.4 cites it, now at §6).
**`range.md`** and **`control-flow.md`**: enumeration prose respelled to implicit keys —
observable behavior unchanged (`foreach (k => v in 10..20)` always gave the index), but
the model is now uniform and the keys are real, `keys` and `keyOf` included.
**`associativity.md`** tier 1: `x->P` generalized to `x->name` (bare protocol-member
access), `x?->name` added, notes updated for assignability-where-granted. **`lexer.md`**:
the deferred **`?->` token lands** — `OPT_PROTO_ACCESS`, regex `\?->`, slotted into the
maximal-munch ordering (`??` › `?->` › `?.` › `?`). **`wildcard.md`**: the unused-parameter
example moves from `map` to `reduce` — under the catalogue signatures the old
`map(fn (_, index) => ...)` would need a `mode` argument (and would arity-error without
one, functions §3.3); `reduce`'s two-argument callback (`fn (_, item)`) makes the point
with no mode at all. **`regex.md`**: `text->find(pattern)` → `text.find(pattern)` (UFCS).
**`constraints.md`** §7: its cross-reference respelled — "protocol *element* types
(protocols §5.4)" → "protocol *member* types (protocols §3.3)"; the
checked-on-write / trusted-on-read analogy survives intact, since member writes still
check the declared type wherever the site cannot discharge it statically. `index.md`'s
Stream API row updated to the slimmed scope.

**R102 — producers produce streams; the string API sheds its flags.** The convention gets
its name: everything that generates a sequence from a non-sequence source — generators,
ranges, `io`'s `lines()`/`chunks()`, and now the string API — returns a **stream**, with
retention always the explicit `collect()`. `strings.md` was the last holdout (eleven
`asStream: bool` flags, a `stream | table` return convention, and a "materialize by
default" stance nothing else shared); all eleven flags are deleted and
`findAll` / `split` / `lines` / `codepoints` / `graphemes` / `characters` return `stream`,
with `lines`' inexplicable `table` return fixed by the same stroke and `slice`'s
vestigial flag dropped (one string in, one string out). The cost is one word in the small
case (`s.split(' ').collect()[1]`) — and the compiler may fuse `collect(split(...))` into
the eager build, an elision, not a semantics. **`bytes()` splits along the
producer/conversion seam**: `bytes(str): stream` is the iteration view (octets as ints);
`toBytes(str): bytes` is the conversion to the packed value (`to*` family, R94), the
inverse of `fromBytes`. Also swept while in the file: §12's builder summary — a **R99
straggler**, missed because the grep pattern "meta fn" does not match "meta functions" —
respelled to `&b->append(...)`, `take` noted retired; `join`'s glue-first receiver
deleted in favor of the ruled catalogue signature (the exact "receiver position
wandering" functions §3.4 flagged); `toInt`/`toDouble` respelled `int!`/`double!`
(postfix-errorable convention); `isValidUtf8`'s "future `bytes` type" updated (it
exists); §14's build-transfer question marked resolved by R99. **Discovered and flagged,
not fixed**: the conversion family (`toInt` over `string`/`bool`/`double` with differing
signatures and errorability across `strings.md` and `conversion.md`) still has the
per-receiver variants that functions §3.4's one-name-one-signature rule forbids — the
catalogues' half was discharged (R100); the conversion family's half is open below.

**R103 — stream destructuring: take-what-you-bind.** Positional patterns accept a stream
source, pulling **exactly as many elements as they bind**. Exhaustion binds the remaining
targets to `undefined` — the stream's ordinary absence, the answer `peek` already gives —
and surplus is simply left in the stream; neither is an error. This is deliberately *not*
destructuring §1.1's exact-length rule, and the ruling names why the asymmetry is
principled: the table rule is a **shape assertion**, meaningful because a table's length
is checkable in O(1) before binding; a stream's length is unknowable without consumption
and may be infinite, so a stream pattern is a **take-request**, and the no-silent-loss
philosophy does not bite (nothing is asserted, and the tail remains recoverable via a
rest binding or `restart`). **`...rest` binds the remaining stream, not a list** — lazy
head/tail decomposition with nothing buffered (on a table, rest collects; on a stream,
collecting would defeat the point). **The destructure takes the source** (the `|>`
transfer discipline): `rest`, if bound, is the one live handle. Two guards: keyed
patterns reject streams (no random access — compile error where statically known,
`typeError` otherwise), and **match arms reject streams** (a failed pattern test would
have consumed elements it cannot restore; streams are identity values to `match`, never
structure). Swept: `destructuring.md` (§1.4 added; intro, §5's rest type, §6),
`stream.md` (§2.1 added).

**R104 — bytes: `foreach` yes, `iterable` no.** The criterion that excluded strings from
iteration becomes the stated rule: **`foreach` consumes anything with an unambiguous
element sequence.** `bytes` passes — every element is unambiguously a byte — so
`foreach (x in b)` (and `foreach (i => x in b)`, offsets as keys) is direct; a bare
`string` fails (bytes, codepoints, or graphemes?) and keeps choosing its unit through
producers. But **`iterable` stays exactly `table | stream`**: admitting `bytes` would
break kind-follows-primary at every transform — `map`'s output cannot promise `0..255`,
`filter` cannot leave a sparse packed buffer — costing either ~47 per-function special
cases or an implicit bytes→stream conversion, and Luna does neither. The catalogue is
reached by the explicit bridge instead: **`toStream` widens to `iterable | bytes`** (a
union parameter, the documented no-overloading pattern), the single place `bytes` touches
the catalogue, yielding ints; `collect` of a byte stream is a **list of ints** (no
special case), and repacking is an explicit build — a `toBytes(iterable)` conversion is
flagged open below. `bytes.md`'s promised direct `b.map` / `b.filter` (§2, §6) are
**retracted** accordingly. This closes the bytes-iterability flag standing since R91's
landing. Swept: `bytes.md`, `control-flow.md` (the foreach-source rule),
`iterable-functions.md` §2.11.

**R105 — restartability: the immutable-snapshot rule.** `canRestart` is decided by one
rule: **a stream whose source is an immutable retained snapshot is restartable** — string
producers, ranges, and `toStream` over a table or `bytes` (the COW capture *is* a
snapshot, the case easy to miss); generator functions stay source-dependent per stream
§4, since a generator over a socket cannot promise replay. The rule's cost, asked and
answered: a restartable stream **pins its snapshot** for its lifetime. Not a real
problem — it is ordinary value lifetime, identical in kind to a closure's deep-`const`
capture (functions §2.1) and to a string slice pinning its parent's buffer (string-api
§6, the in-corpus precedent), and the escape is the ordinary one: `collect` the small
result and drop the stream. Swept: `stream.md` §4, `stream-api.md` §4, `range.md`.

**R106 — the conversion family unified: three prefixes, three contracts.** The last
standing violation of functions §3.4's one-name-one-signature rule — `toInt` in three
per-receiver variants (`string → int!`, `double → int!`, `bool → int`), `toDouble` in two
— resolves by the **distinct-names** arm, not the union arm, because this family is the
union pattern's weak spot: errorability varies with the input, so a union signature
(`toInt(v: string|bool|double): int!`) would force the `try` tax onto the provably-total
`bool` path — a signature that lies in the safe direction is still a signature that lies.
The resolution recognizes **three different operations wearing one verb**, and gives each
its prefix, tabulated in conversion §2: **`to*` is total, always** (`toString`, `toInt`,
`toDouble`, `toBytes`, `toJson`, `toStream` — seeing `to` means no error handling);
**`parse*` acquires from bare text, always `!`, and names the *target*** (`parseInt`,
`parseDouble`, `parseBool` — the input type, universal `string`, says nothing, so the
name must); **`from*` decodes a typed carrier, always `!`, and names the *source***
(`fromJson`, `fromBytes`, `fromYaml` — the output, ambient `table`/`string`, says
nothing, so the name echoes the input). The principle: *the name carries whichever end
the signature doesn't make obvious.* The families never compete — `parseJson` would mean
"text → `json`", which already has its one spelling (`raw as json`, the constraint
entry), so it does not exist and `fromJson` keeps its name; the `parseFromJson`
contortion dies with the false dilemma. Noted, not papered over: `from*` is uniform about
naming, not about where validation runs (`fromJson` trusts its constraint-validated
input; `fromBytes` validates raw octets itself). **`double → int` is a policy, not a
conversion**: the retired `toInt(d)` silently truncated; it becomes the **policy verbs**
`trunc` / `round` (ties away from zero) / `floor` / `ceil`, each `fn (d: double): int!`,
deliberately outside the prefix families — they are decisions, not conversions, and the
choice is now visible in the source. Survivors, each exactly once and total:
`toInt(b: bool): int`, `toDouble(n: int): double`. Swept: `conversion.md` (§2 rewritten
around the contract table, §4, §5), `double.md` §7 (the four verbs), `strings.md` §4
(`parseInt` / `parseDouble`) and §14, `functions.md` §3.4 (the discharge note now true in
full), `bool.md` (already conformant — `toInt(b)` *is* the surviving `toInt`), and the
examples, where the sweep surfaced two latent drifts fixed with cause:
`one-billion-rows.md` **indexed a `split` result** (unindexable since R102 made it a
stream) — rewritten to R103 stream destructuring, which the example now showcases; and
`testing.md`'s `parsePort` used `n as int` on a `double`, violating the as-never-converts
rule (as spec §3) — rewritten to a direct `parseInt`. `fromString`-as-open-coercion stays
open (conversion §6), unchanged.

**R107 — `toBytes` widens; the `to*` contract is precise about panics.** The R104 open —
repacking an iterable of ints into a `bytes` — resolves into the **existing name**:
`fn toBytes(src: string | iterable): bytes`. Two observations make the name legal:
constraint violations are **panics**, not declarable errors (constraints §7.1, bytes §2),
and panics are signature-exempt (functions §4, "just about every function can panic") —
so the iterable arm, which checks each element against the `byte` constraint, carries no
`!`, and the union R106 forbade for `toInt` is clean here: *both* arms are `!`-free (the
string arm cannot even panic — a string's octets are bytes by construction), so neither
forces a `try` tax on the other. `parseBytes`, the floated alternative, is rejected by
R106's own table: it would be the one `parse*` taking no text and carrying no `!`,
eroding both halves of a one-ruling-old contract — and "parse" misdescribes an operation
that decodes nothing (the ints are already values; only the packing changes). Semantics:
the iterable arm is a **bulk append**, morally the `b[] = x` loop it abbreviates,
inheriting its per-element `typeError` panic — and panic is *right*: a non-byte int out
of your own transform is an invariant bug, not the data-dependent recoverable failure
that makes `fromBytes` errorable (world octets may not be UTF-8; your map's range is
your contract). A stream argument is taken (iterable-functions §1.5). Sharpened
alongside, in conversion §2: the contract table's "**never**" means never **`!`** —
panics stay possible in `to*` as everywhere, with `toJson`'s `typeError` on fn values
(json §2.1) and `toBytes`' constraint panic as the in-family examples; the contract is
"no error *handling*," not "cannot fail on misuse." Swept: `strings.md` §9,
`conversion.md` §2, `bytes.md` §6; the R104 open is retired below.

**R108 — named arguments and variadics: the call surface completed.** The R89/R90 flag —
three parameter notations used across the std surface and defined nowhere — closes as
functions §3.3.1–§3.3.3. **Named arguments** (§3.3.2), on the PHP rules: always optional,
pure ergonomics (skipping defaulted parameters; `a.merge(b, preserveKeys: true)`),
positional-first (a positional after a named is a compile error), usable with any
function including a type-erased `fn` — parameter names ride fn values as runtime
metadata, and are therefore **contract**: renaming a std parameter is a breaking change,
stated in the spec. Double-binding and unknown names error on the established
static/dynamic split: compile error against a known signature, the new
**`NamedArgumentError`** panic (errors §2's tree, the sibling of `ArityError` — arity is
the count-mismatch binding panic, this is the name-mismatch one) through erased calls.
One deliberate asymmetry named: surplus *positional* arguments stay dropped (§3.3, the
callback idiom) while a surplus *name* panics — an extra positional means the callee
ignores it; a wrong name always means the caller was aiming at something. The PHP 8.1
associative-spread-becomes-named-arguments behavior is **rejected** ("an evil, evil
footgun", ruled): spread into arguments remains a list-only sequence context (spread
§4); names are visible at call sites, never manufactured from data. Function resolution
is untouched — names bind arguments, never select functions. **Variadics** (§3.3.3):
`...name: T`, collected as a **`list`** always (zero arguments → `[]`, each element
checked against `T`, bare is `any`, no declarable default) — and the R35 unification
**now holds**: the variadic is destructuring's trailing rest in the *positional*
parameter sublist, with what follows outside positional space. **Only defaulted
parameters may follow a variadic**, named-only by construction — a *required* named-only
parameter would make named arguments mandatory at every call, contradicting their
always-optional charter. The `*,` keyword-only marker is **retired as redundant**
("after the variadic" already says named-only); the four catalogue signatures shed it.
Call-site spread composes as the identity (`f(...xs)` re-collects to `rest == xs`,
COW-cheap; list-like streams fill variadics, R89). **`name?` settled** (§3.3.1): `?` is
only ever the type (`T | null`, uniform with proto members, R96); a parameter `p?: T`
with no written default reads as `= null` — sugar, not a divergence. And the convergence
R97 hedged on is embraced: apply initializers and named arguments share one surface
(`name: value`) by design, binding members and parameters respectively — protocols §4.2
and §10 updated, the initializer-grammar open closed. Swept: `functions.md`
(§3.3.1–§3.3.3), `errors.md` (the panic tree), `iterable-functions.md` (§1.6, four
signatures), `spread.md` (§4's rejection bullet, §7 resolved), `protocols.md` (§4.2,
§10), `associativity.md` (argument punctuation).

**R109 — the growth seal is removed: tables carry no seal state at all.** `open()` /
`close()` / `neverOpen()` are deleted, and `OpenViolationError` / `InvalidOpenError`
with them — §5.2's freeze/thaw argument transferred verbatim to the growth axis: under
copy-on-write value semantics a callee receives a copy and tasks never share a mutable
table, so nobody can add a key to *your* table but you, and a growth seal protected a
table only from its own holder — a three-state runtime flag, a revocability
distinction, and two panic types spent encoding *discipline* in a
safety-by-construction language. The old §5 design note had already confessed the
direction ("better expressed as a compile-time contract… under review"); the
replacements now exist, and the removal record names them (tables §5.1): a fixed shape
as contract → a **protocol** (compile-checked member space, R95–R96); an element-space
invariant including a fixed key-set → a **table-level constraint** (tables §8,
value-carried, elided where provable, `list` the built-in instance); the `neverOpen`
optimization claim → **`const` tables** (Amendment A) and the deferred `toImmutable()`
(§5.2.1). One use has no zero-setup replacement, deliberately: accidental key creation
(`tab['tpyo'] = v`) is now guarded only by a *declared* invariant — an invariant you
care about is declared, not toggled. What the deletion buys: **element-space operations
have no runtime errors at all** (indexable §5's inventory is empty — R98 took the
permission errors, R109 takes the seal errors; ambient panics only, as everywhere);
**`??=` and `???=` are total** (the seal was their only failure mode; both compound
tables lose their error rows); **`&`-write-back is ordinary assignment** (§4.2's
"flag-respecting structural update" had no flags left to respect — governed by the
binding's mutability and declared constraints, like any assignment); and tables §7
simplifies to "derived tables are born bare." Swept: `tables.md` (intro, §4.1.1's
seal parenthetical → the declared-invariant note, §4.2 rewritten, §5 restructured as
the two-axis removal record with §5.2 / §5.2.1 preserved and subsection numbers stable,
§7), `indexable-functions.md` (intro, §2 → removal record with its section number kept
so references land, §3's legality note, `splice` / `fill`, §5 — where a stale "denial"
mention from before R100 was also caught), `iterable-functions.md` (intro,
`prepend` / `append`), `optional-access-and-coalescing.md` (write-side totality, both
tables, the sealed-tables section deleted, the laziness ruling), `bindings/variables.md`
(the `const` paragraph — where two stale "table-protocol violation" phrases, R95–R98
residue, were discovered and respelled as `typeError` panics), `index.md` (two rows).
`indexable-functions` drops from 22 functions to 19; `defer.md` and the build-cache
spec's `open()` / `close()` are file handles and untouched.

**R110 — error equality: the identity surface; `toTable`.** Equality §7's oldest open
resolves as **structural-minus-trace, made principled**: `a == b` for errors iff the
same error **type** (nominal, no erasure — the enum-variant rule) and the **identity
surface** deep-matches by `==` — `message`, the declared fields, `data`, and `cause`
(recursively, each level by its own surface) — with **`stacktrace` never comparing**:
the trace is runtime-attached provenance, written by `throw`, recording *where* the
error happened rather than *what* it is, so two equal errors thrown at different sites
are equal, which is exactly the tests-and-dedup case `==` exists for. This is the
**surface principle's third instance** (protocols' granted members, R96; tables'
element space), now stated as one sentence: *equality compares what the author
declared; what the runtime attaches is not identity.* A premise from the discussion
corrected on the way: the stacktrace is **not** a `secret` and cannot be one
(`stacktrace: table`, sealed but readable, errors §2.1 — with the documented
`stacktrace.isEmpty()` idiom; and `secret` wraps `string | bytes` only, secret §6), so
the secrets-never-equal trap does not fire — though **secret contagion** is now stated
explicitly where it was only derivable: a container whose compared surface holds a
secret (a table element, an error field) is never equal, including to itself, the same
family as nan; guidance recorded (don't put secrets in compared fields). **`toTable`**
lands as the surface reified: `fn toTable(e: error): table` — total (`to*` contract),
*the* definition of the surface (`==` is typeid plus `toTable` equality), and the
shape-matching bridge (`match (e.toTable()) { ['code' => 11] => … }` rides ordinary
table patterns while the type axis stays with typed binders / `is` / `@`). It claims
the global `toTable` name under one-name-one-signature; nothing else wants it. Swept:
`errors.md` (§2.2 added), `equality.md` (§2's list, §5's error bullet and the secret
contagion line, §6's row, §7 resolved), `conversion.md` (§2's table, §5's catalogue).

**R111 — secrets widen to `table`; the gate-constraint idiom; the stacktrace becomes a
secret.** Three rulings in one motion. **The payload set gains `table`** — §6's old "there
is no meaningful secret table" met its counterexample: data whose *structure itself* is
the disclosure, the stacktrace (frames leak paths and internal shape) being the motivating
case. The kind tag goes three-way, `revealTable` joins the extractor family, and the
doctrine is re-scoped rather than deleted: **wrap the leaves** when only values are
sensitive (the credentials object stays the canonical example), **wrap the table** when
the shape is the secret — the whole-table secret is the exception, not the default. The
challenge was run and found obligations, not blockers, all discharged in the sweep: the
`stacktrace.isEmpty()` idiom (unreadable through a secret) is replaced by
**`wasThrown(e: error): bool`**, a dedicated predicate disclosing one bit and no
contents; the crash reporter becomes a named reveal boundary (secret §5.1's
infrastructure pattern — and user-facing display now redacts traces *by construction*,
the display concern from R110's discussion solved as a feature); and **the R110/R111
interlock is stated in three files**: because R110 already excluded the trace from the
identity surface, wrapping it in a secret adds no equality contagion — had equality been
ruled structural-in-full, this widening would have made every error never-equal to
itself. Discharged in passing: the `revealBytes` deferral (`bytes` exists). **The
gate-constraint idiom** delivers "secrets parameterized over capabilities" with zero new
mechanism — no generics, the `json` pattern over the immutable base `secret`:
`export const dbSecret = constraint { s: secret where gatesOf(s).exists(@dbCred) };`
entry-checked once, then `fn (cred: dbSecret) use (dbCred): conn!` tells the whole story
(authority in `use`, material in the type, `reveal` joining them at the effect site with
the existing requirement-⊆-grant test, statically discharged through constraint-typed
parameters in matching frames); convention recorded — a module exports its secret
constraint beside its capability. **A membership operator was considered and scratched**:
the draft spelling `@dbCred in gatesOf(s)` would have made `in` a membership operator,
which keywords §6 explicitly reserved against ("`in` remains spoken for by `foreach`") —
and the survey surfaced that protocols §8's `stringBuilder in @@b` example (inherited
from the retired views spec) had been illegal under that ruling all along; both spellings
land on the catalogue's `exists`, the note stands, and `in` stays foreach-only. The
trace's gate is the default `[@reveal]` for now, with the dedicated-trace-capability
question flagged (errors §10). Swept: `secret.md` (intro, §3, §3.1, §3.3 added, §5, §6),
`errors.md` (§2.1, §2.2, §6.1, §10), `equality.md` (the interlock clause),
`protocols.md` (§8's example).

**R112 — call-site delegation: `use` on a call; the dynamic check stays frame-local.**
The R39 contradiction is resolved by *addition*, not by picking a side. Capabilities §5.1
said value-mediated calls check against "the executing frame's granted set (the frame's
declared `use`)" — frame-local, under which a `use`-free function invoking an effectful
closure panics, the guarantee that a declaration bounds its dynamic extent. §3.1
simultaneously promised "callback-taking APIs accept effectful functions with no special
cases," which frame-locality makes false (`each`'s frame holds nothing). Two earlier
resolutions were examined and rejected: an **ambient / task-root grant** (the check
nearly vacuous within a task — "every function implicitly holds `main`'s capabilities"
for the dynamic frontier, extent purity lost, recoverable only by an opt-in `pureFn`
constraint, purity-as-opt-in in a language whose charter is authority-as-opt-in); and a
**dynamic-grant statement** (`grant io { … }` — ambient authority manipulation,
degrading the audit from "read the declarations" to "trace the grants"). The synthesis:
**the frame-local check stands, and a frame's grant is its declared `use` plus what
callers explicitly delegated into it** — a clause on the call, in the same spelling:
`someFn(cb)` panics when `cb` needs io (the negative case, now a worked example);
`someFn(cb) use (io)` extends io into that call's dynamic extent, legal only where the
delegator itself holds io (statically checked). Delegation is extent-scoped, feeds the
**dynamic frontier only** (value-mediated invocations and reveal gates — named calls
still require declared `use`, everywhere, at compile time), and `spawn f() use (io)` is
the explicit spelling for granting a task. §3.1's promise becomes true as written: the
*API* has no special cases; the caller authorizes at the site. The audit strictly
improves: `grep "use (io)"` now returns declarations *and* delegations, one search for
the complete authority story. **Reuse of `use` over a new `with` keyword, ruled**: the
unified reading is real (capabilities flow where `use` names them — a body's extent or a
call's), position-resolved dual roles are the established device (`apply`, `error`,
`comptype`), the grep unification *requires* one spelling, and `with` would add a
keyword with JS's worst associations. Grammar: the clause wraps one complete postfix
expression, no postfix may follow it, operators and statement modifiers compose outside;
decided at one token (`use (` after a postfix expression vs. after a keyword-introduced
header), LR(1). Every corpus phrase "the executing frame's granted set" stays true —
its *definition* gains the delegation component in one place. Swept: `capabilities.md`
(§3.1 ×2, §5.1, §5.2 added), `keywords.md` (`use`'s row), `associativity.md` (the
clause). R88's flagged reflection query (`requirementsOf`) stays open but is now
**decoupled from safety**: extent purity is the default again, so no `pureFn` bandaid is
needed.

**R113 — secrets completed: union `reveal`, `canReveal`, `revealStackTrace`,
`<secret>`, delegated serialization.** Five rulings landing on R112's foundation.
**`reveal` returns the union** `string | bytes | table` — one extractor, superseding
R111's `revealBytes` / `revealTable` days after they landed (the log preserves the
chain): the "no overloading; unions instead" doctrine applied to reveal itself, with the
payload narrowed like any union (`as`, `match`) and §3.1's static kind tag dissolving
into ordinary union typing — less static precision, full uniformity. **`canReveal(s):
bool`** is the probe form to reveal's assertion form — the same gate ⊆ grant test
returned instead of enforced, the hard/soft pairing of `.`/`?.` and `->`/`?->`, and the
panic-free render-or-redact idiom (`canReveal(s) ? reveal(s) : '<secret>'`). **The
`reveal*` convention**: capabilities whose purpose is revelation are `reveal*`-prefixed —
`reveal`, and now **`revealStackTrace`**, the trace's dedicated gate (resolving R111's
open; the crash reporter holds it; `grep "use (revealStackTrace)"` audits who may see
internal structure) — so `grep "use (reveal"` returns every revelation authority,
declarations and delegations alike. **The placeholder is `<secret>`**, replacing
`<redacted>` on every display path (toString, interpolation, `debugJson`, error display):
it names *what kind of thing* was concealed, so a reader knows to look for a gate rather
than wonder which redaction policy fired. **Serialization ruled** (the flag standing
since R96): `toJson` renders every secret as `'<secret>'` — serialization is a display
path and concealment-on-display is the secret's designed behavior, so no error (contrast
fn values, a structural impossibility) and no skip flag; lossy by design. Revealed
serialization is **explicit twice over**: both writers take
`revealSecrets: fn (s: secret): string | bytes | table = null`, and the idiomatic call
delegates the gates at the site —
`toJson(cfg, revealSecrets: r) use (dbCred, revealStackTrace)` — with revealed tables
serialized recursively, revealed bytes routed through `string.fromBytes` (the one
revealer-path error), and declining spelled by returning the placeholder. Swept:
`secret.md` (§3.1, §4, §5, §7), `errors.md` (§2.1, §10 resolved), `json.md` (§2's
signatures, §2.1), `command.md` (two placeholder mentions; prose uses of "redacted" as a
verb stay).

**R114 — call-site delegation does not breach the comptime sandbox (amends R112).** The
review question: did R112 break the "comptime needs no sandbox because effects are
structurally impossible" guarantee (capabilities §8)? **It did** — the hole is
`comptime render(tpl) use (exec)`: `render` is eligible (its declared set is empty, it
only *invokes* a closure argument), the delegator-holds check passes at module top level
under `main`'s grant, and the value-mediated check passes because the delegated `exec` is
now *in* the frame grant — so `exec` reaches inside a comptime evaluation. The guarantee
had an unstated premise: **`use` appeared only in declarations, which eligibility
inspects.** R112 added a second `use` site (the call) that eligibility does not inspect,
and the premise silently failed — the "no sandbox needed" assertion would have been false
after R112 without a fix. Closed by three rules, all now in the spec: **(1)** a comptime
boundary **resets the frame grant to ∅**, regardless of what the enclosing runtime frame
declared or was delegated — a hard floor no `use` of either kind can raise, and now
stated as the premise §8 rests on; **(2)** **`comptime f() use (X)` is a compile error**
(ruled a hard error, not a vacuous no-op: `use` in that position is purely runtime and
holds zero compile-time meaning) — the `comptime`/delegation interaction R112 never
considered, the sibling of `spawn`'s narrowing; **(3)** delegation is **invisible to
comptime-eligibility**, which reads declared `use` only — it *could not* contribute
soundly, since eligibility is a fixed property of a value (§5.1) while a delegation is a
property of the caller, so letting it flip a callee's eligibility would make a value fact
depend on who calls it (the same reason it stays out of §6's inference). The laundering
theorem holds at comptime again: the only non-comptime authority in reach is one the
compile-time frame was never granted, and neither `use` site can manufacture it. A second,
independent §8 argument (no non-comptime capability *instance* exists at comptime, so the
dynamic check fails vacuously) was already correct and is unaffected — belt, brace, and
bolt still agree. Swept: `capabilities.md` (§5.2's two carve-outs, §8's boundary-reset
premise and the vacuous-check phrasing), `functions.md` §5.5 (eligibility reads declared
`use` only).

**R115 — cancellation is specified alpha semantics, runtime-initiated only.** The
concurrency review found the family's largest contradiction: `concurrency.md` built
fail-fast (§4), structured lifetime (§6), and the guarantees (§7) *on* cancellation as
current semantics, while `await.md` §3 said "there is no cancellation in the alpha."
Resolved in concurrency.md's favor — the alternative was examined and found untenable:
without cancellation, fail-fast degrades to fail-slow (scope exit waits on the slowest
unrelated sibling), a task blocked on a dead socket hangs program shutdown *permanently
with no in-language remedy*, timeouts become impossible forever (§8's own no-time-limits
resolution cites cancellation existing), and structured concurrency loses the co-feature
that makes scoped tasks worth having. The semantics (new §6.1): **cooperative,
suspension-point-delivered, refused-on-entry** — `cancelled` (a runtime-minted panic,
now in errors §2's tree) is delivered *instead of* performing the suspension point's
operation, the same before-the-effect principle as the R39 check, and a parked task is
interrupted at the park (the blocked-io fix); **observable, never stoppable** —
catchable like any panic (uniformity kept), but re-delivered at the next suspension
point, the pending flag uncloseable by user code, with the safety proof recorded:
catch-resistance is exactly as strong as never suspending, which is the
already-conceded compute-hang carve-out, so zero new attack surface; **defers run
uncancelled, unconditionally** — and are therefore *the compensation context* (a catch
block's io gets re-delivered; a defer's completes), with body-maintained progress state
as the exit-reason channel and the misbehaving-defer hang accepted as a residual beside
logic-bug hangs; **runtime-initiated only** — fail-fast and scope exit cancel, no user
`cancel(p)` exists, and timeouts / `awaitAny` / deadlines stay deferred *as surface*
over these semantics. The Luna-specific asymmetry is stated in §6.1: the classic
async-exceptions blast radius is a shared-state blast radius, and Luna deleted the
shared state — a cancelled task's partials are invisible copies, its handles already
taken, its promise resolves; only the external world remains, the existing carve-out.
Swept: `concurrency.md` (§6.1 added, §7's two carve-out bullets, §8's cancellation open
resolved), `await.md` (§3 rewritten from full deferral to surface-only deferral),
`errors.md` (the `cancelled` row).

**R116 — error collection is per-promise; the stream-of-`T!` form is retired.** The
second contradiction: concurrency §4 promised "await into a stream of `T!`" for
collecting failures, while await §1.1 ruled streams have no error channel (a failed task
panics at the pull). await.md's side wins — it is the newer text and the one consistent
with the stream model: the stream-collecting `await` is fail-fast in stream form, and
collection is **individual** (`try await p` per promise, where the declarable channel
exists), kept honest by ordinary errorable-value rules. Swept: `concurrency.md` §4 (the
paragraph rewritten, the retirement recorded inline).

**R117 — promise confinement wins; the circulation rule made precise.** The third
contradiction: concurrency §3.1 ruled promises confined (compile error crossing spawn
boundaries — the premise of the await-DAG deadlock proof), while await §4's open floated
"it moves" (transfer + taken, like streams). Confinement wins, because the deadlock
guarantee cites it; and the review forced the precise circulation rule: a promise flows
through **bindings and streams only** (single-pass, scope-local — the §5
`map(fn (x) => spawn f(x))` composition, load-bearing for await §1.1) and may **not**
enter retained storage — a table element would let a copyable, boundary-crossing
container carry it — nor be captured, passed into, or returned from a task; `collect` on
a promise stream is likewise an error (await the stream, then collect the *results*).
Compile error where statically evident, panic otherwise. Swept: `concurrency.md` §3.1,
`await.md` §4 (the open resolved).

**R118 — the task root; concurrency aligned with R112; three opens closed.** The
R42-era closing entry — "capability scoping at spawn: none… no narrowing-or-widening
mechanism" — was falsified by R112 (`spawn f() use (io)` *is* the widening mechanism).
Superseded in place: a task's **root grant** is the spawned function's declared
requirement set **plus spawn-site delegation**, checked against the spawner's grant at
the spawn; frames inside follow the ordinary R112 rules from that root. The §5 examples,
which predated the catalogue and the pipeline spec, are respelled legal:
`map(spawn expensiveThing)` (spawn is a word-prefix operator, not a passable value) →
`map(fn (x) => spawn expensive(x))` with the R112 delegation annotation where the work
is effectful, and `|> await` (await is not a pipeline stage) →
`await (xs |> map(…))` per await §1.1; await.md's tier number corrected (12, not 11).
Closed by pointing at the now-correct text: stream-api §6's parallel-transformers open
(concurrency is opt-in per stage; no transformer is implicitly parallel), stream §8's
parallel-consumption open (streams transfer with the taken state; two live cross-task
handles cannot exist), and concurrency §8's capability-scoping open (the task root is
the mechanism). The await-surface open is trimmed to its one genuinely-open remainder,
`awaitAsCompleted` versus fail-fast. Swept: `concurrency.md` (§5, §8, the closing
entry), `await.md` (§1), `stream-api.md` §6, `stream.md` §8.

**R119 — channels: the stream receive end, the shared `sink`, the owner-task pattern.**
The last major missing piece lands as `channels.md`, on the shape §8's old open predicted
and this design confirmed. **Creation**: `let [tx, rx] = channel(capacity: int = 0)` — a
destructured two-list; `0` is rendezvous, `n` buffers with backpressure. **The receive
end is literally a `stream`** — the whole catalogue applies unmodified, parking on empty
is ordinary stream consumption, `canRestart` is `false` by R105's own rule, and
exhaustion *is* the closed signal (receive-from-closed is a stream ending, not an
error). **The `sink`** (a new predeclared type) is the one deliberate exception to
single-ownership in the stateful class, governed by the principle that makes the
exception precise — **ownership follows readability**: a stream is taken because reading
is stateful consumption; a sink has no readable surface (no peek, no count — "once sent,
it's gone"), so sharing it shares no readable state. Sinks are **shared** on every copy
and crossing (the taxonomy row is capabilities', for capabilities' reason; the channel
interior is runtime machinery beside the scheduler), which is fan-in — the feature; the
residual mutual observables (interleaving, backpressure timing, finished-ness) are all
synchronization-class, never data-class, so §7's no-data-races survives verbatim. MPSC
now; select and MPMC deferred. **Sent values cross by the spawn taxonomy unchanged**
(eager deep copy for mutables — §2's non-atomic-refcount argument forces it at this
boundary too — `const` shares, streams/builders transfer, promises forbidden per R117);
"gone, poof" is ruled as no-shared-view, in-flight values owned by the runtime alone.
**Parked sends and receives are suspension points** (the R115 list grows), so
cancellation delivers there, refused-on-entry. **Completion is per-handle**: `finish(tx)`
relinquishes one handle, the stream ends when the last is finished or scope-dropped, and
there is **no whole-channel close** — which dissolves multi-producer close coordination
entirely (nobody can close a channel out from under a sibling). The name is `finish`
because `close` is unavailable under one-name-one-signature: io's
`fn close(&fd: file) use (io)` differs in reference mode *and* requirement set, which a
union cannot carry per-arm (and defer.md's `f.close()` vs. io's `close(&fd)` drift is
flagged for the io sweep). Send after finish, or to a departed receiver, panics —
**`ClosedChannelError`**, new in the panic tree — rare under structured lifetime, since
producers parked on sends receive `cancelled` at the park when the consumer's scope
fails. **The owner-task pattern is now real**: the counter example in channels §5 is
R96's "mutable static" as an owning task with reply sinks riding request tables —
protocols §2.1's pointer finally has a referent, and the R95–R98 open closes as *an
answer, not a deferral* (statics stay inexpressible by design; the owner task is the
expression). **`sync` variables considered again and rejected again**, citing
concurrency §5's own words: reintroduced shared state, false safety on compound
operations, hidden cost — the owner task is `sync` with the synchronization made
explicit and visible. **The honest cost, stated in bold in both specs**: §7's "no
deadlocks" weakens to "no lock or await deadlocks" — **channel-wait cycles exist** (two
tasks parked sending to each other's full channels), classed with logic-bug hangs,
contained by scope-bounding, cancellable at the parks, not structurally prevented; and
one leak shape is flagged (a sink sent through its own channel keeps it alive forever).
Swept: `channels.md` (created), `concurrency.md` (§2.1's sink row, §6.1's suspension
list, §7's deadlock guarantee, §8's channels open resolved), `protocols.md` §2.1,
`errors.md` (the tree), `keywords.md` §5 (`sink`), `index.md`.

**R120 — the BEAM scrutiny: five deferrals named, one softened.** The concurrency model
was audited against Elixir/BEAM, the SOTA. Where it stands: even on isolation (both
share-nothing-by-copy), **ahead** on structured lifetime (BEAM processes free-float and
leak; Luna orphans are structurally impossible), effect containment (BEAM has no
capability analogue), bounded-by-default channels (BEAM's unbounded mailboxes are its
classic overload death; Luna's rendezvous default makes backpressure the default), and
failure defaults (unawaited-error elevation, fail-fast); **behind** on hang *recovery* —
BEAM survives its own deadlocks because call timeouts are ubiquitous, and Luna currently
cannot express "wait, but not forever." Hence the notes, each now on the ledger:
**(1)** timeouts + `awaitAny` / select are deferred and **named the top post-alpha
priority** (concurrency §8) — *safety, not convenience*: the admitted channel-wait-cycle
deadlock has no in-language recovery until they land; a deadline is a cancellation and a
select is a race, riding R115. **(2)** **`std/time.md` created as a full deferral
record**: nothing in the corpus can read a clock, sleep, or build a timer (a
retry-with-backoff is unwritable today); two constraints are ruled now (`sleep` is a
suspension point; the timeout family is race-against-`sleep`, so the module and the
surface land together), everything else deferred. **(3)** capacity-as-decoupling
guidance in channels §1 (rendezvous maximizes both backpressure and wait-cycle risk).
**(4)** the stdlib patterns layer recorded in channels §7 — `call(tx, req)` (the
`GenServer.call` shape), the supervisor loop, the registry task; library, not language,
wanted especially once timeouts land. **(5)** unconditional kill (BEAM's
`Process.exit(:kill)`) recorded as nonexistent and **extremely unlikely** ever to exist —
softened from "never" at Lucas's direction, since the Go backend (which cannot kill a
goroutine) is the forecloser and a backend change could reopen it; concurrency §7 and
await §3 both carry the phrasing. Also acknowledged in the audit, not actioned: the
crossing taxonomy's six rows are the model's honest complexity concentration (BEAM has
one row — everything copies), the taken state is a runtime lesson where Rust teaches at
compile time, and task observability (BEAM's observer) has no story yet. Swept:
`concurrency.md` (§7, §8), `await.md` (§3), `channels.md` (§1, §7), `std/time.md`
(created), `index.md`.

**R121 — the io review: the stream convention for files, creation-authorized lazy
effects, three deferral records.** The io family's verdict: the failure model is the
best-reasoned corner of the corpus (the three-category table; io-errors' five-fates
errno partition, where every errno the target can return has exactly one row) — but §2
missed the protocol redesign, the `&fd` convention contradicted the settled model, and
the review surfaced one genuine capability-model gap. Fixed: **(1)** io §2's "meta state
(protocol-private)" — an R99-family straggler — respelled as ungranted per-table `var`
members, the builder's shape. **(2) The `&` is gone from every file signature** (`close`,
`flush`, `append`, `appendLine`, `write`, `seek`): a file is a **referent-stateful**
value in the transferred/taken class, "like a stream or a builder" by io's own words, and
`close` *marks the referent's terminal state* — the concurrency §2.3 model — so file
operations follow the **stream** convention (take the handle by value, mutate the
referent, no write-back), not the COW-table convention. The R119-flagged
`&fd`-vs-`f.close()` drift resolves in **defer.md's favor** — it was right all along;
seven call sites swept (`index.md`'s front page, both big examples, log-scan, tests,
await §3's quote), and channels §5's `finish`-not-`close` rationale re-grounded on the
capability axis alone (which was always sufficient). **(3) Lazy io ruled
creation-authorized** — the interesting find: `lines(fd)` performs its reads at *pull*
time, possibly in a `use`-free frame, with no invocation check (streams are consumed by
syntax, not called), which made the laundering theorem's literal statement false for
lazy carriers. Ruled (option (a)): the theorem's honest general form is now stated in
capabilities §3.1 — *every capability exercise is authorized by a declared `use`, at the
exercising call or at the creation of the value that carries it* — with the stream as a
pre-authorized effect in motion, the §5.2 trust model verbatim; io §6 carries the
companion paragraph. **(4)** io-errors §4's `interrupted` open **closed by R115**:
`EINTR` absorption and cancellation are separate mechanisms (syscalls restart
transparently; cancel-pending is checked at the park, `cancelled` refused-on-entry) —
user code sees neither. **(5)** file streams ruled **non-restartable** (a live cursor is
not an immutable snapshot; R105) in io §6 and stream §4, whose "a file can be re-opened"
example was the drift; re-traversal is explicit, `seek(fd, 0)` plus a fresh view.
**(6)** the `sink` wordage collision with R119's type reworded in io §2.1/§4. **(7)**
Three more absences become decisions: **`std/platform.md`** (the most load-bearing stub
in the corpus — `println`'s *default parameter* reads it today), **`std/system.md`**
(the metadata boundary io §9 names, under the separate `system` capability), and
**`std/net.md`** (the largest missing std family — with its gating dependency stated
plainly: no network API before the timeout surface, the R120 lesson applied
prospectively). Healthy and untouched: the capability story, the `path` constraint, the
printing surface, the per-format composition seam, and exec's secret boundary. Swept:
`std/io.md`, `std/io-errors.md`, `capabilities.md` §3.1, `stream.md` §4,
`channels.md` §5, `await.md` §3, `index.md` + five example/spec call sites;
`platform.md` / `system.md` / `net.md` created and indexed.

**R122 — error casing: camelCase everywhere; the R87-era flag closes.** The oldest small
flag in the file resolves the way the evidence always leaned: **every error and panic
type name is camelCase**, matching the roots (`error`, `panic`), the always-camel
builtins (`typeError`, `outOfMemory`, `cancelled`), and the std family (`ioError`,
`fileNotFound`, `commandError`). The
eight live PascalCase holdouts renamed in place across twelve files: `arityError`,
`namedArgumentError`, `overflowError`, `divisionByZero`, `closedChannelError`,
`applyError`, `writeOnceViolationError`, `stringBoundaryError`. **Historical mentions
keep their dead spellings deliberately**: the retirement records (tables §5.1's
`OpenViolationError` / `InvalidOpenError`, the R98-retired violation errors) name things
that no longer exist, and their names are frozen in the record — renaming a tombstone
would falsify the history it preserves; the same holds for this log itself. One
collision caught in passing: protocols §2.2's write-only example member was named
`sink`, a type name since R119 — renamed `output`. Swept: `errors.md` (the tree),
`functions.md`, `match.md`, `spread.md`, `concurrency.md`, `channels.md`,
`numeric-operators.md`, `defer.md`, `int.md`, `protocols.md`, `variables.md`,
`strings.md`, `keywords.md` §6 (the flag itself, now a resolution record).

**R123 — removal exists: `unapply`, a checked write, never a free mutation.** The
R95–R98 open closes on the side of existence, and the standing condition (§6.3: removal
must get invariant-constraint treatment, constraints §7.1) turned out to be the design,
not an obstacle. The soundness audit found the hard part already built: tables are
copy-on-write values (tables §4) and Luna refuses flow narrowing (`as` §7), so no third
party ever holds your table (`let q = t as @person` is a value copy a later `unapply` on
`t` cannot reach) and no scoped static assumption exists to falsify — the only promises
in the universe are the written-back binding's declared type and the value-carried
constraint typeids, both checkable at the one place removal happens, the write. And the
post-removal state needs no new semantics: a stripped protocol is an unapplied protocol,
protocols §3.2's fully-specified world (`undefined` on bare read, panic on hard use,
`?->` to ask). The shape: **a built-in free function mirroring dynamic `apply`** —
`fn unapply(tab: table, protocol: proto): table!`, `&t.unapply(p)` write-back — no
keyword, no operator: typed *construction* is common and fully compile-time-checkable,
typed *deconstruction* is neither, and a static form would buy refinement-subtraction
type algebra for a rare payoff. Failure taxonomy: **not applied → no-op** (the mirror of
idempotent re-apply, §4.3); **still required by an applied requirer → `applyError`** —
stripping `person` under an applied `employee` would leave `@employee <: @person`
claiming members that no longer exist, so unapply refuses and the caller peels in
reverse requirement order (**cascade removal rejected**: silently removes more than
asked; **a minted `unapplyError` rejected**: one name for the protocol subsystem's
runtime-data failures, `applyError` widened to application/removal); **a breaking write
→ `typeError` panic**, never the error union, compile error where statically evident
(`&p.unapply(person)` on `p: @person` always is — the operand's declared type contains
what is being removed). Per-table member state is destroyed, apply-initialized `const`s
included — data loss is the point — and re-apply after removal is a genuine fresh apply
(the "already has" tests never fire); §2.1's heading is honest now: **"one binding per
application," not "ever."** The audit also surfaced a **latent hole predating this
ruling**: constraints §7 defined the checked-mutation class enumeratively (key writes,
element writes), but predicates can observe protocol facts — negatively too (`where
!(t is @tagged)`) — so a dynamic `apply` through an untyped container slot could break a
constraint unchecked; monotonicity protects `@P` promises, never arbitrary predicates.
Fixed by defining the class semantically: **every mutation a predicate can observe** —
element-key writes, writes to `get`-granted protocol members through any path (a
predicate's reach is the granted surface, so ungranted writes are exempt), and
applied-set changes in either direction. Swept: `protocols.md` (§2.1 heading and body,
§4.3, §4.4, new §4.6, §6.3 soundness rewritten, §10 resolved), `constraints.md` §7 (the
mutation class), `errors.md` §2 (`applyError` annotated), `keywords.md` §3 (the `apply`
row; the keyword table itself untouched — `unapply` is a predeclared identifier, §5),
`operators.md` (the `apply` row).

**R124 — the F-series closes: F6 ruled (`as` is lossless), F4/F9/F22 were already
dead.** The audit first: three of the four F-entries this file's tail still carried were
stale, closed long ago — F4 (`list` drift vs panic) by R9/R10's fact/promise split keyed
to the write path's declared type; F9 (union subtyping vs the interval test) by R18's
two-tier test; F22 (`any` pipelines) by R34's types/any.md (universal operations work,
`|>` demands narrowing). The tail now says so. F6 — "the `as` algebra exceptions" — was
real: as.md §3 ruled "same bits, never a conversion" while the numeric tower granted
`as` powers beyond subset-narrowing: `double as float` (rounds — a silently computed new
value), `decimal as int` (panic-unless-exact over a precision-losing direction), and the
representation-crossing `int as u64` / fixed-to-arbitrary entry. **Ruling: the criterion
is losslessness, not representation.** "Same bits" was wrong on both sides — `int as
u64` legally changes representation while preserving the value exactly, and a
bit-preserving reinterpretation that changed the value would be exactly what `as`
forbids. `as` may move a value between representations precisely when the value, where
accepted, is preserved exactly, so the only possible failure is a membership/range check
(panic), never precision. Consequences: `int as i8`, `u64 as u8`, `int as u64`, and
`int as decimal` (total; §3.1's spelling updates from the `n.toDecimal()` placeholder —
the cost argument there was against *implicit* widening, and `as` is explicit, so the
rationale survives untouched) are all legal `as`. **`double as float` does not exist**:
rounding is a computation, so it is the conversion `toFloat(d: double): float`, total
(IEEE round-to-nearest-even, overflow to `float` inf, `nan` to `nan`), landing with
`float`; `toF16` likewise when `f16` lands. **`decimal as int` does not exist**: a
fractional `decimal` has no lossless `int` reading and picking a nearby one is a
rounding *decision* — exactly the double→int question R106 answered with policy verbs —
so `trunc` / `round` / `floor` / `ceil` widen to `double | decimal` when `decimal`
lands. Corroboration that the algebra was already at work unnamed: R106 made int→double
the *function* `toDouble` because it is lossy above 2^53, and R94 renamed `asStream` →
`toStream` on the same instinct. En-route finds, both fixed: as.md §8's lone open ("`as`
on secret payloads, pending `bytes`") was **resolved by R113** — `reveal`'s union
narrows with ordinary `as string` / `match` (secret §5) — and is now recorded closed;
and variables.md still used the retired `values()`-as-collector idiom
(`(0..50).values()` "materializes… a list" — `values` has been the kind-preserving
reindexer since R92, the materializer is `collect()`) plus an inference example claiming
`t.values()` infers `list` against the catalogue's `iterable` signature — re-exampled
onto a declared `fn (): list` producer. Swept: `as.md` §3 (the criterion, the table
row), §6 (the numeric known-uses bullet), §8 (resolved); `numeric-tower.md` §1.3, §2,
§3.1, §4 (all three narrowing rows rewritten), §5 footer; `conversion.md` §2 (the
verbs-widen note), §5 (the deferred `toFloat` / verb-widening entry); `variables.md`
(two sites); this file's tail (the stale F-list cleaned).

**R125 — protocol serialization: the `"@@"` section, off by default.** The JSON-nesting
open (R95–R98) closes. **Shape**: with `includeProtocols: true`, both writers emit the
protocol surface under one reserved key, `"@@"` — the axis's own operator name — mapping
each applied protocol's name to an object of its `get`-granted per-table members,
recursively serialized, sections in **application order** — not aesthetics but the
requirement-safe replay order (a requirer never precedes its requirement, protocols §7),
so the document doubles as an apply script. Empty sections emit: a marker protocol's
presence is equality-bearing data. **Default: excluded** (`includeProtocols: bool =
false` on both writers, baked into the generated writer like `skipFunctions`).
Serialization is an interop boundary first — the common call feeds consumers that know
nothing of protocols — and the default keeps `fromJson |> modify |> toJson` total over
foreign documents, a literal `"@@"` key included. The honest cost, recorded in protocols
§5: the one-boundary claim weakens to "the fourth consumer on request" — by default two
non-`==` tables can serialize identically; equality and the initializer surface are
untouched. A quiet win the default buys: the fn-member `typeError` narrows to protocol
mode, so a table wearing an interface-pattern protocol (conversion §3) serializes its
data cleanly by default. **Opt-in refusals, both `typeError`**: an element key literally
`"@@"` (in default mode it emits verbatim and no question arises — default-exclude is
what made refusal affordable, since the foreign-JSON objection lives entirely on the
default path), and two applied protocols sharing a name (legal composition, §6.1, but
duplicate section keys are illegal JSON; module-qualifying would make data depend on
file layout — refusal is cheaper, the case degenerate). **The read side stays
caller-driven**: no registry (R19), a name string cannot summon a proto, so `fromJson`
parses `"@@"` as ordinary nested data; rebuilding is the caller's — proto values in
hand, apply in section order, each section the initializer table; a reordered document
may fail with `applyError` (stated, not defended against). Round-trip is thereby
**`==`-faithful, not state-faithful** (ungranted members re-default, `==` reads the
granted surface — the one-boundary theorem), with two recorded exceptions:
`identityEquality` protocols (never `==` anything but themselves) and interface-pattern
protocols (the required fn member raises `typeError`, and `skipFunctions` omits exactly
what `apply` then demands — they do not round-trip; fn has no data form). Deferred,
named: whether `jsonTag` attributes reach member declarations inside a `proto` block,
riding with the generated read side (json §4). Swept: `json.md` §2 (signatures), §2.1
(rewritten around flag and shape), §3 (the read-side bullet), §4 (nesting resolved, the
`jsonTag` open added); `protocols.md` §5 (boundary reworded, serialization bullet), §10
(open closed); this file's tail.

**R126 — `@@` is total; protos are const-declared brands; a pre-R95 fossil deleted.**
The last R95–R98 open closes. **Operand surface**: `@@` is total over `any` — on a value
with no protocol axis (everything but a table) it yields `[]`, joining any.md §1's
universal-question set beside its sibling `@`. The coherence argument decided it:
`5 is @person` is already `false`, not an error — the language answers protocol
questions about non-tables with "no," and `@@` is the same question through the sibling
operator; refusing statically would make the two answers disagree. The result value
pinned: a **fresh snapshot `list`** of `proto` values in application order (value
semantics — mutating the copy touches nothing; after `unapply` (R123) the next `@@`
reflects the shrunk set), carrying the `list` commitment into inference. **Protos are
const-declared**: a `proto` block is legal in exactly one position, the initializer of a
`const` declaration (the `capability` precedent), and the binding identifier *is* the
protocol's name — captured at declaration, carried by the value, never renamed by
aliases or reexports. Anonymous protos do not exist (small use case; may be added
later). One declaration, one identity, one name makes a proto a **brand**, and the brand
settles equality: **protos join the identity-equality class** (equality §2) — two
structurally identical protos from different modules are deliberately distinct, so
structural proto comparison is meaningless. Honest cost, recorded in protocols §1:
membership-shape tests ("does this table wear something *shaped like* X") cannot be
spelled structurally — you need the proto value in hand — and that is not the hot path.
Both rulings are what R125 quietly needed: `protoName`, now the JSON section key and
collision comparator, is well-defined for every proto that can exist. **The fossil**:
reflection.md missed the R95–R98 sweep in six places — §3.4's pre-R95 query set
(`elementMembers`, `metaMembers`, `metaFunctions`, `hasApply`), views citations in
§3.4/§3.5 and the §5 operator summary, a `view` variant still in §3.3's `TypeKind`
enum, the closing-summary bullet still routing meta members through the deleted
queries, and two §6 opens premised on protocol-installed *element members* (a thing
R95 made structurally impossible — both dissolved, the `fields`-ordering half
surviving alone) — all reflecting a protocol model (meta space, declared element
members, custom apply bodies) that R95–R98 retired. **Deleted, not renamed** (per the tombstone rule
the deletions are recorded here and in place); `protoName` and
`declaresIdentityEquality` survive; the member-model query surface (members with
binding keyword / grants / type / default-presence; requirements) is **explicitly
deferred to the reflection deep pass**, with the two boundaries any future surface must
keep recorded in place: keyed on the proto, not the table; declarations, never values.
Swept: `protocols.md` §1 (const-only, the brand paragraph), §2/§7/§10 examples
(`const` added), §8 (totality and snapshot pins), §10 (open closed); `any.md` §1
(`@@v` universal); `equality.md` §2 (proto in the identity list); `reflection.md` §3.3 (the `view`
variant), §3.4 (rebuilt short), §3.5 (views cites), §5 (summary bullets), §6 (two
opens dissolved); `operators.md` (`@@` row); `keywords.md` (`proto`
row); `overview/types.md` (the literal); `stringBuilder.md` and `conversion.md` §3
(example spellings); this file's tail.

**R127 — introspection: the name, the module, the principles.** The reflection deep pass
opens with structure rather than API: the surface moves to a standard module,
**`std.introspection`** (new file `std/introspection.md`; `reflection.md` is a
retirement stub with a was→is section map), and the name change is load-bearing, not
cosmetic — names carry the contract (R94/R106's discipline), "reflection" is the
industry's name for the mutable surface Luna structurally refuses (runtime type
mutation, accessibility overrides, the PHP/Ruby failure), and *introspection* is the
read-only word; the module's own name declines the feature requests. **The split:
operators are language, functions are library.** `@`, `@@`, `declared`, `comptype`,
`is`, `as` stay built-in — grammar, the hot path; every named query imports from
`std.introspection`, and **the import is an audit signal**: a file that introspects says
so on its first lines, the same greppable-declaration property `use` gives effects.
**The module is capability-free, recorded as a theorem, not a choice**: every export is
a pure read of static declaration data, and a surface that can neither mutate nor
resolve names has no authority to protect. Comptime-tier exports fold exactly as
builtins (modules resolve at compile time, the R19 argument). **The five principles**
(introspection §1), each already latent in scattered rulings, now pillars: (1)
introspection, never reconstruction — rebuilding is `apply` plus initializers (R125),
never a query; (2) **no name→value resolution, ever** — no registry, no `forName`
(R19), every query takes a value already held; (3) declarations, never values — the
R126 encapsulation boundary, promoted; (4) results are inert value-semantic snapshots —
no live link into the closed type universe; (5) **nothing grantable, nothing
bypassed** — capability-shaped results are inert descriptors (the `gatesOf` precedent),
never authority, and no query opens a side door: grants hold, constraints check,
secrets stay sealed, the closed member space stays closed (dynamic member access by
runtime name never exists). Plus the home rule: kind-specific value probes live in
their kind's spec (`gatesOf`/`canReveal` in secret, `toTable`/`wasThrown` in errors);
this module owns the declaration level. The sound content carried over intact (the two
tiers, `comptype` and its confinement, `@P`-by-decomposition); the audit-condemned rows
carried **with explicit in-place flags** naming their re-derivation slices (§7):
`TypeKind` re-derived from the closed universe, `fields`/`attributes` re-grounded
(errors/enums/constraints; the dead `@P` domain), the proto member surface, the
fn-value cluster (R88's capability set + R108's parameter names, inert descriptors),
`baseOf` (subsuming `constraintBase`), the `unionMembers`/`T!`/alias-`typeName` pins,
and the §5 worked example rewritten onto the ratified `comptype` pipeline. En-route
fixes: enum.md's live `IOError` → `ioError` (missed by R122's sweep — enum.md was not
on its file list); overview/types.md's `@@`-over-"table or view" and two stray "views"
cites; internals' "`super` companion" → `declared` and "view types" → `@P` refinements;
constraints §8's dangling "detailed type-reflection API is deferred" now points at the
module. Swept (cites `reflection §3.x` → `introspection §4.x` and prose):
`serialization.md`, `any.md`, `json.md`, `attributes.md`, `is.md`, `enum.md`,
`operators.md`, `keywords.md`, `type.md`, `compiler.md`, `functions.md`,
`constraints.md`, `errors.md`, `protocols.md` §8 (retitled), `associativity.md`,
`variables.md`, `internals/internal-representation-of-variables.md`,
`overview/types.md`, `overview/high-level-overview.md`, `examples/serialization.md`,
`index.md` (stub row + std row), this file's tail (the R88 open now names its slice).

**R128 — the `kind` enum: nineteen closed variants, `kindOf`, and a fourth fossil
layer.** The first API re-derivation slice. **Names**: the enum is **`kind`**
(lowercase — `TypeKind` was a PascalCase island, the R122 argument) and the function
is **`kindOf`** — the two cannot share one name (a module exports one binding per
name), and `kindOf` joins the `*Of` query family (`gatesOf`, `baseOf` pending).
**Spelling**: the old enum was illegal by Luna's own lexer — `fn`, `capability`, and
`constraint` are reserved words (keywords §1) and cannot be variant names. The rule:
**where the natural name is a reserved keyword, the variant appends `Type`** (`fnType`,
`errorType`, `enumType`, `constraintType`, `capabilityType`); everything else keeps its
bare name — including `type` and `protocol`, which are **not** reserved (`type` is a
predeclared identifier, keywords §5; the keyword is `proto`), so the old `typeType`
dodge was over-caution. Predeclared names are safe as variants because variant
references are **fenced** (enum §3.3, R20) and resolve against the expected enum, never
lexical scope — the precedent being the catalogue mode enum's `values` variant beside
the live `values` function. **The derivation** (from keywords §5's closed predeclared
list, no ellipsis — a closed universe deserves a closed, exhaustively matchable enum):
`scalar` (int, double, bool, **string** — ruled a scalar, the enum dispatches
structural queries and a string walks like an atom — null, undefined, never, and the
committed tower primitives as they land), `bytes`, `table`, `stream`, `sink`,
`promise`, `command`, `regex`, `secret`, the five `*Type` dodges, `protocol`,
`refinement`, `union`, `type`, `any`. **`union` retained over the initial instinct to
drop it**: `@x` never yields a union (R18, concrete typeids — the instinct was exactly
right for the `@` path), but `declared x` does, `number` and `iterable` are predeclared
union aliases, every `T!` is one, and `unionMembers`' guard *is* `kindOf(t) ==
{union}`. `list` correctly absent (a constraint, R10 — and the reconciliation with
tables §2.1 recorded: a value that entered `list` carries the constraint typeid, so
`typeName` says `"list"` while `kindOf` says `{constraintType}`, a constraint name, not
a kind). No `intersection` variant: `&` normalizes at interning (type §3.1, R25), with
**one pin deferred** — the kind of the mixed normal form (`list & @drawable`).
**The fourth fossil layer**: the carried §4.5 claimed "`@P` is not a `type` value, it
has no `typeid`" while *citing* type.md §5, whose literal title is "Every type-position
form is a `type` value, **including `@P`**" — a pre-R25 relic contradicting R25,
type §5, and protocols §6 (refinements intern canonicalized protocol-set typeids).
§4.5 rewritten on the corrected foundation: `kindOf(@P)` answers `{refinement}`; what
survives is that membership stays the applied-set test on the value, `@x` never
*reports* a refinement, structural queries have nothing to walk (decomposition via
§4.4), and dispatch is `match`. En route, more pre-R95 residue cleaned from type.md:
`view` in §5's universe list, "views spec" cites, a stale "protocols §9" cite, and
§7's meta/view-vocabulary passage (the old `b->P`-produces-a-view story) rewritten in
member-model terms with `?->` and the qualified form. Swept: `introspection.md` §2,
§3, §4.1 (`kindOf` signature and bullet), §4.3 (rewritten), §4.5 (rewritten), §5, §7
(slice closed, pins extended: mixed-intersection kind, refinement protocol-set query);
`type.md` §5, §6 (the Kind bullet), §7/§7.1 (de-viewed); `reflection.md` (stub map row
annotated).

**R129 — the protocol member surface: declarations fully visible, granted values
readable, ungranted values sealed.** The second and third re-derivation slices land
together. **The foundational split** the ruling turns on: "introspecting a table's
members" conflates two reads with different safety profiles. Member **declarations** —
ungranted included — are fully visible: a declaration is source structure the author
published by writing it, and knowing `stringBuilder` has a private `var buf: bytes`
discloses nothing about any table (pillar 3's exact line, now exercised). Member
**values** split by grant. **Ungranted values stay sealed** — the ruling's one refusal,
against the initial trial balloon that reads are harmless because mutation is
impossible. The mutation half is indeed structurally dead three times over (immutable
typetable declarations, inert results, no spelling for a grant change — no
`setAccessible` is *possible*), but disclosure is an independent, live danger the
corpus already legislates against twice: serialization excludes ungranted members
*because* emitting them would disclose (protocols §5), and secrets gate reads, not
writes. A read-side bypass would make `get` advisory — privacy by discipline, not
construction — and because grants never change retroactively, an ungranted member is
*permanently* private by declaration; introspection reading it would be the one place
the language lets that declaration lie. **Granted values become generically readable**
via the `read` accessor: each `get`-granted row of `members(p)` carries
`fn (t: table): any`, the `constraintPredicate` pattern (the declaration hands you its
public reader *to run*), mirroring `->` exactly (`undefined` on an unapplied table,
§3.2; the uniform value for definition-fixed members). No name→value resolution occurs
(the accessor comes from the declaration you hold, pillar 2) and **no setter accessors
exist** — introspection is read-only, and generic writing is not a walker's need
because rebuilding is `apply` plus initializers (R125). This closes the R127
asymmetry: user-space generic walkers (pretty-printers, differs) now have exactly the
power of R125's builtin dynamic writer — the granted surface, nothing more. **The
surface**: `members(p)` (runtime tier — `@@t` protos are runtime values; rows: name,
`binding`, `get`/`set` bools, type, `required` = no-default, `definitionFixed` =
const-with-default, `read`, `attributes` reserved against the `jsonTag` deferral) and
`requirements(p)` (**direct** requirements only, proto values held never summoned; the
transitive closure is a caller's fold), both in **declaration order** — resolving the
last pre-R95 ordering pin (deterministic generated output; tables are ordered, proto
blocks read top to bottom). The **`binding` enum** (`constBinding` / `letBinding` /
`varBinding`) dodges the reserved ladder words per R128's suffix discipline; a
semantic vocabulary (`{mutable, fixed, frozen}`) was rejected as a second name-set for
a ladder users know by keyword. **The re-groundings**: `fields(t)` scoped to **error
types** (the one nominal declaration form with fields; empty everywhere else — enums
via `variants`, constraints via `constraintBase`/`constraintPredicate`, refinements
decompose, anonymous shapes via `comptype`), and `attributes(t)` scoped to
errors/enums/constraints (protos are not types). Swept: `introspection.md` §4.2 (both
flagged bullets rewritten), §4.4 (the surface), §7 (two slices closed, ordering pin
resolved); `protocols.md` §8 (the `members` pointer line).

**R130 — the function axis: `capabilitiesOf`, `params`, signature decomposition; the
`fn ≡ fn (...any): any` equation rejected.** The fn-value cluster lands
(introspection §4.6), and with it the **last review-era open closes** — R88's
"reflection-visible in principle" becomes an actual query. **The governing split was
already law**: functions §3.2 says verbatim that the capability "requirement set rides
the value, not the type," and the ruling generalizes it — *the signature lives in the
type; names and capabilities ride the value* — with one sharpening recorded: **erasure
is a declared-position phenomenon, never a value phenomenon** (function types are not
erased, `@f` reports the full signature, typeids are concrete, R18; a bare-`fn` slot
erases what the slot knows, not what the value is), and errorability sits in the type
even at the wildcard tier (`fn`/`fn!` split on it alone). **`capabilitiesOf(f)`**
returns the *declared* requirement set as **capability types** — `gatesOf`'s exact
twin, inert by construction (a type can never appear in a `use` clause, so nothing
grantable leaks; the user's own framing: nothing important leaks because the values
cannot be used) — with delegation invisible (R112) and frame grants absent (not part
of the value). **`params(f)`** is the home R108 promised its metadata: names are value
metadata *by force* — structural typing makes `fn (x: int)` and `fn (y: int)` one
type, yet named arguments bind through erased values at runtime, so the names
demonstrably ride the value — rows name/type/optional/variadic in declaration order
(R129). **`paramTypes(t)` / `returnType(t)`** decompose fn *types* for
no-value-in-hand codegen (walking `members` rows' fn-typed member types), `null` on
the wildcards — the existential has no signature to report. **The rejected equation**,
recorded in place: bare `fn` is not `fn (...any): any`. The property the equation
seems to buy already holds operationally (erased calls are statically accepted,
dynamically checked — `arityError` / `typeError` / `namedArgumentError`), but the
equation is unsound twice over: contravariance would make *no* concrete function a
subtype of the wildcard (every argument list would have to fit each concrete
signature), and the spelling belongs to a real citizen — `fn (...args: any): any` is
R108's declarable `println` shape, the *most-accepting* signature, where the wildcard
means the opposite quantifier, an existential, soundly formalized as the interval over
the function typeid region (type §7.1). One spelling would conflate ∃ with the top
signature: **`fn` calls like `(...any): any`; it is not typed as it.** Swept:
`introspection.md` (intro, new §4.6, §7 slice closed), `functions.md` §3.2 (the
`capabilitiesOf` pointer on the requirement-set law), this file's tail (the review-era
opens list now reads *none*).

**R131 — `baseOf`, `{intersection}`, `protocolsOf`, the sugar pins: the introspection
re-derivation closes.** The final slice; introspection §7 is now a closure record and
**nothing is open in that spec**. **`baseOf(t): type?`** is the general
refinement-parent query — a constraint's base (`byte` → `int`, `list` → `table`,
`json` → `string`), an error type's parent (`fileNotFound` → `ioError`; the root
answers `null`), an enum variant's enum (`@Shape.circle` → `Shape`, resolving enum.md's
standing recovery deferral on the **general** side, `enumOf` retired unminted), and a
refinement's or mixed intersection's base (`@person` → `table`); atoms, unions, and
`any` answer `null`. It **subsumes `constraintBase`** — one query, one question — with
every cite swept. **The mixed-intersection pin resolves with a new kind**:
`{intersection}` names exactly the mixed constraint-and-protocol normal form
(`list & @drawable`), the *only* form that survives R25's normalization as an
intersection (pure constraint meets conjoin to `{constraintType}`, pure protocol meets
to `{refinement}`); it is genuinely both, so its kind privileges neither and dispatch
queries both halves. The proposed third variant **`{complex}`** ("union and
intersection both involved") was **rejected**: `&` distributes over `|` at interning,
so the outermost form is always a union whose members are intersection-free-or-mixed —
`kindOf` reports the outermost constructor and `unionMembers` recurses, which answers
what `{complex}` would double-encode — and the name collides with the committed
numeric type `complex` (a future `{scalar}`); the enum is now **twenty** variants,
still closed. **`protocolsOf(t): list`** completes decomposition: a refinement's set,
a mixed intersection's protocol half, `[]` for everything else — total, mirroring
`@@`'s R126 totality, protos held through the type in hand (pillar 2). **The sugar
pins**: `unionMembers` decomposes the sugar because the sugar *is* the union mechanism
(`?` is `| null`, `!` adds the error arm — the governing small-surface idea) —
`unionMembers(int!)` is `[int, error]`, `unionMembers(int?)` is `[int, null]`, no
special case because no special type. And **`typeName` never shows alias names** —
the answer the "could `baseOf` own this?" musing dissolves into: **forced, not
chosen**. Aliases are pure sugar (R21), `iterable` and `table | stream` are one
typeid, one typeid has one name, and with two aliases for one type a display-name slot
would have no sound owner; `baseOf` cannot carry it either, because a union refines
nothing (`baseOf` answers `null`, not a spelling). The alias name lives in source; the
canonical structural spelling lives in output. **The §5 worked example** is rewritten
on the module's own surface — a ten-line generic `describe` walker (imports as audit
signal, `@@`'s totality, `members` rows, the granted-only `read` accessor) whose
closing observation is the whole design: it *could not* see more if it tried. Swept:
`introspection.md` §4.1 (`typeName` alias rule, `unionMembers` sugar rule,
`constraintBase` → `baseOf`), §4.2/§4.3 (cites, the twenty-variant enum, the
`{intersection}`/`{complex}` note), §4.5 (`protocolsOf`), §5 (the example), §7 (the
closure record, external riders named: `jsonTag` reach, json §4/attributes §6.3; the
deferred tower's numeric questions); `constraints.md` §8; `enum.md` (the deferral
resolved).

**R132 — `std.time`: built-in `duration`/`instant`, one monotonic clock, `sleep`; the
timeout surface is unblocked.** The R120 deferral record becomes a real module — the
named prerequisite of the top post-alpha priority delivered. **The types are
built-ins, and that is forced**: the essence of a chrono-style library is dimensional
safety (`instant + instant` must not compile), Luna has no generics and no operator
overloading, and the R120 record's own lean ("the constraint idiom, as everywhere")
does not survive contact with arithmetic — a constraint over `int` erodes on first use
(`byte + byte` widens) and can forbid nothing dimensional. So the built-in-only
operator rule becomes the feature: only built-ins get operators, make them built-ins —
the path the tower already reserves (breaking-change-before-1.0, universe-growth
tolerance, tower §6). The **dimensional operator table** (time §2) is closed and its
compile errors are the safety: `duration ± duration`, `-duration`,
`duration * int`, `duration / int`, `duration / duration = int` (the ratio),
`duration % duration`, `instant - instant = duration`, `instant ± duration`; nothing
else — no point addition, no time-squared, no bare-number mixing, no `double` scaling
(a policy question deferred with datetime's needs). **Representation: 64-bit signed
nanoseconds** (one inline word, ±292 years, overflow panics never wraps, signed
either-order subtraction). **One clock, monotonic** — "high resolution" ruled a
quality of implementation, not a second type, killing cross-clock subtraction by
construction; `now() use (time): instant`, arbitrary epoch, order-and-subtract only.
An `instant` has no data form that survives the process, so `toJson` refuses it (the
`fn` precedent); a `duration` serializes as its canonical string, round-trippable via
`parseDuration`. **The `time` capability gates both effects** (clock read and
`sleep`) — recorded as a theorem, not a taste: eligibility is empty-requirement-set,
every ineligibility source is a capability (R43, capabilities §10), and a build must
not depend on when it runs; the record's is-sleep-gated open closes on the same
argument. Corollary recorded: `now: fn (): instant` parameters make virtual time the
path of least resistance. **`sleep(d) use (time)`** is a suspension point *always*
(cancellation delivers, R115; zero/negative returns immediately but still suspends —
`sleep(seconds(0))` is the portable yield point), sleeps at least `d` monotonically,
absorbs `EINTR` (R121). **Wall-clock time is exiled to `std.datetime` entirely**
(user-ruled: nothing is lost — "what time is it" was always a calendar question),
which kills the monotonic-versus-wall conflation bug structurally, and the seam is
fixed: `duration` is the shared currency datetime will consume. Units: constructors
`nanoseconds`…`hours` (total, pure, comptime-foldable; the ladder stops at `hours` —
a "day" is a calendar claim); extraction is the `whole*` family (truncation named in
the word; no `toSeconds` — one name one signature, and `to*` would hide the loss the
spelling states, the R106 discipline); `parseDuration(s): duration!` joins the
`parse*` family; `toString` is Go-style compound units, exact. Deliberately absent,
each with its reason: days-and-up, a second clock, `tick` streams (an R102 stream
producer, deferred so its shape follows the timeout surface), deadline objects
(patterns layer). Swept: `std/time.md` (rewritten in full), `keywords.md` §5
(`duration`/`instant` predeclared), `introspection.md` §4.3 (the `{scalar}`
as-they-land clause), `operators.md` (`+` and `-a` rows), `concurrency.md` §8 (the
timeout open now reads **unblocked**), `index.md` (the row). The timeout / `awaitAny`
/ select session is next, sitting directly on `sleep`.

**R133 — `std.datetime`: mandatory timezones, two arithmetic families, the DST
policies ruled.** The calendar module lands on R132's seam exactly as contracted
(`duration` the currency; wall reading exiled here). **Three commitments**: every
datetime has a timezone, always — no zoneless value exists or ever will (C#'s
`DateTimeKind.Unspecified` is the recorded cautionary tale; the one legitimate
pressure, recurring civil events, is deferred as a future `date`/`timeOfDay`
component pair, never a zoneless datetime); **immutable by grants** — the `datetime`
protocol's members (`epochSeconds: int`, `nano: int`, `zone: @timezone`, all
`const get`, no `set` anywhere) make interface immutability free (protocols §2.2 +
COW), derivations returning new values via the factory pattern; **no operators** —
named functions (`difference`, `isBefore`/`isAfter`, `add*`), consistent with
protocol-tables and the built-in-only rule. **Representation**: seconds-since-epoch +
nanosecond-of-second (two integer members, ~24 bytes of heap-backed protocol state
like any table's — the Go model, the PHP size) — a single `duration`-since-epoch was
rejected because int64 nanos spans only 1678–2262, amputating history.
**Strict `==` includes the zone** (the one-boundary rule: all three members granted),
with `sameMoment(a, b)` as the named zone-blind instant question. **The default zone
is UTC and the language decided it**: `localZone()` is an environment read under the
`time` capability, so a pure constructor structurally cannot default to local —
"local" is always a visible opt-in in the `use`-auditable position; the user's
local-vs-UTC split dissolved on Luna's own rules. **Zones versus offsets**: one
`timezone` type, two origins (`zone(id)!` with full IANA rules; `offset(d)` fixed and
DST-blind; `isFixed` distinguishes), with the ISO-text trap recorded (parsed
datetimes hold offset-zones; `withZone` is the upgrade). **The tzdb is bundled with
the runtime** (the Go backend's `time/tzdata` makes it nearly free), which makes
`zone` **pure and comptime-eligible** — `const chicago = zone('America/Chicago')`
folds and a typo is a compile error; a `timezone` **enum was rejected** (~600 ids,
renames in nearly every tzdb release = perpetual breaking changes; ids arrive as
runtime data anyway; comptime folding already delivers the enum's static checking
without its breakage). **The two arithmetic families** — absolute (`add`/`subtract`
by `duration`, exact physics) versus calendar (`addDays`/`addWeeks`/`addMonths`/
`addYears`, zone-aware) — with the three policies ruled: **month-end clamps** (Jan 31
+ 1 month = Feb 28/29, the C# answer); **DST gap: lenient shift-forward**; **DST
overlap: earlier wins** (the first occurrence in real time — the java.time/NodaTime
convention; the user's earlier-or-later question answered on convergence and
physicality), overridable by named argument (`onAmbiguous: {later}`), policy visible
per R106/R108. **Derivation**: `next`/`previous` over the **`weekday` enum** (ISO,
Monday-first — ruled once, keeping the module out of locale space; months stay `int`
1–12, arithmetic operands more often than names), `startOf*`/`endOf*`, `withZone`.
**Construction**: `create(...): @datetime!` (errorable — the user's call, wide
data-shaped failure surface), `now(zone = utc) use (time)`, `fromUnixSeconds!`
(R106's `from*`), `parseDatetime!` (ISO 8601/RFC 3339; **PHP's format specification
is the planned, deferred adoption** for custom formats — noted, stolen later).
**Serialization is deliberately not special** (user-ruled): a datetime serializes
like any protocol table (R125), and the wire idiom is `toString` into the field you
mean — ISO 8601 with offset, round-trippable. **Leap seconds do not exist** (unix
semantics); the calendar is **proleptic Gregorian**, named as such. One capability
(`time`) covers both effects (`now`, `localZone`); everything else folds. Swept:
`std/datetime.md` (new, the full module), `std/time.md` (three deferred-pointers now
landed-pointers), `index.md` (the row). Deferred with reasons: PHP format spec,
sequences/recurrence (a separate stream-shaped library), floating civil values,
locale, non-Gregorian calendars.

**R134 — `std.system` retired: `std.process` lands, `std.filesystem` named.** The
alpha-modules audit found the old grab-bag hiding two modules, and the split follows
**R121's own argument**: the record justified separating metadata from `io` because
contents and structure are "different authorities" — and the authority *is the
filesystem*, which is what a `use` clause should say to an audit. So the metadata
surface becomes **`std.filesystem`** under a **`filesystem` capability** (superseding
R121's capability-name half; the io-stays-contents-only boundary stands; the surface
itself is the next ruling, R121's composition constraints carrying unchanged), keeping
every effect module **1:1 with its authority** (`io`/`io`, `time`/`time`) — the
C++/Rust fine-grained precedent over Go's `os` grab-bag. Everything process-shaped
lands now as **`std.process`** (new file): **`args()` under `argv`** (the capability
R43 ruled; the "module home flagged with std.system" row in capabilities §9 resolves
here) and **`envVars()` under `env`, relocated from exec §6** — it sat there because
exec passes environments to children, but reading one's *own* environment is
process-self; the R42 ruling carries unchanged (secret-valued entries, enumeration
and reading separately gated through `reveal`). Two refusals recorded: **no `chdir`,
ever** — the working directory is process-global mutable state, one task's change
re-resolving every relative path in every other task, a data race by OS design, the
shared-mutable-state class the language forbids; relative paths resolve against the
start-of-process directory, always — and **no `exit()`** — the exit code is `main`'s
return, teardown is structured, and no call unwinds the process past pending `defer`s
from mid-frame. En-route finds, both fixed: capabilities §9's table **was missing the
`time` row entirely** (R132 never added it) and its `system` row still claimed the
clock (moved to `time` in R132) — row replaced by `filesystem`, `time` added; and
never.md's worked example was a user-written `exit(code) use (system)` wrapping a
deferred `exitProcess` — contradicting both halves of this ruling — re-exampled onto
a `die`-based `fatal` helper with the no-exit rationale stated in place. Swept:
`std/process.md` (new), `std/system.md` (rewritten as the split record),
`exec.md` §6 (the env bullet now points home), `capabilities.md` §9 (four rows),
`io.md` §9 (the boundary names `filesystem`), `tests.md` (temp-resources deferral
repointed), `never.md` §1, `index.md` (two rows, plus `import std.process;` in the
front-page example), `examples/one-billion-rows.md` and `examples/log-scan.md`
(imports). `pid`/hostname/username deferred inside the module. `std.filesystem`'s
surface is next.

**R135 — `std.filesystem`: the structure surface, the collect-idiom convention, and
the slot-inhabitant rule.** The alpha-blocking module lands. **The import convention
is the ruling's front door**, two lines, each forced by an existing rule: `import
{ filesystem, path } from std.filesystem;` plus `const fs = import * from
std.filesystem;` — names like `delete`/`copy`/`join` are too valuable to dump bare, so
the **importer-collects idiom** (modules §6, the mechanism the user half-remembered)
is the documented convention, keeping the author's exports free functions (the
author-side forced table was rejected: modules §6 assigns namespacing to the
importer's choice, selective import stays available to scripts, and static capability
checking rides direct references). The user's storability challenge produced **the
slot-inhabitant rule, now ruled in modules §6**: collection gathers every export that
can inhabit a table slot — a **capability export is excluded**, because capability
tokens never inhabit value slots (capabilities §3.1, the anti-laundering rule already
on the books) and nothing is lost: `use` clauses name *bindings* (R19), so authority
is only ever useful arriving through the name-dumping forms. Authority travels by
name; data travels by value. Protos, types, enums, fns collect fine (all already
load-bearing as table contents — `@@`, `requirements`, `unionMembers`). Adjacent
wrinkle recorded: annotations take type *names*, never element accesses, so `path`
also arrives bare (pinned against type.md if contested). **The surface**: `path`
**relocated from io §2.0** (io imports it; `isValidPath` still rides std.platform);
the pure half (`join` variadic, `dirname`, `basename`, `extension: string?` — null,
coalesce if you want text — `normalize`), comptime-eligible, the
pure-half/gated-half module shape for the third time running; the gated half under
`use (filesystem)` — `exists` (the probe form, never errors, `false` covers absent
*and* inaccessible, **advisory by declaration**: check-then-open is a race, the
open's own error is the truth), `stat` following symlinks into a get-only
`@fileInfo` (`size`, `modified: @datetime` UTC — the R133 payoff — `kind` as the
`entryKind` enum; **permissions deliberately absent**, the model deferred whole),
`entries`/`walk` as non-restartable stream producers yielding **paths only** (ruled:
smallest surface; the runtime may cache d-type internally) under the
creation-authorized-carrier law (R121), `walk` **never following directory symlinks**
(cycle safety is not optional), `createDir(recursive:)`, **`delete(p, recursive:
true)` as the visibly-flagged rm-rf** (no separately-named `deleteAll` to reach for by
accident), `rename`, `copy` (file-only; recursive deferred with its
metadata-preservation question), and `tempDir`/`tempFile` — the primitive tests.md
waited on, with the soundness note (entropy inside an already-gated effectful
function is as lawful as `now()`'s nondeterminism) and `tempFile` returning the
opened `file`, not a path (a path would be a TOCTOU invitation). **Errors extend the
`ioError` family** rather than minting a tree (errors classify what failed;
capabilities classify who may — orthogonal): `alreadyExists` already existed
(EEXIST), `directoryNotEmpty` added (ENOTEMPTY). **chmod deferred whole** with the
reasoning recorded: a separate capability rejected (R121's split was
contents-versus-structure and permissions are structure; `delete` is strictly more
destructive and lives here), `exec chmod` the existing escape hatch, setuid flagged
for the eventual permissions scrutiny. Deferred with owners: symlink axis, watching,
recursive copy, `cwd()`. Swept: `std/filesystem.md` (new), `modules.md` §6 (the
slot-inhabitant rule), `io.md` §2.0 (relocation pointer), `io-errors.md` (the new
arm, the moved cite), `capabilities.md` §9 (row closed), `std/system.md` (surface
landed), `tests.md` (primitives exist; only machinery remains open), `index.md` (the
row).

**R136 — the import grid: four forms, two axes, no `*`.** The module-import surface
resolves into a **two-axis grid**, now stated as a table in modules §5 (the user's
request — the table *is* the motivation): *position* decides dump-versus-collect
(statement dumps names; assignment collects a table), *braces* decide all-versus-some.
Statement-all is the bare **`import std.filesystem;`** — legalizing the form every
example already wrote, which modules §5 had never defined (the wrinkle R135 parked
resolves as ratification, not repair) — statement-some is the existing braced form,
assignment-all is `const fs = import std.filesystem;`, and assignment-some is **new**:
`const fs = import { stat, exists } from std.filesystem;`, partial collection with
aliases renaming keys (`t.jsonParse` — §8's one mechanism, one more consumer). Under
the grid, **`import * from p` is retired entirely**: bare-path already means
"everything," so the glob sigil was a second spelling for the first cell — the `*`
disappears from the import grammar (lexer note updated). Four supporting rules:
**assigned imports are `const` only**, load-bearing not style — a const table with
comptime-known members is what lets `fs.stat` fold to statically resolved, statically
capability-checked calls (the `platform.lineEnding` precedent), so `let`/`var` would
demote every call to the dynamic frontier for nothing; assignment-position imports are
**top-level only** like the statement forms (§4, reaffirmed); **naming a capability in
a braced assigned form is a compile error**, not a silent exclusion — an explicit
request for what slots cannot hold (R135) fails loudly, with the fix in the message —
while the bare assigned form keeps R135's silent exclusion (nothing you named is
missing); and **the path never becomes a name** — `import std.filesystem;` binds
nothing called `filesystem`, this is not Python's `import os`, and namespacing is
exclusively the assignment form's job. The §5 coupling warning survives, rescoped:
bare import is the happy path for `std.*` and your own modules; the
entire-export-surface coupling stays worth a thought for third-party dependencies.
`import` is the language's one bare directive, and that is fitting — mechanics, not a
value. Swept: `modules.md` §5 (the grid table, the forms), §6 (partial collection,
const-only, the loud error, the one-line distinction de-globbed), `std/filesystem.md`
(the canonical import updated), `lexer.md` (the `*`-glob note now a retirement
record).

**R137 — constraints go braceless; inline `where` considered and rejected.** The user's
parse observation held all the way down: the braces in `constraint { i: int where … }`
had **no function**. Not parse — the keywords table already carried the proof, `where`
is "never part of a type, which is what lets it terminate one," so the type ends and
the predicate begins with no delimiter, the declaration's `;` ends the predicate, and
a further `where` (reserved, never an expression operator) unambiguously starts the
next conjunct — multi-clause survives braceless with its reason intact (which clause
failed). Not purity — §2's "enforced by the form" was always the *declaration form's*
property, not the braces'. Not content — every other brace-former holds a list (proto
members, enum variants, error fields); a constraint holds one typed binder, and
`capability`, the other fixed-shape form, never had braces. And dropping them
*strengthens* §1's own claim that a constraint body "is exactly a match arm" — arms
are braceless. New form: **`const byte = constraint i: int where i >= 0 && i <= 255;`**
The companion ruling that makes the parse airtight: **constraint literals are
const-initializer-only, stated explicitly** (the R126 proto precedent — §1 said
"bound to a const" but never forbade expression position), with **name-capture now
stated**: the binding identifier is the constraint's name, what `typeName` reports and
a failing check cites — a rule the corpus relied on (`"byte"`, `"json"`) without ever
writing down. **Inline `where` in signatures — anonymous constraints,
`fn (n: int where n > 0)` — considered and rejected** (constraints §1.1, a tombstone
because PHP/TS-lineage users will ask), three times over: it breaks R79
*structurally* (the inline predicate sees sibling parameters, so
`fn (lo: int, hi: int where lo <= hi)` — not a function of the value alone — becomes
representable and needs a rule, where the named form makes it unrepresentable by
construction); it forces a typeid identity crisis (per-occurrence minting makes
identical signatures different types against R130's structural rule; interning
demands alpha-equivalence over predicate ASTs — permanent machinery for a
convenience); and it optimizes away the feature (the name is the API — `typeName`,
the panic's citation, the third caller's reuse). Rejection costs one reusable line,
cheaper now. Swept (28 sites, 14 files): `constraints.md` (§1 rewritten with the
braceless rationale, const-only, name-capture, §1.1; §2's wording), `json.md`,
`types/json.md`, `serialization.md`, `csv.md`, `yaml.md`, `xml.md`, `filesystem.md`
(`path`), `secret.md` (`dbSecret`), `double.md`, `int.md` (the sized-int family),
`bytes.md`, `tables.md` §8, `overview/types.md`, `keywords.md` (the `constraint` row,
the `as` row's R87 note, the `where` row crediting its terminator property as the
enabler).

**R138 — `std.platform`: one export, target facts, the tension inverted.** The most
load-bearing stub in the corpus becomes the smallest module in std, deliberately: one
export, the `const` **target-facts** table (`os`, `arch`, `lineEnding`,
`pathSeparator`). **The comptime tension dissolves on one distinction**: these are
facts about the *target* — an input to the build; in script mode the host is the
target — never the build machine's ambient environment. So comptime access is not a
portability hazard but **conditional compilation done right**: the same source
compiled for linux folds `"\n"`, for windows `"\r\n"`, each binary correct for its
target, reproducible under the only definition that survives cross-compilation (same
source + same target = same binary); and the flip side is decisive — without
comptime-visible platform facts, portable libraries are unwritable. No capability,
recorded as **the R43 theorem run in reverse**: capabilities mark what must not fold;
deterministic per-build inputs are eligible, nothing to gate. **`os`/`arch` are
strings, not enums** (the Go `GOOS`/`GOARCH` vocabulary): an exhaustive `match` over
an `os` enum would break on every toolchain release that adds a target — the R133
enum-growth hazard arriving through slow growth rather than volatility; strings grow
silently, and one matches an open set with a wildcard arm. **Module over ambient
global** (considered and rejected): predeclaring the table would erase the audit
trail — platform-dependence is exactly the cross-cutting concern a portability review
wants greppable, the R127 import-as-audit-signal argument — and the cost is nothing,
since under R136's grid `import std.platform;` dumps exactly one name and the table
is its own namespace, pollution-free by construction (the user's
global-const-table instinct, landed as the module's shape). **The debtors settle**:
`isValidPath`'s deferral chain (io → filesystem → platform) terminates — it is
`std.filesystem`'s export, comptime-branched on `platform.os`, and for the sole
current target the rule is real: nonempty, no NUL byte, ≤ 4096 bytes; errno
portability stays io-errors' own question. Deferred: endianness, word size, CPU
features — FFI-era facts; a row is added only when a *target* fact earns it. Swept:
`std/platform.md` (rewritten from the R121 record), `std/filesystem.md` §1
(`isValidPath` ruled), `std/io.md` §2.0 and §10 (the stub note now a landed
pointer), `index.md` (the row).

**R139 — `std.random`: seeding is the effect, generation is pure; the catalogue's
`randFn` was doubly unsound.** The last non-network alpha gap closes on one idiom —
one capability-gated entropy read at the top, a pure deterministic stream everywhere
after — whose consequence is a feature no bolted-on RNG gets: **every randomized run
is replayable by logging one int**. **Two findings fixed the shape.** First, the known
one: the catalogue's optional `randFn?` on `random`/`shuffle` defaulted the randomness
source to nothing specced, and an ungated nondeterministic default breaks the R43
theorem — a capability-free `shuffle(t)` would fold a "random" order into the binary.
Second, the new one: **a function-shaped PRNG is unimplementable in Luna** — a PRNG
carries mutable state between calls, closures capture a `const` snapshot (functions
§2.1), so a stateful counter closure cannot exist; stateful sequence generation has
exactly one home, the generator, which is to say a **`stream`** (the user's phrasing,
now the spec's: stateful functions *are*, semantically, streams — and O(1) state
besides). So `randFn` was mis-typed the day it was written, and the catalogue
parameter becomes **`rng: stream`, required** (`random`/`shuffle` respecced; the
retired-spellings table gains the row) — optional-with-default was the unsoundness,
since a pure function cannot conjure entropy and a `use` set cannot be conditional on
an argument's absence. **The surface**: the **`entropy`** capability (not `random` —
the catalogue's picker owns that name, and the authority *is* the entropy source);
gated `randomSeed`, `randomBytes` (the secure path — OS entropy, never the PRNG;
tokens wrap `as secret`), and **`randomStream()`** — the everyday one-call spelling,
which exists because the convenient alternatives died under scrutiny: **the seed
default was considered and rejected** (§6, a tombstone) — an entropy-read default is
structurally impossible (a capability set cannot be conditional on argument presence;
defaults are comptime-known, functions §3.3.1), and a constant default is the C
`rand()` footgun verbatim, the same sequence every program every run, shipped as the
convenient spelling. Pure side: **`prng(seed)` with the algorithm pinned as contract —
PCG-64** (Go `math/rand/v2`'s choice, backend-free; pinning matters because
comptime-folded values and seeded tests must not change across toolchain releases),
**no engine zoo** (PHP's Mt19937/Pcg/Xoshiro/Secure menagerie is compat history not
inherited — one pinned engine plus one secure source); `nextInt` (unbiased, rejection
sampling — nobody ships dice that roll low), `nextDouble` ([0,1), 53-bit), `nextBool`,
each visibly consuming the by-reference stream. **Restart is replay, reseed is
rebinding**: a PRNG's source is its seed, an immutable int, so `restart(rng)` replays
the identical sequence — the *exemplar* of R105's immutable-snapshot rule (a range
restarts from `lo`, a PRNG from its seed), holding for `randomStream` too (its
snapshot is the seed drawn at creation — restart the rng, replay the exact randomized
execution); fresh randomness is an ordinary new stream, never an in-place reseed —
"same sequence again" and "different sequence now" never share a spelling. `prng`
with a fixed seed is comptime-eligible (reproducible test data folds); the gated
three are ineligible by the same theorem, landing the R43 fix exactly where it
should. Deferred: distributions and sampling utilities (library territory over
`prng`/`nextDouble`), cryptographic constructions (`randomBytes` covers secure
material). Swept: `std/random.md` (new), `iterable-functions.md` §2.9 (`random`
respecced; the retired-spellings row), `indexable-functions.md` §4 (`shuffle`
respecced), `index.md` (the row).

**R140 — the PCG security analysis on the record; `std.crypto` named and deferred,
deliberately.** The user's lock-in scrutiny of PCG-64 produced three permanent
records. **PCG-64's security is zero, settled, and irrelevant by design**: it is a
statistical generator with no cryptographic claim, and prediction is not an open
question — practical full-state recovery from a handful of outputs is published
(Bouillaguet, Martinez & Sauvage, 2020). **The seed theorem** (random §3.1, new):
`prng(seed: int)` has a 64-bit seed, so *no* engine in that slot could be secure — an
attacker brute-forces 2⁶⁴ seeds offline regardless of the algorithm, and the module's
headline feature (every run replayable from one logged int) is precisely the property
a security RNG must never have; the slot is structurally non-secure, so engine choice
is a statistics-and-speed question only, which is what makes the PCG pin a *low*
lock-in risk (statistically battle-tested; the surface is engine-agnostic; the
contract-pin makes any future change a visible versioned break in the pre-1.0
window, never silent drift). **The Go attribution precised** (random §3): PCG is
`math/rand/v2`'s *seedable* engine; Go's auto-seeded default is ChaCha8, a
misuse-hardening chosen because Go's rand API predates the secure/statistical
split — legacy pressure Luna does not have, because this module *is* the split.
**`std.crypto` is named and deferred in full** (new record, std/crypto.md; the
user's rationale verbatim in spirit: crypto surfaces are really tight stuff and poor
decisions last a very long time — an ecosystem inherits its crypto API's mistakes
for decades, the mcrypt precedent) — designed as its own dedicated effort, never in
passing. The record fixes what exists today (`randomBytes` for secure material, the
`secret` type for containment, the exec hatch) and the constraints any future design
inherits: capability-gated effects, `secret`-shaped key material, and the permanent
statistical/secure split — nothing in `std.crypto` will ever be seedable-for-replay,
nothing in `std.random` will ever claim security. Swept: `std/random.md` §3
(attribution), §3.1 (new), §7 (crypto pointed home), `std/crypto.md` (new),
`index.md` (the row).

**R141 — `std.math`: the alpha standard library completes.** The shortest real module
after platform, everything pure, capability-free, comptime-eligible, IEEE-sentinel
throughout (`sqrt(-1.0)` is `nan`, nothing errors, nothing panics — double.md's
stance applied). **What it deliberately does not duplicate** frames the module: the
catalogue owns collection aggregates (`sum`/`average`/`product`/`min`/`max`/`mode` —
so `mean` is not added, it is `average`), double.md owns the special-value probes and
the rounding **policy verbs** — and a double-returning `floor`/`ceil` family is
**recorded absent**: the policy verbs own rounding, and a parallel float family would
put two meanings behind one name. **The surface**: `pi`/`e`; `abs`/`sign`/`clamp`
over `number` with **kind following the operand** (the R92 precedent; `abs(minInt)`
panics, the int rule); **`lerp`** (user-added — simple, very useful for graphics)
with the C++20 endpoint discipline (`lerp(a,b,0)` and `lerp(a,b,1)` exact; `t`
unclamped, extrapolation is the graphics convention, compose with `clamp`);
`sqrt`/`hypot`/`pow`/`exp` — `hypot` stating the module's inclusion criterion, a
function earns a row when the obvious composition is a trap (`sqrt(x*x+y*y)`
overflows); **`ln`, not `log`** (bare "log" is ambiguous between mathematics and
engineering, so no export bears it; `log2`/`log10` round out three
precision-optimized names, a general base being a one-liner); trig in **radians
only** with `toRadians`/`toDegrees` at the boundary (R106's `to*` contract exactly);
and **statistics split by the R92 retention rule**, which slots them perfectly —
`variance`/`stddev` take `iterable` (single-pass Welford, stream-legal, `sample:
bool = false` for Bessel's correction), `median`/`percentile` take `table` only (they
sort; whole-input family), empty input yielding `nan`, the IEEE answer to an
undefined statistic. Deferred until earned: hyperbolics, `gcd`/`lcm`, combinatorics,
integer `pow`. Swept: `std/math.md` (new), `index.md` (the row). **With this, the
alpha standard library is complete below the network tier**: io, json, time,
datetime, introspection, process, filesystem, platform, random, math, secret, exec,
channels — all landed; what remains is the designed-last networking sequence, the
timeout / `awaitAny` / select session and `std.net` behind it.

**R142 — the timeout surface: `awaitAny` is the one primitive, scope exit was the
cancel all along; the top priority delivered.** The ruling twenty rulings built
toward (concurrency §5.1, new). **The central proof**: timeout is a *library
function* with zero new cancellation machinery, because R115's scope-exit rule was
the missing cancel primitive — `timeout(f, d)` spawns the work and the `sleep(d)`
timer *in its own frame*, races them, and its **return is its scope exit**, so the
loser is cancelled by the already-ratified rule; there is **still no user-facing
`cancel(p)`** (R115 reaffirmed — the race adds no third canceller, only a new reason
for scope exit to fire), and raw `spawn` stays timeout-free (the user's instinct:
deadlines live in scope-owning wrappers, because scope ownership is what makes loser
reclamation fall out for free). **The primitive**: `awaitAny(...ps: promise): [int,
any]!` — first completion wins (already-completed → immediate; ties by position),
winner's error propagates on §4's per-promise channel, **losers not consumed and not
cancelled** (observed, still awaitable, still scope-owned). **The family over it**:
`awaitTimeout(p, d)` (timer frame-local and reclaimed; `p` consumed if it wins,
untouched and still the caller's if it loses) and `receiveTimeout(rx, d)` — the
channel-recovery form the BEAM scrutiny demanded: the one admitted deadlock shape,
channel-wait cycles, is now *escapable*, not merely contained (channels §6 amended;
the `GenServer.call`-with-deadline pattern is buildable, channels §7). All three
yield **`timeoutError`** — declarable, never a panic: a timeout is expected,
recoverable, data-shaped (errors §2). **The contract, stated loudly**: timeout
bounds *waiting*, never *execution* — the caller always unblocks; the loser stops at
its next suspension point, and a suspension-point-free loop has none (§7's accepted
cost, the Go backend cannot kill, R120; `sleep(seconds(0))` is the yield-point
discipline) — the one place Luna is honestly weaker than BEAM, traded knowingly.
**Go-style `select`: mostly dissolved, remainder deferred** — Go needs select
because bare channels are the primitive and fan-in requires choosing; Luna's MPSC
sinks make **fan-in one channel with N senders**, the owner-task pattern *is* the
select loop, residual heterogeneous races get a merge task or `awaitAny` over
wrappers, and a dedicated construct waits for a case that survives the merge idiom —
recorded as a decision, not a gap. **Two supporting rulings in §3.1**: the
**carrier-list extension by the rule's own criterion** — a carrier is legal iff it
structurally cannot retain, duplicate, or export; the variadic's frame-bound
argument list passes the same audit bindings and streams passed, enforcement is
type-directed (`...ps: promise` makes the element type static; existing confinement
checks fire transitively; no new check family, no special runtime representation —
stock Go select underneath), and provenance is closed (user code cannot construct a
promise-bearing list, the literal is the banned store; the variadic calling
convention is the only producer, joining apply-initializer lists and fenced enum
literals in the grammar-constructed-ephemera family). And **a promise is `nocopy`**
(the user's call; the `argv` precedent, legal because built-ins own their binding
semantics): `let q = p;` is a compile error — one handle, one name; parameter
passing is **by reference**, joining the consumable class streams defined (variables
§5); `await` consumes, a second await is a compile error where evident and a
**`doubleAwait` panic** (errors §2, new leaf) through the one dynamic path nocopy
leaves open. Swept: `concurrency.md` §3.1 (both rulings), §5.1 (new), §8 (the
top-priority open is a landed record); `await.md` §1/§3/§4 (surface landed,
no-cancel reaffirmed, `awaitAll` dissolved into §1's stream form); `channels.md` §6
(recovery), §7 (select dissolved-record; patterns layer unblocked); `errors.md` §2
(`timeoutError`, `doubleAwait`); `std/time.md` §5 (the seam closed as designed);
`std/net.md` (**the gate is open** — pending real use alone).

**R143 — `std.net`: TCP and UDP under `egress`/`ingress`; the alpha closes.** The
last module, shaped by two principles stated as its header. **Zero timeout
parameters, anywhere**: every net operation is a suspension point (R121), so every
wait is bounded by the R142 family — Go threads `SetDeadline` through its entire net
API because its timeouts do not compose; Luna's do, and this module collects that
payoff by shipping no deadline in any signature. **Alpha net is plaintext, loudly**:
TLS is gated on `std.crypto` (R140, deferred deliberately), and the chain is fixed
and recorded — **crypto → tls → http**, no link before the one under it.
**Two capabilities, not one** (superseding R121's provisional single `net`):
**`egress`** (originate — `dial`, `send`) and **`ingress`** (bind and accept —
`listen`, `udpBind`), because "may phone home" and "may open listening ports" are
different authorities — the distinction every firewall draws, drawn in the `use`
clause where Luna draws everything; splitting later would break, splitting now cost
two good names. Bytes on established connections stay **`io`'s** — the R134 symmetry
completed: `filesystem` : structure :: `egress`/`ingress` : connections :: `io` :
contents. **A `connection` wears `fileDescriptor`** (its proto requires it, §7), so
io's entire byte surface — `chunks`, `write`, `close`, `defer close` — works on
connections with **no new functions**, per R121's referent-stateful no-`&`
convention; `connection`'s own members are the socket facts, identityEquality,
single-owner, transferred class. **Accept is a stream** — `connections(l)`, R102 —
making the server three lines (`foreach` + `spawn`, handlers scope-bounded), lazy
and creation-authorized (the listener carries the `ingress` grant, the laundering
rule), non-restartable (a socket is the canonical non-replayable source), bounded by
`receiveTimeout` like any wait. **UDP**: `udpBind` / `send` / `datagrams` — the
datagram is the unit (rows of from/port/data), and the capability shape is honest:
one socket can need both authorities, `use (ingress, egress)`, each word meaning
itself. **`port` becomes real**: the constraint that has been the corpus's running
example since R9 is exported by the module that owns it (constraints §1 notes the
graduation). **Errors extend `ioError`** (the R135 orthogonality rule):
`connectionRefused`, `connectionReset`, `hostUnreachable`, `addressInUse`,
`dnsError` — all declarable (network failure is expected, recoverable, data-shaped —
the `timeoutError` argument). Free by composition, stated: backpressure (pull-based
streams — no buffering-policy surface exists because none is needed), cancellation
(every park is a suspension point; R142's contract holds verbatim), credentials as
secrets at the boundary. **`std.http` deferred by decision** (new record,
std/http.md): a whole other beast atop net, its secure half gated two modules deep
by the chain; today's answers are hand-spoken HTTP/1.1 over net or the exec hatch;
future constraints fixed (no new authority — HTTP is a protocol, not a new reach;
R142 timeouts; stream bodies; secret-shaped credentials). Also deferred with owners:
socket options, unix domain sockets, half-close, explicit IPv6 surface. Swept:
`std/net.md` (rewritten from the R121 record), `std/http.md` (new deferral record),
`io-errors.md` (five arms), `capabilities.md` §9 (two rows), `constraints.md` §1
(the graduation note), `index.md` (both rows). **With this ruling the alpha surface
is complete**: every module on the ledger is landed or deliberately deferred with
its reason recorded, and the corpus stands at R143 with no open contradiction.

**R144 — housekeeping: `docs/retired/`, and one more fossil.** Routine cleanup, on
the ledger so future greps understand the moves. The four retirement stubs leave the
live directories for **`docs/retired/`** (git-moved, history preserved):
`table-api.md` (R91–R93), `views.md` (R95), `reflection.md` (R127), `system.md`
(R134) — each a was→is tombstone map, none authoritative, and the rule stated in the
index's new **Retired** section, which replaces their four scattered rows. Path
references swept: `process.md` (the split-record pointer), `indexable-functions.md`
(the R98 retirement cite), `index.md` (consolidated). The deep name-sweep caught
**one live fossil the R95 passes missed**: compiler.md's optimization pass still
read "protocol-dispatch devirtualization (protocols, **views** specs)… resolve the
**meta-function**… instead of a runtime **view lookup**" — pre-R95 on all three
counts, and conceptually stale besides: the member model has **no virtual dispatch
to devirtualize** (protocols §2.1), so the pass is rewritten as **protocol-member
resolution** (static applied-set at `@P`-typed sites → direct access; otherwise the
dynamic check, protocols §3.2/§6.2), with the correction recorded in place. Frozen
history untouched, as always: retired names inside `retired/` stubs and CHANGES
entries keep their spellings.

**R145 — housekeeping: the spec directory is `specs/`.** `docs/` renamed to `specs/`
(a plain `git mv`, its own commit, history preserved — git detects renames at diff
time, so `--follow` and blame walk through unbroken). More accurate: the directory
holds the specification, not documentation; `user-docs/` remains the planned name for
the latter. References swept: `CLAUDE.md` (the repo map, plus its stale
README-mismatch note — README had since been fixed and needed only the rename — and
the orientation-layer paths corrected to `specs/overview/`), `README.md` (three path
lines), `tooling/shiki-luna.ts` (the source-of-truth comment; `make-archive.sh`
needed nothing — it is path-agnostic via `git ls-files`). Two pieces of drift caught
in README's Taste example en route: `defer close(&fd)` predated R121's de-`&`'d io
surface (now `close(fd)`), and the imports predated R134 (`import std.process;`
added for `args()`/`argv`). Rulings before R145 cite `docs/` paths and are frozen
history, per the tombstone rule.

**R146 — the pipeline operator `|>` is retired; commands get `pipe()`.** The
scrutiny's finding: the operator's own §1 condemned a general pipe as "a second
spelling of what `.`-chaining already does" and reserved `|>` for dataflow, "a notion
UFCS cannot express" — **a claim that went false at R91–R93**, when the catalogue made
every transformer a lazy, kind-following, stream-taking free function. Since then
`s |> map(f)` and `s.map(f)` have been the *same operation* (lazy-start, pull-driven,
short-circuiting, source-taking, effects at the pull — none of which were ever the
operator's, as its own §5.1/§5.2 admitted), and mechanically `s |> filter(p)` had to
inject the left operand as the call's first argument — UFCS with different
punctuation. The stream half had become exactly the redundant second spelling its spec
was written to forbid. The command half (`a |> b`, stdout→stdin — genuine semantics,
neither side a function) was one function's worth: it is now **`pipe(first: command,
second: command, ...rest: command): command`** (command §4) — variadic, the two
leading required parameters making a one-stage pipeline *unrepresentable* rather than
checked, every property kept (structured, shell-free, injection-safe, inert, immutable
operands, `commandError.stage` per argument), the name evoking the shell pipe without
spending an operator on one domain. The spec moved to **retired/pipeline.md** with the
why and the was→is map; the `PIPELINE` token is gone (lexer §4, munch lists);
**associativity tier 11 is a tombstone** (the number kept so tier-12 citations
stand); operators.md's two rows deleted; any.md's `|>`-needs-narrowing rule is moot
(`pipe` is an ordinary typed function under the existing UFCS rule). **Stream §7 is
rewritten as "Chains are pipelines"** — same section numbers (widely cited), same
semantics, now stated as what chains always had; §7.1 keeps the explicit
stream↔command bridge rule. **A precision the sweep forced** (concurrency §5): the
old `xs |> map(fn (x) => spawn …)` examples respell as `xs.toStream().map(…)`, and
the `toStream` is load-bearing, not style — kind follows the primary
(iterable-functions §1.3), so a spawning map over a *table* would yield a table of
promises, the retained storage §3.1 bans; the operator's spelling had been hiding the
kind question, and the honest spelling surfaces it. Swept (18 files):
`retired/pipeline.md` (the stub), `command.md` §2/§4/§8, `stream.md` §7/§8,
`iterable-functions.md` (four sites), `stream-api.md`, `any.md` (rule deleted),
`bytes.md`, `range.md` (both examples), `spread.md`, `channels.md`, `json.md` (the
figurative pipe), `concurrency.md` (three sites plus the toStream note),
`exec.md` (three sites, `pipe(a, b, c)` spelling), `associativity.md` (the
tombstone tier), `lexer.md` (token, escape note, two munch lists),
`examples/log-scan.md` (rewritten to the chain), `index.md` (live row → the Retired
table). One process note, honestly: a careless sed corrupted three lines of
concurrency.md mid-sweep; restored from git and redone with exact-match edits — the
committed-before-sweeping discipline paid for itself.

**R147 — nested destructuring lands; the deferral's cost had already collapsed.** The
opens-combing pass begins, and the first question answers itself from the corpus:
destructuring §7 deferred nesting "until real code demands depth," but **match §4 had
already built everything** — the nested shape grammar, the recursion, the binding
semantics, and the declaration that a match pattern is the *strict superset* of a
destructuring pattern. So a `let` reusing that grammar costs nothing new, and the
standing asymmetry (the same pattern legal in a `match` arm, a syntax error in a
`let`, for data shaped exactly like the language's bread and butter) was a wart, not
an economy. **The one genuinely new question** — statements have no next arm to fall
to — resolves by the flat rules' own personalities, stated as one recursion rule
(destructuring §3.1): *a nested pattern destructures the value at its position under
its own mode's rules.* **Keyed stays partial and absence propagates** — a nested
keyed pattern under an absent or `undefined` value binds all its names `undefined`
(§2.1's philosophy extended; what the flat spelling plus a second statement would
have produced; `??` recovers) — while **positional stays exact and asserts at every
level** (§1.1's error, `typeError` panic or compile error where static, at any
depth): `['server' => ['host' => h]]` navigates, `[[a, b], c]` asserts, each mode
keeping the personality it always had. **Tests stay match's**: statement patterns
exclude literals and typed binders at every depth — a failed test needs a next arm —
which is precisely what keeps the superset relation a relation rather than two
homographs (match §4.3). `_` and `...rest` compose per level with flat rules
unchanged (rest trailing-only within its level); streams at any depth follow §1.4's
take-what-you-bind. Swept: `destructuring.md` §3.1 (new), §7 (the open resolved);
`match.md` §4 (the superset note gains the back-reference).

**R148 — defer on the Go backend: implementable, two lowerings ruled; three defer.md
opens close.** The combing reaches compiler.md's hard question — Luna `defer` versus
Go `defer`, especially around goroutines — and the answer is **yes, cleanly**, with
the differences smaller than feared: registration-on-reach with by-value capture
(defer §4) is *exactly* Go's argument-evaluation rule, LIFO matches, panic-in-defer
supersession with remaining-defers-run (§6) is Go's own behavior, and return-value
mutation never arises (we never emit named returns). The one real difference is the
known one — **block-scoped versus function-scoped** — so Go `defer` is unusable at
Luna-*function* granularity only. **Two sound lowerings recorded** (compiler §7.3):
(1) *blocks become functions* — each defer-carrying block wraps in an
immediately-invoked Go func holding real Go `defer`s, every property delivered
natively, control-signal returns for `return`/`break`/`continue` crossing the
wrapper; and (2) **the zero-cost hybrid, the target** — normal exit edges get inlined
guarded cleanup (the destructor-flag lowering; the pending set is statically known),
panic paths use a **per-task defer list with block-depth markers** drained at
recovery sites. **The constraint that decides where to drain is `catch (p: panic)`**:
panics are catchable mid-stack (errors §8), so defers between throw and catch must
run before the catch body — every catch is a Go `recover` boundary anyway, so its
handler drains to the catch's depth marker, and the goroutine-entry trampoline —
which *already exists*, because a task panic must resolve its promise (concurrency
§4.1) — drains the remainder. Same trampoline, one added drain. **Goroutine
composition is free by construction**: the defer list is per-task state beside the
cancellation flag and promise; scope-bounding and const-snapshot capture mean
nothing crosses tasks; cancellation unwinds through the same machinery (R115), with
the one addition R115 demands — the **shield flag**, a per-task in-defer bit
suppressing `cancelled` delivery inside defer bodies, checked exactly where delivery
already checks; a task leaked on an uncancellable loop runs its defers at its
eventual suspension point, consistent not special. **The combing bonus — defer §8
was stale on three of four bullets**: cancellation cleanup was resolved by R115 two
eras ago (now a landed record); early stream cleanup was answered by the R121 file
model (the owner-scope `defer close(f)` pattern — the file, not the stream, owns the
descriptor, so abandoned short-circuited chains leave nothing unclosed; recorded
closed); and the panicking-defer residue is **resolved by R148 with machinery that
now exists** — supersession is *chained, not lossy*: the displaced panic rides the
superseding one as its **`cause`** (R110's identity surface), recursively, so control
flow moves on and the record loses nothing. The top-level-defer question stays open,
correctly (pending the process-exit model). Also clarified: §1.6's "(defer spec,
§7.3)" cite read as a defer-spec section that does not exist; it now says what it
meant (compiler's own §7.3). Swept: `compiler.md` §7.3 (the lowering record), §1.6
(the cite); `defer.md` §6 (the `cause` chain), §8 (three closures).

**R149 — the build cache audited against the current language: two miscompile holes
closed, the target dimension added, two fossil layers cleaned.** The
incremental-compilation spec predated most of R91–R148, and its own correctness
standard ("never serve a stale artifact") is what convicts the drift. **Fossils**:
§1.2's protocol clause still hashed "the full meta-function surface and element
contract" (pre-R95 — now the member surface: binding keywords, grants, types,
required-versus-defaulted, defaults and definition-fixed values reachable as `P->m`,
the requirement set, `identityEquality` — R129's row shape exactly), and its function
clause claimed comptime-eligibility is "type identity" (pre-R43/R130 — eligibility is
a value fact; the interface now lists the signature *plus the declared capability
set*, interface because dependents observe it twice: comptime eligibility and `use`
obligations). **The two silent-miscompile holes**, both caught by §1.2's own logic
run against the current language: exported **const values** (a dependent
comptime-folds them into its binary; §1.2 hashed only the types) and **attributes on
exported declarations** (a dependent's generated serializer reads `jsonTag` at
comptime, attributes §4/json §2) — closed under the generalized rule the corpus can
now state precisely: **the interface is everything comptime-observable through a
dependent**. Which also grounds §5's serialization open: the extraction *is* the
introspection surface computed at compile time (R127–R131 — `members(p)` rows,
signatures, `capabilitiesOf`, `fields`, `variants`), so cache, tooling, and
introspection agree on what an interface is **by construction**, and only byte-level
details remain open. **The missing key dimension**: R138 made platform facts target
facts that fold at comptime, so per-target artifacts differ *by design* — the cache
namespace (§3) and the run-cache key (compiler §0.1) now carry **compiler version
and compile target**, with "version" noted to cover bundled data (the tzdb R133, the
PCG pin R139); latent while one target exists, recorded so the second target finds
it waiting. **The R136 coupling cost gains its build face**, noted in §1.3: a bare
or bare-assigned import couples a dependent to the whole export surface, so adding
any export recompiles every bare-importing dependent — correct, and a real argument
for selective imports in hot dependency cones. **Sibling fossils in compiler.md**:
"protocol devirtualization" survived R144 in three places (the load-bearing-choices
intro, the §1 pipeline diagram, §5's pass list — all now "protocol-member
resolution"; §4's IR note respelled onto applied-set facts) and §7.3's "the full
concurrency model is pending" was four eras stale (the model completed R115–R119 and
R142; the bullet now enumerates the per-task runtime state the defer lowering
already fixed). Eviction tuning stays open, correctly. Swept:
`incremental-compilation-build-cache.md` §1.2 (both clauses, the new
comptime-observable bullet), §1.3 (the coupling note), §3 (version-and-target), §5
(the grounded open); `compiler.md` intro, §1 diagram, §0.1 (the key), §4, §5, §7.3.

**R150 — the escape table lands; lexer G4 closes, G5 is superseded; two lexical
opens settle.** The lexical-structure combing: block-comment nesting **reaffirmed
deferred** (do not implement — the depth counter is cheap but the failure-mode
change has still not earned its keep), the error-casing bullet closed as stale
(resolved by R122; this file missed that sweep), and **the escape-sequence table is
ready and ruled** — the corpus had already fixed most rows piecewise (bytes §7's
enumeration, strings §13's single-quote rule, regex's own language, the COMMAND
mode's "unescaped `` ` ``" terminator), and assembling them surfaced the three
decisions now blessed. **The authoritative table is strings §13.1**, per context:
`"…"` gets `\n` `\t` `\r` `\\` `\"` `\$` and **`\u{H…}`**; `'…'` keeps its ruled
pair; `b"…"` gets the shared set plus `\xNN`, minus `\$` and `\u{}`; `` `…` `` gets
`` \` `` `\\` `\$`; `/…/` passes RE2's language through. **The three rulings**: (1)
the **`\xNN`/`\u{…}` split is safety, not taste** — a raw byte in a string could
break the UTF-8 validity guaranteed at ingress, so `\xNN` is bytes-only, while
`\u{…}` encodes valid UTF-8 by construction (surrogates and >`10FFFF` are lex
errors; without it, control characters would be unwritable in strings since the
raw-byte door is correctly closed); (2) **an unknown escape is a lex error**, never
PHP's silent pass-through; (3) **no `\0` shorthand, no octal** — `\u{0}` spells NUL,
and §13's exemplified `"\0"` is retired by the table. **Two internal contradictions
resolved en route**: lexer G4 closes (span unaffected — `\\.` covers any pair, and
`\u{…}`'s braces ride the existing depth machinery; decoding reads §13.1), and
**lexer G5 is superseded** — its no-command-escapes resolution (a literal backtick
via the ``${'`'}`` interpolation workaround) was ceremony where one escape pair
suffices, and the mode table's "unescaped `` ` ``" terminator had implied the escape
reading all along; `COMMAND` mode gains `ESCAPE_PAIR`, `CMD_TEXT` excludes the
backslash. Swept: `strings.md` §13 (the example list de-`\0`'d) and §13.1 (new, the
authority); `bytes.md` §7 (repointed, the bytes-only rationale in place);
`command.md` §2 (the three escapes, G5's supersession noted); `lexer.md` §4 (two
rows), G4/G5 (records); `lexical-structure.md` §2 (casing), §4 (three bullets:
closed, reaffirmed-R150, stale-closed).

**R151 — modules §11: two opens become decisions.** The combing reaches modules.md,
and both bullets convert from questions to directions-fixed deferrals. **Packaging
and distribution: source-based, ruled** — packages will distribute as source trees,
not compiled artifacts, and the direction costs nothing to fix now because the
corpus already leans on it three ways: comptime folds imported bodies and const
values into dependents (R149's interface rule — a binary package would carry the
source-equivalent anyway), artifacts are per-version-and-per-target (R149 — binary
distribution would be a version × target matrix where source is one tree), and the
capability audit is a *source* audit. What stays deferred, deliberately: mounting
and rooting (likely a project-marker root file), and the standard library's
organization under `std`. **Dynamic loading: excluded and deferred, not open** — the
exclusion is what makes the import graph fully static, which the DAG, the
interface-hash cache, and the comptime sandbox all lean on; a standing decision,
revisited only if a concrete need survives contact with those three dependents.
Swept: `modules.md` §11 (retitled "Deferred by decision", both bullets rewritten).

**R152 — tooling §7: four deferrals marked, and the trivia question dissolves.** The
formatter, LSP, finer-grained incrementality, and debugger designs are **deferred by
decision** to their own dedicated specs — tooling.md fixes the foundations they slot
into (the pass library, the lossless CST, error tolerance), not their surfaces. **The
trivia-in-interface-extraction question dissolves** on a stance the corpus already
held: it assumed a doc-comment subset of trivia, and **no such class exists** — Luna
deliberately has no doc-comment syntax (lexical-structure §3), so comments are
uniformly ordinary trivia, uniformly excluded from the extracted interface and its
hash (build-cache §1.3), never semantic. Hover documentation, when tooling wants it,
arrives through the one declaration-metadata mechanism the language has — attributes —
and **the question's sharp residue is recorded at that future feature's home**
(attributes §6.3): a documentation attribute must pick its **observability class**,
because R149 made comptime-observable attributes interface-hash-bearing, so a doc
edit under today's one attribute class recompiles every dependent — the exact cascade
§1.1 exists to fight; a tooling-only class avoids it but is a new attribute category.
The constraint is fixed now so the eventual design chooses knowingly. Swept:
`tooling.md` §7 (retitled, four deferrals, the dissolution record);
`attributes.md` §6.3 (the doc-attribute constraint).

**R153 — channels §7: nothing open, confirmed and marked.** The combing verifies the
user's read exactly: select was resolved by R142 (the dissolution record already in
place), and the remaining three are deferrals with directions fixed — **MPMC /
work-stealing** deferred by decision (one consumer per stream is the model's grain,
ownership-follows-readability; fan-out has `spawn`/`await`; revisited only if a real
workload outgrows the owner-task pattern), **channel-of-channels** deferred to
practice (nothing forbids them; idioms documented as they prove out, never
pre-specified), and **the stdlib patterns layer** deferred as library work, fully
unblocked since R142, pending write-up only. Section retitled "Resolved and
deferred — nothing open." Swept: `channels.md` §7.

**R154 — attributes §6.3: duplicates are a compile error; the two deferrals
reaffirmed.** **Duplicate application of one attribute on one declaration is
rejected outright** — the alternatives each fail a house rule: last-wins silently
discards data (the no-silent-drop instinct), and a list forces every consumer to
handle multiplicity nobody asked for; the declaration is malformed, so say so.
Trivial, and ruled as such. **Attributes on other declaration forms** stay deferred
by decision pending a concrete need, with the likeliest first customer named (the
`jsonTag`-on-proto-members rider, json §4); **the documentation attribute** stays
deferred with its R152 observability-class constraint standing. Section retitled
"Ruled and deferred." Swept: `attributes.md` §6.3.

**R155 — constraints §11: three ruled, one deferred; stacking lands as §6.1.**
**Predicate expressiveness ruled full**: any expression whose calls are all
capability-free — the statically decidable meaning of *pure* (R43's theorem), with
R79's value-alone requirement discharged by machinery already on the books
(capability-freedom bars ambient effects; const-snapshot capture freezes referenced
environments, so nothing a legal predicate reads can go stale) — and **no cost
carve-out** (the runtime-checked stance already accepts per-entry cost; an expensive
predicate is the user's code costing what it costs). **Static elision deferred by
decision** (the §9.5 mechanism is fixed; the provable-case catalogue is compiler
work). **Constrained bases ruled yes** (new §6.1) — the user's bottom-up instinct
upgraded to a *typing necessity*: `constraint i: byte where i <= 127` binds `i: byte`,
so the predicate may assume base membership, which is only honest if the base chain
ran first; the spelling desugars to §6's own conjunction (`… where byte where …`),
**delta checking falls out of the fact model** (a value already typed `byte` skips
`byte`'s predicate — `b as asciiByte` runs one conjunct, not two), representation was
already ready (nested intervals §9.1; chain-implicit widening §5; `baseOf` answers
the immediate parent, R131), and the base-match rule reads through the chain.
**Other bases confirmed by shipping practice** — the open never closed while the
corpus filled with its answers (`json`, `path`, `probability`, `finiteDouble`); §7
already splits machinery by base mutability. Swept: `constraints.md` §6.1 (new), §11
(retitled, four records).

**R156 — protocols §10: nothing open, confirmed.** The user's read verified: four of
the six bullets were already closure records (R123 removal, R108 initializer grammar,
R125 serialization nesting, R126 `@@` totality); the two stragglers convert — the
**`?->` token bullet was stale** (R101 landed `OPT_PROTO_ACCESS` with the
`??` › `?->` › `?.` munch order two eras before the bullet stopped saying "the
build-spec sweep's concern") and **bound functions** is marked the standing rejection
it always was (§3.4; no concrete need has survived the explicit-closure idiom). The
list retitled "Resolved and rejected — nothing open." The protocol spec — the
conversation's first major redesign — now carries no open question at all. Swept:
`protocols.md` §10.

**R157 — serialization §3: `fromJson` was never still open, and formats get one
generator each.** The user's recall question exposed a doubly stale bullet:
`fromJson` landed eras ago as `fn (j: json): table!` (json §3), but serialization.md
still listed it deferred *and* remembered a drifted signature (`: any`). The bullet
is now a record pointing at the one genuinely deferred piece — the read-side
generator, json §4. **One generator per format, ruled**: `toJson`, `toCsv`, `toYaml`
each their own comptime generator; the format-parameterized alternative rejected
because formats legitimately differ in semantics (flat-tabular csv,
attributes-versus-elements xml, yaml anchors) — one parameterized signature would
express the union of every format's semantics, the same argument that made
`toJson`/`toJsonDynamic` deliberately two names, and the ruling matches the
per-format module layout already on the books (one format, one module, one
generator). Swept: `serialization.md` §3 (retitled, both records).

**R158 — associativity: `apply` and `declared` join the table; the stale heading
retitles.** The make-sure pass found the table current on every existing row (the
R95–R101 tier 1, the R146 tombstone, the R112/R108/R137 prose) — and **two operators
missing entirely**. **`apply` gets its own tier, 1a**: keywords §3's "tier 12 unless
noted" default mis-implied a prefix word, but `apply` is *infix* — and half its
precedence question does not exist, because the right side is the operator's own
closed grammar (a proto name plus initializer list, never an expression, protocols
§4.2), so only the left edge needed a rule: a complete tier-1 postfix expression,
chaining left (protocols §7's own `[] apply person(...) apply employee(...)`),
binding tighter than every comparison so `x apply P is @P` needs no parens; the
keywords row now notes the tier. **`declared` joins tier 12** as the degenerate
member: a word prefix whose operand is exactly one binding name (type §4), so
precedence barely bites, but it lives where it belongs. And §4's heading — "Resolved
drift, and open questions" — promised opens it did not contain; retitled "nothing
open." Swept: `associativity.md` §1 (two rows), §4 (the heading); `keywords.md` (the
`apply` row's tier note).

**R159 — postfix modifiers get their exclusions; unused bindings and imports become
errors.** The user's gap (`let x = 5 if (cond);` desugars to a binding scoped inside
the sugar block — nonsense) is closed **at the grammar, not by a lint**: declarations
take no postfix modifier, compile error — a conditional declaration is nonsense by
construction, so it is unrepresentable, while the line sits one notch over exactly
right (assignment with a modifier is legal and useful: `x = 5 if (cond);` writes the
outer `x`). **The analysis found a trap worse than the nonsense case**: `defer f() if
(cond);` would desugar to defer inside the sugar block, whose exit *is* the
trigger — the cleanup would run **immediately**, silently, at the wrong time — so
`defer` takes no postfix modifier either, and the conditional-cleanup idiom is the
same syntax one level in (`defer { f() if (cond); };` — registration unconditional,
execution conditional, captured at registration per defer §4). Pins completing the
form: no `else` on postfix; postfix `if` is statement grammar, never an expression
(conditional values are `match` and `??`); the desugar-is-the-semantics and
one-modifier rules were already ruled (R46) and stand. **The unused rules, and Luna
was forced to rule them**: compiler §1.7's no-ICE contract ("valid IR implies valid
Go; a Go compile failure is always a compiler bug") meets Go's rejection of unused
locals and imports — so Luna either errors at its own level or launders dead code
through emitted silencers. Ruled: **an unused local binding is a compile error**
(variables §4.1 — the discard is explicit, `_` or don't bind), **an unused import is
a compile error** (modules §5 — earning its keep independently: a phantom import is a
phantom dependency edge the interface-hash cache would rehash against), **unused
parameters are not an error** (signature conformance is legitimate; `_`-name them),
and module-level unexported-unused stays legal for alpha (dead-code elimination's
territory). Swept: `control-flow.md` §4.1 (new), `variables.md` §4.1 (new),
`modules.md` §5.

**R160 — defer §8 fully closes: the last bullet resolves by composition.** The
validation pass confirms R148's three closures and finds the fourth — top-level
defer, "pending the program-entry and process-exit model" — **now answerable, because
the model it waited on landed since**: module top level admits only declarations
(modules §1; execution enters through `main`), so the program's entry block *is*
`main`'s body and a defer there is §1's own function-scoped case, running at `main`'s
return before the process exits with its `int!` code; and R134 sealed the other
path — no `exit()` exists, nothing unwinds the process past pending defers — so
every process end is either `main` returning (defers run, §1/§5) or a panic/`die`
unwinding through `main` (defers run, §2). The honest residue is external and out of
any language's scope (`SIGKILL` runs nothing; signals generally are their own future
question, not defer's). Section retitled "Resolved — nothing open." Swept:
`defer.md` §8.

**R161 — `decimal` specced: exact arithmetic, policy-explicit division, the Java
traps killed by construction.** The committed tower member gets its spec (new
decimal.md; delivery stays post-alpha with the extended tower, §6 unchanged). **The
model**: `unscaledInteger × 10⁻ˢᶜᵃˡᵉ` with an arbitrary-precision integer —
string-like exactness without string storage; the user's arbitrary-vs-fixed question
was already answered by the tower's committed row ("grows, no overflow"), and the
*real* question underneath was division. **The centerpiece ruling**: `+`/`-`/`*` are
exact operators, always; **`/` and `%` are omitted from the operator table** —
compile error naming `div` — because `1/3` has no finite decimal expansion, so
decimal division *is* a rounding decision, and a rounding decision hidden in an
operator is what R106's policy-verb discipline exists to prevent:
`div(a, b, scale, rounding: roundingMode = {halfEven})`, scale required, banker's
rounding the default, `{halfUp}`/`{trunc}`/`{floor}`/`{ceiling}` completing the
closed enum. The exact-division desire has a committed home that is not this type —
`rational` — the family split doing the work. **Python's ambient context rejected
permanently** (frame-dependent arithmetic, the R79-family violation, comptime
poison): every rounding is written at its site. **Equality is normalized value
equality** (`1.10 == 1.1` true — scale is representation; Java's
`equals`-vs-`compareTo` split, the industry's most infamous decimal footgun, is
unrepresentable; display scale is formatting, never identity). **Boundaries**:
`parseDecimal(s): decimal!` is primary (text is how exact decimals arrive), and
**comptime dissolves the literal question** — `const price = parseDecimal("19.99")`
folds, literal ergonomics with zero grammar; `int as decimal` stands (R124);
**`double as decimal` rejected**, resolving R124's hedge to *no* — it would embed
the double's true dyadic value (`0.1` → `0.1000000000000000055…`, the
`new BigDecimal(0.1)` trap), and the deliberate crossing is
`parseDecimal(toString(d))`, the `valueOf` behavior with the lossy moment visible;
`decimal as int` stays nonexistent with the R124 promise honored (the policy verbs
widen to `double | decimal` on landing). **Serialization is the canonical string**
(the R132 duration precedent — a JSON number would round-trip through doubles and
destroy the point), `parseDecimal(toString(d)) == d` the round-trip law.
**Deliberately absent**: transcendentals (an exact type cannot hold inexact results
honestly — that is `double`'s arithmetic), contexts, scale-preserving display.
Swept: `decimal.md` (new), `numeric-tower.md` §3.1 (the `double as decimal`
rejection), §6 (specced note), §7 (the rounding-and-context open resolved),
`index.md` (the row), `keywords.md` §5 (`decimal` predeclared, post-alpha noted).

**R162 — `rational` specced: exact division, the mirror table, and the
two-integers-not-two-decimals model.** The tower's second exact type gets its spec
(new rational.md; delivery post-alpha, §6 unchanged), closing decimal's hole exactly
as R161's family split promised: **decimal is exact radix-10 arithmetic; rational is
exact division — now a theorem, not a pointer**, because the operator tables are
deliberate mirror images: rational **owns `/`** (all four operations exact, always,
re-reducing to canonical form; `/0` panics per the committed row) and **omits `%`**
with the shortest rationale in the tower — *exact division leaves no remainder*.
**The representation question the user probed lands precisely**: a rational is *not*
two decimals — it is **two of the thing inside a decimal**, two arbitrary-precision
integers on the same internal bignum decimal's unscaled value needs (no user-facing
`bigint`, still), held in **canonical form as an invariant** (gcd-reduced,
denominator positive, sign on numerator) — two-decimals could not even be the
semantics, since the scales are redundant degrees of freedom canonicalization
immediately clears, and one-representation-per-value is what makes equality
structural and `1/2`-vs-`2/4` unrepresentable; the tower §7 normalization-and-
overflow open resolves with it (the wide option won, cheaply — the committed row
said "grows" all along). **The crossing trio** (the user's decimal-from-rational
question, R106-clean): `toRational(d): rational` total and exact (a decimal already
*is* rational-shaped, `n/10ˢ`); **`exactDecimal(r): decimal!`** the errorable demand
(finite expansion iff the reduced denominator's primes are only 2 and 5), shelved
beside the policy verbs outside the prefix families; and **`toDecimal(r, scale,
rounding = {halfEven}): decimal`** — total *because* scale is required, so the
`to*`-means-total contract survives untouched — decimal's `div` philosophy arriving
from the other side. The policy verbs widen once more (`double | decimal |
rational`, completing R124's promise through R161's extension). **Boundaries**:
`parseRational!` (`"2/3"`, integer and decimal text; `"1/0"` is a parse *error*, not
a panic — no division was attempted), comptime-folded literals (the R161 story
verbatim), `int as rational` lossless (R124), and **`double as rational` rejected**
with the trap sharper than decimal's — the embedding would be *mathematically exact*
(every finite double is a dyadic rational), which is precisely the problem;
`parseRational(toString(d))` is the visible crossing. Canonical-string
serialization, third application of the R132 precedent; integral rationals print
without `/1`. Deliberately absent: accessors for alpha (their honest return type is
the nonexistent `bigint` — recorded, not forgotten), reciprocal (three tokens),
transcendentals (decimal §7's argument verbatim). `complex` is now the tower's last
unspecced member. Swept: `rational.md` (new), `numeric-tower.md` §3.1 (the
symmetric rejection), §6, §7 (the open resolved), `conversion.md` §2/§5 (the
widening completed, the trio pointed), `index.md`, `keywords.md` §5.

**R163 — the exact types map onto `math/big`: recorded, with the three wrapper
divergences named.** The implementation question answered and pinned (compiler §7.5,
the R148 backend-record pattern): the shared internal bignum is **`big.Int`** (pure
Go, platform-deterministic — what keeps comptime folds and R149's cache keying
sound); **`big.Rat` backs `rational` nearly wholesale** — its always-normalized
invariant is verbatim rational §1's canonical form, `SetString` accepts
`parseRational`'s text forms, `RatString` matches the no-`/1` display; **`decimal`
has no Go counterpart** (`big.Float` is arbitrary-precision *binary*, a semantic
mismatch never to be touched) and is a thin runtime struct
`{unscaled: big.Int, scale: int32}` — the shape of Go's dominant third-party
decimal, well-trodden. Three divergences, all wrapper-level, none semantic:
zero-denominator `Rat` panics in Go where `parseRational("1/0")` is a Luna error
(one validation); `FloatString` rounds half-away-from-zero only, so the
`roundingMode` enum is implemented over quotient/remainder primitives;
`math/big`'s mutable receiver API is emitter plumbing that becomes an
allocation-reuse optimization where uniqueness is proven. Consequence worth the
record: the exact-types implementation cost is far lower than the specs'
sophistication suggests — relevant to post-alpha scheduling. Swept: `compiler.md`
§7.5 (the mapping bullet).

**R164 — `complex` specced: a pair of doubles, IEEE per component, and the tower's
one unordered member.** The last unspecced tower member exists (complex.md): the
one-sentence model is **`double`'s semantics on a plane** — unlike its shelf-mates
it is *inexact*, and what it adds is closure (roots for negatives), not precision.
Component type is **always `double`, permanently** (numeric-tower §7's last
tower-open resolved): `float`-component complex is an array-storage optimization
for an audience Luna does not serve, exact-component (Gaussian rational) complex
has none at all, and no parameterization mechanism exists to express either — and
one component type makes the backend **Go's native `complex128`, boxed**, zero
wrapper divergences, the cheapest tower member to deliver (compiler §7.5). All
four arithmetic operators, `/` included — the deliberate anti-mirror of decimal:
decimal banished `/` because rounding is a policy decision hidden in an exact
type; complex is already inexact, so `/` hides nothing `double`'s own does not,
and division by complex zero is IEEE inf/nan per component, never a panic (the
float family's rule, not `rational`'s `divisionByZero`). `%` omitted (no meaning
on the plane). **No ordering: `<`/`<=`/`>`/`>=` are compile errors — a theorem,
not taste** (were `i > 0`, `i·i = -1 > 0`; were `i < 0`, the same), making
`complex` the tower's first type without comparison operators, noted in
operators §2's ordering row. `==` is componentwise IEEE, nan-contagious,
non-reflexive like `double`. Accessors `real`/`imag`/`conj`/`magnitude` —
**`magnitude` deliberately not `abs`**: math's `abs` contract is
kind-follows-the-operand (R92), which complex-in-double-out cannot honor. The
literal story is the R161 story verbatim: the pure constructor
`complex(re, im)` comptime-folds; an `i`-suffix literal is deferred, with the
finding recorded that numeric-operators §1.1's illustrative `-3-4i` could never
typecheck under the family rules (`int` minus `complex`) — a literal form means
untyped-constant machinery (rejected as a mechanism) or a fused lexical form, and
the constructor makes the question idle; that passage now reads
`-complex(3.0, 4.0)`. Crossings: **`double as complex` legal** — the asymmetry
against R161/R162's rejections is the point, the component is carried bit-for-bit,
not reinterpreted, so R124's lossless criterion is met with no trap; explicit
because it allocates (§3.1's rule). No `complex as double` (a projection is an
accessor, `real(z)`, never a narrowing); **no exact-type interop, ever**
(rational §6's parked item resolved as *never*): components are doubles, and
`double`'s exact-type crossings are already ruled string-mediated — a direct path
would smuggle the lossy moment out of sight, twice. `toString` canonical
(`"3+4i"`, both components always, `i` always); `toJson` is the canonical string,
fourth application of the R132 precedent; `parseComplex!` at the boundary.
Transcendentals and polar form deferred (not decimal §7's exactness argument —
an inexact type could hold them honestly; the surface waits for its audience).
Two stale sites found and fixed en route: numeric-tower §1.4's backend paragraph
still recommended `big.Float` (contradicting R163's never-used ruling — now
points at compiler §7.5), and decimal §7 still called rational interop "deferred
with `rational` itself" (delivered by R162's trio). Swept: `complex.md` (new),
`numeric-tower.md` §1.4 ×2, §3.1, §6, §7 (the open resolved), `operators.md` §2
(the ordering row's exception), `numeric-operators.md` §1–§3 (the per-type
operator-table exclusions stated in §1 — an omitted operator is a compile error;
the §1.1 rewrite, including the fix of `complex` mislabeled an *exact* type; §2's
violation taxonomy completed from two shapes to four — the exact types are "safe
by growth", `rational`'s `/0` alone panics, `complex` is IEEE per component; §3's
opens resolved, the pointed-at type-set questions having landed with
R161/R162/R164), `rational.md` §6,
`decimal.md` §7, `conversion.md` §5 (verbs do not widen to complex; `parseComplex`
joins the family), `compiler.md` §7.5, `index.md`, `keywords.md` §5, and the
`divisionByZero` naming made uniform — `int.md` §5 now names the panic (it said
only "a panic") and the errors §2 panic-tree annotation widened from int-only to
tower-wide (int `/` `%`, rational `/`, decimal `div`).

**R165 — operators.md catalogue validated against the corpus: no new decisions,
ten repairs.** A full row-by-row pass of the master catalogue (§0) against
everything ruled through R164, requested as validation; every fix applies an
existing ruling, none makes a new one. The finds: **`await` appeared twice**
(two rows, drifted independently — merged into one, which now also names the
`doubleAwait` second-await panic, R142); **the compound-assign row contradicted
the coalescing rows** — it glossed `??=` as "assigns only when null", but `??=`
is *absent*-assign and `???=` (which the row omitted entirely) is null-assign;
**two `&`-intersection rows** — the older protocol-only row predated the general
type meet (type §3.1) and was absorbed into it; **the `@@` row still cited the
retired `reflection` spec** and used the retired read-write word ("reflect",
R127's whole point) — now "applied protocols", protocols §8/introspection; **the
spread row called variadics "unspecified"** (resolved by R108, functions §3.3);
**the `?->` token was missing outright** (landed R101, present in five specs,
absent from the table claiming every operator); **`try`, `throw`, `comptime`,
and `yield` had no rows** though the catalogue includes their siblings (`match`,
`defer`, `copy`, `comptype`) and keywords §2–§3 lists all four — added;
**`comptype`'s kind said "reflection"** — now "introspection", and the §0 intro's
kind enumeration was reconciled with the kinds the table actually uses (it
promised "bitwise", which has no rows — deferred, int §8 — and omitted
structure/introspection/comptime); **the `/` and `%` rows** gained the extended
tower's exclusions (decimal has no `/`; `%` omitted for the exact types and
complex) and their `duration` arms (std.time §2); **§2's tail** still called
`decimal`'s representation an open question (R161) — rewritten to point at the
tower's real remainders (literal forms, bitwise). Not touched deliberately:
"green thread" in the `spawn` row is corpus-legitimate terminology (overview,
compiler §7), not drift. Swept: `operators.md` §0 (the catalogue and intro),
§2 (the tail) — single-file by nature; the catalogue is a mirror, and the
corpus it mirrors was already consistent.

**R166 — range.md validated; its "opens" reclassified as defers; one summary
fossil and one cross-spec slicing contradiction fixed.** The §8 items were never
open questions — nothing in them awaits a decision; each waits on a trigger — so
the section is now "Deferred by decision" (more positions: pending experience;
character ranges: deferred with the char/codepoint treatment, §6; a reified
bounds pair: for want of a need — match reads endpoints syntactically). The
validation's finds: **§7's summary bullet said "descending when `lo > hi`"** —
the bounds-implied descending that §4 itself headline-rejects (R28, R48; empty,
never descending) had survived in the file's own summary; the bullet now states
the actual rules (sign is direction, `0` panics, `lo > hi` empty, descending
explicit). And **bytes §4 spelled slicing `b[start..end]`** — inclusive `..`
inside brackets — contradicting the ruled corpus-wide convention that `:` slices
half-open and `..` ranges inclusive, the two never mixing (tables §2.5, range
§2.1, which itself cites `bytes[2:]` as the example). bytes.md never engaged
the question — casual notation predating the convention — and now reads
`b[start:end]`, half-open, with the convention cited. The rest of range.md
checked clean: the §4a desugar, the R93 implicit-keys bullet, R105
restartability, the match §5 membership split, int-only elements. Flagged for a
future bytes.md pass, not fixed here (an API-naming call, not mechanical
drift): `asList(b)` **copies** — under R106's prefix contract a copying total
conversion is `to*`-shaped, so the `as*` name is suspect. Swept: `range.md` §7,
§8; `bytes.md` §4 ×2.

**R167 — `asList` renamed `toList`: the last live `as*`-prefixed function falls
to the R106 prefix contract.** R166's flag, ruled: `asList(b: bytes): list`
**copies** the packed buffer into boxed `lval`s — a total, value-to-value
conversion, which is `to*` by R106's own table, and the `as*` spelling was
worse than merely old: `as` means lossless re-typing without a new value (as
spec, R124), so the name falsely suggested a free view over what is an O(n)
expanding copy — precisely the cost-visibility the prefix contract exists to
carry. The name was pre-R106 convention (its own parenthetical defended
`asList`-vs-`values`, a question from before the prefixes were unified), the
same fossil class as `asStream` → `toStream` (R102). `toList` was unclaimed, so
it lands as *the* `toList`, one name, one signature (functions §3.4); no
collision with `collect`, since `bytes` is deliberately not `iterable` (R104).
The grep confirms this was the **last** live `as*` function — the only surviving
mention is iterable-functions §3's retired-spellings guard table, where it
belongs. Swept: `bytes.md` §2, §4 ×2 (the signature, the bullet — its naming
note now states the R106 rationale), `conversion.md` §5 (the canonical summary
gains the `toList` row beside `toTable`).

**R168 — spread.md validated; §7 reclassified as one resolution and one
deferral; one intro fossil fixed.** §7 was never open: the variadic item is
R108's resolution (already marked so in place) and the `bytes`/`string`-spread
item waits on a use case, not a decision — the section is now "Resolved and
deferred," and the deferral's pressure is noted as low since `toList(b)` (R167)
already spells the explicit form, so deferring costs a name, not a capability
(the Still-open tail's tracking line reworded to match). The validation's one
find: **the intro's own parenthetical still said the parameter-list `...name`
position "is not yet specified"** — contradicting §7's R108 resolved marker
three sections down, the same fossil class R165 caught in the operators
catalogue; it now cites functions §3.3.3. Everything else checked clean against
the corpus: the §1 fold and its `merge` agreement (iterable-functions §2.7,
`preserveKeys = false`), the §2 stream-spread/`collect` distinction (§2.11,
R93), the `flatten` signature (verbatim match, §2.5), §4's list-only rule and
R108 named-argument rejection, §5's lexer claims verified against lexer §6
(`INTERP_IDENT` is `DQ_STRING`-only; `${...expr}` is `INTERP_OPEN` + `SPREAD`
in commands and literals), and §6's "Amendment A" cite (live in tables.md).
Swept: `spread.md` intro, §7; the CHANGES tail line.

**R169 — string internals brought current; the allocator review recorded (three
optimizations rejected, one theorem kept); the R27 concat leaks swept.** The
user proposed four immutability-driven optimizations; the review's outcomes are
now §11.1 of the string-representation spec. **Inline-in-`lval`** (8 bytes + a
flags bit) was already the ruled spec verbatim — tier 1, the string-inline field
of value-representation §2.2 — a proposal and its prior acceptance meeting. **A
separate string heap** is rejected: the expensive-to-GC premise mostly dissolves
on the Go backend (pointer-free `[]byte` buffers live in noscan spans — the
collector never scans string bytes, it marks the 16-byte descriptor and
sweeps), and a real private heap means stalled arena experiments or `unsafe`
manual memory — reintroducing exactly the two problems §3 records deleting, as
the first unsafe memory in the system. The Java analogy corrected in place: no
modern JVM has a separate string heap (the interned pool moved to the ordinary
heap in Java 7); the live feature, G1 string deduplication, is GC-time
invisible interning — the spec's existing §4 stance. **Deliberate close
packing** is rejected as riding on the same allocator ownership while degrading
§7: an arena-packed slice pins the whole arena, promoting `copy` from
optimization to memory-correctness obligation. **Naive-refcount completeness is
a true theorem, kept and rejected**: the string reference graph is acyclic by
construction (inline and owned reference nothing; a borrowed slice references
exactly one pre-existing buffer; immutability adds no edge after birth), so
naive RC is *complete* — no cycle collector ever — recorded for a hypothetical
self-hosted backend; rejected today because it buys nothing under Go's GC and
costs an inc/dec on every `lval` copy/drop, **atomic** ones, since immutable
strings are precisely the values shared by reference across tasks —
cross-core contention purchased for a collector we do not need. The fossil
pass on the same file: `bytes`-doesn't-exist-yet claims ×3 (§1, §8, §9 — bytes
exists; the bridge is `toBytes()`), §9's `stream | table` return shape (R102:
producers produce streams; restartable free off an immutable source, R105),
§10's "repeated `+` in a loop" (no concat operator exists — R27; joining is
interpolation/`join`/builder), §11's builder open (resolved — stringBuilder.md
exists in full). One vocabulary reversal from the pre-bless analysis, checked
and kept deliberately: "views" stays — strings §9 is *titled* "UTF-8 views",
live usage; R95 retired the table-view model, a different thing. And the
en-route discovery swept: **R27 (F10) removed `.` concatenation, but three
files still spoke it as live** — conversion §3.1 ("`.` concatenation, strings
§11" — citing as definition the very section that denies it) and
stringBuilder.md ×4 (the intro's "concatenation operator", §3.1's "`.`
concatenation operator uses", §6's "`join` or concatenation", §7's
"reallocating `.` concatenations") — all now name interpolation/`join`/pairwise
joining, with the operator's absence cited where load-bearing. Grep confirms
the only surviving "concatenation operator" mentions are denials and strings
§11's own tombstone. Swept: `internal-representation-of-strings.md` §1 ×2, §8,
§9 ×2, §10, §11 (+ new §11.1), `conversion.md` §3.1, `stringBuilder.md` §0,
§3.1, §6, §7.

**R170 — the 24-byte `lval` confirmed forced under stock Go; the escape hatches
pressure-tested and recorded; the GC fork scoped and declined; the
value-representation fossil layer cleared.** The question was whether any way
around the three-word hosted `lval` exists; the answer is no, and §1.1 now
carries the review so no hatch is re-attempted piecemeal: scalars in an
`unsafe.Pointer` word (actively fatal — `invalidptr` throws, and bit patterns
aliasing live spans silently retain arbitrary objects); pointers in `uintptr`
(freed under you; non-moving-today is non-contractual); NaN-boxing/tagging (the
same two rows in costume — they need a collector that reads the tag); Go's own
`any` (a 16-byte tagged union whose payload word is always a pointer — every
stored scalar allocates, and 48-bit typeid + flags + string-inline don't fit a
Go type word); handle/slab indirection (the slab pins everything — a memory
manager built to avoid one, plus a double-hop per read); off-heap cgo/mmap
(off-heap-to-heap pointers are GC-invisible). Two stock-Go recoveries recorded
beyond static unboxing: **traced-word-first physical order** (`ptrdata` = 8 —
the GC scans one word in three; 24 is an exact size class) and **homogeneous
table-storage specialization** (a provably-scalar list stores as noscan
parallel words, 16 or even 8 bytes per element with zero scanning — beating
the C layout where bulk data lives; Amendment A is the compile-time version;
the honest residue is 2.67-vs-4 lvals per cache line on genuinely mixed data
only). **The fork verdict**: a conditional-pointer slot permeates gcdata,
`typePointers`/`scanobject`, the write barrier (a *conditional* barrier is
compiler codegen, not runtime), stack maps, and span classes — a permanent
fork of Go's most safety-critical code, damaging the Go-source-to-Go-toolchain
premise and R149's determinism. Ruling: **forking the GC is the self-hosted
runtime on an installment plan** — declined now, reserved beside R169's string
refcount-completeness theorem for a future self-hosted backend that would take
the 16-byte union and string RC together. En-route finds, both fixed:
**compiler §7's error-model bullet claimed an "error bit"** on the errorable
`lval` — contradicting value-representation §2.1's ruling that error-ness is
never a flag (derived, `currentType <: error`, the §4.2 interval test) — now
states the derived check; and the value-representation file carried an
**11-site `IOError` PascalCase layer** (R122-missed; the corpus-wide grep now
returns zero live PascalCase error names). The four unqualified "16-byte
`lval`" sites (value-representation §1, string-representation §3/§10, compiler
§7) now defer to §1.1's logical/physical split. Checked and left standing:
`let v!: string` (the binder-suffix errorable form) is specified in errors
§463, not drift. Swept: `internal-representation-of-variables.md` §1, §1.1
(the review), casing ×11; `compiler.md` §7 (error model);
`internal-representation-of-strings.md` §3, §10.

**R171 — the orientation layer brought current: both overview files, same
fossil classes, swept together.** high-level-overview.md and overview/types.md
each still carried a **`view` row in the structured-types table** — the R95
retirement's most visible survivors, types.md's even pointing its Spec column
at the retired `views` file — both replaced with the missing **`sink`** row
(the send end of a channel, channels §3), which had never been added when
channels landed. The other repairs, applied to whichever file carried them:
the wider-numeric sentence updated from "committed but deferred" to committed
**and fully specced** (R161/R162/R164, delivery post-alpha) in both;
**`duration`/`instant` rows added** to both value-type tables (committed with
std.time, R132 — alpha types absent from the orientation layer the whole
time); `constraint` added to high-level-overview's declaration-forms list (it
was the one form missing); the stale multi-apply example `[] apply proto1,
proto2` corrected to the ruled chaining form `apply proto1 apply proto2`
(R158's grammar — the comma form was this file's alone, corpus-wide); the
"how a table composes *capabilities*" phrase de-collided to "roles"
(capability means the effect token, R43 vocabulary, nothing protocol-shaped);
types.md's `Shape` enum example re-cased to `shape` (the corpus's enum names
are camelCase: `roundingMode`, `weekday`, `kind`); the `float` row's cite
moved to numeric-tower §1.3; the `any` row's Spec pointer fixed to the `any`
spec (it pointed at value-representation); and types.md's closing "Deferred
types" section — which still deferred the module system, destructuring,
spread-into-calls, and operator precedence, all long since ruled (R136, R147,
spread §4, R28/R158) — rewritten to the honest remainder: the extended tower
is delivery-not-design, and only need-gated `bytes` API surface stays later.
Verified live before citing: `moduleof` (modules §7.1), the slice/range rows
(already R166-consistent). Swept: `high-level-overview.md` ×5,
`overview/types.md` ×6.

**R172 — exec is `std.exec`: the module home ruled, the file moved, the
`exec.run` wrinkle dissolved by construction.** exec.md lived in
`concurrency/`, which was never its subject; the question was std module
versus built-in capability + free functions. Ruled: **`std.exec`**, on three
converging precedents — every capability in the corpus is an std-module
export, none predeclared (`reveal` ← std.secret, `time` ← std.time, `entropy`
← std.random, `filesystem` ← std.filesystem, `egress`/`ingress` ← std.net,
`env` ← std.process), and a built-in `exec` would be the lone exception while
deleting the import-as-audit signal (`import { exec, run } from std.exec` is
the grep-able "this file can run programs" line); the **built-in type,
std-module effect** split is exactly `secret`/`reveal`'s shape (`command`
stays types/command.md with literals and `pipe()`; the effect moves); and the
backend itself splits `os` from `os/exec` — std.process (R134, process-self)
plus std.exec mirrors it. Folding into std.process was rejected (children are
a third concern; importing std.process for `argv` must not look exec-capable).
The placement dissolves the parked spelling wrinkle: with free `run`/`capture`
and the capability co-exported, `exec.run` cannot arise — an assigned import
collects the functions but never the capability (the slot-inhabitant rule,
R135/R136), so the file's own internal contradiction (free-function
signatures beside `exec.run(...)` examples) is resolved on the free-function
side, with `use (exec)` now on both signatures (the R143 std convention). The
rewrite's other repairs: "like `io` and `system`" — `system` died in R134 —
now `filesystem`; §2's broken example (element access on `string | error`
plus `is`-as-narrowing, violating the file's own §4 note) replaced with
propagation + a catch pointer; **`commandResult` re-expressed as the
`commandResult` protocol** (`@commandResult`, const-get members) — the
declaration used a record syntax Luna does not have, and R135's `@fileInfo`
is the ruled pattern for typed read-only results (access is `->`, examples
fixed) — flagged for review as the one substantive re-expression; §5's
internal naming drift (`shellExec` vs `unsafeShellExec`) unified on
`unsafeShellExec`, and the three generic `unsafeExec` illustrations of the
prefix rule (keywords §6, lexical-structure, functions §5.6's table) aligned
to the real planned name. Swept: `git mv concurrency/exec.md → std/exec.md`
(history preserved), the full rewrite, `index.md` (row moved from Concurrency
& effects to the std section), `capabilities.md` §9 (the grid row's home →
std.exec), `keywords.md` §6, `lexical-structure.md`, `functions.md` §5.6.
Command.md's seven "(exec spec)" cites are name-based and stand unchanged.

**R173 — `toCsv` committed: csv.md's writing side lands as the R157-family
comptime generator.** The bless completes what R157 already ruled at the
serialization level — one generator per format, each its own comptime
generator, `toCsv` named in that ruling's own list — so csv.md now carries its
member of the family, shaped exactly as json §2's canonical generator:
`export const toCsv = comptime fn (ct: comptype): fn (any): csv;` — `comptype`
in, runtime serializer out, specialization in `const`-captured plain data
(attributes §4), the result entering `csv` typed because a writer produces
valid CSV by construction. Deliberately *not* committed with it: the column
story (field-to-column mapping, header-row emission, the `jsonTag`-analog tag
vocabulary) — folded into the headers open as one question shared by both
directions — and a dynamic walker (`toCsvDynamic`, the `toJsonDynamic`
mirror), deferred pending use since a runtime `any`-walker needs the headers
and dialect answers first. The remaining opens (dialects, headers) stand as
valid, per direction: both now noted as applying to reader and writer alike.
The rest of the file validated clean: `fromCsv` is R106-conformant
(typed-carrier `from*`, always `!`), the constraint-boundary pattern matches
std.json §1.1, the bare `import std.csv;` is the R136 form. Swept: `csv.md`
§3 (new)/§4 (renumbered opens), `index.md` (the per-format row notes the
writer).

**R174 — io.md validated: current except its own §9, which had gone stale
against §4 and the io-errors spec; one cross-spec contradiction discovered
and left for ruling.** The finds, fixed: §9's taxonomy bullet asked about
"the exact **`fileError`** children (disk full on write? interrupted?)" —
the family is `ioError`, named by this file's own §4, whose list already
contains `outOfSpace`, and "interrupted" is answered by io-errors' fates
partition (`EINTR` absorbed by the runtime, never surfaced); the bullet is
now a resolved marker, with the one genuinely-open remainder promoted to its
own bullet — **write-side failures** (whether disk-full *during* a write ever
warrants a declarable arm instead of the §8 mid-operation panic; io-errors'
kept revisit flag). §9's filesystem-boundary bullet stated R134/R135's own
answer while sitting under "Open questions" — now a resolved marker. The
encoding-set and buffering opens stand as valid. Everything else checked
current: the R121 layer (no-`&`, creation-authorized lazy reads, canRestart
false), the R138 platform defaults, `defer close(fd)`, the §2.1 sink-naming
note (already channels-aware), §7.1's composition example, the §8 category
table, camelCase error names throughout. **Discovered and NOT ruled — the
`@P` value-position contradiction** (added to the still-open tail): type.md
§1.1 says `let t = @stringBuilder` (value position) is introspection on the
proto value "and so yields `proto`", while type.md §5, protocols §7's tail,
introspection §5, and io §2 all bless `export const file = @fileDescriptor`
as binding the **application refinement** — the same spelling, two claimed
meanings; §5's is the load-bearing one (a public type must alias), and the
static-protohood steer §1.1 already applies *within* type position extends
naturally to value position, but that is a ruling, not a sweep. Swept:
`io.md` §9 ×2. *(Ruled the next day: R175.)*

**R175 — `@P` in value position yields the induced refinement: the
static-protohood steer extended, the §1.1/§5 contradiction resolved on §5's
side.** The ruling: `@X` in an expression, where `X` is **statically a proto
binding**, yields the **application refinement as a first-class `type` value**
— the same interned typeid type position denotes — and introspection
otherwise; never an error in value position. The unifying story is stated in
§1.1: `@` hands over *the type associated with the operand* — for an ordinary
value the type it **has**, for a proto the type it **induces**; a proto is a
type-maker, and `@` on a type-maker hands over the made type. This is the
steer §1.1 already used *within* type position ("@X is a refinement only when
X is a protocol — a static fact"), now applied on both sides of the position
split, so for protos the two positions **agree** and the disambiguation
remains fully static (closed universe, value-representation §4.1 — the
existing semantic-analysis paragraph gains the value-position arm). What it
buys: the alias idiom is legal by construction (`export const file =
@fileDescriptor;` — an initializer is value position), and §5's `@P == @P`
one-typeid comparison means what it says. What it forecloses: the `@`
spelling for "the type the proto value itself has" — near-useless, its real
content being proto-membership, already spelled `x is proto`. The rejected
alternative — uniform value-position introspection — would have broken the
aliasing idiom at four blessed sites and demanded a new refinement-as-value
spelling. En-route: §1's example block gains the proto line, and its
`@someShape // Shape` comment was re-cased to `shape` (the R171 enum-casing
class). Swept: `type.md` §1 (intro sentence, examples, the reflects-a-value
note), §1.1 (both bullets, the agreement paragraph, the semantic-analysis
paragraph), §5 (the alias parenthetical); `overview/types.md` (the
value-position bullet's new arm). protocols §7, introspection §5, and io §2
already spoke the ruled side and stand unchanged; the still-open tail item
is discharged.

**R176 — as.md validated: one unwritable example, one internally-contradictory
rationale, and the R124 criterion brought up to its own later sharpenings.**
The finds, fixed: §1's subtype-narrowing examples included **`capability as
reveal`** — the corpus's only occurrence, and unwritable since R135: the
slot-inhabitant rule means no `capability`-typed value slot can exist, so the
wider operand of that narrowing can never be held (replaced with `ioError as
fileNotFound`, a real mid-tree narrowing). §6's secret bullet called `"text"
as secret` "**widening** a string into a secret… a coercion" — contradicting
this file's own §1 (widening is implicit; `as` is reserved for narrowing) and
R124's vocabulary; the spelling itself was verified current (secret §3 rules
`as secret`, with `secret(...)` a separate R79 *gated* constructor, now also
noted), and the bullet is rewritten as what it is: a **lossless entry** of the
`int as decimal` class, explicit-though-infallible because the crossing should
be seen (secret §3's own searchability argument). §3's criterion paragraph
predated the exact types: it now carries the **R161/R162 sharpening** —
lossless is *necessary, not sufficient*; the preserved value must be the value
the source type presents, so `double as decimal`/`double as rational` are
rejected though mathematically lossless (the faithful-embedding trap) while
`double as complex` (R164) is the accepted contrast (bit-for-bit, nothing
reinterpreted) — and §6's tower bullet gains the same three moves. §8 marked
none-open. Checked and clean: the §5.1 function-narrowing model (matches
functions §3.2/§3.2.1, both cites verified), the §7 no-flow-narrowing story,
the §4 pattern-position note, the R106 conversion split. Swept: `as.md` §1,
§3, §6 ×2, §8.

**R177 — is.md validated: the semantics sentence overclaimed subtype, exactly
as suspected; the dispatch paragraph self-contradicted on constraints; one
wrong cite.** The user's instinct ("`is` is subtype membership, but only
sometimes") named the defect precisely. §2's opening sentence said `x is T`
"reports whether `x`'s current type is a **subtype** of `T`" — **false for
constraints**: `200 is byte` is `true` while `int` is not a subtype of `byte`
(the relation runs the other way, `byte <: int`); the test runs the predicate.
The ruled meaning, now stated: `is` answers **membership in `T`'s value set**
("would `x` seat in a `T`-declared position") — one question, answered by
whichever mechanism the type's shape requires: typeid-subtype *coincides* with
membership for nominal tree types, constraints answer by **predicate over the
base** (constraints §7's own "admits exactly the base-type values that satisfy
the predicate"), and `@P` answers by the applied-set test, a value property
never in the typeid (type §5, the same axis R175 just walked). The dispatch
paragraph had the matching internal contradiction — it listed "a constraint"
among the **interval-check** tree nodes while its own tail said "a constraint
runs its predicate"; the constraint arm is now stated correctly (valueBase +
predicate, with an in-interval current typeid as the fast path that skips the
re-run, entry-only checking having already paid it). And the applied-set cite
pointed at **protocols §9** ("Extensions are functions") — now §6, the section
that actually holds `x is @P`. Verified real before letting them stand:
`isSubtype` (introspection §4.1 — exists, with introspection's own §0 stating
the value-vs-type-question split verbatim), the fn-ladder interval and
signature pairwise-table claims (value-representation §4.2), the §3
no-narrowing story (compiler §1.4.1). A corpus grep confirms the
subtype-overclaim phrasing existed nowhere else. Swept: `is.md` §2 ×2.

**R178 — `is` soundness recorded: static dispatch proven, the never-panics
contract given its honest asterisk, predicate non-totality ruled at the
predicate's home.** The soundness probe, answered and pinned (is §2.1): the
mechanism is chosen at **compile time**, never by runtime inspection of `T` —
the right operand is a type expression (associativity tier 6), type position
resolves statically (closed universe; every binding's kind statically fixed,
type §1.1), so the compiler emits the mechanism and no shape falls through;
the corollary stated: `x is t` with `t` a **`var` holding a `type` value** is
not writable (a `var`'s kind is *value*, unusable in type position) — dynamic
membership belongs to introspection, the R127 operators-are-language split.
Termination: decomposition cannot recurse (canonical pre-flattening),
intervals/pairwise loads constant, applied-set runs no user code — **the one
unbounded cell is the constraint predicate**, and that is not `is`-specific
(the identical predicate runs at every entry; a diverging predicate breaks
its constraint everywhere equally). The genuine gap found by the probe, now
ruled in both homes: **purity is not totality** (new constraints §2.1) — a
predicate can panic *ambiently* (`i * i > 0` overflows at large `i`:
`overflowError` from inside the predicate, arriving before any membership
answer and, at entry sites, before any `typeError`), and such a panic
**propagates from every checking site, never swallowed into `false`/"check
failed"** — suppression would hide the bug and make the answer a silent
wrong value; and a predicate can **diverge** (pure function calls, §11; no
termination checker exists). Both are authoring bugs in the constraint, not
holes in the checking model, whose guarantee is *where* checks run and that
verdicts are durable — never that an arbitrary pure computation is cheap,
terminating, or panic-free. is §1's "never panics" now carries the
conversion-§2-pattern precision: no `is`-**specific** failure, not "nothing
can panic while the test runs." Swept: `is.md` §1, §2.1 (new);
`constraints.md` §2.1 (new).

**R179 — conversion.md aligned to the R157 writer split and completed; and
the validation uncovered a two-headed json spec, flagged for merge.** The
alignment: §2's `to*` exemplar row listed **`toJson`** as a value→value total
conversion — post-R157 `toJson` is the *comptime generator*
(`comptype → fn (any): json`); the value→value writer is `toJsonDynamic` —
the row now names `toJsonDynamic` (and `toList`, R167's own row, was missing
from its own file's exemplars), with the generator noted as honoring the
contract through its *product*; the §2 precision paragraph and §3's
flagged-call parenthetical (`toJson(v, includeProtocols: true)` — a call
shape `toJson` cannot take, its first parameter being a `comptype`) fixed the
same way. §5 gains the two missing family rows — **`toBytes(src: string |
iterable)`** (strings §9, the R107 per-element panic cross-noted) and
**`toStream(src: iterable | bytes)`** (the lazy O(1) bridge, R102) — and the
deferred bullet now names the full landing `parse*` family
(`parseDecimal`/`parseRational`/`parseComplex`), not just complex's. Checked
clean: §1's dividing line, §2's naming principle and policy-verb paragraph,
§3's stringify machinery (protocols §3.1 *is* the qualified-form section,
§3.4 *is* fn-typed-member-on-proto — both verified), §3.1/§3.2, §4's
open/closed split, §6's three opens (all valid). **The discovery**: the
corpus carries **two diverged `json.md` files** — `std/json.md` (181 lines,
the R125 flag signatures, R146-touched; most "json §" cites resolve here:
§2.1 what-serializes, §3 reading) and `types/json.md` (142 lines, untouched
since the R145 rename, **but holding unique content other specs cite**: the
§1.2 entry-cost rules and §1.3 predicate-dependency-on-constraints-§11) —
with **both** indexed (index.md rows 125 and 180, each claiming
`toJson`/`toJsonDynamic`). Divergence in the flesh: types' `toJsonDynamic`
signature lacks the R125 flags std's carries. Not resolved here — a merge is
structural surgery awaiting direction (tracked in the still-open tail).
Swept: `conversion.md` §2 ×2, §3, §5 ×2.

**R180 — the two-headed json spec collapsed: `std/json.md` is the one json
spec; the orphan retired with a was→is map.** R179's flag, executed. The
merge carried types/json.md's unique, still-true content into std/json.md as
**new subsections of §1 — so no existing "json §" cite renumbers**: §1 gains
the value-carried and equality-erases constraint-rule bullets (constraints
§9.2, equality §1 — `@s` reports `json` through widening, `someJson == "{}"`
compares contents), §1.1 gains the boundary-idiom block, and **§1.2 "The
cost, precisely"** (once per value then free; the O(n) entry parse as the
honest price; §9.5 elision; O(1) `is`/`@` after entry) and **§1.3 "Predicate
dependency"** (`isValidJson` as constraints §11's motivating instance) are
carried whole. §4's opens absorb the orphan's two extra details: the strict
RFC 8259 expectation, and a promoted **number-fidelity** open (`nan`/inf
have no JSON representation — sharpened, not settled, by the exact types'
canonical-string rulings). Everything else was subsumed: std's §2 already
carried the generator and walk with the R125 flags the orphan's signatures
lacked, its §2.1/§3 the what-serializes and reading stories the orphan
deferred. The orphan's §5 "parsing deliberately not specified here" bullet
was simply obsolete (std §3 specifies `fromJson`). Mechanics: `git mv
types/json.md → retired/json-duplicate.md` (history preserved), content
replaced with the R146-pipeline-style tombstone (what it was, why retired,
a was→is table); index.md's types-section JSON row removed (the std.json
row remains, the one row); greps confirm zero external cites to the folded
§1.2/§1.3/§5 (they were internally cited only), zero dangling `types/json`
path references. Swept: `std/json.md` §1 ×2, §1.1, §1.2 (new), §1.3 (new),
§4; `retired/json-duplicate.md` (new tombstone); `index.md`.

**R181 — equality.md validated: two types had no ruled equality at all
(`bytes`, `sink` — both now ruled by §2's own dividing principle), the alpha
types `duration`/`instant` and `proto` were missing from the summary table,
the capability rows described an unwritable comparison, and the
non-reflexive census predated `complex`.** The two rulings, made loudly and
flagged for review: **`bytes == bytes` is content equality** (length then
bytes, a `memcmp`; the shared-storage fast path applies) — nothing had
specified whole-buffer equality anywhere; §2's principle answers mechanically
(contents finite, comparable, meaningful), and it is the already-ruled
element rule (`byte`-vs-`int` erasure, bytes §6) bulked. **`sink == sink` is
identity** — also specified nowhere; channels §3's own "no readable surface"
principle decides it (contents are not a coherent question for a write end),
and the rule is now recorded at both homes. The mechanical repairs:
**`duration`/`instant` rows added** (value equality on the payload; ruled in
time §2's operator table since R132, never mirrored); a **`proto` row added**
(§2 already ruled identity, R126 — the table just lacked the row, with the
`@P == @P`-compares-refinement-typeids distinction noted, R175); the
**`capability` rows** (§5 bullet, §6 row) gained the R176-class honesty note
— the comparison is *unwritable in user code* (tokens never enter a value
slot, capabilities §3.1/R135, and `==`'s operands are value positions), kept
because the relation is real internally (the dynamic grant check is a subset
test over capability identities); and the **extended tower's equality is now
forward-noted** after the table (decimal normalized, R161; rational
structural-because-canonical, R162; complex componentwise IEEE, R164), with
the closing census corrected: the non-reflexive set is `double`, `secret`,
**and `complex` when it lands** — "the two non-reflexive rows" was true when
written and wrong since R164. Checked clean: §1's erasure story
(value-representation §4 verified), §4's structural rules and the §4.1
acyclicity argument, §4.4/§4.5's protocol surfaces (json §2.1 cite still
valid post-R180), §5's string/error/secret/command/regex bullets. §7,
holding only resolved markers, retitled "Resolved" (the R166/R168
reclassification class). Swept: `equality.md` §2, §5 ×2, §6 (five rows + the
tower note + the census), §7; `bytes.md` §6; `channels.md` §3.

**R182 — match.md validated: two mechanical gaps fixed; two semantic finds
raised for ruling, not decided.** The load-bearing core checked clean against
every ruling it leans on: §2's typed-binding dispatch already speaks R177's
corrected mechanism list verbatim (interval, union decomposition, applied-set,
constraint predicate, signature table); §2.2/§2.3's `is`-not-`as` machinery
and the signature-discharge argument match as §5.1 and functions §3.2; §2.1's
type-terminator set carries R137's `where` property; §4's destructuring
consistency holds at both ends (destructuring §2.1 has its half of the
absent-key note, §3.1 the R147 back-flow); §9.1's no-coverage-analysis rule is
exactly what numeric-tower §6 requires of exhaustiveness under a growing
universe; §7's total-order literals, §10, and the `@int`-in-patterns rule
(unchanged by R175 — `int` is not a proto) all stand. The mechanical fixes:
§2's prose literal list lacked **`inf`** (its own §2.1 grammar row has it, and
keywords §4's reserve-them-to-match-them argument covers it identically), and
§2's pattern-kind bullets lacked the **enum-variant pattern** outright — the
grammar row existed, the prose enumeration skipped it; added with the enum §4
cite. The two finds, parked in the still-open tail: **negative numeric
literals are unwritable as patterns** (literals are non-negative and the sign
is an operator, numeric-operators §1.1 — so `match (x) { -5 => ... }` has no
grammar; yet `-inf` is a blessed lexical pair, keywords §4, suggesting
sign-folding in pattern position is nearly forced); and **§11's match-capture
model is anomalous** — `match use (io)` appears nowhere else in the corpus,
keywords §3's `use` inventory has no match position, no other non-callable
construct owns a grant frame, and deep-const snapshot capture for an
immediately-evaluated expression diverges observably from inline evaluation
(live reads during guard sequences). Both need rulings. Swept: `match.md`
§2 ×2. *(Both ruled the same day: R183, R184.)*

**R183 — signed numeric literal patterns: the leading `-` folds in pattern
position.** R182's first flag, ruled *admit*: a match pattern's numeric
literal takes an optional leading `-` — `-5`, `-1.5`, `-inf`, range endpoints
(`-10..-1`), alternation members (`-1 | 1`) — folded by the **parser** from
`MINUS` + literal into one signed-literal pattern node; no lexer change, no
negative-literal token, numeric-operators §1.1's sign-is-an-operator rule
untouched everywhere expressions live. The parsability question was raised
and answered: the fold is unambiguous **because patterns admit no
operators** — pattern position is its own closed grammar, so a leading `-`
has no competing reading, and one token of lookahead (must be `INT`,
`DOUBLE`, or `inf`) decides; LL(1)-clean, and the mechanism is exactly the
`MINUS KW_INF` pair keywords §4 already blessed for `-inf`, generalized.
Three edges inherited rather than invented: the most-negative-`int` literal
form is recognized as at the expression boundary (numeric-operators §1.1's
special case); `-0.0` as a pattern matches both zeros (the total order
merges them, match §7 — the sign adds no distinction); **no `-nan`** (a nan
carries no meaningful sign at the language level). Swept: `match.md` §2 (the
literal bullet), §2.1 (the grammar's literal row), §5 (range endpoints);
`numeric-operators.md` §1.1 (the fold noted beside the operator rule);
`keywords.md` §4 (the `inf` row generalizes its own precedent).

**R184 — match is inline: no capture, no `use` clause, the enclosing frame's
grant; §11's lambda-capture model retired as a fossil.** R182's second flag,
ruled as recommended: a match expression evaluates **immediately, inline, in
the enclosing frame** — it captures nothing (guards and arm bodies read
surrounding bindings **live**, so a write-back between guard evaluations is
visible to later guards, exactly as in an `if` branch), and it takes no
`use` clause: authority is the enclosing frame's grant, covering arm bodies
precisely as it covers any inline branch (capabilities §5). `match use (...)`
is **retired** — no non-callable construct owns a grant frame, and keywords
§3's two-position `use` inventory (header; call-site delegation, R112) is
complete without it. The old §11 (deep-`const` snapshots plus a match-level
`use`) was a fossil of treating the arms as a deferred closure; the
distinction that mattered survives untouched — a `fn` literal *inside* an
arm body is an ordinary closure and captures by snapshot (functions §2): the
function captures, never the match. Grep confirms no other spec referenced
match-capture or `match use`, so the rewrite is single-file. Swept:
`match.md` §11 (rewritten).

**R185 — any.md validated: the F22 answer stands; the universal and excluded
lists each gained the entries the corpus had since ruled around them.** The
core checked clean — the surgical rule (universal operations work,
type-specific narrow first), §3's rejection rationale, §4's honest-signature
note, the R126 `@@` line, and `@v` unchanged by R175 (an `any` binding is a
value binding, so introspection applies). The completions, each derived from
the file's own criterion rather than new policy: §1 gains **`??` / `???`
coalescing** (the absence/null tests read the per-value flags every `lval`
carries, value-representation §2 — a flag test is defined for every value)
and **the introspection runtime tier** (`typeName`/`kindOf`, introspection
§4.3 — whose own text says "the runtime tier makes `any` inspectable,"
aligning this spec with the overview's inspectable-not-a-dead-end claim);
§2 gains **protocol access** (`v->name`, `v?->name`) beside element access —
protocol space belongs to tables (protocols §3), so an `any` receiver is a
compile error by §2's own meaning-depends-on-type rule, previously stated
only for `.`/`[]`. Swept: `any.md` §1, §2.

**R186 — bool.md: `parseBool`'s spellings ruled, the bitwise open deferred,
and a prefix/postfix fossil caught.** The spellings: **exactly the two words
`true` and `false`, case-insensitively** — `"tRue"`, `"FALSE"` parse; one
word, any case, because booleans arrive from a casing zoo (JSON `true`,
Python `True`, SQL/INI `TRUE`) and the value set is two unambiguous words.
Two rejections, each deliberate: **`"1"`/`"0"` error** — ints inside strings;
accepting them would be the truthiness policy this spec refuses arriving at
the text boundary, and the spelling is the visible composition
(`parseInt(s)`, then the comparison you mean) — the no-int-to-bool rule (§3)
holding at parse time; and **surrounding whitespace errors** — parsing is
exact, trimming is the caller's explicit `s.trim()`, stated as the `parse*`
family's general stance (the function parses the text it is given, never a
cleaned-up version). **Non-short-circuit boolean operators: deferred**,
alongside the integer bitwise design (int §8, operators §0.4) — most code
wants short-circuit, explicit sequencing spells the rest. The validation
find, fixed: §2 illustrated logical not as **`true!`** — the *postfix*
spelling, which is the errorable-type suffix position; logical not is prefix
(`!true`), ruled corpus-wide, and the bullet now names the position split
(operators §0, type §1.1). Also aligned: the intro's "value word" → "scalar
word" (the R170 three-word layout's vocabulary). §5 retitled Resolved and
deferred. Swept: `bool.md` intro, §2, §3, §5.

**R187 — typed multi-byte reads land as `std.binary`: the exported `endian`
enum, six named reads, the size enum rejected, and five tower typeids pulled
into alpha.** The reviewed sketch (`readIntFromBytes(b, endianness,
size: enum { b16, b32, b64 }): i16|i32|int`) was sound in type but rejected
in shape, on three grounds now recorded in the module: it lacked an
**`offset`** (a positionless read parses nothing); its **union return
couples the result type to an argument value** the type system cannot see,
forcing a narrowing at every call site — resolved by the policy-verb/R157
two-names discipline, the width living in the *name*
(`readI16`/`readU16`/`readI32`/`readU32`/`readI64`/`readU64`, each
`(b, offset: int, endianness: endian)`); and it was **signed-only**, when
lengths and magic numbers read unsigned at least as often. Placement ruled
std, not bytes surface: endianness is an *encoding* concern, not a property
of the buffer — the std.math pure-domain precedent (R141), the module name
the backend's own (`encoding/binary`, the R172 mirror move), and `std.bytes`
rejected for the type-name shadow. **`endian` is a named export** (the
bless's caveat): `export const endian = enum { little, big };` — its own
small type so libraries and user functions can share the vocabulary; call
sites unchanged (fenced literals target-type). **No endianness default,
anywhere**: a default bakes a silent portability bias. Bounds panic (the
bytes indexing-misuse class); reads are pure and comptime-eligible.
**Option (a) ruled on the tower coupling**: `u64` and the
`i16`/`u16`/`i32`/`u32` constraints are **pulled into the alpha surface** —
scheduling, not design (numeric-tower §6's own "new typeids under existing
rules"); widened-then-tightened signatures rejected as a compatibility wart,
and `readU64` must not ship broken. Deferred deliberately: the write family
(its own pass — it touches the mutation surface), `readI8` (`b[i]` covers
unsigned; signed-8 reinterpretation cannot be `as` and is rare), varints.
Swept: `binary.md` (new), `bytes.md` §9 (the bullet resolved), 
`numeric-tower.md` §6 (the carve-out), `overview/types.md` (the deferred
paragraph), `index.md` (the std.binary row), `keywords.md` §5.

**R188 — command.md validated: a nonexistent "command module," a real name
collision, an untyped JSON return, and a mangled open — all fixed.** The
younger layers checked clean (§4's `pipe` is R146-current with the R158/R146
rationale intact; §2's escapes are the R150 table; the `unsafeShellExec`
references are R172-consistent; §3's interpolation and spread semantics match
spread §5). The finds: §5 claimed introspection "lives with the `command`
module," reached "module-qualified (`command.args(c)`)" — **no command module
exists**; `command` is a built-in type, and the spelling would be key access
on a type value. The functions are **builtin free functions** via UFCS, the
type-catalogue convention, with std.exec owning only the effect (R172). **The
`args` collision, forced and fixed**: std.process has exported
`args() use (argv)` since R134, and one name has one signature (functions
§3.4), so the command reader is **`argsOf(c)`** — the `*Of` suffix being the
established introspection vocabulary (`kindOf`, `baseOf`, `capabilitiesOf`),
which command introspection is; `program`/`stages`/`stageCount`/`isPipeline`
collide with nothing and keep bare names (the asymmetry accepted as minimal
change). **`debugJson` now returns `json`, not `string`**: a JSON-producing
function returning an untyped string is the exact footgun json §1.1 closes,
the output is valid by construction so the entry check elides, and the
connection to conversion §6's deferred general debug-rendering is noted.
`stages`/`argsOf` return types tightened `table` → `list` (their keys are
exactly `0..n-1`). §7's first bullet was **textually mangled** (an orphaned
fragment missing its head) and had *become* resolved — `${...expr}` is fully
specified (spread §5, lexer §6) — restored as the resolution; the
environment/cwd and stdin bullets re-pointed at std.exec §6, named as the
same opens recorded there from the effect side. secret §158's `debugJson`
mention verified unaffected by the return-type fix. Swept: `command.md`
§5 ×2, §5.1, §5.2, §7.

**R189 — double.md: the four opens sorted into their real states, and §6's
float-conversion claim corrected against the tower.** The opens, as
suspected, were largely-but-not-fully resolved — now each is placed: **a
total-equality operator resolves as *no*** (`===`/`!==` are dead, R27's F11,
associativity §4 — no second equality operator ever; the total order's
explicit form is the §2.2 comparator function, used implicitly by
`match`/`sort`, and the nan-scrutinee subtleties were settled by match §7);
**`float`: the spec deferred, the rules ruled** (the family and both
conversion directions are the tower's, §1.3/R124; only the type's own spec
and delivery wait); **the rounding functions resolved** (`trunc`/`round`/
`floor`/`ceil` are the core policy verbs, §7/R106 — never a library
question) with **fma and explicit rounding modes staying deferred** (math §5
omits them today, a std.math extension when the audience arrives); and **the
decimal bullet resolved by R161, its lean wrong twice** — `decimal` exists
and is *built-in*, not the "likely a library type" the bullet guessed
(operators need the built-in line, numeric-tower §1.4). The body fix: **§6
claimed double/float conversion is "explicit and lossy" in both directions**
— contradicting tower §1.3, where `float` → `double` widens *implicitly and
losslessly* (every binary32 value embeds exactly) and only the downward
direction is the `toFloat` function; §6 now states the split. Also
sharpened: §3's "library round-trip stringification" named — it is
`toString`, ruled the shortest round-trip rendering (the property the
exact-type crossings lean on, decimal §5). The rest checked clean: §1/§1.1
IEEE-vs-int-panic (numeric-operators §2's shapes), §2/§2.2 (the
equality/match passes verified these from the other side, R181/R182), §5
`finiteDouble`, §7's verbs, §8's literal-grammar deferral (tower §7's open).
§9 retitled Resolved and deferred. Swept: `double.md` §3, §6, §9.

**R190 — the pipeline's bootstrap resolved: a discovery stage 0
(imports-only lexing), import validation split from it, and the prelude rule
(imports precede all other top-level declarations).** The tension named and
fixed: compiler §1 ordered `lex → module resolution` without saying which
files the lexer had — but the file set is written in imports, which only
lexing can read. Ruled (the user's option 3, refined): **stage 0 discovery**
— from the source roots, an **imports-only mode of the real lexer** reads
each file's imports, BFS with a visited set, yielding the file set *and*,
as a free byproduct, the raw edge list (following an edge and retaining it
cost the same, which dissolves the option's one stated con). The rejected
alternatives recorded in place: "import analysis before lexing" is this
stage under another name (reading a path *is* lexing), and lex-and-follow
interleaving serializes on graph depth and entangles the R149 cache with
traversal order. Three soundness rules pinned: **discovery shares the
lexer's implementation** (a second scanner is a miscompilation seed — naive
scans false-positive in comments and interpolation-nested strings; Go's
`parser.ImportsOnly` shares for the same reason); **the stage is sound by
module-system construction** — imports static, top-level, literal-pathed
(modules §4, R136, R151), so the file set is decidable by lexing alone,
recorded as a fence any dynamic-import proposal must answer to; and **the
prelude rule** — imports precede all other top-level declarations, so
discovery scans O(file-head), with a violating late import a **parse
error**, which is what licenses the early stop (an under-scanned file
cannot survive to analysis). The motivation recorded at modules §4: no use
for a late import besides hurting readability. The old "module resolution"
phase becomes **§1.2 import validation** — discovery *finds*, validation
*judges* (path resolution, cycle diagnosis with the full path from the
retained edges, topological order) — and the parallelism model now names
its two gating artifacts: the **file set** unlocks lex+parse (unordered
parallel — the context-free-parser investments paying off), the **DAG**
orders only semantic layering. Swept: `compiler.md` §1 (diagram), §1.0
(new), §1.1, §1.2 (rewritten), §1.3, §2; `modules.md` §4. Grep confirms no
outside spec cited the old phase name.

**R191 — the back half of the pipeline ordered phase by phase, and the
emitted program is one Go package per Luna module, built by one `go build`.**
The validation questions answered and pinned. **The three middle phases are
not uniform** (each now states its ordering): semantic analysis is
DAG-layered on *signatures* (unchanged, §1.4); **lowering is unordered and
pipelined** — every §1.5 transformation is local to the module's own typed
AST, so a module lowers the moment its own analysis finishes, no layer
barrier (the pleasant surprise: the rich-AST phase parallelizes freely,
because the unit is the module and per-module ASTs are disjoint); and
**optimization is DAG-ordered on *bodies*** — the constraint the spec had
never stated: comptime evaluation *executes* imported pure functions
(`sqrt(2.0)` folds by running `sqrt`), needing the dependency's IR, one
notch stronger than signatures — exactly why R149's cache interface includes
const values — with the local passes (elision, DCE) free within each module.
Emission softens from its all-modules barrier to per-module pipelining
(cross-module facts were resolved *into* the IR by §1.6). **The mapping
ruled**: one Go package per Luna module, the module DAG mirrored as Go's
package graph (legal by theorem — Luna acyclic, Go requires acyclic), one
`go build` invocation, never per-package driving — Go's scheduler
parallelizes along the graph and its **per-package build cache** makes an
unchanged Luna module a skipped native compile: **maximal incremental
builds, the deciding argument**, two cache layers composing (R149 above,
Go's below), neither ours to build. The flat-package alternative rejected
with the Go fact recorded for the non-Go-fluent reader: Go has no file-level
imports — the package is the unit, same-package files share one namespace —
so "flat" means one compilation unit, dead caching, whole-program compiler
memory. Clarified in place: Go *modules* (go.mod) are versioning machinery,
not packages — the emitted program is exactly one, static, networkless.
Mechanical consequences named: capitalization mangling for cross-package
identifiers; §7.4's explicit init sequence unchanged. Swept: `compiler.md`
§1.5, §1.6, §1.7, §1.8, §2.

**R192 — the comptime engine confirmed as the IR evaluator, the evaluator
doubled as the conformance oracle, generate-and-run rejected in full, and
the FMA landmine recorded.** The implementation question re-derived what §6
already ruled (interpret the IR, never generate-and-run Go mid-compile) —
and the discussion surfaced three things the spec lacked, now §6.1/§6.2.
**The oracle** (previously living only in out-of-corpus planning notes): the
IR evaluator has two duties, one artifact — comptime engine and **reference
implementation for differential testing** of the compiled path — which turns
§6's phase-invariance requirement into a *test harness by construction*; its
unoptimizedness is a feature twice (rich unreordered comptime errors; an
oracle you optimize is an oracle you doubt), and the two-implementations
cost is bounded by the shared lowered IR — the divergence surface is two
backends' data operations, never two readings of Luna. **Generate-and-run's
four rejection grounds recorded** so the option is never half-reopened: the
marshaling wall (a comptime-produced `fn` — the generator pattern's product
— is a code pointer plus const environment, unserializable across a process
boundary, so that path contains an evaluator anyway); cross-compilation (a
second toolchain configuration mid-build, where the evaluator runs
in-process with target facts injected — R138's story assumes it); pipeline
serialization (a toolchain invocation inside §1.6's DAG loop, R191); and
sandbox by construction (the evaluator does not implement effect operations
— structural unreachability, not a property to prove of an artifact).
**§6.2, the genuinely evil one**: Go permits FMA contraction within single
expressions on some architectures (arm64, ppc64) — fused rounds once,
unfused twice — so single-expression evaluator float paths would fold the
same Luna expression to different bits on different *host* machines,
silently poisoning §8 determinism and R149 cache keys. The Go spec
guarantees rounding at explicit assignments, so: the evaluator's float
arithmetic is written fusion-proof (explicit intermediates), and the
emitter's per-node emission — which already prevents contraction — is
promoted from accident to **load-bearing invariant**: phase invariance
requires runtime floats to equal comptime folds, so no future emitter
optimization may merge float operations into single Go expressions without
answering to §6.2. Swept: `compiler.md` §6.1 (new), §6.2 (new).

**R193 — comptime host-independence audited channel by channel; targets ruled
64-bit only; cross-compilation recorded with its cgo/FFI fence.** The
question — can comptime folded on an x86 host be trusted by an arm64 build —
answered with the audit now standing as compiler §6.3, and the striking fact
recorded: **most channels were closed by rulings made for other reasons**.
Integer width — closed by the spec (no platform-sized integer exists in the
surface; `int` is i64, Go computes it identically everywhere: the 32-vs-64
poison has no channel). Float arithmetic — IEEE + §6.2 (correctly-rounded ops
bit-identical; amd64 is SSE2, Go removed x87). Endianness — **R187's
no-default rule turns out to carry a second leg**: no endian-implicit read
exists, so the host's byte order is simply unobservable (recorded at both
homes, with a **permanent fence** in std.binary §3: a native-endian
read/write may never be added). Word-size observables — R138 (no `sizeof`;
`platform.*` are injected target facts). Iteration order — insertion-ordered
tables, plus the evaluator discipline rule (no bare Go-map iteration where a
result could observe it). **The one genuinely remaining channel**:
non-correctly-rounded math functions (transcendentals) — pure-Go math is
identical everywhere, but Go carries per-arch assembly overrides on exotic
ports (s390x), so the determinism contract is **scoped to the ruled target
set**, with re-audit required per future port. **Targets: 64-bit only,
`amd64` and `arm64` at alpha** (§1.8), with the honest rationale relocated:
comptime arithmetic does *not* force this (i64 is spec-fixed; Go emulates it
on 32-bit correctly — recorded so nobody later "fixes" comptime to enable
32-bit, which would not help); the value representation does (8-byte words
throughout — the three-word `lval`, 48-bit typeids, string-inline), plus
audit scope. **Cross-compilation recorded** (§1.8): two environment
variables (`GOOS`/`GOARCH`), no toolchains, trivial exactly as long as the
program is pure Go — which it is by construction — with the fence named:
cgo breaks it, the future FFI surface rides cgo, so FFI forfeits trivial
cross-compilation, a recorded cost, not a surprise. Swept: `compiler.md`
§1.8, §6.3 (new); `binary.md` §1 (the second leg), §3 (the fence).

**R194 — the table representation recorded: the third internals sibling
(`internal-representation-of-tables.md`), from the hashmap brainstorm.** The
shape: **one ordered entries array plus key→index Go maps** — values never
enter a map; the maps hold `int32` indexes only, split `map[int64]`/
`map[string]` because Luna's two key types hit Go's specialized fast paths
exactly; deletion tombstones with lazy compaction — **the zend_array design**,
the layout validated for decades by the same workloads Luna's table semantics
descend from. The Go-map assessment recorded so it is not re-litigated: C++'s
`unordered_map` is slow *by API contract* (pointer stability forces node
chaining); Go's opposite bet (no interior pointers) bought open addressing
and, in Go 1.24, Swiss Tables over extendible hashing — the restrictive-API
lesson being the language's own. Structural wins recorded: **the map is never
iterated** (iteration is the entries array), so §6.3's no-bare-map-iteration
discipline is satisfied by construction; the never-shrinks gotcha is defused
(index-sized residue); tiny tables may skip the maps for linear scan (a
measurement knob). **Protocol state: structs, never hashmaps** — `->` is
compile-time resolved, no dynamic protocol index exists, so each applied
proto's state is a fixed field block with **unboxed** fields per declared
member types (the ~24-byte `datetime` sizing, R133, falls out); the three
dynamic surfaces (dynamic apply/unapply R123, `@@` serialization R125,
introspection read R129) are all served by **one shared static descriptor
per proto**, never per-value structures; the honest refinement — the applied
*set* is dynamic, a small `(protoId, ptr)` vector, O(#applied) ≈ O(1).
**Const tables: the struct-vs-perfect-hash dichotomy dissolved** — a PH map
storing *offsets* is the struct viewed from the dynamic path: one
insertion-ordered data block (unboxed slots where the shape pins types), one
key array (required regardless — a minimal PH accepts any input, so
membership needs stored keys), one small index; static path devirtualizes to
a field read, dynamic path runs PH → verify → offset → box-on-read, the
boxing cost accepted on the by-definition-rare path. Two open knobs, both
measurement-driven: compaction ratio, tiny-table threshold. Swept:
`internal-representation-of-tables.md` (new), `index.md` (the internals row).

**R195 — the table capacity cap stated as contract: at most 2³¹ − 1 entries
(tables §1.1).** R194's `int32` indexes had written a hard limit implicitly;
ruled explicit and *guaranteed*, in both directions — programs may rely on
the limit being this and no smaller, the runtime on it being this and no
larger, which contractualizes the 4-byte index width (half the memory of an
8-byte scheme, table-representation §1). Sharpened en route: the cap is
**one `INT32_MAX` total, not 2× across key spaces** — both maps index the
one shared entries array, so key mix never changes the limit. Precisions
pinned: the cap is on **entry count, never key magnitude** (keys remain full
`int64`; `[5_000_000_000 => x]` is one legal entry; a list's largest index is
bounded by consequence); **insertion past the cap panics `outOfMemory`** —
resource-exhaustion-shaped, the structure cannot allocate another slot —
flagged for reversal if a dedicated arm is preferred; and the sanity anchor:
≥85 GB for one table at the cap — a database's or a stream's job — with the
cap industry-normal (JVM, .NET, V8 all near 2³¹). Swept: `tables.md` §1.1
(new), `internal-representation-of-tables.md` §1 (the contractual note).

**R196 — the three storage modes, the two header flags, and the free
tombstone: table-representation §1.1.** The mode ladder: **list** (`isList`
⇒ `isContiguous`; maps *unallocated*; `t[i]` is `entries[i]` — zero hashing,
which is what "lists are stored contiguously" means operationally; the flag
is tables §2.2's ruled O(1) property implemented), **contiguous-with-holes**
(the invariant pinned: live key ≡ entries index, holes are tombstones,
iteration order ≡ index order — deleting from a list lands here with
identity addressing intact, the filter-by-delete workload staying fast), and
**mapped** (the general shape). The flip triggers found by challenge, not
threshold alone: **re-inserting a previously deleted key breaks the mode
immediately** — insertion order demands the re-add iterate *last*, so
refilling its old slot would iterate it mid-order — as do string-key and
out-of-order int inserts; the hole-ratio threshold flips lazily; the flip is
one O(n) compact-and-populate. PHP's packed arrays are the precedent a
second time (`IS_UNDEF` holes, hash on violation). **Flag placement ruled by
the corpus's own principle in disguise**: value-representation §2.1's
"one shared fact must not have per-slot copies that can disagree" (written
for `taken`) applies verbatim — the flags are referent facts on the table
header, beside sharing count, live count, hole count, next-append index.
**The tombstone design**: in-line, zero-cost, no list — the marker is the
entry value's own `isUndefined` flag, unambiguous *because* `undefined` is
unstorable in a table (a semantic rule doing representation work); the
closure recorded: in contiguous mode **the tombstone is its own correct
return value** (`t[k]` on a holed key reads the undefined-flagged slot, and
absent keys are supposed to read `undefined` — no special case exists on the
read path); and a free-list is purposeless **by semantics** — insertion
order makes slot reuse illegal (a new entry can only append), so which slots
are dead is never needed, only how many (the header counter feeding the
threshold). Honest cost kept: one predicted branch per slot and dead
cache-line pollution until compaction, bounded by the knob. Swept:
`internal-representation-of-tables.md` §1.1 (new).

**R197 — the layout's cost story closed: contiguous iteration, and sorting's
honest price (table-representation §1.2).** The crown jewel recorded:
in-order iteration is a **linear memory walk** (~48-byte in-line entries,
one to two per cache line), dereferencing **nothing at all** for the hot
element types — inline scalars, and ≤8-byte strings being
string-representation's tier-1 inline, so a table of ints or short strings
iterates as one sequential stream (contrast: node-per-element maps miss
cache per element). The flip side accepted with its accounting sharpened
three ways beyond the original framing: sort was **never cheap here**
(order is the load-bearing axis — every index changes, so the key→index
maps rebuild wholesale; entry movement is a constant factor on an O(n)
rebuild); the **common case dodges even that** (list sort renumbers
`0..n-1`, maps are nil — pure permutation; and a COW-produced sort result
is ordinary construction in sorted order); and the **standard escape is
free until needed** (sort an index permutation, apply in one pass — each
entry moves exactly once; sort-internals, no representation change). The
rejected `[]*entry` double-boxing gets its indictment: the `unordered_map`
disease imported voluntarily — per-entry allocation, GC scan pressure,
a miss per access, paid on every iteration forever to subsidize the rare
sort — and it kills the homogeneous noscan path besides. Swept:
`internal-representation-of-tables.md` §1.2 (new).

**R198 — key representation closed: the general key cannot shrink (two doors
closed by our own rulings), and the common key costs zero bytes
(table-representation §1.3).** The can-keys-be-smaller question answered
with reasons stronger than the obvious one: **16 bytes is the forbidden
union** — a `{meta, word}` key needs word to be sometimes-scalar,
sometimes-pointer, R170's precise-GC theorem striking a second time (the
inline-string argument was never what closed the door) — and **8 bytes died
by R195's own precision**: "never key magnitude" means full-range `int64`
keys, so a tagged word has not one bit to steal. One genuine shrink recorded
and deferred to the §6 knobs: the 16-byte side-array-index scheme (payload
word holds the int value, inline bytes, or a scalar *index* into a
heap-string-descriptor side array — an index, not a pointer, so the GC
objection vanishes; costs an extra hop and a lifecycle, saves 8B per stored
key). **The real optimization**: in the keyless modes (list, contiguous —
R196), key ≡ index is the invariant, so the key column is *derivable* —
entries split into values + keys columns with the keys column **nil** in
those modes, the third instance of the allocate-on-flip pattern (maps ×2,
now keys). A list entry is **24 bytes, not 48** — iteration density doubles
for the most common table shape — `foreach` yields the index as `k` (R93's
own shape), the flip's compact-and-populate pass materializes the column,
and the **homogeneous-noscan composition completes**: a scalar list is one
pointer-free block, no key column to spoil the classification. Swept:
`internal-representation-of-tables.md` §1.3 (new), §1.2 (the sizing), §6
(the key-scheme knob).

**R199 — the header in one cache line, and the empty-table singleton
(table-representation §1.4).** The overhead accounting corrected twice and
then closed: slice headers are 24 bytes (not 8), and the sketch had omitted
R198's keys column and §3's sharing count — but both dissolve: the keys
column becomes an 8-byte pointer allocated at the flip (the pattern's fourth
instance), and the flag word genuinely holds everything *because two header
fields are derivable* (live count = len − holes; next-append = len, since
contiguous mode only ever appends), the packed counts fitting because R195
caps entries at 2³¹. Result: **56 bytes → size class 64 → the whole header
is one cache line**; a list entry is 24 bytes against PHP 7.4's 32-byte
packed buckets, the pre-7.4 disaster excluded by construction. **The empty
singleton formalized**: `[]` points at one global immortal empty block —
zero allocations until first write, `[] == []` instant via the shared-storage
fast path, PHP's own precedent — with the load-bearing subtlety recorded:
the singleton is shared by every task and therefore **may not carry a
maintained sharing count** (§3's counts are non-atomic because mutable
tables are task-confined), so it joins value-representation §6.1's
count-free class (const tables): flagged always-shared, splitting
unconditionally on write, no count write ever. Considered-not-taken:
small-table inline storage (smallvec) — complicates the COW split for one
saved allocation. Swept: `internal-representation-of-tables.md` §1.4 (new).

**R200 — the small-table state needs no representation: nil-ness is the
mode, the mode bits are dropped, and the sharing count is specified
precisely (table-representation §1.5, §3).** The ≤8 design landed as the
maps' allocation gate **decoupling** from the mode flip: an order violation
materializes the keys column, the maps materialize only at len > 8, and the
dominant shape (a small string-keyed record) lives its whole life between —
where the scan wins by the **swiss-group argument** (a ≤8 table is one
swiss group; the hash exists to pick a group, and with one group scan-only
is the degenerate swiss table minus the pointless half), word-shaped besides
(inline keys are single 64-bit words, §1.3 — eight masked compares against
contiguous memory). The dispatch pseudocode recorded verbatim; the `len`
gate noted as resolving the nil-map ambiguity ("no such keys" vs "not yet
indexed") and as hysteresis-proof (the scan is always correct). **Zero mode
bits, ruled derive-don't-cache**: all four rungs are functions of nil-ness
and two counts (list = keys nil ∧ holes 0; contiguous = keys nil ∧ holes >
0; small = keys ≠ nil ∧ len ≤ 8; mapped = otherwise) — cached bits that can
disagree with the pointer are value-representation §2.1's smell in
miniature, a bug class that cannot exist when the pointer *is* the mode;
§1.4's flag word empties to immortal bit + 31-bit share + 32-bit holes.
Transitions and hysteresis pinned (violation: allocate + identity-fill +
apply; insert #9: populate only existing key spaces' maps; compaction:
rebuild non-nil maps; maps never freed). **§3 rewritten as the sharing
count's precise contract**: the COW discriminator, not GC — alias++/drop−−,
count-1 writes in place, shared writes split — with the **asymmetric
failure directions** recorded as its most important property (overcount =
spurious split, safe; undercount = aliased in-place write, unsound — the
emitter's discipline is a one-directional soundness obligation, "count
high" always legal; the sticky-flag degenerate is the all-safety extreme;
31-bit saturation degrades to exactly it, safe), the non-atomic rationale
(task confinement via the transitively-deep spawn copy), and the two
count-free citizens (const, the R199 singleton). The fingerprint word
joined the §6 knobs. Swept: `internal-representation-of-tables.md` §1.1
(the header enumeration de-staled), §1.4 (the flag word), §1.5 (new), §3
(rewritten), §6 (the knob). *(The fingerprint knob was short-lived: ruled
against the same day, R201.)*

**R201 — the fingerprint word ruled against: a knob demoted to a rejection
with a narrow revival condition.** R200 had shelved it as a measurement
knob; ruled instead as **rejected now** (table-representation §1.5), on the
economics: the swiss control word filters comparisons that are *expensive*
(dereference + memcmp on distant lines), while the small-state scan compares
single words on prefetched lines — a three-op SWAR filter in front of
~1-cycle compares saves approximately nothing, and it adds a parallel
structure maintained on every insert and delete: real complexity and a real
bug surface for a hypothetical win. Recorded as a textbook
**mis-optimization shape** — an optimization imported from a context whose
economics do not transfer. The narrow revival condition pinned: only if
measurement ever shows small tables dominated by heap (>8-byte) string keys,
where the filtered compare is genuinely a dereference plus memcmp — and the
one preserved sweetener: the header's 64-byte size class holds a spare word
of allocation slack (§1.4 is 56 bytes), so revival would cost cycles only,
zero marginal memory. Honestly noted in the spec's own words: not expected
to be implemented. §6's knob shelf now carries an explicit non-entry (a knob
implies an expected experiment; this one has a rejection instead). Swept:
`internal-representation-of-tables.md` §1.5, §6.

**R202 — interleaved entries considered and rejected: the parallel columns
stand (table-representation §1.3).** The proposal — two entry layouts,
values-only for lists and key-beside-value for mapped tables, motivated by
keyed iteration — reviewed and rejected on a corrected premise plus an
accounting table now in the spec. The premise: the keys column is **not an
indirection** (`keys[i]` is direct parallel indexing), and the only real
pointer-follow — a heap string key reaching its descriptor — is
**layout-invariant**, so interleaving changes nothing but stream count for
one operation. The accounting: one marginal win (keyed mapped iteration,
two prefetch streams → one, and prefetchers eat two streams) against two 2×
losses — mapped value-only iteration (keys dragged through cache) and the
§1.5 small-state scan (packed keys ≈ 3 lines vs 48-byte-stride ≈ 6). Since
iteration was the stated first priority, the columns win on the proposer's
own criterion. The structural cost seals it: two entry layouts fork every
value-touching operation by mode (equality walk, COW split, serialization,
spread's fold — all mode-blind today over the uniform values column) and
spoil noscan classification by mixing key representations into the value
block — the two-representations smell §1.5's derive-don't-cache ruling
already guards against. The layout question is now closed the way §1.2
closed double-boxing and R201 closed the fingerprint: with the rejected
alternative's full grounds on the record. Swept:
`internal-representation-of-tables.md` §1.3.

**R203 — the boxing policy named and bounded: type-directed boxing, with
escape analysis rejected as the alternative (compiler §7.1.1).** The
brainstorm's two options resolved into the third the corpus had implied:
**representation follows the static type, nothing else** — the box boundary
is **entry into a dynamically-typed slot**, never a function call as such
(an `int` through `fn (n: int)` travels raw forever; the same `int` into an
`any` slot boxes there, greedily). Four clarifications recorded with it:
**boxing is not allocation** (the Java instinct does not transfer — an
`lval` is a value; boxing is two-three stores with the tag half a
compile-time constant, no heap object, no indirection added — which is why
the greedy boundary needs no cleverness); **escape analysis as boxing
policy rejected**, chaining §1.4.1's standing "no Luna-level escape
analysis" — Luna does type-directed representation, Go does escape, and a
Luna escape pass would duplicate downstream machinery to shave stores off a
boundary that costs stores, with results neither local nor obviously
deterministic (R149 keying and §6.1 evaluator-emitter agreement both prefer
the type rule's locality); **the reflection worry dissolved as a theorem** —
introspection never forces a box the type system didn't already force
(`@x` on a static binding folds to a constant typeid; runtime-typeid reads
happen only on `any` values, boxed by the type rule before introspection
arrived — reflection consumes boxes, never creates them); and **the honest
residue** named (`any`-heavy code mass-materializes lvals inherently, with
the table representation carrying the mitigation). Swept: `compiler.md`
§7.1.1.

**R204 — the function representation recorded: the fourth internals sibling
(`internal-representation-of-functions.md`).** The brainstorm's value-rep
sketch landed with its two corpus-forced corrections and the structural
split that reshaped it. **A fn value is one pointer** to a closure block
`{desc, captures…}` — Go's own `funcval` shape adopted deliberately: boxes
into `lval.ptr` trivially, `==`-identity is a pointer compare (equality §2),
R203 applies with nothing fn-specific. **The per-literal/per-value split**
(the shared-static-descriptor pattern's third use, after protocol
descriptors and const-table metadata): names→positions, arity and defaults,
the capability set, and flags are facts of the *literal*, living once in an
emitted-const `fnDescriptor` — which is simultaneously **introspection's
backing store** (`params`/`paramTypes`/`capabilitiesOf`, R130, read exactly
these fields: one source of truth by construction). The corrections:
**capabilities are a bitmask, not a list** (the closed capability universe;
match §2.3's own "one bitmask compare" — and grants store nothing, tokens
erasing per compiler §7.5: the value carries requirements, the frame carries
grants); and **comptime eligibility needs no runtime flag** (comptime never
runs at runtime — the flag is evaluator-facing). Captures: the functions §2.1
const-snapshot model with R203 inside the block (captured ints are `int64`
fields), placement deferred to Go's escape analysis (§1.4.1's standing
division), capability captures costing zero bytes. **The two ABIs** — R203's
two-tier economics applied to calls: a typed **native entry** (statically
resolved calls are plain Go calls, the devirtualization target) and a
generated **dynamic trampoline** (capability bitmask check → positional bind
of `paramCount` → defaults fill the deficit or `arityError` → named binding
via the descriptor table or `namedArgumentError`, R108 → unbox, call native,
box). **Surplus arguments drop by never being consulted** — callee-driven
binding needs no drop mechanism, compile-time truncation being the same rule
statically — with the semantic line pinned: surplus argument *expressions*
still evaluate (dropping is a binding fact, never an evaluation fact, so
effects cannot vanish based on callee arity). Signature tests read the
descriptor typeid into the R131 machinery (ladder interval; pairwise
leaves). Swept: `internal-representation-of-functions.md` (new), `index.md`
(the internals row).

**R205 — capture-free literals are static singletons, and the capability
check is one masked compare against a lexical constant (function-rep §1.1,
§4).** The two deeper questions, answered and recorded. **Capture-free
literals** (`const somefn = fn () => {};`): nothing is per-value, so the
closure block is emitted as **const data** — one static block, every use the
same pointer, **zero allocations ever** (Go's own static-`funcval` trick),
joining the immortal class. The observable consequence ruled, not left as
accident: **identity canonicalizes per literal** — N evaluations of a
capture-free literal are pointer-equal, hence `==`-equal, where a capturing
literal mints per evaluation — with the clinching argument being **phase
invariance** (a comptime-folded capture-free literal and its runtime
evaluation are trivially the same value under canonicalization, awkwardly
different otherwise; Go behaves identically; the equality spec promises no
per-evaluation minting). One line: *a capture-free literal denotes one
value; its evaluations are identical.* §5's identity note amended to match.
**The capability check**: the questioner's premise corrected first — the
runtime check exists **only for fn-slot calls** (a direct by-name call from
an ungranted frame is a compile error, capabilities §5) — and then the
pretty theorem: **the executing frame's granted set is a lexical constant**
(its function's `use` clause plus R112 site delegation, both static; no
runtime grant state exists, tokens erasing per §7.5), so the emitter
materializes each dynamic site's grant as an immediate and the entire
runtime capability system compiles to `reqMask &^ SITE_GRANT != 0 → panic`
— one load, one and-not, one branch, at dynamic sites only. The check moved
**out of the trampoline to the call site** (the site owns the constant; the
trampoline takes no grant argument — R204's §4 amended). Recorded with its
philosophical due: the audit backbone costs one masked compare on the rare
path, free precisely because grants were designed lexical (no `implicit`,
R33; no dynamic capability creation) — which is what lets the constant
fold. Swept: `internal-representation-of-functions.md` §1.1 (new), §4
(the check relocated, the theorem), §5 (identity note).

**R206 — defaults ruled comptime-known constants (with fn values expressly
legal); the descriptor's fields ruled, with five derivations and two live
flag bits.** The semantic ruling, at its home (functions §3.3.1): **a
default is a comptime-known constant, never a per-call expression** — the
grounds recorded: dynamic defaults are trivially expressible where they
belong (`p?: T` + coalesce-and-call in the body, under the function's own
capabilities, visibly); the classic traps cannot exist (Python's
mutable-default dead by value semantics — a table default is COW-copied per
call; capability-in-default-position never arises; phase-invariant by
construction); and the representation falls out (const values in the
descriptor, not prologue code). **Fn-valued defaults deliberately legal**
(PHP forbids this and it is legitimately annoying): the default is the fn
*value*, nothing is called — and the ruling composes with R205: a named
top-level function is a const binding to a static closure block, literally
a RODATA constant; capability-requiring fn defaults fine (the value carries
requirements; the eventual call checks). The representation rulings
(function-rep §2): **`names` is a positional slice, never a Go map** — the
R200 small-scan lesson applied to our own runtime (a map for three
parameters), and disqualifying alone: Go maps cannot be emitted as static
data, breaking descriptor-as-RODATA; the position mapping is the index
itself. **Five derived fields are not stored** (derive-don't-cache, five
times): `paramCount` = len(names); `minArity` = len(names) − len(defaults);
**comptime eligibility ⇔ requirementMask == 0 — the R43 theorem doing
representation work** (ineligibility sources are exactly capabilities; `use`
propagates transitively, so the mask carries transitive effect-freedom);
errorability in the typeid; post-variadic named-only-ness by rule. **Flags:
two live bits** — `generator`, and `hasVariadic`, the latter load-bearing:
§4's surplus-drop rule amended — a variadic callee's surplus positional
args are not surplus, the binder branches on the flag and collects the
trailing rest list (functions §3.3.3), which is exactly why that bit is
stored rather than derived. Thirty bits honestly reserved. Swept:
`functions.md` §3.3.1 (the ruling), `internal-representation-of-functions.md`
§2 (the descriptor), §4 (the variadic branch).

**R207 — streams: generator defers ruled (exhaustion, mark-first, two
riders), and the representation recorded as the fifth internals sibling —
state machines, with goroutines and range-over-func rejected in full.** The
semantic ruling (stream §1.3): **a generator body's top-level defers run on
exhaustion**, where exhaustion is every body-exit path (completion, early
`return`, body panic), during the final pull, synchronously with
consumption — and the before-vs-on question answered precisely: the
orderings are observable in **exactly one corner** (a panicking defer whose
pull site catches with `try`), and that corner forces **mark-exhausted
first, then defers, then unwind** — the only order leaving the stream
coherent (done, defers run exactly once, re-pull reporting exhausted rather
than resuming a finished frame; a panicked body likewise marks done before
unwinding — a broken generator is never resumable). The riders:
**`yield` in a defer body is a compile error** (runs at exhaustion when
yielding is definitionally over; lexically claims the generator while never
legally executing); **an abandoned stream never runs its defers — a stated
contract** (no finalizers, the backstop-is-not-a-contract discipline), with
the idiom recorded: resources belong to the consumer's defer, which the
R121 creation-authorization model already enforces structurally (the fd is
the owner's). defer §2 cross-notes the host-special-cased exit path. **The
representation** (`internal-representation-of-streams.md`): the stream
block (state; flags; the **one-`lval` peek slot** — nothing in the API
demands more lookahead; `taken` referent-side per value-rep §2.1's own
ruling; the R206 generator bit's native entry constructing the block);
**generator bodies compile to state machines** on lowered IR — lazy start
*is* `state == 0`, abandonment is just garbage, **restart is two stores**
(R105's replay, gated by canRestart — impossible under goroutines, which
cannot be killed), chains are uniform pull-through stages, and
defer-on-exhaustion costs one hoisted store. **Goroutine-per-generator
rejected on four grounds** (the unfixable-politely leak — abandonment is
normal usage and Go cannot kill a blocked sender; 10–20× per-element cost;
confinement fragility — one-task-one-thread soundness resting on a
lockstep accident any buffering breaks; and the pinning escape does not
exist — Go has no co-scheduling primitive). **Range-over-func rejected as
the representation** (push cannot serve a pull surface — `peek`, `zip`,
`merge` pull from multiple sources alternately), allowed as a possible
foreach-boundary emission detail. Swept: `stream.md` §1.3 (new),
`defer.md` §2 (the cross-note),
`internal-representation-of-streams.md` (new), `index.md`.

**R208 — the state-machine lowering pinned pre-IR: the Go-goto constraint
forces the shape, the algorithm is five steps, and two interactions with
existing rulings were uncovered (stream-representation §2.1).** The
hypothetical question paid concretely. **The shape is forced, not chosen**:
Go's `goto` may not jump into a block, so the textbook Duff-style
switch-into-loops emission is illegal Go — the general form is the
**flattened dispatch loop** (every basic block a case, every jump a state
assignment; regenerator's same forced move for JS), with the honest cost
(Go's loop optimizations die in the dispatch loop) recovered by
**structured islands**: only the yield spine flattens; maximal yield-free
subtrees emit as real structured Go. The algorithm pinned in five steps
(CFG; cut suspension edges; **liveness → hoist only locals live across a
suspension**, hoist-all as the correct v1 knob; regions + pc-loop; append
the R207 exhaustion tail), its inputs small *because* §1.5's lowering
already desugared everything. **The two discoveries**: (1) **R148's defer
machinery relocates for generator frames** — the per-task defer list
assumed frames that do not outlive their activation, and a generator frame
suspends, so its pending defers live in the **stream block**, surviving
pulls and handoffs, drained by the exhaustion states (compiler §7.3 carries
the carve-out); (2) **`try` spanning a `yield` is the transform's hardest
corner** — a Luna `try` around a yield spans multiple resume invocations
while Go's `recover` is per-frame, so protection re-establishes from state
via a *handler-range table* (C#'s iterator exception design,
known-implementable) — with the cheap alternative (**forbid `yield` inside
`try`**, a parse restriction) recorded, and the choice **parked in the
still-open tail awaiting ruling** (handler table the default
recommendation). Also recorded: the **push-can't-suspend theorem**
sharpening §3's range-over-func rejection (early stop is not
suspend-resume; delivery-after-stop is resume-by-replay, O(n²), restartable
sources only); and the R192 parity closure — **the evaluator needs none of
this** (a suspended generator is a saved interpreter frame), so the
transform is emitter-only, sitting exactly on the divergence surface the
oracle patrols, with comptime generator folding running transform-free.
Swept: `internal-representation-of-streams.md` §2.1 (new), §3 (the
theorem); `compiler.md` §7.3 (the carve-out).

**R209 — generator `return` must be bare; `getReturn` refused; and
generator-ness confirmed unreadable-off-the-type by design (stream §1).**
The returning-a-stream analysis validated against R33's standing rule —
classification is a parse-time lexical scan per literal, never the return
type, and *couldn't* be the type: a generator `fn (): stream` and an
ordinary function returning streams built elsewhere (a stored stream; an
invoked nested generator, where the invocation is what constructs — the PHP
shape) are **observably identical to callers**, both handing back an
unstarted lazy stream — generator-ness is a private descriptor bit (R206),
and the `stream|table` mixed-return example proves the typeid could never
carry it. The safety note recorded: forgetting the IIFE invocation is a
compile error (`fn` does not fit `stream`), the trap static types close.
**The ruling the example was one brace away from**: in a generator body,
**`return` must be bare** — `return;` ends the stream (the early end,
without `break` shenanigans through enclosing loops, taking the R207
exhaustion path: mark done, run defers), while `return expr;` is a
**compile error** — the caller already received the stream at construction,
so a returned value has **no recipient**. PHP's `getReturn()` (the
out-of-band second result channel you must know to poll) deliberately
refused; the lexical rule kept airtight (a body mixing `yield` with valued
`return` is rejected, never ambiguously classified); the diagnostic
teaches the structural fix (decision in an outer ordinary function,
construction in the nested generator). Swept: `stream.md` §1 (the two new
passages), §1.3 (the bare-return cross-precision).

**R210 — `yield` inside a `try` block ruled out at parse: option B in full,
on the abandonment argument; the transform's hardest corner deleted rather
than built.** The R208 parked item, ruled. The decisive argument, found by
costing the rewrite: **a spanning catch never had power, only grouping** —
after any catch runs, the rest of its try body is abandoned (that is what
catch means, in every language), so "recover and *continue* yielding" was
never expressible with a spanning try under either option; per-element
recovery always required per-element trys. What the restriction forbids is
one spelling of "shared recovery for a prefix-run that then ends," and both
replacement spellings are already-ruled idioms: the **per-element
try-expression** with the R209 bare return (`let v = try parse(x);` — the
try-expression cannot contain a yield *structurally*, expressions not
containing statements, so the workhorse is untouched) and the
**consumer-side supervisor** (a resume panic propagates out of the pull;
`try` around consumption is the boundary errors §8.2 and io §6 already
designate). The rule's edges pinned: **catch blocks are unrestricted**
(post-recovery code is pc-shaped — `catch (e) => { yield fallback; }` is
legal, and a yielding catch inside an outer try is rejected transitively by
the same rule, self-consistent); **defer bodies are the parallel ban**
(R207) — the two places a yield can never run are the two rejected at
parse, in the same lexical walk that classifies the generator, one
try-depth counter, near-zero cost. Stream-representation §2.1's
handler-range passage rewritten as **the road not taken** (the C#-style
table, multiplied by nested trys, per-state defer-drain depths, and
rethrow — deleted rather than built); every resume frame's protection stays
ordinary R148 machinery. Swept: `stream.md` §1 (the ruling),
`internal-representation-of-streams.md` §2.1 (the passage rewritten); the
still-open tail item discharged.

**R211 — enum.md: the variant syntax gains its `:`, the payload shape ruled
the deliberate exception with constraints composing not competing, the
PascalCase field re-cased, and §9 sorted.** **The syntax**: a variant is
`name: payloadType` — the earlier juxtaposition (`circle ['radius' => int]`)
was the grammar's lone name-then-type-by-adjacency, every other
type-introducing position using `:` (parameters, bindings, proto members,
the constraint binder, match's typed binders); parses with no new machinery
(`,`/`}` already terminate types, R137). The proposed `=` rejected with the
proposer's own model turned around: **protocols use `:` for member types**
(`=` there is initializers/values, the corpus-wide split), and
`= ['radius' => int]` would even parse as a table *value* holding a type —
a misreading inviting defaults semantics variants do not have. Construction
and patterns unchanged (inside the brace fence the adjacent thing is a
value/pattern — a closed own-grammar). **The shape-vs-constraint question
ruled as composition** (new §2.3): the shaped payload is the one place
shape-typed tables exist — variant-scoped, justified not tolerated, because
two consumers *read* the contract rather than run it (the construction
checker's field-level diagnostics; the match binder inheriting declared
field types — `r: int` in `{circle ['radius' => r]}` *because* the shape
says so). A constraint cannot replace it — any shape *check* is expressible
but as an **opaque boolean**: static field types die (binders at `any`),
diagnostics collapse to "constraint failed," closedness becomes discipline,
and R137's const-only rule makes per-variant ceremony — while constraints
**compose within it** (field types may be constraints,
`['radius' => positiveInt]`, §2.1's own rule: shape owns structure,
constraints own value refinement, each doing what the other cannot) and the
whole-payload predicate contract stays available as explicit opt-in
(`circle: circleTable`). **The casing field**: ~30 PascalCase sites re-cased
(`shape`, `event`, `expr`, `direction`, `hand`, `tree`, `loggable`, `foo` —
the R171 class, now at the source), with the four outside stragglers swept
(introspection's `baseOf(@shape.circle)`, type.md ×3). **§9 retitled
Resolved and deferred**: parameterized enums reworded from "out of scope"
to *deferred with generics* (it *is* parametric typing; no enum-local
answer exists); the R131 marker already stood. Swept: `enum.md` §0, §1,
§2 (examples, prose, the ruling note), §2.1, §2.2, §2.3 (new), §8, §9,
casing throughout; `overview/types.md` (the declaration example's colon);
`introspection.md`; `type.md` ×3.

**R213 — functions.md's close audit: ten findings, all fixed — three
internal contradictions (one a whole fossil model), three stale
representation claims, three internals-compatibility gaps, and the `!=>`
spelling normalized out of existence.** The contradictions: **§7's opening
was the pre-R43 fossil** — it still claimed comptime-eligibility
"encoded into the typeid" with "comptime-eligible variants [as] distinct
typeids," flatly against §3/§5.2/R43; rewritten as the two-placement story
(errorability in the typeid — not per-value, type-derivable; eligibility on
the value — per-value, derived from the requirement set, never cached).
**§5.1's whole-program fixpoint was a fossil contradicting R33 itself**:
with no inference tier — every capability explicitly declared, propagation
by declaration (capabilities §5, verified) — the transitive information is
already in each function's own declared set, so eligibility is a **local
read**, the same shape as errorability's check; the §5 rule's redundant
second conjunct ("every callee eligible") deleted, slot-calls noted as
sound via the comptime-empty-grant panic (§5.4), and §4's parenthetical —
which cited the fossil as its contrast — now records all three checks
(errorability, capabilities, eligibility) sharing the
local-against-declarations shape. **§5.2 misstated the binding ladder**
("a `let` that could be reassigned" — `let` never rebinds, keywords §1):
the rule and example now say `var`, with `let` noted as coinciding with
`const` for functions (§8). The stale claims: §1's "16-byte value" (the
R170 sweep's fifth missed site — now the logical/physical split), §1's
"everything lives in the type" (wrong §6 cite, and imprecise post-R43 —
now type-or-descriptor, never lval flags), §3.3.2's "function values pay a
small fixed metadata cost" (names ride the shared per-literal descriptor;
a value pays one pointer, R204/R206). The compatibility gaps closed at
both ends: **the eligibility formula refined** in function-representation
§2 — comptime capabilities exist (§5.5) and occupy mask bits, so the test
is `mask & NON_COMPTIME_CAPS == 0`, a link-time constant, still one
compare (R206's `mask == 0` had forgotten them); **the optimistic-`as`
claim shown representable for free** (function-representation §5): the
claimed signature rides the lval typeid — re-typing the lval is what `as`
*is* — the real one stays in the descriptor, and §3.2's two-sided checks
read their natural sources; **R205's per-literal identity folded into
functions.md §2.1** (observable `==` semantics were living only in an
internals file): a capture-free literal denotes one value, its evaluations
identical, phase invariance the clinching ground. And **`!=>` is ruled a
non-token**: the errorability `!` belongs to the return type
(`: int! => {`), the detached `int !=>` habit recorded as a drafting
accident — technically the same parse, stylistically wrong — and all six
corpus sites normalized (functions §4, exec, capabilities ×3,
stringBuilder). Swept: `functions.md` §1, §2.1, §3 (the R45 note), §3.3.2,
§4 (the example + the parenthetical), §5, §5.1 (rewritten), §5.2, §7
(rewritten); `internal-representation-of-functions.md` §2, §5;
`exec.md`, `capabilities.md` ×3, `stringBuilder.md` (the spelling).

**R212 — general shape types deferred, with the full design recorded in a
new home: `deferred-constructs/`, for deferred core-language constructs.**
The brainstorm's outcome, recorded so it is never re-derived
(`deferred-constructs/shape-type.md`): **the sharpened case for** (the real
payoff is not sealing — expressible today as a table constraint plus §7's
mutation machinery — but *static field access*, a contract accessors and
binders read, enum §2.3's two-readers lesson generalized); **the sharpened
case against, which currently wins** (the corpus's records trajectory is
protos — `@fileInfo`, `@commandResult`, `datetime`, and json §4's planned
generated read side all reached for them — so shapes would open a second
record mechanism beside one in motion, the abuse vector made concrete);
**the impossibility result** (static-only checking cannot exist: dynamic
data — `fromJson` output, the flagship case — has nothing static to check,
so any shape type is forced onto the constraint model, static-when-provable
plus runtime entry plus mutation class — the distinction from constraints
being only *what the compiler reads*, never *when it checks*); **the forced
design if revived** (`const circle = shape ['radius' => int];` — const-only
per R137's discipline, sugar over a table constraint plus retained readable
structure, exact and closed with width subtyping refused, inline anonymous
shapes rejected permanently); and **the revival condition** (only if
post-alpha experience shows protos too heavy for plain data records — the
apply ceremony, nominal identity, or serialization split proving a real
tax). The new folder's charter stated in the index: deferred *language*
constructs, distinct from deferred std libraries (recorded in modules) and
deferred decisions (recorded where they arose). Swept:
`deferred-constructs/shape-type.md` (new), `index.md` (the new section).

**R214 — never.md validated: the `die` contradiction resolved (R134 forces
always-throws), `die` given its ruled home, and two fossils fixed.** The
finds: **never.md contradicted itself about `die`** — §1 called it "the
primitive case" of `fn (): never` (the exit form) while §2 defined it
`never!` (always-throws), and `die` was defined *nowhere* (errors.md
silent; usage only in examples). **R134 decides it**: a `die` that exited
the process would *be* the abolished `exit()`, while `die` as `never!`
composes exactly — "exit with a message" *is* "throw an error nobody
catches," unwinding through pending `defer`s (structured teardown, R134's
own requirement), reaching `main`, the runtime reporting and terminating
(functions §4's `main` story); a *caught* `die` is an ordinary handled
error — both correct, chosen by the caller, which no true process-exit
could offer. Ruled and homed: **`fn die(msg: string): never!` ≡
`throw error(msg)`**, a builtin free function beside the throwaway it
sugars (errors §5.2). The corollary recorded in never §1: since users
cannot construct panic values (errors §9), `fn (): never`'s only honest
user-written inhabitants are **divergers** (event loops) — §1's `fatal`
example, which called the throwing `die` from a non-`!` function (a
functions-§4 containment violation besides), moved to §2 as the `never!`
wrapper it must be. The fossils: **§2.1 said errorability "is propagated
over the call graph"** — the exact phrasing functions §4 refuses (declared,
locally verified, never propagated) — fixed; and **§3's lattice example
called `exit()`**, the R134-dead function, contradicting §1's own
parenthetical two sections up (the earlier combing fixed §1's mention and
missed §3) — now `die("no x")`, with the value-arm/error-channel split
noted. Checked clean: §1.1/§1.2's unverified-claim-plus-runtime-trap
design, §3's algebra, §4's asymmetry, §5's both resolutions. Swept:
`never.md` §1, §2, §2.1, §3; `errors.md` §5.2 (the `die` ruling).
*(The `die` half is superseded the same day: R215.)*

**R215 — `die` re-ruled: a true panic, `fn die(msg: string): never` with no
`!` — superseding R214's declarable-thrower answer, whose R134 argument
conflated *must unwind* with *must be declarable*.** The correction owned in
the entry: both channels unwind through defers with structured teardown, so
R134 never forced the declarable form — it forbids only non-unwinding
process exit. What decides the channel is die's **use profile**, and it is
panic-shaped on every axis: assertions, impossible states, and usage-bail
are exceptional conditions *outside the caller's contract*, so the
declarable form would have spread **`fn!` contagion** through every
die-using codebase (exactly what the panic exemption exists to prevent,
functions §4); as a true panic, `die` is **catchable at deliberate
boundaries** (a bare `catch (e)` catches everything by the single-root
design; supervisors catch `panic`-typed) so die-using code survives
supervised contexts without systematic deletion; and the `!` is not merely
unnecessary but **false** — `!` names the declarable channel, and a
panic-raiser has nothing on it. Mechanically: `die` raises the new **`died`
panic type** (carrying the message; joins the tree beside `cancelled`,
whose non-`*Error` name is the precedent — rename open to the user),
runtime-minted on the caller's behalf, so "users construct no panic values"
stands unbroken. The pleasant reversal recorded: never §1's *original*
text ("die is itself the primitive case") was right all along — R214's
restructure swung the wrong way — and `fn (): never`'s inhabitants are now
two kinds, divergers *and* always-panickers, the latter existing because
`die` does; `fatal` returns to §1 as an always-panicker, §2's example
renamed (`rejectAll`) as the deliberately-not-die declarable shape, and
errors §5.2 now pairs **the two one-line failure forms, one per channel**:
`throw error('msg')` (declarable, `fn!` required) and `die('msg')` (panic,
no signature change). R214's fossil fixes (the §2.1 propagation phrasing,
§3's `exit()`) stand. Swept: `errors.md` §5.2 (rewritten), the panic tree
(the `died` arm); `never.md` §1, §2, §3.

**R216 — numeric-tower.md closed out: the last two opens deferred, §7
retitled, and §6's stale status sentence corrected.** The file was indeed
mostly correct (the R164/R187 sweeps had kept it current); the remainders:
**literals for the wider types — deferred**, cheaply, because the standing
answer already covers the need (R161's comptime-folded-constructor ruling,
applied three times since: `parseDecimal`, `parseRational`,
`complex(re, im)` all fold at build time — a suffix would buy spelling, not
capability, and waits until it earns grammar); **bit operations —
deferred** with the bitwise spec as a whole (int §8, operators §0.4 — `&`
and `|` are spoken for, the surface needs its own pass, nothing in alpha
demands it). §7 retitled Resolved and deferred: three resolved markers
(R161/R162/R164) stand, nothing open. The one staleness found: §6's opener
"the current specced primitives are `int`, `double`, and `byte`" — stale
twice, since the exact types *are* specced (specced ≠ delivered) and R187
pulled five typeids into alpha — now states the **alpha-delivered core**
(int, double, byte, plus the R187 five) with the carve-out below it
unchanged. Swept: `numeric-tower.md` §6, §7.

**R217 — named captures ruled (canonical `(?<name>...)`, the PHP-shaped
both-key-space match table), and the `regex.escape` module fossil normalized
to the one `regexEscape`.** The brainstorm's outcome. **Syntax** (regex
§5.4): `(?<name>...)` canonical — the form JavaScript, .NET, and Go 1.22+
share — with RE2's classic `(?P<name>...)` an accepted engine synonym; the
feature costs the language nothing (the literal passes its interior as
pattern source; the only literal-special characters are `/` and `${`), works
identically in plain literals, verbose mode, and `regex()`, and a bad group
name in a literal errors at the literal per §2's standing rule. **The match
table** (string-api §5): one table, **both key spaces** — int keys the
positional groups (0 the whole match), a named group under **both** its
number and its name — PHP's `preg_match` shape, proven by the lineage
Luna's tables descend from; `m['year']` is the access path, keyed
destructuring composes for free, and no accessor function exists or is
needed (the proposed `.regexCaptures()` reinterpreted: regex-side
introspection, deferred as `captureNames(r): list` until need). Positions
deliberately not in the table (a position-returning variant deferred).
Named backreferences (`\k<name>`) ride the `b` engine's deferral. **The
fossil** (R188's class, regex edition): §7 spelled `regex.escape` "in the
regex module," and string-api §5's entry was a "delegating alias"
(`const regexEscape = regex.escape`) — but `regex` is a built-in type, no
module exists, and there was never anything to delegate. Ruled as the user
spelled it: **`fn regexEscape(str: string): string`**, one builtin free
function, one name one signature, pure and comptime-eligible (which is what
lets it run inside literal interpolation, regex §7) — both files rewritten
onto it. regex §9's named-captures open resolved; the b-engine, step-budget,
and delimiter opens stand. Swept: `regex.md` §5.4 (new), §7, §9;
`strings.md` §5 (the match-shape ruling; the `regexEscape` entry rewritten).

**R218 — secret.md closed out: `reveal` stays a name, mark-preserving operations
dead, never-equal confirmed; two missed sweep sites fixed.** The three opens,
ruled. **`reveal` is not a keyword**: the guarantee never lived in the name — it
lives in the gate ⊆ frame-grant check at the effect site, which no aliasing can
launder (the laundering theorem, secret §5). Keyword-ness would harden the wrong
half: `reveal` the default gate is an ordinary capability const, deliberately
aliasable and delegatable like every capability (capabilities §5.2), so freezing
the extractor's spelling while the authority it checks stays a value protects
nothing; the audit that matters is `use (reveal…)` in signatures, not `reveal(`
at call sites — and keywords.md never listed it, so the ruling formalizes the de
facto corpus. **No mark-preserving operations** — concatenation specifically is
dead, and the invariant is stated positively: **`reveal` is the sole consumer of
a secret's payload**. Three grounds: the combined gate set is invented policy no
matter how it is chosen, while reveal-then-rewrap (`secret(reveal(a) .
reveal(b), @g)`) already requires the combined authority at the site, proven by
machinery that exists (the re-gating shape, §3.2); admitting even one string
operation for secret operands is the flagged-string failure mode §1 refuses; and
payloads are `string | bytes | table`, so "concatenation" is meaningless for a
third of the set. **Never equal, including the same secret** — confirmed, not
newly ruled: equality §5 already carried the full position (constant `false`,
non-reflexive beside IEEE nan, the same contagion, `command` identity-equal
precisely to avoid dragging secret comparison in); secret §7 had simply gone
stale behind it. Stated on the record: the payloads are never consulted at all,
so `==` is not a timing oracle either; token checking is reveal-and-compare
inside the granted frame, with the constant-time form named in std.crypto's
deferred scope (R140), which inherits "key material is `secret`-shaped." **Two
missed sweep sites fixed in passing**: §3.2's constructor still read `raw:
string|bytes` — R79's signature, missed by R111's widening, and
self-contradictory since R113 made the stacktrace a gated *table* secret
(`@revealStackTrace`) that the runtime itself constructs; now
`string|bytes|table`. And §6 still promised per-kind extractors "checked at
compile time" — R111's plural-extractor language, superseded by R113's one union
`reveal`, contradicting §3.1 and §5 in the same file; rewritten onto the union
story. Swept: `secret.md` (§3.2 two sites, §6, §7 → Resolved).

**R219 — the default gate renamed `revealSecret`; the capability/extractor
collision dissolved and the namespacing deferral retired.** The default gate was
spelled `reveal`, the same identifier as the extractor it keys, and capabilities
§1 held the pair apart with "different namespaces (the exact namespacing
mechanism is the module system's, deferred)" — a two-namespace resolution rule
(`use`-position vs expression position) the module system would have owed, since
both names are exports of `std.secret` and both appear bare in one signature
(`use (reveal)` over a body calling `reveal(s)`). Renamed: the capability is
**`revealSecret`**; the function stays `reveal`. Grounds. **The family already
names authorities apart from the functions they gate** — `env` gates
`envVars()`, `argv` gates `args()`, `egress` gates `dial`/`send` — and the
`reveal`/`reveal` pair was the lone exception, so the rename joins the standing
style instead of inventing one. **The R113 `reveal*` convention survives
verbatim**, being prefix-anchored: `grep "use (reveal"` still returns every
revelation authority, and `revealSecret` is the convention's own shape, reveal +
the material opened (default-gated secrets are exactly the ones that are just "a
secret"). The name is the default gate's key, not a skeleton key — R113's
demotion stands, restated against the new spelling at secret §5. **The rejected
alternative** — keeping `reveal` for the capability and renaming the function
(`expose`) — would orphan the convention's verb (capabilities named for an act
the language no longer spells), drag `canReveal` with it, and churn every
example call site in the corpus, for no audit gain: R218 already placed the
audit in `use (reveal…)` signatures, not call-site spellings. Beyond the
collision, the rename buys a real deletion: capabilities §1's deferral dies —
capability names are chosen distinct from the functions they gate, so no
namespacing rule is owed anywhere. Adjacency noted and accepted: json's
`revealSecrets` revealer parameter (json §2.1) is plural, a delegated closure,
not a capability. Swept: `capabilities.md` (intro, §1 declarations + the
coexistence passage rewritten, §2 subtype example, §3.1 illegal-forms ×4, §4
export line + example, §5 absence example + honest-limit, §7.2 impersonation,
§9 table — `reveal` and `env` rows), `secret.md` (§3.2 default set ×2, §5
default-gate key + convention list, §7 header + R218 bullet + new bullet),
`overview/types.md` (capability bullet ×2 + subtype line), `index.md` (std.exec
row), `exec.md` (§0 shape cite), `process.md` (§2 double gate),
`constraints.md` (§2 purity list). The extractor's own mentions (`reveal(`,
`canReveal`, prose verbs) stand unchanged throughout, as does
`revealStackTrace`. One misstatement fixed in passing: secret §7's R218 bullet
called the default gate "deliberately aliasable and delegatable like every
capability" — capability aliasing is illegal (nocopy, capabilities §3.1);
aliasable-without-laundering describes the *extractor*, delegatable the
capability, and the bullet now says which is which (R218's entry above stands
as written, frozen history).

**R220 — the gate-naming constraint re-shaped exact and compiler-blessed;
§3.3's elision claim made sound; `secret use (…)` rejected as syntax.** The
question was compiler legibility: the constraint idiom (R111) names a gate
through a runtime predicate the compiler treats as opaque, and a dedicated form
was proposed — `const dbSecret = secret use (dbCred)`. **Rejected, three
grounds.** *Grammar*: `use (` after a completed postfix expression *is*
call-site delegation, decided at one token (R112, associativity §1), and
`secret` is a predeclared identifier, not a keyword (keywords §5), so
`secret use (dbCred)` already parses today as delegation over the expression
`secret`; discriminating a second meaning needs either reserving `secret` or
value-dependent parsing — two settled principles spent on one form. *Keyword
semantics*: `use`'s two positions share one meaning, capture — capabilities
flow where `use` names them (keywords §3); a gate stamp captures nothing and
demands rather than holds, which is why gates are spelled as typeid *data*
(`@dbCred`, secret §3.2) in the first place — and it would dilute the
`use (dbCred)` audit (capabilities §5) with hits that neither exercise nor
extend authority. *And it would not buy the analysis*: the blocker was never
predicate opacity. R111's conventional predicate,
`gatesOf(s).exists(@dbCred)`, is a lower bound — a
`{@dbCred, @prodAccess}`-gated value satisfies it, enters, and panics at
`reveal` under `use (dbCred)` — so §3.3's claim that the compiler "can prove
the gate check passes and elide it" was **unsound as written**, on exactly that
counterexample, under any surface syntax. **Ruled instead: the blessed shape is
exact** — `constraint s: secret where gatesOf(s) == [@dbCred]`, superseding
R111's `exists` convention. An upper bound is what elision needs: a frame's
grant is a superset of its declared `use` (delegation only adds, capabilities
§5.2), so pinned-gates ⊆ declared-`use` proves gates ⊆ grant and the
reveal-site check is provably redundant — elided in constraints §9.5's
meaning-preserving sense (the comptime corner is unreachable: a frame declaring
a non-comptime capability is comptime-ineligible, functions §5.5). The exact
predicate also moves the wrong-material failure to the entry boundary, where
the mismatch is legible; the `exists` shape admitted values that were doomed to
panic mid-body. Mechanics: list `==` is strict structural equality (equality
§4) and type values compare by identity, so the predicate is one identity
compare per gate; `gatesOf` order is now pinned as **construction order**
(secret §5, previously unstated and newly load-bearing), knowable by the
predicate's author through the pairing convention — the module that constructs
the material writes its constraint beside it. A set-semantics probe
(`gatesAre`) was considered and **deferred** until a real order mismatch shows
up. The sugar `constraint secret use (dbCred)` — keyword-introduced,
second-token-decided against the binder form, desugaring to the exact
predicate — is recorded as **considered and deferred**: grammatically clean,
sugar over one existing mechanism, but the blessed predicate alone serves
until demand exists. Fixed in passing: `secret` was missing from keywords §5's
predeclared-names list while every other builtin type is present; added.
Swept: `secret.md` (§3.3 heading, predicate, example comment, all three
bullets, §5 `gatesOf` order note), `keywords.md` (§5).

**R221 — inline streams ruled: the `gen` block, a keyword-introduced literal;
`stream {}` rejected.** The stream spec's oldest open, closed. The form:
`gen { body }`, an expression, optionally `gen use (io) { body }` — **pure
sugar** over the immediately-invoked anonymous generator
(`(fn () => { body })()`, the exact shape §1's R209 discussion already
exhibited), so lazy-start, const-snapshot capture, creation-site capability
check (the R121 carrier story), R207/R209/R210, and §1.1 keys all inherit with
zero new semantics. One strengthening: a `gen` block is a generator **by
form** — the keyword is the lexical marker, no yield-scan, and a yield-free
`gen {}` is the canonical empty stream. The spelling question was decided by
parse cost. `stream {}` — the blessed candidate — fails twice: in
return-annotation position it collides with the generator's own canonical
spelling (`fn (): stream { ... }` — the brace must be the body), and
`stream use (io) {` re-runs the delegation-grammar objection R220 just
sustained against `secret use (…)`, with `stream` a predeclared identifier
whose shadowability is a standing flag (keywords §6) — contextual parsing
would hang on an unresolved question. `gen` is a full keyword and only ever
the literal former: **one-token decision, zero carve-outs**, `use (` after a
`gen` head joining `fn`/`test` in R112's list verbatim. The former≠type split
is not new doctrine but the house pattern: backticks construct a `command`,
slashes a `regex`, `gen` a `stream` — and the corpus already names the concept
(generator functions, generator bodies; fn : function :: gen : generator; the
same spelling Rust chose for the same construct). Also rejected: `yield { }`
(one keyword meaning construct at the head and suspend inside, two lines
apart), compound formers (`fn stream`), a sigil literal (command and regex
earned theirs from universal outside precedent; generators have none to
borrow). Swept: `stream.md` (§1 intro, §1.4 new, §8), `keywords.md` (§1 new
row, §6 classification note), `internal-representation-of-streams.md` (the
parity note's example generator was named `gen()` — now a keyword; renamed
`naturals()` in passing).

**R222 — single-pass enforced everywhere; the `useAfter` panic family;
granularity-via-subtyping recorded as a standing convention.** §8's
consistency review ran, and the empty second pass lost: **re-consuming an
exhausted stream panics** (`useAfterConsumed`) — the silent empty pass hid
exactly the double-consumption bugs single-pass exists to surface, and every
neighboring construct (`spawn`, `await`, `close`, every catalogue call)
already enforced its move. Consumption means `foreach`, destructuring, spread,
and the catalogue; the panic is about **handle reuse, never emptiness** (a
first pass over an empty stream is ordinary and zero iterations). Probes stay
total — the hard/soft pairing: `isConsumed` now answers "can this handle still
produce?" (true on exhausted **and** taken, the exact guard for the panic),
joining `taken()` as a query-not-a-use, legal on taken handles; `peek`/
`isEmpty` panic on a taken handle (they must run a body another owner holds)
and stay honest on an exhausted one. The panic taxonomy: parent **`useAfter`**
(use of a spent handle — the use-after-free of a language without free), the
prefix naming the family exactly as `reveal*`/`unsafe*` do (R113, R219), with
children **`useAfterTaken`** (moved — naming what was previously a bare
`panic`, concurrency §2.3) and **`useAfterConsumed`** (ended; the participle
pair matches the probes: `taken()` / `isConsumed()`). Siblings, not a chain: a
prospective `useAfterClose` (file after close, today a plain io failure) fits
a family of siblings but not a chain rooted at taken — recorded as a deferred
candidate. `doubleAwait` **reparented** under `useAfterTaken` (a second await
is precisely a taken use; the name survives as the finer instance) — the new
convention applied to an existing type on day one. The convention itself,
recorded at errors §2: **granularity via subtyping** — one recovery boundary,
several causes ⇒ finer panic types under a catchable parent, never one coarse
type; catch the parent for the family, a child for the cause; new runtime
panics join or found a family rather than widening a catch-all. Swept:
`stream.md` (§2 rewritten, §3 probes, §7.3, §8, §2.1/§6.1 stale "discipline"
cites), `errors.md` (§2 tree + convention paragraph), `concurrency.md` (§2.3 —
the "consumed yields empty, no panic" sentence, the direct casualty),
`spread.md` (§2), `stream-api.md` (§2 — `isConsumed`/`isEmpty` probe wording),
`index.md` (the stream row refreshed across R221–R223).

**R223 — `yield from` ruled: one compound token, pure sugar; the implicit key
unified as the running next-integer-index.** Delegation:
`yield from src;` ≡ `foreach (k => v in src) { yield k => v; }` — the desugar
*is* the spec, so table iteration, laziness (one element per outer pull), the
R210/R207 bans (the desugar contains `yield`), and stream-taking (a stream
operand transfers, iterable-functions §1.5 extended to the syntax) all
inherit. Lexing: `yield from` is a single compound token; `from` stays
unreserved, exactly as contextual as import's `from` — the one casualty,
bare-yielding a binding named `from`, parenthesizes (`yield (from);`). What
makes pure sugar *possible* is the key ruling: §1.1's implicit key is
redefined as a **running next-integer-index over the whole yield sequence** —
a bare yield emits at the counter; an explicit or delegated integer key is
emitted verbatim and advances the counter past it (`max(counter, k+1)`);
string keys never touch it. This is the table-literal fold's counter
(spread §1) minus its renumbering, and the divergence is principled: a table's
keys are an index and must be unique, a stream's keys are **flowing data**
(duplicates representable, passing through), with uniqueness enforced only at
materialization by `collect` applying the table's own write rules. PHP's
delegation key-collision wart dies as a corollary of the counter rule, not as
a carve-out on delegation. Swept: `stream.md` (§1.1 rewritten, §1.5 new),
`keywords.md` (§2 yield row).

**R224 — stream.md's remaining opens closed: bidirectional axed, element
typing is the table rules, cleanup is R207.** **Bidirectional generators:
axed.** `channel()` already returns the two-way pair (`[sink, stream]`,
channels §1); a value-returning yield would be a second, *implicit* channel
mechanism — against small-surface — and it composes wrong: a sent-back value
cannot thread through `map`/`filter`, the wart PHP's `send()` and Python's
both carry into every pipeline. Corollary banked immediately: **`yield` is a
statement**, never an expression — `let x = yield v` is unrepresentable rather
than forbidden, the hole closed by construction. **Element typing:** a stream
carries no static element typing; elements and keys are per-element dynamic
exactly as table members (the §6 sentence stood; the open closes onto it), no
generics by doctrine (secret §3.3), transformers track nothing, narrowing is
the consumer's `is`/`as`/`match`. One precision added: keys are **`int` or
`string` and nothing else** — the table key rule verbatim, enforced at
`yield k => v` (`typeError`; compile error where statically evident) — without
which `collect` and the stream↔table parallel (list : keyed table :: implicit
: explicit, §1.1) break. **Cleanup:** no scoped-cleanup convenience rides the
stream; R207 is complete — defers on exhaustion at the final pull, abandoned
streams run nothing by stated contract, resources belong to the consumer's
`defer` (io §6). Swept: `stream.md` (§1.1 key rule, §1.5 statement note, §8 →
Resolved).

**R225 — the fused lowering (stream-representation §2.2): the as-if license
and the syntax-directed catalogue.** Streams that cannot be observed *as
values* need never exist: producer and consumer compile into one loop — no
streamBlock, no dispatch — `foreach (x in (1..n).filter(p).take(k))` emitting
the counting loop a programmer would write. The license extends elision's
doctrine (constraints §9.5, "never changes meaning") from checks to
representation, and it is *sound because the semantics already paid for it*:
pull-driven single-pass **is** loop semantics (the observable order — steps
alternating per pull, defers at the final pull, panics from the pull site —
is the loop's own), and the language outlaws observation exactly where fusion
would show (stream §7.3's enforced move; R222's exhausted-handle upgrade).
Identification respects the compiler's refusal of flow-sensitivity (compiler
§1.4.1): a **syntax-directed catalogue** in the §9.5 shape — mechanism fixed,
catalogue pending implementation. Tier 1: the chain wholly visible at its
consumption site (a `foreach` head, spread, or `collect` argument), source a
range / `toStream` / `gen` block / generator call, stages catalogue
transformers with literal arguments — nothing bound, nothing escapes, nothing
observes, decided from the parse tree alone; the bound-once tier is deferred.
Fusion is a fast path, never load-bearing. The name: "flattening" was already
taken in the same file (§2's flattened dispatch loop), "stream elision" would
stretch a term the corpus uses precisely for check-removal — **fusion** is the
literature-exact word (the Haskell lineage) under the file's own §2.1 word,
**lowering**. Distinct from comptime generator folding (same file), which
evaluates rather than emits. Swept:
`internal-representation-of-streams.md` (§2.2 new), `stream.md` (§7.2
cross-reference).

**R226 — `u64` renamed `uint`; `nat` minted as the non-negative `int`
constraint; the two jobs of "unsigned" split by family.** The trigger was
strings.md's sentinel review: `indexOf` wants a structurally non-negative
index type, the obvious name was `uint`, and a full-width merge of that name
with `u64` was proposed — one 64-bit unsigned type for both jobs. **The merge
is rejected on the tower's own rulings.** A full-width unsigned type cannot
subtype `int` — int §6.2's top-bit argument is representation, not policy —
so merged-`uint` indexes would live in the *other* integer family, where the
ruled semantics bite in sequence: `idx + 1` is an explicit-crossing compile
error (§3; literals are int-family), `idx == 0` is *silently false* (the
`1 == 1.0` rule — the exact silent-wrong-value class the language closes),
`idx - 1` panics at zero (unsigned computes at its own width with no wider
signed space for intermediates — the `size_t` footgun, panic-flavored), and
an offset could not key a table (`int | string`) or enter any `int`-taking
signature without ceremony. The empirical record concurs: Go — the backend —
has a full-width `uint` and deliberately types `len()` as `int`. **Ruled
instead, the split**: *the rename* — the unsigned primitive is **`uint`**,
the chain `u8 <: u16 <: u32 <: uint` the exact mirror of
`i8 <: i16 <: i32 <: int`, each family topped by its width-unsuffixed 64-bit
primitive, so the name now promises exactly what the type delivers (`int`'s
full-width unsigned twin — the aesthetic complaint that triggered the merge
proposal is *dissolved*, not argued away); std.binary's `readU64` keeps the
wire width in the function name (R187's width-in-the-name rule names what is
read, not what is returned) and returns `uint`; `toU64` follows R106's
target-naming to `toUint`. And *the mint* — **`nat`** =
`constraint i: int where i >= 0` (constraints §10, predeclared, keywords §5,
alpha beside `byte`): the signed family's one **range** refinement, range
`0..2^63 - 1`, `nat <: int`, compute-at-`int`-width with entry checks, so a
`nat` flows into every `int` surface with zero crossing ceremony — the
property indexes need and the unsigned family structurally cannot offer. The
division of labor, stated: **`uint` is the boundary type** (binary formats
whose values need the top half), **`nat` is the domain refinement** (indexes,
counts, sizes). The string-API adoption of `nat` that motivated all this is
**deferred by instruction** — a follow-up ruling sweeps that surface. One
contradiction fixed in passing: int §6.1's code block still declared
`u8`/`u32` as constraints on *`int`* with a `u8 == byte` note — flatly
contradicting §6.4's "`u8` is not `byte`" row and numeric-tower §1.2's
constraints-on-the-unsigned-primitive rule; stale since the family split,
rewritten signed-only (and its `someU8` example, now wrong-family, moved to
`i16`). Swept: `numeric-tower.md` (§1.1 `nat` paragraph, §1.2 chain + mirror
note, §1.4, §2/§3 examples incl. `toUint`, §4, §5 table — `uint (u64)` row
mirroring `int (i64)`, new `nat` row, §6 + carve-out), `int.md` (§6.1
rewritten, §6.2 renamed, §6.3, §6.4 table + `nat` row, §8), `binary.md` (§2
signature + readU64 note, §2.1), `as.md` (×4), `overview/types.md` (×3),
`overview/high-level-overview.md`, `constraints.md` (§10 `nat`),
`keywords.md` (§5), `index.md` (std.binary row), `introspection.md` (comment),
`compiler.md` (§7.5 width row), `internal-representation-of-tables.md` (R201
note's `u64` was a machine word, reworded "64-bit word").

**R227 — strings.md split: `string.md` (the type) and `string-api.md` (the
catalogue), the stream/stream-api shape.** The corpus had already voted:
cross-references throughout said "string-api §N" while the file was
`strings.md`, and the file titled "String API" carried type-level content —
immutability and binding, the units doctrine, the no-concat rule,
interpolation and the R150 escape table — fused to the function catalogue.
Split along that seam, mirroring the existing stream.md / stream-api.md pair.
**string.md** takes the type: §1 immutability and binding, §2 the units
doctrine (the count functions and offset conventions stay catalogue-side), §3
no concatenation operator, §4 the builder's place, §5 interpolation with §5.1
the escape table — the R150 one-authority moves with its section, and every
pointer at it moves too. **string-api.md** keeps the catalogue with **§1–§10
numbering preserved**, which is what made the split's direction obvious:
every pre-existing "string-api §N" citation (regex ×8, bytes, stream,
stringBuilder, control-flow, conversion) now lands correctly with no edit.
§1 keeps the catalogue rules (no-overloading, UFCS, naming, return shapes)
with pointers to the moved type facts; the opens renumber §14 → §11. **No
function content changed** (by instruction): the review findings — `cString`'s
R150-stale `"\0"`, the `-1` sentinels, the slice-length sentinel — stay
recorded in §11 for their own ruling. The file rename is a git move
(history preserved on the catalogue half). Swept (file-name and section
fixes): `associativity.md` (×3 → string §3), `operators.md` (×2),
`conversion.md` (×3), `lexer.md` (×6 → string §5 / §5.1),
`lexical-structure.md`, `command.md` (§2), `bytes.md` (×2 + §9 name),
`bool.md`, `spread.md`, `functions.md` ("strings spec" → string-api §1),
`type.md` (same), `stringBuilder.md` (×7),
`internal-representation-of-strings.md` (×3), `one-billion-rows.md`,
`overview/types.md` (string row), `index.md` (one row → two).

**R228 — string-api closed out: `nat` adopted across the surface, both
sentinels retired, the three failure channels recorded; `stringBoundaryError`
defined and homed; two R150-stale `\0` fixed; the builder's `bytes` parameter
renamed.** The half R226 deferred by instruction, landed. **The convention,
recorded at §1**: a **miss** is an answer — `null`, typed `T?` — a **failure**
is the error channel (`parseInt: int!`), a **misuse** panics. The miss half's
type-system ground: `undefined` is unspellable in a return type, so
undefined-returners degrade to `any` (`keyOf`, `peek`), while null keeps
`indexOf: nat?` precise; regex `find` was already `table | null`, now spelled
`table?`, the house sugar. (`keyOf` and iterable `find` under the same
convention: a recorded follow-up for iterable-functions' own ruling.) **The
adoption**: `indexOf`/`lastIndexOf` return `nat?` and take `from: nat` — the
`-1` sentinel dies structurally; the counts (`byteLength`, `codepointCount`,
`graphemeCount`, `count`, `cStringLength`) return `nat`;
`repeat(times: nat)` (a negative count was a silent `""`), pad widths,
`chr(codepoint: nat)`, `split`'s `limit: nat` (its documented `0` = uncapped
stands; a negative computed limit, formerly silently uncapped, now panics at
entry). **`slice`**: `offset: nat`, and `length: nat? = null` — null is "to
the end" (the `finalGlue` pattern: absence spelled as absence), retiring the
`length <= 0` sentinel, under which a negative *computed* length silently
returned the whole tail. **`stringBoundaryError`** — name kept — gains a real
definition: a leaf in errors §2's panic tree (the §6 cite previously pointed
at §10, C-string interop, and the type existed nowhere); and the hard/soft
pair completes with the probe **`isCodepointBoundary(str, offset: int):
bool`** — deliberately `int`, never panicking: a guard must be askable with
exactly the arithmetic-produced offset it guards, a negative one answering
`false` (`byteLength` itself is a boundary, the end). **`chr`** panics
(`typeError`) on a non-scalar (surrogates, above `0x10FFFF`), compile error
where statically evident — the runtime mirror of `\u{…}`'s lex-time rejection.
**Two R150 sweep misses fixed**: §10 defined `cString` as exactly `"$str\0"`
and exampled `"ab\0cd"` — `\0` is an R150 lex error whose tombstone sits in
string §5.1; both now `\u{0}`. **The `sliceBytes` ghost deleted**: §2 named
it beside `slice`, no catalogue entry ever existed — a fossil of the
pre-byte-slice draft. **The builder**: `capacityHint` is **bytes** (the unit
`reserve` already speaks) and `nat`; `reserve`'s parameter, literally named
`bytes`, renamed **`numBytes`** — shadowing a predeclared type name in a std
signature is legal (keywords §5, shadowability itself a standing flag) and
terrible, so the surface will not model it. **Opens** (§11 → Resolved): the
slice unit confirmed (byte-offset, boundary-checked, no `graphemeSlice`);
`cString()` returns a `string` and no distinct C-string type exists
(unnecessary — NUL is one valid codepoint, validity holds, interior-NUL
honesty lives in `cStringLength`, the deferred FFI consumes a `string`);
error-vs-sentinel resolved by the convention; regex interpolation resolved at
regex §7 (comptime-only). **One newly open, held from this ruling**: the `""`
separator — currently an error pointing at `graphemes()`; challenged in
review: an empty separator matches at every position, so "split on `""`" *is*
"split everywhere," and any non-error meaning must silently pick the unit
(JS's code-unit answer severs surrogate pairs) — the silent choice string §2
exists to refuse — against the convenience of a runtime-computed separator
that happens to be empty; recorded at §11, pending decision. Swept:
`string-api.md` (§1 return shapes, §2 counts + conventions ×2, §4 `repeat` +
`chr`, §5 `indexOf`/`lastIndexOf`/`count`/`find`, §6 `slice` + the new probe,
§8 `split` limit + pad widths, §10 ×3, §11 rewritten), `stringBuilder.md`
(§2 signature + unit sentence, protocol sketch, member table),
`errors.md` (§2 tree).

**R229 — the `""` separator: ban kept, widened to the every-match class, and
named `emptyNeedle`.** R228's held-open item, closed on the ground the
challenge itself sharpened. The empty string occurs at every position, so
"split on `""`" *is* "split everywhere," and advancing past a zero-width
match forces a silently chosen unit — JS's code-unit answer severs surrogate
pairs, PHP's `str_replace` answers "matches nowhere"; the cross-language
chaos is the ambiguity's signature — exactly the silent pick string §2 exists
to refuse. **The principled boundary is not `split`**: the disease is
every-match *enumeration*, so the ban covers the trio — `split`, `count`,
`replace` — and `split`'s **int arm joins** (previously unspecified): a chunk
width `<= 0` is a zero-byte step, the same emptiness. **Single-match
operations are defined, not banned** — a single answer needs no unit, and the
definitions are the universal ones: `indexOf(s, "") = 0`,
`lastIndexOf(s, "") = byteLength(s)` (both ends are boundaries),
`contains`/`startsWith`/`endsWith` trivially `true`, `replaceFirst` inserts
at offset 0, `before`/`after` follow `indexOf`. **The name: `emptyNeedle`** —
a leaf beside `divisionByZero` in errors §2, the same shape: a bare
condition-name for one argument-degeneracy, spelled in the catalogue's own
parameter vocabulary (§5's `needle`); no family to join or found (R222's
convention consulted). Rejected spellings: `emptySeparator` /
`invalidSeparator` (split-only framing, and "invalid" says nothing the tree's
names don't say better), `zeroWidthMatch` (mechanism-named, and the panic
fires before any match exists), the `*Error` suffixes (the condition-name kin
go bare). The diagnostic names the three explicit spellings of "every
position" — `graphemes()`, `codepoints()`, `bytes()`. Swept: `string-api.md`
(§5 the empty-needle rule + `count` note, §6 `before`/`after` note, §7
`replace`/`replaceFirst`, §8 `split`, §11 open → resolved), `errors.md`
(§2 tree).

**R230 — type.md tidied: the `is` position restored, the binding ladder
stated, §5's enumeration completed, `baseOf` reconciled, the `declared` open
closed.** Five smalls from a review pass. **(1)** §1.1's type-position list
omitted `is` — `x is @P` is a type position, as overview/types.md already
states; one word restored. **(2)** §2 read "a `type` binding is `const`"
while §1.1's own examples bind with `let` — resolved by the strings ladder
(string §1): an inline immutable primitive has no interior for `const` to
additionally freeze, so **`let` and `const` are equivalent and both legal**;
`var` stays disallowed. **(3)** §5's enumeration of type-position forms
omitted **error and capability types** — the two interval-heavy tree families
(typed `catch` binders name one; `use` clauses and gate-set typeids name the
other) — completed, with `nat` joining the constraint examples (R226).
**(4)** The `baseOf` three-way wobble resolved in favor of the facts:
introspection §4.1 **defines** `baseOf` (R131 — exported signature and full
entry), and constraints already cites it as in place; the one stale site was
introspection's own `kindOf` note still reading "`baseOf` pending, §7" —
written before R131 landed in the same section and never updated; type.md
§6's constraint-base bullet now cites `baseOf` directly. **(5)** §9's open —
`declared` on nested and destructured bindings — closes with **zero new
machinery**: a destructured binder is an ordinary binding with an inferred
type, and §4 already makes written and inferred indistinguishable, so the
answer is uniform; a table **field is not a binding**, and §4 already defines
`declared` on bindings only, so a field is a compile error by the
definition's own consequence, not by new rule. Swept: `type.md` (§1.1, §2,
§5, §6, §9 → Resolved), `introspection.md` (§4.1 note).

**R231 — undefined.md closed out: `any`-held undefined is uniform, `@` on
undefined is a use, taken is neither undefined nor a type change; the
production count made honest.** Both opens, ruled. **`undefined` in `any`**:
`any` binds anything by definition, so an `any`-typed binding may hold
`undefined` — and nothing changes, because the rule was never about the
binding's type: holding is never the error, and **no operations are defined
on an undefined value**. The sanctioned surface is exhaustive and short —
hold, `== undefined` (equality), coalesce (`??`/`?.`/`???`), and `declared`
on the *binding* (a compile-time binding fact, not a value use; type §4).
Everything else is a use, panicking at runtime and rejected at compile time
where statically evident — **including `@`**: asking the type of a value
that is not there is a use, which settles the open's reflection half (`@u`
panics; `declared u` answers — the binding/value split of type §4 doing the
work). The open's "generic positions" phrase is dropped: Luna has no
generics. **Taken vs undefined**: confirmed distinct, and sharpened with the
type angle — a taken stream is **still a `stream`**; takenness is referent
*state*, deliberately not type-determining (value-representation §2.1's
discipline), read by the total queries (`taken`, `isConsumed`, R222) and
enforced by `useAfterTaken` (errors §2). The behavioral split is the design:
absence **coalesces away** (a routine question), taken **panics through** (a
moved value is a bug). Productions stay closed at the two classes; a future
producer needs its own ruling, never a quiet extension. **Fixed in passing**:
§1 claimed exactly *two productions* (missing key, void return) while the
corpus already produced `undefined` from the catalogue's miss and empty
answers (`keyOf`/`find` misses, `first`/`last`/`peek` on empty,
iterable-functions §2; a destructuring shortfall, stream §2.1) — an
undercount, not a contradiction in meaning; reframed as two production
**classes** (the absent read, the void return) with the catalogue family
enumerated under the first. Also verified, no change needed: §3.2's
`remove`/`unset` matches tables §4.1 (the static `delete` form is §4.1.1's
recorded rejection), and §5's `var x?: T = null` is the ruled optional
spelling (variables §1.2). Swept: `undefined.md` (§1, §7 → Resolved).

**R232 — lexer.md brought current: `gen` and `yield from` land, `meta` and
`from` leave, `get`/`set` ruled identifiers; the keyword count made honest.**
The pre-implementation audit of lexer.md against its authorities found four
rulings that never reached it — the token inventory is the first thing an
implementation consumes, so the sweep debt came due. **In**: `KW_GEN`
(`\bgen\b`, R221 — keywords.md §1 had the row, the lexer did not) and
`KW_YIELD_FROM` (R223's compound token), pattern `\byield[ \t\r\n]+from\b`,
attempted before `KW_YIELD` exactly as `KW_MATCH_BANG` precedes `KW_MATCH`;
the two words separate by whitespace only, the regex normative — a comment
between them defeats the fold — which is the lexical fact behind stream
§1.5's parenthesize-to-bare-yield-`from` casualty. **Out**: `KW_META`
(retired R96, its keywords.md row deleted in R99 — but R101's lexer sweep
landed `?->` without removing the row, a missed site standing since) and
`KW_FROM` with its "reserved everywhere" note (G1's first resolution,
superseded by R223: `from` is unreserved, `IDENT` to the lexer, contextual
to the import grammar; the lexer's G1 bullet now records both halves of the
history). **Ruled here**: `get` / `set` — R99 added them to keywords §4 as
contextual modifiers without fixing their lexing, and the lexer was silent;
they follow the `panic` pattern, **identifiers, never reserved**, recognized
positionally by the parser in proto member heads
(`<const|let|var> [get] [set] name`), which keeps `get` and `set` usable as
ordinary member and binding names. The alternative — reserving them like
`in`/`by`/`self` — was rejected: those three sit where expressions do and
must stay unbindable, while `get`/`set` occupy one closed declaration head
where position already disambiguates, and reserving two catalogue-plausible
names buys nothing. **The count**: §3 claimed "47 patterns" over a 49-row
table; the inventory is now stated as 47 word-shaped keywords plus the two
compound tokens, 49 in all, matching keywords.md §1–§4 exactly. Discovered
in the same pass and fixed: operators.md's `yield` row predated R223 and
showed only suspension — delegation added, with the §1.5 cite. Import,
deliberately, gets **no** compound-token analogue: after a braced import
list the from-clause is the only legal continuation, so the parser matches
the identifier by spelling (the ECMAScript mechanism — `from` is unreserved
there too), whereas `yield` is followed by an arbitrary expression, which is
exactly why delegation alone needed the fold and carries the parenthesize
casualty; the mechanism is now stated at the syntax it governs (modules §5).
Not swept:
the tooling grammars (shiki-luna.ts, the vscode tmLanguage, tree-sitter) —
their keyword alternation is R85-era (`meta`, `from`, `view`; no `gen`) and
stale across many rulings, not just these; derived artifacts, regenerated as
a batch when the grammar is next published, not per-ruling. Swept:
`lexer.md` (§3 intro, table, notes, §8 ordering, G1 bullet), `keywords.md`
(§4 `get`/`set` row), `operators.md` (§0 yield row), `modules.md` (§5
selective bullet).

**R233 — the Go toolchain is bundled, not required: one pin serves as both
build toolchain and emitted-`go.mod` floor, three components are dropped
from the shipped bundle, and Go's build cache moves under
`$HOME/.lunalang/`.** The implementation's first decision forced a spec
question the corpus had left unstated: "the backend is Go source handed to
the Go toolchain" (compiler §0) never said *whose* toolchain, and the answer
decides whether installing Luna means installing Go. **It does not** — the
pinned toolchain ships inside the `luna` binary. That is what makes the
single-binary claim (index, "the whole toolchain, runner, compiler,
formatter, and language server") true rather than nearly true, and it is the
difference between a language that emits Go and a language whose users must
know that it does. **The pin is dual-purpose**, which is what promotes it
from packaging to design: it is simultaneously the toolchain that builds a
program and the language floor of the single static `go.mod` the emitter
writes (compiler §1.8), and because the toolchain travels with it that
floor has **no user-facing version to negotiate** — nobody downstream can be
too old. Pinned at **Go 1.26.5**, matching the sandbox that builds the
compiler (claude-agent-plan §A.1), bumped deliberately, never by drift.
**Licensing, checked rather than assumed**: Go is BSD-3-Clause, which
permits redistribution in binary form inside a closed product, with an
attribution notice in the accompanying materials and no endorsement implied
— but a stock distribution ships **33 license files**, not one, and three
components carry terms the rest do not. All three are **excluded from the
bundle**: `cmd/vendor/github.com/google/pprof` (Apache-2.0, reachable only
through `go tool pprof`), `crypto/internal/boring` (an
OpenSSL/SSLeay/ISC/Intel-BSD composite whose SSLeay half carries the
advertising clause, inert unless built with `GOEXPERIMENT=boringcrypto`),
and the race detector's `.syso` blobs (built from LLVM `compiler-rt`, dual
NCSA/MIT, and the one component Go ships with no license file beside it).
None is reachable when emitting machine code, so each would attach an
obligation to every `luna` distribution in exchange for code that never
runs. The rejected alternative was **shipping the tarball intact**, and its
argument is real and was weighed: an unmodified tree carries its own 33
license files and satisfies the source-redistribution clause automatically,
where a curated bundle must curate notices to match. It loses anyway,
because the notice artifact is required either way — intactness buys
convenience, not compliance — and convenience is a poor reason to ship an
advertising clause and an unlicensed-in-tree binary blob. The exclusions are
a *distribution* boundary, not a development one: the sandbox keeps all
three, so testing-strategy §7's `-race` gate is untouched. **The consequence
that reaches the cache**: current Go distributions ship **no precompiled
standard library**, so the bundle must carry Go's `src/` (which R193's
two-environment-variable cross-compilation needs regardless) and the first
build on a user's machine compiles the standard-library packages it touches
before anything is warm. That cost is paid once and cached — and the cache
is **Luna's**, rooted under `$HOME/.lunalang/` rather than the user's
default `GOCACHE`, so the two layers compiler §1.8 already composes are
evicted by one owner; a bundled toolchain writing to a cache Luna does not
own would leak build state the eviction model cannot see. Root only: the
layout beneath it, and whether Go's cache ages out on the incremental
spec's §4.2 schedule, stay open and are recorded there. **Not ruled here**,
deliberately: the notice artifact's contents, and the trademark question
(the Go marks may be retained on substantially unmodified redistribution,
but the exclusions above make this bundle modified — a `trademark@go`
question before any binary ships, not a spec question). Swept: `compiler.md`
(§0.1 new bundled-toolchain paragraph, §1.8 assemble-and-build), `index.md`
(distribution paragraph, Backend, Using the compiler),
`incremental-compilation-build-cache.md` (intro, §5 open question).

**R234 — Luna self-hosts, and that splits R192's one artifact in two: the
comptime evaluator follows the compiler into Luna, the oracle stays Go,
test-only and permanent, and the compiler may never import it.** The
decision is to **self-host** — the production compiler written in Luna —
taken for a reason stronger than dogfooding: testing-strategy §1 concedes
that the alpha front-end is shared between oracle and backend and therefore
*not* differential-tested, "closable later by an independent front-end," and
a Luna-written front-end **is** that front-end. Self-hosting also puts the
language's own performance on the critical path of every build, which is the
point: the overflow-enforcement tax and the cost of tree-walking over tagged
unions stop being speculation and become findings. **Bootstrap late, not
early**, and the rejected alternative is recorded with its argument intact —
bootstrapping early on a minimal subset, to avoid translating a large Go
compiler later. It fails on its premise: nothing is ever *translated*,
because the **spec** is the source of truth and the differential harness
grades a from-scratch Luna implementation automatically, so the cost being
avoided does not exist, while the cost incurred — every ruling applied to two
implementations through the churn years — is real and recurring. It also
fights itself, since a compiler written in a deliberately minimal subset
dogfoods the subset, not the language. So: idiomatic full Luna, after the
surface is frozen and std has grown what a compiler needs (filesystem, exec,
process, a hash, platform — `claude-agent-plan` §F's "io, stringBuilder, and
perhaps 1–2 others" is about a third of it). **Vocabulary, fixed before it
collides**: this corpus already uses **self-hosted backend** for *native
codegen replacing Go* (R170, string-representation §11.1), a different axis
entirely. **Self-hosting** is the compiler being written in Luna, and it
removes no Go whatever — the backend still emits Go source and R233 still
bundles the Go toolchain. **The split.** R192 gave one artifact two duties.
Self-hosting cannot hold both: the **evaluator** is a component of the
compiler, in-process, producing values that land in the compiler's own IR and
typetable, so it follows the compiler into Luna; the **oracle's** entire
value is being an implementation the compiler under test did not produce, so
it stays Go. R192's four grounds against generate-and-run survive untouched —
they concern comptime being in-process — but its economy does not: "the
two-implementations cost is bounded by structure" was the argument for one
artifact, and the duplication is now the product, bought deliberately for
independence. **The oracle is a test instrument that ships exactly once**: it
is alpha v0, the first shippable Luna, and stops shipping when a stable
Luna-written compiler exists. It is nonetheless **permanent**, because after
self-hosting testing-strategy §3's script-vs-compiled pair degenerates — one
compiler drives both paths, so it tests the run/cache path, not two readings
of the semantics — leaving oracle-vs-compiled as the only pair with two
independent implementations behind it; retiring the oracle would end
differential testing outright. **"Frozen" is re-read, not relaxed**: frozen
*to the agent loop*, the `:ro` mount that stops an agent editing its way past
a failing differential, never feature-complete — a reference that cannot
track rulings drifts from the spec on the first one after it is written, and
then every divergence is ambiguous, compiler bug or stale oracle. **The
compiler may never import the oracle**, gated on the build graph rather than
on intention. The **Go-FFI route** — a Luna compiler calling the Go oracle
for comptime — is rejected in full, first because it would convert the oracle
from a check on the compiler into a dependency of it, making an oracle bug a
*production miscompilation* and paying for two implementations to get one's
worth of testing; and on three mechanical grounds besides: `unsafeFfi` is a
**C** FFI riding cgo, forfeiting R193's two-environment-variable
cross-compilation for the one program that most needs both targets; it is not
even a foreign boundary, since Luna compiles *to* Go and both sides would
share one runtime and one GC; and `unsafeFfi` is deferred to its own spec,
which would put an unwritten spec on self-hosting's critical path.
**Bifurcated into §6.2/§6.3**, both of which were written as hand-discipline
about *Go* code: fusion-proof float arithmetic stays a discipline for the Go
oracle and becomes **structural** for a Luna evaluator (per-node emission
never puts two float operations in one Go expression), and the
no-bare-Go-map-iteration fence becomes *unviolatable* for a Luna evaluator,
which has no Go map to reach for. One requirement replaces what the
unification gave free: evaluator and oracle must fold floats **to the same
bits**, a disagreement there being indistinguishable from a real differential
failure. Transcendental agreement survives — a Luna evaluator reaches Go's
`math` through `std.math`, longer chain, identical callee. Swept:
`compiler.md` (§6.1 rewritten, §6.2 float fence, §6.3 order fence and the
transcendental channel), `internal-representation-of-streams.md` (§2.1's R192
parity note, §2.2's folding-vs-fusion bullet — both said "oracle" where they
meant the evaluator). Also swept, outside the spec corpus:
`testing-strategy.md` (§1, §3), `claude-agent-plan.md` (Phase 0.2). **Not
ruled here**: when the bootstrap happens, and whether Phase 1's Go-written
compiler is kept alongside the interpreter as a second reference.

**R235 — F2's predecessor set enumerated, inverted: the division side is the
closed one, `}` and the three mode-path closers join it, and the mode openers
finally get names.** The pre-implementation pass over lexer.md found F2's
regex-vs-division rule stated as a list of *regex* positions — "after
operators, `(`, `[`, `{`, `,`, `;`, `=>`, `=`, `return`, **and the other
prefix positions**" — which is not a rule an implementation or a test can
consume, and which had left `}` unclassified in either direction. The defect
is structural, not sloppiness: the regex-allowed side is open-ended (every
operator, every declaration keyword, every opener), so any enumeration of it
trails off. **Inverted, the rule closes**: `/` is division exactly when the
previous significant token can end a value, otherwise it opens a regex — and
the division side is **25 tokens**, written out in F2 as a table. The other
85 allow a regex, as do the two no-predecessor positions, start-of-file and
just after `INTERP_OPEN`. *Significant* excludes what §2 skips. **`RPAREN` is
unconditional, and Luna earns that where JavaScript cannot**: there, `)` is
undecidable from the token alone because a brace-less body lets an expression
follow it (`if (c) /re/.test(x)`), which is parser knowledge. Luna has no
such form, every control-flow construct being either block (`{` follows) or
postfix (`;` follows), so no `)` precedes an expression. **`RBRACE` is
unconditional as a consequence of tables being bracket-delimited** (`['name'
=> 'Lucas']`): the braces that close a *value* are enum-variant literals
(`{point}`) and `match`, both ordinary, while the brace that closes a *block*
is a statement boundary where a regex could begin in principle — except the
no-discard rule (errors §540) makes a regex-leading statement unreachable,
since the legal spelling is `_ = /re/…`. Tracking block-vs-value on the brace
stack was **considered and rejected as not lexer-decidable**: `{point}` and
`{point;}` diverge arbitrarily far past the `{`, and §1.1 grants the lexer no
parser feedback, lexing being a complete phase over all files in parallel.
**The three mode-path closers are the entries most easily missed**, because
the two halves of the fact live in different sections: §4's span regexes are
the no-`${` fast path only (F1, F3), so an interpolated literal ends not at
`STRING_DQ`/`REGEX`/`COMMAND` but at `DQ_CLOSE`/`REGEX_CLOSE`/`CMD_CLOSE` —
omit them and `"a${x}b" / 2` opens a regex. **`KW_SELF` likewise**: a
value-ender that §3's value-keyword list does not name, that list enumerating
the six literal-denoting words. **`WILDCARD` and `QUESTION` are placed on the
safe side of an asymmetry** rather than on a semantic argument, neither being
plausibly followed by a regex: misclassifying toward division is benign — one
`SLASH`, a parse error in place, §1.1's collect-don't-abort recovery
unharmed — while misclassifying toward regex is destructive, the scanner
hunting the next unescaped `/` and swallowing arbitrary source into a ruined
token stream. Anything genuinely indifferent therefore belongs on the
division side. The one token where this reasoning does **not** license
conservatism is `BANG`: `!` is prefix logical-not and a regex literal is an
expression, so `!` directly followed by one is grammatically constructible,
and unlike the other dual-role tokens (`&`, `@`, `?`) its
regex-allowed classification is a requirement. Recorded with it: **the flag
is per-frame state on the mode stack, not a global** — `INTERP_EXPR` lexes
with the full `DEFAULT` rule set, so entering a splice resets it to
regex-allowed and popping restores the enclosing frame's; one global boolean
gets either `"${x}" / 2` or `"${/re/.source}"` wrong depending on which way
it leaks. **The opener gap, closed in the same pass**: §6 named the three
mode *closers* and only described the openers, in a file otherwise exact
enough about its inventory to have caught a 47-vs-49 keyword discrepancy
(R232). They are now `DQ_OPEN`, `REGEX_OPEN`, `CMD_OPEN` — mode-path only,
none a division position — and the consequence is stated where it was
previously implicit: the same source construct reaches the parser as
**one token or a delimited sequence** depending on whether the fast path
applied — F1/F3's optimization, not two grammars.
Swept: `lexer.md` (§1 mode table, §5 slash note, §6 openers and
closers, F2 rewritten). Not swept: the tooling grammars, on R232's precedent:
their alternation is stale across many rulings and is regenerated as a batch
when the grammar is next published. **Not ruled here**, both live and both
touching this file: whether comments and whitespace are *retained* for the
formatter (§2 still marks all four trivia forms "skipped", which a formatter
cannot work from), and the position model (byte offsets in tokens versus rune
columns at the diagnostic boundary, with LSP wanting UTF-16 regardless).

**R236 — the two lexer opens closed together: whitespace and comments
become emitted *trivia* tokens, and tokens carry byte spans with line and
rune column computed on demand.** Both were flagged unruled by R235 and
both are settled here, because they are the same question asked twice —
what a token stream must carry for consumers the compiler itself is not.
**Trivia.** §2's four forms (`WHITESPACE`, `SHEBANG`, `LINE_COMMENT`,
`BLOCK_COMMENT`) were marked *skipped*; they are now **emitted**,
collectively the **trivia** tokens. The forcing argument is the formatter:
`luna -f` (compiler §0.1) cannot reproduce text the lexer discarded, and it
is the sole consumer that needs it — the parser filters trivia out with one
predicate over the stream. The rejected alternative was a
**trivia-suppressing lexer mode**, off for compilation and on for the
formatter and language server. It buys a shorter stream and costs the thing
this file just spent R235 arguing against: two token streams for one source
construct, hence two behaviours to test and a standing risk that formatter
and compiler disagree about what a file contains. One stream, one filter.
Two consequences recorded where they land: **spans now tile the source
exactly** — monotonic, gapless, summing to file length — promoting a
partial invariant into a total one for any consumer checking positions; and
**trivia attachment is deliberately left undecided**, the stream staying
flat with no leading/trailing binding of a comment to a neighbouring token,
because whether a trailing `// …` belongs to the line above or below is
formatting policy and the formatter spec is pending. A flat stream lets
that spec choose; an attached one would freeze the answer before the
question is asked. One interaction swept in passing: `KW_YIELD_FROM`'s fold
**consumes** the run between the two words, so its span covers them both
and no `WHITESPACE` token is emitted inside the compound — the same fact
R223's "a comment between them defeats the fold" states from the other
side. **Positions.** Tokens carry a **byte offset and length** — a span,
not a copy, the source buffer being retained for anyone wanting the lexeme
— and line/rune column are **computed, never stored**. Bytes win on four
counts, none of them convenience: the scanner is byte-native over text the
ingress check has already validated (lexical-structure §1); the tiling
invariant above is exact in bytes and only approximate in anything else;
slicing a line out for an error snippet needs byte indices regardless; and
the language server wants **UTF-16 code units**, a third encoding, so a
conversion layer exists no matter what and is cheapest with one canonical
origin to convert from. The corpus already leaned this way without saying
so: lexical-structure §1 refuses to strip a BOM *precisely* to keep byte
offset 0 meaningful for the shebang rule. Diagnostics nonetheless report a
**rune** column, being what a person counts, and it stays off the common
path — a line-start table built once per file, binary search to the line,
then a rune count over that line's prefix alone, bounded by line length
rather than file length, and never run at all by a compile that emits no
diagnostic. **The pure-ASCII fast path costs nothing** because the pass
that enables it already exists: lexical-structure §1's validation visits
every byte "exactly once, up front", so recording whether any byte was ≥
`0x80` is free, and in a file where none was the rune column *is* the byte
column. Even where non-ASCII appears, §1 confines it to string, `command`,
`regex`, and comment content, so the counting path runs only for a
diagnostic on a line carrying some. Swept: `lexer.md` (§2 retitled and
rewritten, §3's `yield from` note, F2's *significant* definition, new §9
Token positions), `lexical-structure.md` (§1 pure-ASCII record, §3's "both
skipped"), `compiler.md` (§1.1 Lex output). **Not ruled here**: tab
handling in a column count — one column or advance to the next tab stop —
which is a rendering question for the diagnostics spec and reaches neither
byte spans nor the lexer; recorded as open in §9 so it is not decided by
whatever the first implementation happens to do.

**R237 — regex literals take a sigil: `~"…"` replaces bare `/…/`, which
deletes F2's context rule and supersedes R235's division set outright.** A
bare `/…/` literal is the single most expensive piece of surface syntax in
the lexer: it makes `/` three-way ambiguous — division, comment, or regex —
resolvable only from the **previous significant token**, which RE2 cannot
express (no lookbehind), so it becomes lexer state threaded per-frame
through the mode stack. R235 had just specified that state precisely, as a
closed 25-token division set. **R237 deletes the mechanism rather than the
specification of it**: `~` is a token in no other position in the language,
so `~"` is self-identifying, `/` is unconditionally division-or-comment
decided by the *next* byte, and the lexer consults no context whatsoever.
R235 is superseded on this point and kept in the log; its other half —
naming the mode openers `DQ_OPEN`/`REGEX_OPEN`/`CMD_OPEN` — stands. **The
decisive argument was the failure mode, not the table size.**
Misclassifying toward division is benign: one `SLASH`, a parse error in the
right place, §1.1's collect-don't-abort recovery unharmed. Misclassifying
toward regex is destructive: the scanner hunts the next unescaped `/` and
swallows arbitrary source into a single token. A design whose worst case is
"swallow the rest of the file" sits badly beside safe-by-construction, and
the fix costs one character. **Two rejected alternatives, both with real
arguments, recorded so neither is re-proposed.** An **identifier-shaped
prefix** (`r/…/`, on the `b"…"` precedent) fails outright, and the reason
is worth stating because the precedent looks exact and is not: `b"…"` is
safe because `"` cannot follow a value, so juxtaposition is unavailable and
the prefix reading is the only reading — but `/` *can* follow a value, that
being division itself. So `let a = r/2; let b = s/3;` lexes `r/2; let b =
s/` as one regex, and worse, whether it does depends on whether a `/`
appears later in the file. Non-local lexing is strictly worse than the
ambiguity it was meant to cure. **Arbitrary or multiple delimiters**
(`~#…#`, Perl-style) were considered more seriously and declined on three
grounds: RE2 has no backreferences, so "the same byte that opened it" is
not expressible as a pattern and the file's table idiom would break (a
restricted set of N delimiters would mean N static rows, which does work);
`#` specifically collides with the `x` flag's comment syntax (regex §3–4),
so the most natural alternate delimiter is the one that cannot be used; and
a canonical formatter (`luna -f`) would be forced either to normalize —
rewriting the author's pattern text and re-escaping — or to preserve,
leaving the corpus permanently heterogeneous. Reversibility settles the
rest: `~#…#` is a lex error today, so a second delimiter can be added
compatibly later and can never be removed once used. **The delimiter is `"`
and the pattern is near-raw.** Luna decodes exactly one escape, `\"`, which
is what lets a quote sit inside; every other backslash sequence — `\d`,
`\w`, `\n`, `\\`, `\p{L}` — reaches the engine verbatim. This is not a new
concept: R150's escape table already ruled the regex context "passed
through undecoded", so only the delimiter escape changed, `\/` becoming
`\"`. The trade is deliberate and favourable — `/` is common in patterns
(paths, URLs) and now needs no escaping at all, while `"` is rare and costs
`\"`. Consequences that fall out and were swept: an **empty pattern is
`~""`**, retiring the `/(?:)/` workaround that existed only because `//`
was a line comment; **`#` comments in `x`-verbose patterns can no longer
terminate a literal**; **lexical-structure §3.1's "comments never collide
with regex" invariant is moot**, comments and regex literals no longer
sharing a starting character; and regex §9's **alternate-delimiter open
question is dissolved rather than answered**, since slash-heavy patterns no
longer pay anything. A bare `~` not followed by `"` is a lex error, as a
bare `#` is. Swept: `regex.md` (§1–§5, §7 examples and prose throughout,
§9's open question), `lexer.md` (§1 mode table, §4 `REGEX` row, §5 slash
and sigil notes, §6 opener/closer, §8 ordering item 3, F2 rewritten to
history), `lexical-structure.md` (§3.1), `string.md` (§5.1's regex row),
`string-api.md` (§7 cross-reference), `index.md` (spec table),
`overview/types.md` (type table). Not swept: the tooling grammars, on
R232's precedent — their alternation is stale across many rulings and
regenerates as a batch. **Not ruled here**: whether a second delimiter is
ever admitted, which regex §9 now carries, reversibility note attached.

**R238 — the numeric literal grammar, ruled in full: octal joins hex and
binary, leading zeros become a lex error, and literal magnitude is
parsing's problem, not lexing's.** G2 was the last gap lexer.md carried
open, deferred "by choice" behind a set of working assumptions the file had
been running on unratified. Six of them are adopted as they stood; two
questions were genuinely open and are decided here. **Octal `0o` is
added**, and the honest accounting is that its only modern constituency —
Unix file modes — is a *deferred* consumer: filesystem §5 defers the
permission model whole (chmod, chown, mode bits), with `exec` running
`chmod` as the standing escape hatch. What earns octal a place now anyway
is entanglement, not need: the leading-zero question had to be answered
regardless, and its answer is only coherent once `0o` exists. **Leading
zeros are a lex error**, and specified as an explicit **error production**
(`0[0-9_]+`) rather than as a hole in the grammar — the distinction matters
because §1.1 collects lexical errors rather than aborting, so a mere hole
would silently lex `007` into three adjacent `INT` tokens and hand the
parser garbage instead of handing the author a diagnosis. The substance:
`0755` means octal to a C or Python-2 reader and 755 to a language that
permits it, which is a silent wrong value of exactly the class Luna exists
to close, and `0o755` now spells the intent unambiguously. Bare `0`, `0.5`,
and `0x0` are untouched. **Prefixes are lowercase only** — `0X`/`0B`/`0O`
are lex errors, since two spellings of a prefix buy nothing — while hex
*digits* stay either case (`0xDEADBEEF` is idiomatic) and the exponent
marker stays either case (`1E10`); where two spellings genuinely carry
idiom, the formatter canonicalizes rather than the lexer forbidding, which
is the general principle this file should follow whenever the question
recurs. **`_` separates digits and nothing else**: one underscore, strictly
between two digits, in any radix and on either side of a point. `_1` is an
identifier, `1_` and `1__0` are typos rather than intents, and `0x_FF` is
rejected too — Go permits that one, Luna does not, a digit must follow the
prefix. **No leading or trailing point**: `.5` is written `0.5` and `5.` is
written `5.0`. The trailing ban was already load-bearing and merely gets
ratified — requiring a digit on both sides is what makes `1..5` lex as `INT
RANGE INT` and `1.toDouble()` as `INT DOT IDENT` with no lookahead, which
RE2 could not supply anyway — and the leading ban is symmetry plus
legibility. **Exponents take an optional sign and plain digits**, at least
one, with separators legal in the significand and never inside the
exponent, and no hex-float form. **Literal magnitude is not lexical** (the
question the working assumptions never reached): the lexer accepts any
digit string, and a value too large for `int` is caught in **parsing**.
That this needs no type information is a consequence of the last decision
rather than an accident — because **no wider-type literal form exists**,
every integer literal is an `int` and its range is always i64. Assigning an
in-range literal to a narrower target (`let b: byte = 300;`) is a different
check and belongs to analysis, where the target type is known. Extended by
symmetry to doubles: a literal that **overflows to infinity** (`1e400`) is
a compile error, because `inf` is a keyword and the explicit spelling
exists, so a finite literal turning infinite is a wrong value rather than a
rounding; ordinary rounding, underflow included, stays undiagnosed, `1.1`
being inexact too. **R216's deferral is reaffirmed, not spent.** It rode
explicitly on "the literal grammar", which has now happened — and happened
*without* adding suffixes or context-driven forms, so the standing answer
holds unchanged: the comptime-folded constructor is the literal story
(`parseDecimal("19.99")`, `parseRational("1/3")`, `complex(3.0, -4.0)`), a
suffix would buy spelling rather than capability, and it may still be
considered later. Recording the reaffirmation matters because a deferral
whose trigger has fired and gone unmentioned is indistinguishable from an
oversight. Swept: `lexer.md` (§4 table gains `INT_OCT` and the error
production, `INT_DEC` and both `DOUBLE` rows re-anchored against leading
zeros, §4 notes gain the four-rule grammar, §8 ordering item 4, G2 marked
resolved and the gaps preamble corrected to seven of seven), `int.md` (§7
literals, §8's separator bullet), `double.md` (§8 literals),
`numeric-tower.md` (§9's R216 bullet). Not swept: the tooling grammars, on
R232's precedent. **Not ruled here**: tab handling in a column count, which
is lexer §9's remaining open item and belongs to the diagnostics spec.

**R239 — the lone `$` gets a name, `DOLLAR_TEXT`, and the mode-internal
attempt order is written down.** Compiling §10's inventory surfaced a row
in §6 carrying a pattern and no token name: a `$` that starts no
interpolation form, described only as "text (fallback, all modes)". It is
not an edge case — `$` is the regex end-of-line anchor (`~"^\d+$"m` is the
spec's own example), `"costs $5"` is an ordinary string, and `INTERP_IDENT`
is `DQ_STRING`-only so `` `echo $HOME` `` hits it too. And it cannot be
absorbed silently, because §2's spans tile the source with no gaps while
`DQ_TEXT`, `REGEX_TEXT`, and `CMD_TEXT` all **exclude** `$` from their
classes — an exclusion that is itself load-bearing, since a text run able
to swallow `$` would consume `${` before `INTERP_OPEN` saw it. The rejected
alternative was to emit the byte **as the enclosing mode's own text
token**, which adds no name and keeps the inventory at 125; it loses
because the emitted token would not match its own documented pattern,
forcing all three text classes to become `[^X\\$]+\x7c\$` with an
order-dependent branch apiece. In a file whose method is one token, one
name, one readable pattern, three smuggled alternations cost more than one
honest row. **`ESCAPE_PAIR` settles the shape**: it is already one name
with one pattern shared across `DQ_STRING`, `REGEX_BODY`, and `COMMAND`, so
a single `DOLLAR_TEXT` across the same three modes follows precedent rather
than breaking symmetry, and the three-per-mode alternative (`DQ_DOLLAR` and
friends) is what nobody wants. Ruled out first, and recorded because it
looks attractive: **requiring `\$` for a literal dollar**, deleting the
case entirely. It is fatal to regex under R237's near-raw rule — Luna
decodes only `\"`, so `~"^\d+\$"` would hand the engine `\$`, which *is* a
literal dollar to the engine, leaving the end-of-line anchor unwritable —
and it would break `"costs $5"` for nothing, string §5.1's `\$` already
being available and optional. **Swept in with it**: §6 now states the
**mode-internal attempt order** (closing delimiter, `ESCAPE_PAIR`,
`INTERP_OPEN`, `INTERP_IDENT`, `DOLLAR_TEXT`, text run), which §8 never
covered — §8 is explicitly the `DEFAULT`/`INTERP_EXPR` order — and which
`DOLLAR_TEXT` makes necessary to state, its pattern `\$` being correct only
because the two interpolation forms are attempted ahead of it. **Unaffected
by construction**: single-quoted strings and `b"…"` bytes literals do not
interpolate and are matched by one span regex with no mode (§1), so `$` is
ordinary content in `[^'\\]` there, `\$` is correctly absent from their
escape rows (string §5.1), and neither ever reaches this decision. Swept:
`lexer.md` (§6 row and new ordering paragraph, §10 inventory —
literal content 4 → 5, total 125 → **126**).

**R240 — every diagnostic carries a code: one-letter stage prefix plus four
digits, per-stage numbering, and a span model with one mandatory primary.**
testing-strategy §2 pinned diagnostic tests to "the ruled error **type** +
source location", which was unwritable for most of the compiler:
`errors.md` §2's hierarchy names *runtime* types, and the phases that
produce most diagnostics — lex, parse, semantic — named nothing at all.
lexer.md had at least twelve ruled error conditions and no vocabulary for
any of them, so the error half of the test plan could not be written
without inventing names and freezing them, the same trap G2 posed before
R238. **The scheme**: a one-letter prefix naming the stage that *defined*
the check, then four digits — `L0003`, `S0143`, `M0011` — with the prefix a
**separate numbering space**, so `L0001` and `P0001` are unrelated.
Per-stage rather than flat is chosen for a reason particular to this
project: `claude-agent-plan` implements slices in parallel, and independent
number spaces remove the central registry those agents would otherwise
contend on. MSVC's `C####`/`LNK####` split is the precedent; ten thousand
per stage is far beyond what any compiler has spent (Rust is near six
hundred after a decade). **Nine prefixes**, derived from §1's phases: `L`
lexical, `P` syntax, `S` semantic, `M` modules (§1.0 discovery and §1.2
import validation together, since a user cannot tell which noticed an
unresolved import), `C` comptime, `B` build (assemble, toolchain
invocation, the incremental cache), `F` format, `T` tooling (LSP, debugger,
test runner), `I` internal — an invariant violated, "this is a compiler
bug". **No prefix exists for lowering or emission**, and the omission is a
theorem rather than an oversight: §1.7 guarantees the emitted Go compiles,
so a failure there is not a user diagnostic but a compiler bug, and lands
in `I`. No severity axis exists either, §3's "**No warnings, ever**" having
already settled it — every code is an error. **Allocation is append-only**,
starting at `0001`; `0000` is never allocated because too much tooling
reads zero as "no error". A retired check's code is **retired, never
reused** — search results outlive the check that prompted them. Numbers
carry no meaning, with **no ranges reserved by topic**, because a range
always overflows and then lies. And **a code never changes prefix**: when a
check migrates to an earlier phase, as checks do, it keeps its original
code and is reported by whichever phase now runs it. That is deliberately
impure — the prefix records where a check was *defined*, not where it lives
— and it is what makes per-stage numbering safe, since renumbering would
collide with codes already allocated. **A code is not an error type, and
both are needed.** A code identifies a *diagnostic*: a message about a
program that will not be built, uncatchable, with no runtime existence. A
type identifies a *value*: `useAfterConsumed` (errors §2) is catchable
because the program ran and the check failed dynamically. The same
condition frequently has both, the compiler proving what it can and
deferring the rest — exactly what variables §7's "compile (runtime when
branch-dependent)" column has been recording all along — so a static
use-after-consume is `S0143` while its dynamic twin stays
`useAfterConsumed`, and a code with a runtime counterpart names it so `luna
explain` can say so. Runtime panics get no codes; their type name is
already the stable referent. **Prose splits by lifetime**: the **title** is
fixed per code and part of its identity ("Use-after-consume"), the
**description** is per-instance and volatile (naming the binding, the file,
the type). Only the title is documentable, which is what makes a page per
code possible while instance text churns — and what makes
`claude-agent-plan` §F's "diagnostics are volatile in alpha" safe rather
than merely tolerated. **Spans**: exactly **one primary span**, mandatory,
the caret site, so "the location" is never ambiguous; plus zero or more
**labeled secondary spans** ("declared here", "consumed here") carrying the
narrative. A span is `(file, byte offset, length)` — file identity
required, not optional, because a secondary span routinely lives in another
module. Byte offsets fall out of R236 at no cost: the diagnostic layer
stores offsets only and lexer §9's lazy line index resolves line and rune
column at render time. Notes and hints are prose and never load-bearing,
but a hint **may carry a structured suggestion** (a span plus replacement
text), designed in now because it is what lets `luna -l` surface code
actions later without every hint being rewritten. **testing-strategy §2 is
amended accordingly**: tests pin the **code** plus the **primary** span's
file and line, with secondary spans opt-in per test — they are the half
that churns as diagnostics improve. Runtime errors continue to be matched
by type. **Applied immediately as lexer §11**, the worked example every
later spec can copy: twelve `L00xx` codes for conditions already ruled,
from `L0001` invalid UTF-8 through `L0012` unexpected character — the
catch-all that makes the lexer **total**, since every byte now either
begins a token or raises a code, which is what lets §2's tiling invariant
hold on invalid input as well as valid. Writing it surfaced a hole R238
left: R238 declared `0X`/`0B`/`0O` lex errors but added no error
production, so `0X1F` would have split into `INT_DEC` + `IDENT` and
diagnosed as a syntax error; §0 gains the `0[XBO]` production, and the
inventory's row count moves 129 → 130 while the token count stays 126.
Swept: `compiler.md` (§3's thin codes bullet replaced by new §3.1),
`lexer.md` (§0 error production, §10 counts, new §11),
`testing-strategy.md` (§2). **Not ruled here**: codes for the error-summary
tables that predate the scheme (variables §7 and elsewhere), which acquire
them as their specs are next revisited; and `luna explain <code>`, which
the scheme makes possible but compiler §0.1's flag table does not yet carry.

**R241 — the oracle is a complete implementation and the production
compiler shares no code with it: full disjointness replaces the shared
front-end, which closes R234's gap by construction and makes the
never-import rule free.** testing-strategy §1 and claude-agent-plan Phase
0.3 both recorded an "alpha choice" — Phase 1 reuses the human front-end
(lex/parse/check/desugar → LIR) and builds only the backend, "so the
front-end is **not** differential-tested — acceptable for alpha, closable
later by an independent front-end." R241 makes the two implementations
**wholly disjoint** instead: the **oracle** is a complete Go tree-walking
interpreter, lex through eval, and the **production compiler** is written
in Luna (R234) and shares not one line with it. **This is a strengthening,
and it retires the concession rather than deferring it.** The gap R234
could only promise to close "later" is closed on the first day: with two
complete implementations and no shared code, lexing and parsing are
differential-tested exactly like evaluation, and the divergence surface is
the whole pipeline rather than two backends over a common front. What
survives untouched is testing-strategy §1's *other* residual — **shared
spec-misreading** — which no amount of implementation independence can
remove and which stays covered the way §1 already says: the human owns the
semantic core and adjudicates every disagreement. **The never-import rule
becomes structural.** R234 required that the compiler never import the
oracle, "gated mechanically on the build graph". Under disjointness the
gate needs no build-graph test at all, because **a Luna program cannot
import a Go package** — the language barrier enforces it, which is the
strongest form the rule could take. One residual surface is worth naming so
it is not wired in by accident: the emitted program's runtime must not be
the oracle's `value`/`std`, which would be a deliberate act rather than a
slip. **The consequence that reaches the oracle's scope.** If the
production compiler is Luna and the oracle is the only complete
implementation, then **the oracle is what runs the compiler's source**
until it can self-compile — it is the bootstrap interpreter, not merely a
test instrument. That raises its bar above §F's "standard library —
deliberately tiny for alpha, `io`, `stringBuilder`, and perhaps 1–2
others": an interpreter that must execute a compiler needs what a compiler
needs — `filesystem` for module discovery, `exec` to invoke the bundled Go
toolchain (R233), `process` for environment access, a hash for R149's
content-addressed cache, `platform` for target facts. §F's tiny-std scope
stands for what *alpha programs* need and no longer for what the oracle
must implement; the two were the same claim while the front-end was shared,
and are not any more. **Not ruled here**, and both now live: the **agent
loop's target and gates**. claude-agent-plan's header describes Phase 1 as
"the automated loop that builds the production Go-emitting backend", which
no longer exists as an artifact — the loop's target is the Luna compiler —
and §E's Tier-1 lint gate is `gofmt` + `go vet` + `golangci-lint`, every
one of which is Go-only and therefore inapplicable to a Luna target. What
replaces them, and whether the loop's mechanics survive the language change
at all, is a pipeline question rather than a spec one, and is left open
deliberately rather than assumed. Swept: `testing-strategy.md` (§1's
independence paragraph), `claude-agent-plan.md` (header's two-phase
summary, Phase 0.3's alpha choice, §F's IR/desugaring and std bullets).

**R242 — the lexer emits a token for every byte: `INVALID` covers what no
real token claims, which makes §2's tiling invariant unconditional and
leaves diagnostics purely presentational.** §2 claimed token spans "tile
the source exactly", and §11 claimed `L0012` made that total — "every byte
either begins a token **or** raises it". Those two do not compose: a byte
that raises a diagnostic and produces no token is a hole, so on `let x =
0755;` four bytes are recorded only in the diagnostic channel. The
invariant was true of valid input and quietly false of everything else,
which is the opposite of what a fuzz property needs. **Every byte now
begins a token.** Bytes that no real production claims are covered by
**`INVALID`**, a token in category `error`, emitted alongside the
diagnostic that explains them — §0's two error productions (leading zero,
uppercase radix prefix) name it, and a new catch-all row names it for any
byte beginning no token at all, which is `L0012`'s shape. §0 goes to 131
rows and **127** token names; §10's arithmetic simplifies, because the
"rows that are not tokens at all" caveat disappears with the last nameless
row. **The decisive argument is R240's, not convenience.** A diagnostic's
primary span is "where the caret goes", and for `L0009` the caret belongs
on the *opening delimiter* — that is what went unclosed — while the bytes
consumed run to end of file. Two different spans. Requiring the diagnostic
span to double as a coverage record forces one of those two jobs to be done
badly, and it is always the caret that loses. Keeping coverage in the token
stream lets the caret go where it helps, which is what makes the two
channels genuinely separate rather than merely returned separately: the
token stream now reconstructs what the scanner saw without consulting the
diagnostics at all. Two consequences follow that were not the motivation
and are worth as much. **Termination becomes structural.** The scanner's
rule is now "every step emits exactly one token covering at least one
byte", so the plan's progress property — never loop on an unexpected
character, the classic lexer bug that example-based tests never find —
holds by construction rather than by discipline, and tiling and termination
become one invariant instead of two assertions. **The lossless CST survives
broken input.** §1.3 builds a lossless CST and §3 has the tooling drivers
"consume [partial results] and never abort"; a stream with holes cannot
reconstruct a file, and a half-edited file is the only kind the language
server ever sees. **The zero value is renamed.** Go's `token.Invalid` was
the never-emitted zero, documented so that an uninitialized token could not
masquerade as a real one — a distinction that would not survive sitting
beside an emitted error kind of nearly the same name. The zero is now
**`Unset`**, which says what it is (no kind assigned), and **`Invalid`** is
the emitted kind, `INVALID` in §0. The rejected alternative was to leave
the invariant conditional and assert only monotonicity and non-overlap on
erroring input. It works, and it is what the golden harness did as a
stopgap, but it disables the strongest property precisely where fuzzing
operates: a fuzzer's inputs are almost all erroring, so a gaplessness check
that only runs on clean input is a check that never runs. Precedent for the
emitted kind is uniform — Go's `token.ILLEGAL`, rustc's
`TokenKind::Unknown`, Swift's `tok::unknown`; every production lexer
carries one, and none of them treats it as a lexeme of the language. Swept:
`lexer.md` (§0's two error rows and one new catch-all row, §2's invariant,
§10's counts and the rows-versus-names note, §11 gains `INVALID`'s own
entry and `L0012`'s wording), `lexer-testing-plan.md` (§6's tiling
property, now total). Also swept, outside the spec: `oracle/token` (the
`Unset`/`Invalid` split), `oracle/lexer`'s golden harness (the tiling
check, now unconditional). **Not ruled here**: what span each unterminated
code carries — `L0009` spanning the opener versus the opener through end of
file is a diagnostic-quality question, and now an independent one, since
coverage no longer rides on it.

**R243 — `INVALID` covers bytes no production claims; it is not owed to
every diagnostic.** §11 closed R242's sweep with "**Every one of these is
accompanied by an `INVALID` token** covering the bytes it condemns", and
then, one sentence later, "diagnostics and tokens are separate channels and
stay separate". Both cannot hold. R242 severed one direction of that
coupling — a diagnostic's primary span no longer has to double as a
coverage record — and the new sentence quietly restored it in the other,
letting the diagnostic channel dictate what the token channel emits. **The
test is whether any other production claims the bytes.** That is what §0's
catch-all row already says, correctly, and what §11 restated wrong:
`INVALID` exists so that §2's tiling is total, and tiling is a property of
the stream alone, which no diagnostic has standing to affect.

The clause was **self-defeating on two of its own twelve rows**, which is
the tell. An unknown escape (`L0005`) and a bad codepoint escape (`L0006`)
sit *inside* a literal that is lexically well formed — `'a\qb'` is one
`STRING_SQ`, and on the mode path the offending bytes are an `ESCAPE_PAIR`
— so those bytes are already claimed, and an `INVALID` over them would
overlap, breaking the very invariant the clause was written to serve. Two
further rows falsified it outright: `L0001` and `L0002` are raised at
ingress, where there is no token stream to tile.

What survives is a shorter list and a sharper one. `L0003` and `L0004` keep
their `INVALID`, because §0's error productions are not real productions
and nothing else claims `0755` or `0X`. `L0007`, `L0008`, and `L0012` keep
theirs by definition — an unclaimed byte is precisely what they report.
`L0009` and `L0010` keep theirs on the span-regex fast path, where a
literal or comment that never closed leaves the single-token reading unable
to complete. `L0011` needs none: every byte of the splice was emitted as it
was scanned, and what failed is a stack that never unwound. `L0005`,
`L0006`, and the two ingress codes emit no token of their own.

**The rejected alternative was to keep the blanket clause and carve out the
exceptions** — four of twelve, enumerated in §11. That reads as bookkeeping
and is worse than it reads: two of the four are *forced* by the invariant
the clause was meant to uphold, which means the clause was stated over the
wrong subject rather than merely stated too broadly. The argument in its
favour, that a consumer could then locate every error region from the token
stream without reading the diagnostics, is the same coupling under another
name, and it does not work regardless — the two ingress codes have no
stream to locate anything in.

Nothing else moves. §0 is untouched: `INVALID` keeps all three of its rows,
§10's **131 rows / 127 names** stands, and the token pin is unaffected,
this being a narrowing of when the kind is *emitted* rather than of what it
is. The oracle needed no change either, having been built to the narrow
rule — it emits `INVALID` only where nothing else claims the bytes. Swept:
`lexer.md` (§11's closing paragraph, rewritten around the coverage test;
§2's invariant paragraph and §0's catch-all row already carried the narrow
form and were left alone). **Not ruled here**: whether the fast path should
fall back to the delimited form on an unterminated literal instead of
emitting one `INVALID` blob. The observation that prompts the question is
that on the mode path an unterminated `"abc` is `DQ_OPEN` + `DQ_TEXT` with
every byte claimed and no `INVALID` anywhere, so `L0009`'s `INVALID` is an
artifact of the fast path's commitment to a single-token reading rather
than a necessity; the fallback would also hand the parser a partially
intelligible prefix instead of an opaque span, which is §1.3's
lossless-CST interest. R242's open on `L0009`'s caret span carries forward
unchanged.

*(Found by the same implementation pass and recorded so the edit is not
silent: R237's sweep left one site behind — `string-api.md` §5's
named-group example still spelled a regex `/(?<year>…)/`, now
`~"(?<year>…)"`. The oracle found it by lexing all 436 corpus blocks,
which narrows `lexer-testing-plan.md` §9: the gate stays permissive
about retired *spellings* — `pub`, `caps.io`, and `use (&io)` all lex
clean — but R237 is the one retirement that made its predecessor
lexically **invalid**, so that class the gate does catch.)*

**R244 — a raw newline ends a string, bytes, or command literal; only
`~"…"` may span lines.** Every delimited form carried `(?s)` and a
character class admitting `\n`, so an unclosed `"` consumed the rest of the
file as one token. F2 named that failure exactly — "swallowing arbitrary
source into one token" — and R237 removed only half of it: the
context-sensitivity went, the unbounded consumption stayed, for every quote
form rather than just the retired `/…/`. **A raw newline now terminates
`'…'`, `"…"`, `b"…"`, `b'…'`, and a backtick command literal**, raising
`L0009` with its caret on the opening delimiter. The newline itself is not
consumed, so it lexes as ordinary `WHITESPACE` and the following line lexes
as code.

**The decisive argument is error locality, not recovery.** The scanner
pairs quotes greedily, so an unterminated `"` on line 10 of a file with
more strings below never reaches end of file — it closes on the *next*
quote it finds, silently making one `STRING_DQ` out of `"oops;\nlet b = "`.
No diagnostic is raised at line 10 at all. `L0009` surfaces only at the
**last unpaired quote in the file**, which is the perfectly correct opening
quote of some other literal, so the caret lands on innocent code and every
line between is mis-tokenized in silence. Bounding at the newline is what
makes the diagnosis land on the typo. **The rejected alternative was
newline-bounded *recovery*** — keep multi-line literals legal, and on
reaching end of file unterminated, back up and re-lex from the first
newline after the opener. It falls to the same argument: it can only ever
fire at that last unpaired quote, which is the one place the mistake almost
certainly is not. A rule that repairs the symptom at the wrong site is
worse than none, because it looks like it worked.

**The corpus was measured, not guessed.** Lexing all 436 `luna`-labeled
blocks finds exactly **one** literal spanning a newline: the `x`-verbose
regex of regex §4. Zero multi-line strings, bytes, or commands. That is
recorded with its weakness stated — spec examples are short by
construction, so their silence about embedded SQL, JSON, and templates is
weak evidence about real programs. The ergonomic question this does not
answer belongs to the multi-line form, below.

**Regex is exempt, and not as special pleading.** Spanning lines is the `x`
flag's documented purpose (regex §4, "a long pattern can be spelled out
across lines"), it is the corpus's only instance, and R237 made `~"` a
deliberate two-byte opener rather than the single stray byte that is the
realistic typo. `REGEX` keeps `(?s)`; the other five patterns lose it and
gain `\n` in their negated classes. **Splices inherit their literal's
rule**: `${…}` sits inside the literal, so a splice in a newline-bounded
form may not span lines either — one sentence instead of two, and a local
binding is the workaround. **A backslash-newline does not continue a
literal**: the escape pair in a newline-bounded mode is `\\[^\n]`, so a
trailing `\` cannot carry the literal onto the next line. That is
conservative on purpose. Line continuation is a plausible feature and it
belongs to the multi-line question; deciding it here would pre-empt that
ruling by accident.

Two consequences fall out. **The fast-path probe becomes line-local**:
F1/F3's "is there a `${` before the closing delimiter" scan is now bounded
by a line rather than by the file, so the choice between the single-token
and delimited shapes (§6) is made from bounded lookahead. And `L0009` is
**reworded, not reallocated** — a newline-terminated literal is the same
error as an EOF-terminated one, and codes are append-only (R240). Swept:
`lexer.md` (§0's five span patterns plus the `ESCAPE_PAIR`, `DQ_TEXT`,
`CMD_TEXT`, and `REGEX_TEXT` rows; §1's mode table; §4, which gains the
rule and its rationale; §11's `L0009` row; F1, F2, F3),
`lexical-structure.md` (§1's "load-bearing in exactly two places", now
three), `regex.md` §4 (the exemption recorded where the feature lives),
`string.md` §5.1, `bytes.md` §7, `command.md` §2. Also swept, outside the
spec: `oracle/lexer`'s literal scanner. Two pre-R150 survivors were
rewritten in passing, both found by implementing the scanner: §0's
`COMMAND` row and F3 still said command literals had no escapes and that
`\` was an ordinary byte, the reading G5 recorded as **superseded** and
that §0's own `ESCAPE_PAIR` and `CMD_TEXT` rows already contradicted.
**Not ruled here**: a dedicated
multi-line literal form, and whether `\<newline>` should later become a
continuation — both belong to the multi-line question this ruling opens
rather than closes. R243's open on the fast path's unterminated fallback
survives but shrinks: the span at stake is now one line, not one file.

**R245 — `ESCAPE_PAIR` covers `\u{…}` whole, and a malformed codepoint
escape gets its own code, `L0013`.** §0 spelled `ESCAPE_PAIR` as `(?s)\\.`
— exactly two bytes — so on the mode path `"\u{41}"` tokenized as
`ESCAPE_PAIR("\u")` followed by `DQ_TEXT("{41}")`, splitting an escape at a
boundary that is not its end. The pattern gains a first alternative,
`\\u\{[0-9a-fA-F]{1,6}\}`, tried before the one-pair form, so the token
covers the escape's whole extent. No new token kind and no count moves:
`\u{…}` was always an `ESCAPE_PAIR` and still is. The alternation bar is
written `\x7c`, as `INT_DEC`'s already is, so the cell survives markdown —
the same constraint §4 cites for the unrolled-loop spelling.

**The alternative is `DQ_STRING`-only**, which is tighter than it first
looks and is the whole justification. `\u{…}` is a legal escape in exactly
that context (string §5.1): commands take only `` \` `` `\\` `\$`, bytes
literals exclude it explicitly, single-quoted strings have two escapes, and
a regex body passes its escapes to RE2 undecoded. Everywhere else `\u` is
an ordinary *unknown* escape, and one pair is precisely the right span to
put a caret under. So the longer match is added where it buys a better
diagnostic and nowhere else, rather than uniformly for symmetry.

**The split token was not cosmetic.** `L0006` has to read the digits to
decide whether a scalar is a surrogate or above `10FFFF`, so whoever raises
it had to re-glue two tokens first — an operation that works until an
interpolation lands between them. Worse, `"\u{41"` tokenized as a
*perfectly well-formed* stream: `ESCAPE_PAIR`, `DQ_TEXT`, `DQ_CLOSE`,
nothing in its shape recording that the `}` never arrived. With the
alternation the long branch simply fails, `\\.` matches `\u` alone, and a
bare `\u` is not a row in string §5.1's table — so the malformation becomes
visible in the token stream instead of having to be reconstructed from it.

**`L0013` is allocated because the two mistakes are different mistakes.**
`\u{D800}` is a *well-formed* escape naming a scalar that does not exist;
`\u`, `\u{}`, `\u{XYZ}`, and `\u{41` are not escapes at all. Different
cause, different fix, different sentence to write. Folding both into
`L0006` would have forced one title to cover both, and a title is fixed per
code (R240) — so the message would have had to hedge, which is the failure
`luna explain` exists to avoid. The rejected alternative was to let `L0005`
absorb the malformed case: it reads badly, since "Unknown escape" is wrong
for `\u{XYZ}` — `\u` *is* known, it is the brace group that is broken.

Left standing: `L0005` for a genuinely unknown escape (`\q`), `L0013` for a
malformed codepoint escape, `L0006` for a well-formed one naming an invalid
scalar. §11 goes to **thirteen** codes. Swept: `lexer.md` (§0's
`ESCAPE_PAIR` row, §11's table and its `INVALID` paragraph — `L0013` joins
`L0005`/`L0006` in emitting no token of its own, R243, being inside a
well-formed literal — and the "all twelve" count), `string.md` §5.1 (the
malformed/invalid split recorded where the escape table lives). Also swept,
outside the spec: `oracle/diagnostic`'s code constants and titles, and the
explicit list in its test that pins them against §11 both ways. **Not ruled
here**: which phase raises `L0005`, `L0006`, and `L0013`. R243 left the
decode question open and this does not close it — it only makes the token
stream carry enough shape for the answer to be cheap either way.

**R246 — multi-line string literals: `"""` cooked, `'''` raw, and the
closing delimiter is the margin.** R244 bounded every single-byte-opener
literal at its line, which closed the swallowing failure F2 named but left
`\n` escapes as the only way to write multi-line text — untenable for the
embedded SQL, JSON, and templates a data-focused language exists to handle.
Two forms land. **`"""`** is `"…"` with more lines: the same escape table
(string §5.1), the same interpolation, plus margin stripping and trailing
whitespace stripping. **`'''`** is raw: margin stripping and nothing else —
no escapes, no interpolation, trailing whitespace preserved. The existing
`"`-interpolates / `'`-is-literal split extends to the triples unchanged,
so the pair costs no new concept.

**The margin is the closing delimiter's indentation**, and every non-blank
content line must begin with it. Lines indented *deeper* keep the excess as
data, which is what makes nested JSON and SQL work; a line indented less is
an error. Blank and whitespace-only lines are exempt, since requiring the
margin on them would fight every editor that strips trailing whitespace on
save.

**The rule that matters is that the margin is set by punctuation rather
than by content.** Java's text blocks take the *minimum* indentation over
all lines, and the failure is spooky: given three lines at indents 2, 2, 1
with the closer at 2, the margin becomes 1 and the first two lines each
silently gain a leading space — adding one line changed the value of the
others, with no diagnostic. Setting the margin from the first content line
fails the same way from the other end, plus the first line is often the
unrepresentative one, a blank first line yields a margin of zero, and the
closer's own indentation becomes meaningless so nothing visibly marks the
margin at all. The closer cannot participate in either failure, because you
never reorder it. Perl's `<<~` and Swift both landed here, and both landed
here *after* shipping the unstripped form; Java is the outlier.

**The margin is matched as a byte prefix, never as a column.** A column
comparison requires a tab width, and §9 (R236) refuses to pick one —
"tabs need no decision", which is also what keeps diagnostic tests free of
a tab-width setting. So the test is whether the line begins with the
closer's exact indentation bytes. That is stricter than leftness: a margin
of four spaces rejects a line beginning with a tab, whose position is
unknowable without the width nobody has chosen. The cost is real — such a
line may render flush in the author's editor — and it is the right cost,
because the alternative is a literal whose value depends on a setting the
language deliberately does not have.

**An error, because §3 forbids the third option.** "No warnings, ever"
means a condition either stops the build or is not reported, so
under-indentation is either `L0014` or silence. Every alternative design
chose silence: min-indent silently reinterprets, and Kotlin's
`"""` + `trimIndent()` relocates the computation into a function, where it
becomes undiagnosable by construction — a function cannot complain about
its input. That library shape was the serious rival, and it loses on the
governing idea rather than on taste: remembering to call it is discipline,
and the default value is the one nobody wants.

**Delimiter placement is asymmetric, each pinned on the side facing the
content.** The **opener** must end its line — trailing whitespace tolerated,
then the newline — so the first content line is unexceptional and the
margin applies uniformly from line one; anything may precede it, so
`const s = """` is ordinary. The **closer** must begin its line after the
margin; anything may follow it, so `""";` and `""".trim()` and `""", x)`
all work. One consequence is worth having: content may contain `"""`
anywhere *except* at the start of a line at exactly the margin, which
removes most of the case for a variable-delimiter raw form.

**`'''` has no escapes at all**, which is what "raw" should mean. `'…'`
carries `\'` and `\\` for one reason — to put a quote inside — and the
closer's line-start rule already solves that, a mid-line `'''` being
ordinary content. With nothing left for an escape to buy, the form is every
byte between the delimiters minus the margin, and `\` is an ordinary byte.
It is also what makes stripping affordable in `"""`: **trailing whitespace
is not durable in source.** Editors, `.editorconfig`, and CI hooks delete
it, so a value that depends on it changes when someone saves the file, with
nothing visible in the diff — and the Markdown hard break, the canonical
argument for preserving it, is exactly the case that would break. `"""`
therefore strips and `\u{20}` is the durable spelling; `'''` preserves, and
says so at the call site, which is the honest signal to a reader and to a
formatter that the content is fragile.

**The margin is a trivia token, so nothing strips anything.** This is the
implementation consequence and it pays for itself several times: §2's
tiling holds with no special case (R242), the decoder concatenates content
tokens and skips trivia rather than reimplementing the margin rule a second
time where the two copies could drift, the formatter reindents by rewriting
a trivia run — its native operation and §2's stated reason trivia exist at
all — and **escapes survive by construction**, since trivia is only ever
assigned to literal whitespace bytes and an `ESCAPE_PAIR` is content. There
is no rule protecting `\t` from the trailing strip; there is nothing that
could reach it. The `"""`/`'''` difference reduces to one classification
bit: in `"""` a line's trailing whitespace is trivia, in `'''` it is
content. Triples accordingly have **no whole-literal fast path** — they
always take §6's delimited shape, because a triple always has margins to
tokenize, which removes a decision rather than adding one.

**The newline before the closer belongs to the delimiter** (Swift, Kotlin),
so `"""` + `\nabc\n` + `"""` is `"abc"`, and a blank line before the closer
supplies a trailing newline when one is wanted. Structurally this is one
byte: the closing token spans `\n<margin>"""`. Java's reading — the newline
is content — was rejected because opting out of it requires `\<newline>` as
a line continuation, and R244 ruled that a backslash-newline is not a
continuation. **`\<newline>` inside `"""` is therefore an unknown escape**
(`L0005`). Adding the continuation later is backward-compatible; removing
it would not be, and `\n` already spells the intent.

**A splice suspends margin checking.** Inside `${…}` the content is code,
where newlines are insignificant whitespace (lexical-structure §1), so a
splice may span lines and its lines carry no margin obligation. The
alternative would impose an offside rule in the one place Luna has none.
R244's "splices inherit their literal's rule" stands unchanged and is
satisfied here: the triple may span lines, so its splices may.

**On the obvious objection — no, this is not significant indentation.**
lexical-structure §1 commits to "no offside rule and no significant
indentation", and that commitment is about *program structure*: nothing
here changes where a statement or block begins, statements staying
`;`-terminated. §1 already carves out literals ("whitespace is
insignificant except as a token separator and inside literals"), and
whitespace inside a string has always been data. The margin is nonetheless
a genuinely new fourth thing — whitespace as **measurement**, a ruler
declaring where data starts, neither separator nor data nor structure — and
it is recorded as new rather than filed under the existing carve-out. It is
contained: it exists only between the delimiters and cannot reach the
grammar.

Inventory: six new tokens, §0 going to **133 names over 137 rows** —
`TRIPLE_DQ_OPEN`, `TRIPLE_DQ_CLOSE`, `TRIPLE_SQ_OPEN`, `TRIPLE_SQ_CLOSE`
(delimiter, 6 → 10), `MARGIN` (trivia, 4 → 5), and `RAW_TEXT` (content,
5 → 6). Categories stay at ten. `DQ_TEXT` gains a `\n` alternative in the
triple modes, a line break inside a triple being content; `ESCAPE_PAIR`,
`DOLLAR_TEXT`, and the three `INTERP_*` are reused unchanged, and stripped
trailing whitespace is an ordinary `WHITESPACE` trivia token. §1 gains two
modes, `TRIPLE_DQ_STRING` and `TRIPLE_SQ_STRING`, so the mode count goes
5 → 7. §11 gains **`L0014`** (insufficient indentation) and **`L0015`**
(content after a multi-line opener), reaching fifteen codes; an unterminated
triple is `L0009`, already worded to cover any literal. **Bytes literals get
no triple form** — binary data is not line-oriented and no use case asked —
so `b"""` is an empty `BYTES` followed by a quote, as it is today.

**R244's rule reaches its final form**, which is shorter than the version
that shipped: *a literal may span lines exactly when its opener is more
than one byte.* `~"`, `"""`, and `'''` may; `"`, `'`, and the backtick may
not. That is not a coincidence dressed as a principle — it is the rationale
R244 already gave for exempting the regex: a multi-byte opener is typed
deliberately, where a stray single quote is the ordinary typo.

Swept: `lexer.md` (§0's six new rows and the `DQ_TEXT` pattern, §1's mode
table, §2 — `MARGIN` joins the trivia and "four" becomes five, §4's literal
rules including R244's final form, §6's mode-internal attempt order, §8
which gains an ordering item since `"""` must be attempted before `"`,
§10's counts, §11's two new codes, F1/F3 on the absent fast path),
`lexical-structure.md` §1 (newlines load-bearing in a fourth place, and the
significant-indentation caveat above), `string.md` (the two forms and their
escape-table rows). **Not yet swept, outside the spec**: `oracle/token`'s
inventory and `oracle/lexer`. The three-party pin fails until they follow,
and that failure is the intended signal rather than an oversight — the
spec moved first, by design. **Not ruled here**: which phase raises the
decode-time escape codes (R243's open, and `L0014` joins the same
question); whether `\<newline>` later becomes a continuation; and whether a
variable-delimiter raw form is ever needed for content whose line begins
`'''` at the margin.

**R247 — an unterminated literal keeps its single `INVALID` on the
span-regex fast path, and `L0009`'s caret is the opening delimiter.** Two
open items close, both about the same construct. R243 left the first:
whether the fast path should fall back to §6's delimited shape rather than
emit one `INVALID` blob, the observation being that on the *mode* path an
unterminated `"abc` is `DQ_OPEN` + `DQ_TEXT` with every byte claimed and no
`INVALID` anywhere, so the fast path's blob looked like an artifact of
committing to a single-token reading. R242 left the second: whether `L0009`
spans the opener or the opener through end of file.

**The first question was answered by R244 and the answer was not noticed.**
When it was raised, an unterminated `"` consumed the rest of the file —
thousands of bytes with no structure, no node for §1.3's lossless CST,
nothing for a language server that only ever sees half-edited files. That
was the whole case for the fallback. R244 then bounded every single-byte
opener at its line, and the argument did not survive the bound; it was
carried forward unre-weighed, which is precisely the drift this log exists
to catch, here caught in a ruling of its own rather than in a sweep.

**What the fallback would now add is nothing.** For `let s = "a formula:
let x = 5;` the two shapes are `INVALID("a formula: let x = 5;")` against
`DQ_OPEN` plus one `DQ_TEXT` carrying the same bytes — the same information
in three tokens instead of one. The fast path is reached *precisely* when
the literal holds no `${`, so there is no splice to preserve and no escape
worth separating; `DQ_TEXT`'s own class stops at a newline, so nothing
about the tail is re-read as code either way. **And `INVALID` is the more
honest of the two.** `DQ_TEXT` asserts that the bytes are string content,
where the literal never closed and what the author meant is the very thing
in question; `INVALID` asserts only that the bytes begin no valid token,
which is true.

**R243's framing of the asymmetry as a defect is withdrawn.** The mode path
is entered only when a `${` is present, so it has real interior structure —
a splice that genuinely was lexed correctly and is worth keeping. The fast
path is entered when there is none. Two paths producing different shapes
from different inputs is not an inconsistency, and the rejected alternative
that would have made them uniform — a distinct token kind naming an
unterminated literal, so a parser could tell it from a stray `^` without
reading the diagnostic — re-couples the two channels R243 separated and
buys one line of bytes. **The cost is real and small**: from the token
alone a consumer cannot tell which condemned those bytes, and must consult
the diagnostic sitting at the same offset. That is what a diagnostic
channel is for.

**`L0009`'s caret is the opening delimiter**, which R242's own argument
already required — "the caret belongs on the *opening delimiter*, that is
what went unclosed, while the bytes consumed run to end of file. Two
different spans" — and which the token stream now records independently, so
the caret is free to go where it helps. Since R244 the two spans differ by
at most a line rather than by a file, which weakens the case without
reversing it: an author reading `L0009` wants to be shown the quote that
opened, not the text that followed it. The mode path agrees by
construction, each frame carrying the offset its delimiter began at.

No code changes: `oracle/lexer` was built this way, so this records the
shape rather than altering it. Swept: `lexer.md` §11, whose `INVALID`
paragraph already noted that `L0009` and `L0010` emit one on the fast path
and now says the choice is deliberate. **Not ruled here**: nothing further —
both of R242's and R243's remaining opens on unterminated literals are
closed, and what stays open about `L0009` is only its *wording*, which
§11 has always held to be volatile (R240).

**R248 — escape validity is lexical, and the lexer raises it: `L0005`,
`L0006`, `L0013`, and a new `L0016`.** R243 left open which phase checks
escapes, and the answer had been drifting toward "the decoder" on an
argument that turns out to be false. **The check is three-stage, and the
stages are ordered**, each answering a different question about the same
backslash pair:

1. **Is the escape character in this context's row of string §5.1?** If not,
   `L0005`. This is the whole of the check for `\q`, and for a legal-looking
   escape in the wrong literal — `'\n'`, where single quotes carry only
   `\'` and `\\`, or `b"\u{41}"`, where the bytes row excludes `\u{…}`.
2. **Is its shape well formed?** `\u{…}` wants `{`, one to six hex digits,
   `}` — otherwise `L0013` (R245). `\xNN` wants exactly two hex digits —
   otherwise **`L0016`**, allocated here.
3. **Is its value legal?** `\u{D800}` and `\u{110000}` are well formed and
   name no scalar: `L0006`.

Reaching stage 2 requires passing stage 1, which is what keeps the codes
disjoint: `\x` in a double-quoted string is `L0005`, not `L0016`, because
`x` is absent from that row entirely, while `\xZZ` in a bytes literal is
`L0016`, `x` being legal there and only the digits wrong. The regex row
needs no work at all — RE2's escape language passes through undecoded and
Luna decodes exactly one escape, `\"` (string §5.1) — so everything is
legal in `REGEX_BODY` by construction.

**The argument for deferring to the decoder was mistaken and is corrected
here.** It held that the lexer would have to re-scan a fast-path literal
byte by byte, doing the work the fast path exists to avoid. It would not:
`spanLiteral` already walks every byte and is already sitting on the
backslash when it steps over the pair, so validity is a table lookup per
escape and no extra pass. `L0006` was likewise called "genuinely decoding"
and is a range check over hex digits the lexer already recognizes for
`INT_HEX`. With both objections gone, what remains favours the lexer: it
knows the literal form, which is the table's *key* and the one thing a
later phase would have to re-derive; §11 lists all four codes in the
lexer's own error summary; and §1.1 collects lexical errors and aborts at
the phase boundary, which is where a malformed escape ought to stop a
build.

**R247 supplies the governing principle.** It ruled that the span-regex
fast path should be *unobservable* — taken only when it provably succeeds,
its output indistinguishable from the mode path's. Validating in both
paths is what keeps that true. Validating in neither would also be
consistent; validating in only one would break a property ruled on one
ruling ago. There is one real constraint: `spanLiteral` doubles as the
**probe** that chooses between the two shapes, so it must collect and
report only on commit, or an escape sitting before a `${` is diagnosed
twice — once while looking ahead and again when the mode path walks it.

**Being pinned is not being alive.** All three existing codes were defined,
titled, and checked against §11 by a three-party test, and referenced
nowhere in `oracle/lexer`: `"\q"`, `'\n'`, `"\u{}"`, and `"\u{D800}"` all
lexed clean. A pin over an unraised code reports agreement about a check
that never runs — the same shape as the `go test` cache serving a stale
pass and as a corpus reader silently skipping files, both found earlier in
this same session. The rejected alternative, leaving the codes for a
decoder that does not exist, would have left that state indefinitely.

**One table, two questions.** Validation and decoding read the same five
rows, so the table lives in one place: the lexer asks "is this legal", and
whatever later turns a `STRING_DQ` span into a string value asks "what is
its value". R240 already permits the split — a prefix names the stage that
*defined* a check, not the one that runs it — but no split is needed if
neither phase owns a private copy.

**`L0012` stays for a backslash at end of input.** It competes with
`L0005`, and the wording decides it: there is no following character to
look up, so nothing can be absent from a table row, while §11's `L0012` row
names *"a bare `\`"* as its own example and its condition — a byte that
begins no token in the current mode — is exactly satisfied.

§11 reaches **sixteen** codes. Swept: `lexer.md` §11 (the `L0016` row, the
count, and the `INVALID` paragraph, where `L0016` joins `L0005`/`L0006`/
`L0013` in emitting no token of its own, being inside a well-formed
literal), `string.md` §5.1 (the staged check recorded where the table
lives), `bytes.md` §7 (`\xNN`'s two-digit requirement now has a code).
**Not yet swept, outside the spec**: `oracle/diagnostic` and `oracle/lexer`
— no code was written for this ruling, so the code pin fails until it is,
which is the intended signal. **Not ruled here**: which package holds the
escape table, an implementation question; and `lexer-testing-plan.md` §10's
entry recording this gap is superseded rather than swept, the gap being
what this closes.

**R249 — a raw triple preserves `\r`, so a `'''` value depends on the file's
line endings. Raw means raw.** `"""` and `'''` disagree about CRLF, and the
disagreement is real rather than an oversight: in `"""` a `\r` before the
newline is trailing whitespace, which R246 already strips, so a CRLF
checkout and an LF checkout produce the same string; in `'''` nothing is
stripped but the margin, so the `\r` is content and the two checkouts
produce different values.

**The hazard is stated rather than removed.** Line endings are the least
durable bytes in a repository — `core.autocrlf`, an editor's default, and
whoever happened to clone it — and `'''` is exactly the form reached for
when the bytes matter, so this is where non-durability lands hardest. That
is the same argument R246 used to justify stripping trailing whitespace in
`"""`, and it does not carry across, because the two forms answer different
questions. `"""` is for text that should read the same everywhere; `'''` is
for content whose bytes are the point.

**What `'''` promises is one sentence, and that is its whole value**: every
byte between the delimiters, minus the margin. "Every byte except a `\r`
before a newline" is not one sentence, the exception would be invisible in
the source, and a form that quietly edits its content is not a raw form.
Both rejected alternatives cost exactly that. Normalizing `\r\n` to `\n` in
raw triples breaks the guarantee for one sequence and leaves no way to write
a literal CRLF at all. Treating `\r` before a newline as trivia in *both*
forms is tidier and uniform, but it takes a byte away from the one form
whose purpose is keeping bytes.

So the obligation moves out of the language: a project depending on a `'''`
value pins its line endings in `.gitattributes`, exactly as it would for any
other byte-exact fixture, and `"""` stays the right default for text that
should not vary by checkout. Swept: `string.md`'s multi-line paragraph and
`lexer.md` §4's rule list, both of which now say which form is
checkout-independent and why. The golden `triple-crlf.lex` pins both
behaviours, so a later normalization cannot land silently.

**R250 — the module phases split by job: discovery finds and never judges,
import validation moves after lex and takes the prelude rule with it, and
an assigned import is part of the prelude.** R190 settled the finding half
of the bootstrap and left the judging half thinner. Implementing §1.0
against it surfaced one ambiguity that is a silent miscompilation, and
three placements that were never load-bearing where the spec put them.

**An assigned import is part of the prelude, `export` included.** §5's grid
(R136) has four cells and two of them begin `const`; §4 states the prelude
rule for an `import` *statement*, and §6 calls the assigned form an
*expression* outright. Read literally, discovery stops at `const fs =
import std.filesystem;` as a non-import declaration, drops the edge, and
the module is never lexed — and nothing backstops it, because a
const-import is legal, so the parser has nothing to reject. That is exactly
the divergence R190's soundness rules exist to exclude, reached from the
other side. Ruled: all four cells are the prelude, and `export const fs =
import …;` with them, re-exporting a collected table being ordinary. The
consequence falls on the implementation rather than the rule: the stopping
condition is a parse decision and not a token test, since `const` and
`export` need lookahead to `= import` before discovery knows whether the
prelude has ended.

**Discovery finds; it never judges.** R190 sent cycle *diagnosis* to §1.2
but said nothing about a path resolving to no file — a condition discovery
is the first to meet, having to open the file in order to follow it. Ruled:
discovery raises no diagnostic at all. An unresolvable path is skipped, and
§1.2 reports it from the retained edges. The rationale is the contract:
discovery exists to answer *which files*, and the phase with one product
and no diagnostic surface is the one that stays cheap and stays correct.
Rejected: erroring in discovery, which couples the cheapest phase to the
diagnostic surface and would make any later, more permissive reader fail
valid programs — a commented-out `// import std.experimental` becoming a
build failure. Outside this rule: a file that exists and cannot be read is
an I/O failure, not an import error, and belongs to whoever meets it.

**Import validation runs after lex (§1.2 after §1.1).** The §1 diagram
ordered discover → validation → lex, and nothing required it: lexing needs
the **file set**, validation's only consumer is §1.4's layering, and R190
had already named those two as the separate gating artifacts. The diagram
listed them in section order, which is not the same claim. Ruled: §1.2 runs
after §1.1 and may proceed alongside §1.3, finishing before §1.4. This
narrows §1.2's old "runs while lex and parse proceed": the DAG half still
needs nothing beyond discovery's output and may be computed as early as the
implementation likes, but the phase *reports* after lex, because the
prelude check reads token streams. What the move buys is the next item:
§1.2 then holds every token stream. The cost, accepted: a lexical error
anywhere now suppresses cycle diagnosis, where the old order reported a
cycle despite a typo elsewhere. That is a wash rather than a regression —
under either order the failing phase aborts at its boundary, and one error
class hides the other.

**The prelude rule is enforced in §1.2, superseding R190's placement of it
in §1.3.** The check needs no structure: any `KW_IMPORT` past the prelude
end is invalid, because both violations §4 names — a late top-level import,
and an import inside a function, a block, or a conditional — are errors, so
detection never has to tell them apart. Soundness comes from the reader
rather than from the check: the lexer's mode machine already guarantees
that no `KW_IMPORT` arrives from `// import x` or from `"import x"`. Ruled:
§1.2 raises it, as an `M` code. The rule is the module system's, and codes
are owned by the package that raises them (R240), so leaving enforcement in
the parser would file a module rule under `P`. Rejected: discovery, where
detecting a late import means reading past the prelude — spending the
O(file-head) property that is the prelude rule's own dividend, and spending
it in the one phase that gates everything and parallelizes only by graph
level. R190's licensing sentence is rewritten with the move: the early stop
is licensed by §1.2 catching the violation, not by §1.3. The parser's
grammar still admits an import only in the prelude, so a misplaced one
remains a syntax error — now unreachable in practice, §1.2 having aborted
at the phase boundary first. It stays as a structural invariant, and is not
dead code to be tidied away later.

**Discovery emits a third free byproduct: the prelude-end offset per
file.** It stops there, so it knows it; recording the offset costs nothing,
exactly as retaining the raw edge list cost nothing (R190). It is what
makes §1.2's check a filter over tokens rather than a second scan of the
source.

**What R190 keeps.** Its first soundness rule is untouched and still
load-bearing: discovery is the real lexer in an imports-only mode, never a
second scanner. Nothing here trades that for a cheaper reader, and the
arithmetic is the reason — a naive scan is *slower*, not faster, because it
cannot know where the prelude ends without the same parse, and must
therefore read every byte of every file where the lexer reads a head.

Swept: `compiler.md` §1 (the diagram), §1.0 (the byproduct list, the
no-diagnostics contract, the rewritten licensing sentence), §1.2 (position
in the pipeline, prelude enforcement), §1.3 (the prelude paragraph, now a
backstop); `modules.md` §4 (the prelude covers all four cells of §5's grid)
and §6 (assigned imports are prelude members, `export` among them).

**Not ruled here.** The `M` code's number: the modules error summary that
would allocate it does not exist yet, and a code allocated before there is
a table to pin it against is a code nothing checks — lexer §11 is the
model, and §1.2 has no equivalent. `std.*` resolution: §10 makes `std` a
virtual root and §11 defers the standard library's organization, so what
discovery does with the reserved root while no stdlib tree exists is its
own question. And whether §1.2's concurrency with §1.1 and §1.3 is
exploited or merely permitted.

**R251 — importing the root module is its own error, and three smaller
module rules settled while §1.0 was built.**

**The root module cannot be imported.** modules §3 gives the root the empty
path, but the root's *file* sits in the tree like any other — `app.luna` —
so `import app;` resolves to it and that file acquires a second identity.
modules §3 forbids exactly this, in its own words: paths are root-relative
"so a module's path is the same everywhere it is referenced (no
relative-path ambiguity where the same module could be reached by two
different paths)". A root reachable both as `""` and as `app` is that
ambiguity, arriving through the one module §3 exempted from the naming
rule.

Ruled: an import resolving to the root's file is an error in its own right,
raised by §1.2, which holds the file set and recognizes the condition
exactly.

Rejected, each worse in a different way. **Treating it as an ordinary
import** hands one file two module paths, which modules §7 cannot carry —
provenance is a fixed compile-time fact about where a name came from, and
two paths make it two answers. **Reporting it as a cycle** is what falls
out of the implementation, the edge genuinely closing a loop, but it names
the wrong problem: a cycle report sends the reader hunting for a dependency
to invert when the fix is to stop importing the entry. **Giving the root an
ordinary path** would dissolve the ambiguity by removing the special case,
but the empty path is what keeps module identity project-name-independent
(§3), and that rename-safety is worth more than the uniformity.

**A file whose bytes ingress rejects stays in the file set.** Discovery
cannot read its prelude, so it contributes no edges — but dropping it
altogether means §1.1 never lexes it, and §1.1 is what owns the lexical
codes, so invalid UTF-8 or a leading BOM would be reported by no phase at
all and would then surface at §1.2 as an unresolved import naming a file
that plainly exists. The file set is *the files the program consists of*,
not the files discovery could parse.

**`std.*` edges are not unresolved imports.** modules §10 makes `std` a
virtual root with no tree behind it, and R250 has discovery follow nothing
there, so every `std.*` edge reaches no file **by construction**. §1.2
excludes them before reporting, or importing the standard library would be
a list of errors.

**Every cycle is reported, each with its full path.** compiler §3 has a
phase run to completion and collect, so stopping at the first cycle is the
wrong shape; and §1.2 already owes the path, which constrains the algorithm
to one that produces it rather than one that merely detects a cycle exists.

Swept: `modules.md` §3 (the root is not importable, with the two-paths
argument it already makes); `compiler.md` §1.0 (ingress-rejected files stay
in the set) and §1.2 (the root-import error, the `std` exclusion, every
cycle with its path).

**Not ruled here.** Whether a *consumer* may import a library's root once
packaging exists: modules §11 defers the mounting question entire, and this
rule governs a single compilation. And the error's code, for the reason
R250 gave — there is still no modules error summary to allocate it in.

**R252 — a module path segment may be a keyword.** modules §5 had already
decided this without saying so: "the path never becomes a name", so
`import test.helpers;` binds nothing called `test` and can collide with
nothing. §3 maps a path straight onto directories, and `test/` and `error/`
are among the most ordinary directory names there are — forbidding them
would be a rule nobody expects, enforced by a parse error pointing at a
perfectly reasonable folder.

Ruled: in path position, any keyword token is a segment, `_` included. The
lexer is untouched — it still emits `KW_TEST` — and only the grammar's view
of that one position changes. Luna already settles a token-kind-versus-role
question positionally: R223 leaves `from` unreserved and has the parser
match its spelling in the from-clause. This is the same move in the other
direction.

**The boundary is the braced name list**, whose entries bind, and the
`const NAME` of an assigned import, which binds too. Both stay identifiers.
Without that line this would not be "keywords may appear in paths" but
"keywords are identifiers", which is a different and far larger change.

Rejected: forbidding keyword segments, as Python, Java and Rust do. Their
path segments *are* names — `import os` binds `os` — so a keyword there
genuinely collides. R136 severed that link for Luna, and the objection went
with it.

Two consequences accepted. **Syntax highlighting is wrong**: `error` in a
path renders keyword-coloured, and nothing available fixes it —
`grammar.js` is deliberately lexical, and `cmd/highlight` is a stateless
kind-to-class map by design. Cosmetic, and cheaper than the
context-sensitivity a fix would need. **`import match!.x;` names the
directory `match!`**, which is what a uniform rule admits; enumerating
exceptions would cost more than the absurdity does.

A fence, since §3 alone does not imply it: this rests entirely on §5's "the
path never becomes a name". Any proposal to make a path bind — a
Python-style `import os` — retires this with it.

Swept: `modules.md` §3 (the rule) and §5 (the sentence it depends on, now
marked as load-bearing beyond its own paragraph).

**R253 — the grammar becomes a spec of its own: `specs/build/grammar.md`,
stratified, written over token names, and validated by a spec-literal
parser built before the oracle's.** compiler §1.3 has specified the parse
*phase* since it was written — context-free, lossless CST, error-tolerant,
fully parallel — and there has never been a grammar for it to implement.
The corpus holds exactly one production, lexical-structure §2's `IDENT ::=
…`, and nothing else: no expression grammar, no statement grammar, no
declaration grammar. What stands in for one is associativity.md's two tier
tables, its pointer at match §2.1 for pattern position, and a scatter of
**grammar notes stranded in topic specs** — enum §3's rule that `{` after
`=>` opens a block, so a variant-literal body is parenthesized (R45);
control-flow's postfix modifiers, which never chain; associativity §4's
prefix `&`, accepted uniformly and rejected by semantics; constraints §1's
`where`, which can never appear in a type, that being what lets the
braceless form parse; R252's keyword path segments. Those are decisions
already taken and presently unfindable, and collecting them is the larger
half of the case for the artifact — larger than writing productions nobody
has written yet.

**The file is `specs/build/grammar.md`, and `lexer.md` is its template.**
It is the same job one level up: a spec that collects from every other one,
is authoritative for form, and leaves meaning where it lives. The structure
transfers whole — the productions in one place, the sections keeping their
*notes* rather than a second copy of the rows, an inventory section whose
counts a test asserts, an error summary, a flagged section for the corners,
and a cross-reference-notes section recording the gaps the sweep found.
Rejected: **extending `associativity.md`**, which is a binding table derived
from operators §0, and precedence is one chapter of a grammar rather than
the grammar; and **folding it into compiler §1.3**, which owns the
pipeline, where the language's shape does not belong. The name is
`grammar.md` and not `parser.md` because §1.3 already owns the component —
and the asymmetry with `lexer.md`, which is named for its component and
carries modes and positions, is deliberate: the parser's implementation
surface (recovery points, CST node shapes, trivia attachment) stays with
compiler §1.3, tooling §2, and `driver.md`.

**Authority: `grammar.md` owns form, the topic specs own meaning.** The
lexer's model exactly — keywords.md is the keyword authority and lexer.md
is the authority for how those words tokenize. So match.md stays
authoritative for what a pattern means and `grammar.md` owns the
production; each production cites its source spec, and each topic spec
keeps its examples and gains a `grammar §n` cross-reference. Where prose
and grammar disagree, the grammar is the shape and the disagreement is a
ruling and a sweep. That is where the artifact earns its cost, not a side
effect of paying it.

**Terminals are lexer §0 token names, never spellings**: `KW_MATCH LBRACE`,
not `match {`. This is what makes the two specs compose, and it buys a
day-one mechanical pin of the kind lexer-testing-plan §1 already runs on
the token table — every terminal is a real constant, checked both ways.
R252 gets one free: `PathSegment` admits every keyword token, so a
`Keyword` nonterminal enumerates §0's keyword category and a count against
§10's **49** catches a dropped row. The metasyntax is `::=`, following
lexical-structure §2 rather than introducing a second notation beside the
corpus's one existing production. And the consequence that is easiest to
miss: **a string literal is not a terminal.** Since R236 and R239 the lexer
emits `INTERP_OPEN`, `INTERP_IDENT`, `DOLLAR_TEXT` and content runs, so
interpolation — and the command and regex literals with it — has
productions over sub-tokens. That is a section of the grammar, not a row in
it.

**Precedence is stratified: thirteen tiers, thirteen nonterminals.** The
deciding argument is not tidiness but the **non-associative tiers** — 5
(range), 6 (comparison) and 7 (equality) are `none`, so `a..b..c`, `a < b <
c` and `a == b == c` are errors that today are prose and under
stratification are the production shape. That is R242's direction, a tested
property converted into a structural one, applied to the parser. Rejected:
a flat `Expr ::= Expr BinOp Expr` with associativity §1 carried alongside
as a disambiguation rule, which is what most language specifications do and
is markedly cheaper to write — but it makes *is this grammar ambiguous* an
unanswerable question, and the validation ruled below depends on that
question having an answer. `associativity.md` stays the reader-facing
summary of the same facts; `grammar.md` carries the mechanical form.

**Three grammars, and a fourth category that is not one.** Expression /
statement, type, and pattern — the split the corpus already makes
(associativity §1, §2, and its pointer at match §2.1) — each its own
section. Set apart from all three: the forms whose interior is a **closed
sub-grammar** rather than an expression — `apply P(...)`'s initializer list
(R158, "never an expression"), the `use (...)` clause in both its positions
(R112), the `name:` head of a named argument, decided at one token, and
`fn`'s fixed header order (R45). Naming them as a category is what stops an
expressions-everywhere grammar from swallowing them.

**The grammar is permissive by rule: a restriction belongs in it only when
it is decidable with no symbol knowledge.** associativity §4 already
establishes the principle for one case — the parser accepts prefix `&`
uniformly and semantic analysis rejects non-argument uses, "keeping the
grammar regular and the diagnostic precise". Generalized, stated, and
carrying its list: prefix `&` anywhere; an `import` outside the prelude,
structurally admitted with §1.2 having aborted first (R250); `get` and
`set` as ordinary identifiers recognized positionally (R232); `{Enum.variant}`
qualification. Unstated, the rule does not survive contact with readers:
every later hand pushes one more semantic check into the CFG.

**A spec-literal parser is built, and built before the oracle's.** This
reverses lexer-testing-plan §7 — and it reverses it for §7's own stated
reason. There, transcription could reach only what RE2 expresses, roughly
550 of the lexer's ~1,600 lines, and *every* bug found while building the
lexer lived in the half it could not reach: the mode stack, the margins,
the closer lookahead, the escapes. A parser's entire job **is** the CFG, so
a transcription reaches all of it. Three things follow that nothing else in
the plan provides. **Ambiguity is detected** over the corpus rather than
asserted — associativity §4's LR(1) claim currently has nothing behind it.
**The grammar is validated before the recursive-descent parser exists**, so
that parser has a spec to be differential-tested against instead of being
the definition of what it implements. And it delivers the **parse gate**,
which lexer-testing-plan §9 already names as the strong one: a lexing gate
is permissive by construction — `pub`, `caps.io`, `use (&io)` and `!T` all
lex clean — where a parse gate over the 436 corpus blocks is the
corpus-wide retired-spelling audit no gate performs today. The cost is a
third artifact to keep in step, and the mitigation is the second difference
from §7's case: it is generated **from** the spec's own productions rather
than maintained beside them, so it cannot drift by construction. Order:
sweep, then `grammar.md`, then the spec-literal parser over all 436 blocks,
then the oracle's recursive-descent parser, differential against it.

**`P` codes land with the grammar, not after it.** compiler §3.1 assigns
`P` to §1.3 and names lexer §11 the worked example. R250 and R251 each had
to defer their `M` code for one reason — there was no summary table to
allocate it in — and lexer-testing-plan §0 records that the code table is
what made the lexer's error tests writable at all. `grammar.md` carries its
error summary from its first version rather than acquiring one later.

**Not ruled here.** The **fragment convention**: lexer-testing-plan §10
counted 31 labeled blocks using `...` as an elision, which lex cleanly
(`...` is `SPREAD`) and will never parse, so the parse gate needs a second
label separating complete programs from fragments. It falls due when the
gate lands, and its shape — a second fence label, a per-block marker, a
directory — has no evidence behind it yet. The **grammar class as a
claim**: associativity §4 says LR(1), and this ruling neither confirms nor
retires it, because the spec-literal parser is what will answer it. A
general parser is chosen for that reason — so the grammar is not shaped by
a generator's limits before anyone knows what the grammar is. And the
**exact metasyntax and extraction mechanism** (by fence label or by
section), which are mechanical and settle when the file is written.

**Swept: nothing yet, deliberately.** The artifact this ruling governs does
not exist, and an index row pointing at an absent file is precisely the
drift this process exists to prevent. Three sites land *with* `grammar.md`
and are named here so they are not missed: `specs/index.md` (a row under
"Modules, tooling & implementation", beside `lexer.md`); `associativity.md`
§1–§2 (a cross-reference naming `grammar.md` as the mechanical form and
itself as the summary, and §4's LR(1) sentence marked as pending the
check); and `compiler.md` §1.3 (a pointer to the grammar, the phase
description otherwise unchanged).

**R254 — the grammar sweep's findings: the conditional operator exists and
was specified nowhere, and four places where the corpus contradicted
itself.** R253's sweep read every section header of all 96 specs and all 436
`luna` blocks end to end. Five things it found are ruled here, because a
grammar cannot be written over a corpus that disagrees with itself about the
function literal.

**The conditional `c ? a : b` exists, tier 11, non-chainable.** It was
specified in no table and used at four sites — `std/json.md` §2 inside a
`luna` block, `secret.md` §5.1, `internals/…-tables.md` §2, and `type.md`
§4, where the inference claim `var u = cond() ? 5 : 5.0` infers `int |
double` *rests* on it. Meanwhile lexer §5 listed it among the forms Luna
does **not** have, beside `===` and the bitwise operators. Nothing caught
this because `QUESTION` and `COLON` are both ordinary tokens: the absent
form lexed perfectly at every site that used it. Ruled: it exists, and the
lexer needs nothing — like `&`, `!` and `@`, the `?` is resolved by
position, expression position being the conditional and declaration
position the optional marker (`let n?: T`, `name?: T = null`, a proto
member's `name[?]:`), with `T?` belonging to the type grammar. It takes
associativity **tier 11**, which the coalescing spec had already fixed by
writing that the coalescers sit "just above the ternary" — a sentence that
referred to a tier that did not exist, and is true for the first time now.

**Non-chainable** is the one part of this the sweep decided rather than
recovered, and the argument is the one that retired `===` and `|>`: match
§6's open-ended form already **is** the multi-way conditional expression, so
`a ? b : c ? d : e` would be a second spelling for one mechanism. Luna
already answers `none` at tiers 5, 6 and 7 wherever a chain has another
spelling, and this is that rule's fourth application. Rejected:
right-associative chaining, which is what every other language with the
operator does and what a reader coming from one will try — the cost is real
and is a parse error rather than a silent misreading, and `match` is one
line away. Nesting by parentheses works in either arm. The tier number is
the slot R146 vacated retiring the pipeline `|>`; that retirement stands,
recorded now in associativity §4 rather than as a table row, and tier-12
citations are unaffected either way.

**`??` and `???` are right-associative and mix freely.** associativity §1
tier 10 and optional-access-and-coalescing's Rulings section contradicted
each other on **both** counts — right versus left, and mixes-freely versus
parentheses-required — while associativity §4 claimed nothing was open.
Ruled: associativity §1 is authoritative, being the file whose whole job is
the binding table; the coalescing spec's paragraph is corrected. `a ?? b ??
c` is `a ?? (b ?? c)`, the fallback of the fallback, which is also the
reading that makes the chain mean what it looks like.

**An error declaration takes `const`, like every other declaration.** All
**20** sites in the corpus wrote `myError = error { … };` and `export
ioError = error { … };` with no binding keyword, across `errors.md` (3),
`io-errors.md` (16) and `exec.md` (1) — and **zero** wrote the form with
one. What decides it is errors §3's own two sentences: an error is bound
"the same way a protocol is defined with `proto`", and "an error definition
binds like any value". Both are true and neither survives the spelling the
section then demonstrates — every one of the 13 `proto` sites writes `const
NAME = proto {…}` (R126), and a value that binds like any value takes a
binding keyword like any value. The `export` form settles it independently:
`export` applies to a declaration, and `export ioError = …` is an
assignment, which modules §1 does not admit.

**Error fields are `;`-separated**, as a `proto` block's members are.
`errors.md` used `;` and `io-errors.md` and `io.md` used `,`; the two forms
described the same construct. `;` wins because the error body is a
declaration list, not a literal — the same reason proto members carry it —
and because enum variants already own the comma-separated reading.

**The `fn` arrow is mandatory, and a block body is an expression that
carries no terminator of its own.** functions §3 (R45) states the arrow is
mandatory and rests its LL(1) claim on it: `fn` commits the production and
each junction is decided by its next token (`use`, `:`, `=>`). **13** sites
wrote `fn (…) [use (…)] [: T] { … }` with no arrow — including *every*
generator example in the corpus (`fn (): stream {`, three sites) — which
would have made `{` a fourth junction token and cost R45 the property it
was claiming. Ruled: R45 stands and the 13 sites are corrected. Both bodies
are **expressions**: `=> expr` and `=> { … }` alike, the block form being
multi-statement rather than a different kind of thing. A block is
`LBRACE Statement* RBRACE` and nothing more — the `;` in `const f = fn ()
=> { … };` belongs to the **declaration**, which is why the same literal
takes none in expression position (`each(xs, fn (x) => { g(x); })`) or as a
match arm's body. Rejected: a trailing semicolon-less expression as the
block's value, Rust-style — `return` is how a Luna block yields one, every
corpus example writes it, and the alternative would add a production the
language has never used.

**Corpus hygiene, swept with the above.** Three `import` statements in
modules §5's block were unterminated, two lines below that section's own
grid showing them terminated. And five blocks fenced ` ```luna ` were not
Luna in any form — a set-builder expression (build-cache §1), an algorithm
sketch in paren-less pseudo-Go (`internals/…-strings.md` §6), a line of
JSON output (json §2), an ordering diagram (double §2.2), and a list of
bare type names (numeric-tower §1.4) — now fenced as `text` and `json`. The
corpus is **431** `luna` blocks after the retagging.

**Not ruled here.** The **fragment convention** (R253's open item), which
the sweep resized: lexer-testing-plan §10 counted 31 elision blocks, and the
real picture is four-valued, not two — 59 elision lines, **110 blocks whose
content is the `fn name(params): T` signature *notation*** rather than
Luna, the not-Luna class now retagged, and a long tail of blocks that are
expressions rather than programs (`@5`, `x is int`, `` `grep -n foo` ``).
The signature notation itself needs no ruling — iterable-functions §1.6
already calls it notation and functions §1 makes every function a lambda
bound to a variable — but it needs a *label*, and one site uses it with a
body (`enum.md` §3.2) and one writes `export fn` (json §2), which are drift
against a notation rather than a second declaration form. Recorded so the
gate's first run is not a surprise.

Swept: `associativity.md` §1 (tier 11, replacing R146's tombstone row) and
§4 (the conditional, and the pipeline retirement relocated);
`lexer.md` §5 (the no-ternary claim struck, `:`'s roles extended);
`optional-access-and-coalescing.md` Rulings (associativity and mixing);
`errors.md` §3 (the `const`, the `;` rule, the two claims that decide both)
and §4/§5 (two declarations), §5.1 (a prose `fn`);
`io-errors.md` §1–§2 (17 declarations, and the field separator);
`io.md` §2 (a prose `ioError` shape) and §1 (a `fn` arrow);
`exec.md` §4 (one declaration);
`capabilities.md` §3.1, §4, §7 (five `fn` arrows, one missing `const`);
`stream.md` §1, §1.5, §8 and `stream-api.md` §1 (six `fn` arrows);
`modules.md` §5 (three terminators);
`incremental-compilation-build-cache.md` §1, `internals/internal-representation-of-strings.md` §6,
`json.md` §2, `double.md` §2.2, `numeric-tower.md` §1.4 (fence labels).

**R255 — Luna has no prototypes: the corpus's two signature notations were
mistakes, and every catalogue entry becomes a real declaration.**
Superseding R254's "not ruled here", which expected the notations to need a
*label*. They needed deleting.

The corpus described an export's signature two ways, neither executable:

```
fn has(tab: table, key: any): bool                              // A: 174 lines
export const exists = fn (p: path) use (filesystem): bool;      // B: 111 lines
```

**A has no production at all** — there is no named-function declaration form
in Luna, functions being lambdas bound to variables (functions §1) — so it
fails loudly wherever it is read. **B is the dangerous one**, and it is what
forces this ruling rather than a label. With a `use` clause it does not
parse, capabilities being deliberately absent from the type grammar
(functions §3). *Without* one it parses **clean and means something else**:
`fn (params): T` is a type expression (associativity §2 tier 5) and types
are first-class values (`const number: type = int | double;`, type §2), so
`export const sqrt = fn (d: double): double;` binds `sqrt` to a **type
value** rather than declaring a function. A parse gate passes math.md's
entire export list while every line of it means the wrong thing — the exact
failure R253's validation argument exists to catch, and the one a labelling
convention could never have caught, because labelling only decides whether
the gate *looks*.

Ruled: **there are no function prototypes in Luna, and no value prototypes
either.** A catalogue entry is an ordinary declaration binding a `fn`
literal, with an empty body:

```luna
const has = fn (tab: table, key: any): bool => {};
export const exists = fn (p: path) use (filesystem): bool => {};
```

The `=>` is mandatory (R45, R254) — the arrow is what makes the right side a
literal instead of a type, which is precisely the distinction B lost. The
body is `{}` because the catalogue specifies a *signature* and the prose
specifies the behaviour.

**The cost, accepted and named.** `=> {}` returns `undefined` where the
signature says `bool`, so 289 declarations now carry a body that contradicts
their return type. This is invisible to a parse gate and fatal to any
semantic gate over the corpus — recorded here so that gate's authors meet it
as a known quantity rather than 289 surprises. Rejected: `=> die('spec')`,
which type-checks by way of `never` (never §1) and would have been sound,
but reads as noise repeated 289 times in a reference catalogue where the
reader wants the signature and nothing else.

**Three value prototypes are left standing, deliberately, because fixing
them means inventing API.** `io.md` §2.1's `export const stdin: file;` and
its two siblings, and `datetime.md` §2's `export const utc = /* the fixed
UTC timezone value */;`. Each declares that an export exists with a type and
supplies no value a program could write — the same defect one level over,
and the honest fixes (`stdHandle(0)`, `offset(seconds(0))`) either invent a
function or change what the spec claims the value *is*. They are the
remaining unparsable declarations in the corpus and they need an owner's
decision, not a sweep's.

Also recorded, since the grammar will meet it: an entry whose result is
itself a function type now reads `const toJson = comptime fn (ct: comptype):
fn (any): json => {};`. The inner `fn (any): json` is a **type**, and the
`=>` binds to the outer literal — deterministic, because a `fn` type carries
no arrow and `=>` cannot extend a type (match §2.1's terminator rule), but
it is the corpus's densest collision between the type grammar's tier 5 and
the expression grammar's function literal.

Swept: `iterable-functions.md` §1.6 (the notation's charter, rewritten) and
§2 (47 entries); `string-api.md` (45), `indexable-functions.md` (17),
`math.md` (24), `datetime.md` (19), `time.md` (15), `filesystem.md` (15),
`io.md` (14), `introspection.md` (14), `random.md` (9), `double.md` (8),
`command.md` (7), `binary.md` (6), `int.md` (6), `net.md` (6), `bytes.md`
(5), `functions.md` (5, including §3.1's two entries whose *return type* was
an elided `...`, now written without an annotation), `secret.md` (4),
`complex.md` (4), `stream-api.md` (4), `channels.md` (3), `rational.md` (3),
`errors.md` (2), `enum.md` (2), `exec.md` (2), `json.md` (2), `regex.md`
(2), and one each in `csv.md`, `decimal.md`, `process.md`, `protocols.md`,
`serialization.md`, `spread.md`, `stringBuilder.md`, `xml.md`, `yaml.md`.
Prose mentions of notation A retired at three sites: `channels.md` §5,
`errors.md` §2.2, `incremental-compilation-build-cache.md` §1.3.

*(Sweep amendment, found while sizing R253's fragment convention: four sites
wrote the signature with **no `fn` at all** — `awaitAny(...ps: promise):
[int, any]!` and the three timeout builtins, `concurrency.md` §5.1 — and the
sweep's pattern keyed on `fn NAME(`, so it passed over them. Now declarations
like the rest. The record is corrected rather than superseded: the ruling
stands as written and only its site list was short, which is the partial
application this process exists to catch, caught here by a different query
rather than by the same one run twice.)*

**R256 — a type expression reaches value position only under a `: type`
annotation, which is what makes it parse.** R255 left a question standing:
why did `const sqrt = fn (d: double): double;` bind a *type* instead of
failing, and what stops the next such trap. Chasing it found that `fn` was
never the special case — it was the only type head that failed **quietly**.

**No type expression has an expression production.** The expression tiers
have no infix `|` (only `||`), no infix `&` (only prefix `&x` and `&&`), and
no postfix `?` or `!` (associativity §1). So `int | double`, `string?` and
`@P & @Q` are not expressions, and `const number: type = int | double;` —
type §2's own headline form, written that way at every site in the corpus —
had **no grammar at all**. Every type value except one fails loudly in value
position today. `fn (params): T` is the exception, because it is the single
type-grammar form that also begins an expression form, so it produced a
tree: the wrong one, silently.

Ruled: **value position is the expression grammar, and a type expression
enters it only through a `: type` annotation**, which puts the right-hand
side in type position. The parser decides at the annotation, one token, before
it reaches the `=` — keying on the *spelling* `type` in one position, the
move R223 already makes for `from` in a from-clause and R232 for `get` /
`set` in proto member heads. This is not a new restriction invented to patch
`fn`; it is the rule that was always required for any type value to parse,
and which the corpus has silently obeyed everywhere.

**What is untouched**: forms that already are expressions — a bare name,
`@x`, `declared x`, `comptype x`. `export const file = @fileDescriptor;`
(std.io §2) stays legal exactly as written, `@` being a prefix operator
whose result is an ordinary value; type §5 leans on that and continues to.

**What it buys beyond closing the trap.** R45's LL(1) sentence becomes true
as written: `fn` in expression position can only begin a literal, so `fn`
really does commit the production and each junction really is one token.
Without the rule the literal and the type share a prefix to the `=>`, `fn`
commits nothing, and the grammar needs left-factoring to stay LL(1) — which
would work, and would still leave the silent tree. It also settles a second
ambiguity before it was reached: if table-literal keys are arbitrary
expressions, `[fn (int): string => x]` is otherwise ambiguous between a
one-element table holding a literal and a one-entry table keyed by a `fn`
*type*. Expression position is now always the literal.

**The cost, accepted.** A type expression cannot be a bare **call
argument**: `isSubtype(x, int | double)` has no annotation to key on, and
inferring one from the callee's parameter type is symbol knowledge, which
compiler §1.3 denies the parser. Name the type first. Passing an
already-named type is unaffected, and is what the catalogue does throughout,
so the idiom this costs is one the corpus never used. Rejected: **inferring
type position from the annotation's resolved kind**, which is the same
symbol knowledge one step removed; and **parenthesizing `fn` types in value
position** (`const t = (fn (double): double);`), which was the first fix
considered and fails on its own terms — the inside of a parenthesized
expression is still expression position, and it does nothing for `int |
double`, leaving the general case unparsable while patching one head.

Swept: `type.md` §2 (the rule, its rationale, the `fn` case, and the
call-argument consequence) and §1.1 (`const p = int | table` → `const p:
type = int | table`, the corpus's one violation, in prose);
`associativity.md` §2 (where type position is entered — the four places, and
what that means for `fn`); `functions.md` §3 (what licenses R45's
first commitment).

**Not ruled here.** Whether a **type-quotation form** is ever wanted for the
call-argument case. Naming the type first is the answer for now, and a
one-idiom cost does not justify new syntax before anyone has missed it.

**R257 — a module's top level holds declarations only; the grammar admits a
statement there and semantic analysis rejects it.** The question surfaced
from R253's fragment convention: 139 of the corpus's 431 `luna` blocks put a
statement at column 0, and whether those are programs or fragments turned
out to rest on something the spec had never said either way. modules §1 and
§4 and compiler §7.4 all say "top-level **declarations**" without ever
ruling out anything else, while the language's headline promise is that a
file runs directly like a script.

**The grammar admits it**, which is the half that matters for R253. This is
the third instance of a split the corpus already makes twice: a misplaced
`import` is admitted structurally and rejected by §1.2 (R250), and a
non-argument prefix `&` is "accepted uniformly" by the parser and rejected
by semantic analysis, "keeping the grammar regular and the diagnostic
precise" (associativity §4). The dividend is immediate — every one of the
431 blocks parses from one start symbol, so R253's label set collapses from
four classes to three, and no statement-sequence start symbol is needed.

**Semantic analysis rejects it**, and capabilities §7 is what forces the
shape of the answer. `main`'s `use` clause is "a complete, machine-checked
upper bound on the whole program's authority" — a reviewer reads the
program's entire permission surface off one line. Top-level code runs
outside `main` and has no `fn` header to carry a `use` clause, so either its
grant is **∅** or §7's guarantee is false. Given ∅, a top-level statement
can express almost nothing: no effect is reachable, so all that remains is
mutating an already-declared top-level binding, and `_ = expr` is a
statement too. The feature costs a rule and buys an idiom nobody has
written — every complete program in the corpus, `index.md`'s taste and all
four `examples/`, is imports plus `const` and nothing else.

Rejected, each on its own grounds. **Admitting it under the ∅ grant** keeps
§7 intact but delivers the paragraph above: a scripting affordance that
cannot print. **A top-level `use` directive** would make init authority
explicit and preserve §7's read-it-off-the-top property, but it is new
surface for one narrow case and needs its own rule for non-root modules.
**A script body replacing `main`** is that proposal wearing different
clothes, and it additionally collides with root discovery — modules §3
finds the project root *by* the `main` file, so a root with no `main` has no
root.

**Every module's top level, not only the entry's.** A file is a module (§1);
a rule about what a module contains should not ask which one. Initialization
is unaffected and still means what compiler §7.4 says: initializer
expressions evaluate in dependency order, and now provably run no statements.

**The code is an `S`, and its number is deferred.** This was first written
as `M0006` and is corrected here before it could set a precedent. The
argument for `M` was R240's "a prefix records where a check was *defined*,
not where it lives" — but that sentence is scoped to **migration**, its own
clause saying so: *"when a check migrates to an earlier phase, as checks do,
it keeps its original code."* It governs a check that already has a prefix;
it licenses nothing about allocating a new one. Initial allocation is
compiler §3.1's table, which scopes `M` to "§1.0 discovery, §1.2 import
validation" — both phases that hold token streams, neither able to tell a
declaration from a statement. A check born in §1.4 is an `S`.

Which *spec* owns a rule and which *stage* owns its code are separate
questions, and conflating them is what produced the error: modules §1 states
this rule and keeps it, exactly as keywords.md owns the keyword set while
lexer §11 owns the `L` codes. The number waits on a semantic error summary,
which does not exist — the same deferral R250 and R251 took for `M` before
§12 was written, on the same reasoning: a code allocated before there is a
table to pin it against is a code nothing checks. modules §12 gains a note
saying where the rule's code went, so the gap is not refilled by mistake.

**Corpus impact: none that is real.** No complete program in the corpus has
a top-level statement. The 139 blocks that do are illustrative snippets —
`myTable.name = 'Lucas';`, `['name' => n] = person;` — and most were already
not modules, naming bindings that no surrounding code declares. Nothing
checks them today and nothing is planned to: the gate R253 commissions is a
**parse** gate, and all 139 parse.

A fence, since the motivation will recur: if a script form is ever wanted,
this is the ruling it retires, and it must answer capabilities §7 — not by
weakening the upper bound, but by giving init an authority the reader can
see as easily as `main`'s one line.

Swept: `modules.md` §1 (the rule, the grammar/semantics split, and the
deferred `S` code), §12 (a note that this rule's code is a semantic one and
why, so the row is not added here later); `capabilities.md` §7 (why the
upper bound is total — nothing executes outside `main` that could hold
authority, with initializers' ∅ grant named alongside §8's comptime floor).

**R258 — the fragment convention, settled by deleting it: every ` ```luna `
block is a complete Luna file, and the label set is one label.** R253 left
this open and expected three or four classes; R257 removed one of them by
admitting top-level statements. This closes it by converting the rest rather
than labelling them.

**What was actually there**, once measured rather than estimated. Of 431
blocks: **36** contained an elision hole, not the 6 a first count found —
the first count looked for a lone `...` line and missed the far commoner
inline `{ ... }`. And **~32** were bare expressions with no terminator
(`x is int`, `@5`, `` `grep -n foo` ``), which parse perfectly as
expressions and not at all as files.

**Holes become the empty forms**, and no code was invented to fill them:
`{ ... }` is `{}`, `=> ...` is `=> {}`, `fn (...)` is `fn ()`, and a lone
`...` is deleted. This is the spelling R255 already chose for an elided body
across 289 signatures, so the corpus gains no new convention — the same
`{}` means the same thing in both places, *the body is not what this block
is about*. Rejected: inventing plausible bodies (`try { risky(); } catch (e)
{ handle(e); }`), which puts fictional names in the spec to satisfy a
parser.

**Bare expressions become discard statements**, `_ = expr;` — the form
wildcard §2 exists for, and required here rather than optional, since an
unused return value is a compile error and only a **void** call is exempt
(undefined §4.1). Three sites read better as bindings and got them:
wildcard §3's partial applications bind (`let add5 = add(5, _);`), which is
what the surrounding prose was already describing. Module-level unused
bindings are legal, so this is available at all — variables §4.1 scopes the
unused-binding error to **locals**, and that exemption is what makes the
choice free.

**Two blocks needed more than a wrapper**, and both are worth recording
because R256 caused one of them. type §3's `number == (int | double)` cannot
be an expression at all now: a parenthesized type is still expression
position, so the comparison is rewritten over two `: type` bindings.
And functions §3's `fn (params) : result` is a **schematic** — `params` and
`result` are metavariables, not code — so it is fenced `text`, joining
R254's five. That is the whole of the residual `text` class: schematics and
non-Luna, never merely-incomplete Luna.

**The result is one rule with no exceptions**: every ` ```luna ` block is a
complete file, ` ```text ` is for what is not Luna, and the gate needs no
label vocabulary, no second start symbol, and no per-block skip list. The
alternative — a third fence, ` ```lunaexpr ` — was rejected on a cost the
tooling makes concrete: fence recognition is duplicated in
`internal/spec/corpus.go` and `internal/highlight/markdown.go`, which
carries the comment *"Fence recognition matches internal/spec exactly"*, so
a second label doubles a lockstep obligation permanently for 8% of blocks.
Conversion pays once; a label recurs at every future reader, and every
future gate — semantic, eval — would have to be taught it again.

Swept, 34 files: the hole fill in `capabilities.md`, `protocols.md`,
`errors.md`, `stringBuilder.md`, `range.md`, `modules.md`, `match.md`,
`conversion.md`, `attributes.md`, `functions.md`, `stream.md`,
`stream-api.md`, `secret.md`, `bool.md`, `equality.md`, `as.md`,
`operators.md`, `await.md`, `type.md`, `undefined.md`; the discard wrapping
in `is.md`, `command.md`, `int.md`, `numeric-tower.md`, `double.md`,
`tables.md`, `spread.md`, `tests.md`, `introspection.md`, `datetime.md`,
`regex.md`, `bool.md`, `wildcard.md`, `protocols.md`, `type.md`. Comment
columns were re-flowed per block where the wrapping pushed them out of true.
The corpus is **430** `luna` blocks and one `text` block more than before.


**R259 — the value prototypes: `utc` is derived, the standard handles are
described rather than declared, and the gap between them is named.** R255
ruled that Luna has no prototypes and left four declarations standing that
had a type and no initializer — the last unparsable declarations in the
corpus. They turned out to be two different things.

**`utc` was never a prototype; it is a derivation nobody had written.** UTC
*is* +00:00 — no rules, no DST, always zero — so it needs no origin of its
own: `export const utc = offset(seconds(0));`. `offset` is pure, total and
`use`-free, so the initializer is comptime-eligible and legal under R257's
empty grant, which is what lets `utc` go on serving as the default argument
it is used as throughout datetime. The one thing this decides rather than
discovers is rendering: the zero offset's `id` is **`"UTC"`**, not
`"+00:00"`, which is what the §2 examples already assumed. Rejected: a
distinguished UTC zone beside the offset, which would give one value two
origins and put a hidden special case inside a function documented as "a
frozen number with no rules."

**The three standard handles cannot be written, and the reason is worth
recording.** `stdin`, `stdout` and `stderr` are `@fileDescriptor` values
the runtime supplies. There is no literal for a protocol refinement, no pure
expression yields a descriptor, and the effectful route closed with R257 —
module initialization runs under the empty grant, so `= openFile(…)` is not
available. They must also stay *values* rather than becoming calls, because
`println(line, fd: file = stdout)` uses them as default arguments, and a
`stdout()` default would demand `io` wherever the default is evaluated.
Ruled: the block is fenced `text` and says in prose that the runtime
supplies them.

**Why that is a notation gap and not a language gap**, which is the correction
this ruling exists to make. The *functions* beside them are equally
runtime-supplied — FFI is deferred (capabilities §9), so no Luna source
reaches a syscall, and every effectful `=> {}` in std is a placeholder for a
native implementation. The asymmetry is only that Luna can **spell** the
function placeholder with the whole contract intact — name, parameters,
result — and cannot spell the value one, an initializer being the entire
content of a value declaration. Nothing about the handles' semantics is in
doubt.

Rejected, and the second one is why this is written down. **A
runtime-provided declaration form** — new syntax meaning "the runtime
supplies this" — buys three sites and adds language surface to make a
documentation block parse; the function next to it is equally fictional and
already accepted. **The write-once optional** (`let stdout?: file = null;`,
variables §1.2) parses, and fails on semantics rather than taste: it types
the handles `file | null`, which no `fd: file` default accepts, so every use
site narrows forever; it forces `let`, discarding the `const` that §2.1's
own cross-task-sharing argument rests on; and it still does not express the
runtime's write, which no Luna statement can perform under R257. A `text`
fence is wrong about the container; that would be wrong about the language,
and the container is the cheaper error. **Inventing a constructor**
(`stdHandle(0)`) puts fiction in the spec to satisfy a parser, which R258
already refused.

**Not ruled here.** Whether the standard library's native boundary wants a
notation at all. It is invisible today because `=> {}` covers the function
case and prose covers this one, and it becomes a real question when FFI
lands (capabilities §9, deferred) or when std is written in Luna rather than
provided by the oracle in Go (R241). Recorded so that decision is taken on
its own merits and not inferred from a fence label.

Swept: `datetime.md` §2 (the derivation, the `"UTC"` rendering, the
`std.time` seam that `seconds` crosses); `io.md` §2.1 (the fence and the
runtime-supplied paragraph). The corpus is **429** `luna` blocks and two
`text` blocks more than R258 left it, and no declaration in it now lacks an
initializer.

**R260 — `specs/build/grammar.md` exists.** R253 fixed its shape and R254–R259
cleared what stood in its way; this is the file, and R253's three deferred
sweep sites land with it.

**What it is.** 117 nonterminals in nine groups, over lexer §0's token names
as terminals, `::=` after lexical-structure §2. The expression grammar is
stratified — thirteen tiers, thirteen nonterminals, loosest first — so the
non-associative tiers (range, comparison, equality, conditional) reject
`a < b < c` and `a ? b : c ? d : e` by production shape rather than by a
check. The type and pattern grammars are separate sections, as
associativity §2 and match §2.1 always had them, and a fifth category is
named outright: the **closed sub-grammars**, whose interiors are not
expressions — `apply`'s initializer list, the `use` clause, the named-argument
head, the declaration bodies, and the enum payload shape.

**Every terminal is real and every nonterminal resolves**, checked
mechanically rather than by eye: no production names a token absent from
lexer §0; each nonterminal is defined exactly once; `File` is the only one
appearing on no right-hand side, a second such being dead grammar; and the
`Keyword` class enumerates exactly lexer §10's **49**, which is the pin that
catches a keyword added to the lexer and forgotten in the one position
R252 lets keywords appear.

**Writing it found seven things**, which is the return R253 predicted from
converting prose into productions. Six were fixed in place and are recorded
in the file's cross-reference notes: the type grammar's **missing grouping
production** (fixed as associativity §2 tier 0, a form the corpus used and
tier 5's own note instructed); `is` / `as` taking a whole `Type`, which is
why `v is int | string` needs no parentheses; the **prelude being two
productions rather than a filter**, which is what makes a misplaced import
fail to derive as compiler §1.3 asserts; **`error` missing from `Primary`**
in the first draft, a token with three roles that is easy to enumerate as
two, caught by tracing `throw error('wrong count')`; the **enum payload
shape**, which needed a production scoped to `VariantDecl` because putting a
bracketed form in `Type` would have granted shape types language-wide and
undone `shape-type.md`'s deferral by accident; and the corpus's **one
bracketed type**, `awaitAny`'s `[int, any]!` (concurrency §5.1), which is
that same non-existent form used in earnest — corrected to `list!` with the
pair named in the comment, matching how channels §1 already spells the
identical shape of value. That the corpus held one legal bracketed form and
one illegal one, indistinguishable by eye, is the argument for productions
in miniature.

**The seventh is open and is flagged in the file rather than decided here.**
**`moduleof` is specified as an operator and exists as no token.** modules
§7.1 and the types overview both call it "a unary, compile-time prefix
operator (not a function)" — the exact sibling of `declared`, which is
`KW_DECLARED` — yet it appears in **neither** keywords.md §3, lexer §0, nor
operators.md §0, "the master catalogue of every operator". So `moduleof
parse` lexes as `IDENT IDENT` and derives nothing. The grammar carries it
provisionally as the spelling-match `IDENT("moduleof")`, that being the only
form using terminals that exist, and the flag says plainly that this is not
a recommendation. The three candidates — a fiftieth keyword (moving lexer
§10's counts and the pinned inventory), a positional spelling-match like
`from` (R223), or a predeclared comptime function taking parentheses — differ
in language surface, not just notation, so this is a ruling of its own.

**`P` codes: the table lands, the numbers do not.** grammar §11 is the
summary the first syntax code will be allocated in. None is allocated now,
on R250's and R251's rule: a code allocated before there is an implementation
to raise it and a test to pin it is a code nothing checks. The point of
landing the table with the file is that the first `P` code has a home — which
is exactly what those two rulings lacked when they had to defer their `M`
codes, and what R257 lacked again for its `S` code.

**Not ruled here.** The **LR(1) claim**: associativity §4 asserted it, this
ruling neither confirms nor retires it, and the sentence there is now marked
unverified with a pointer to where it will be tested. grammar §11 records
the one junction already known to need two tokens — `KW_EXPORT? KW_CONST
IDENT ASSIGN` must see whether `KW_IMPORT` follows — which R250 predicted in
as many words. R253 commissions the spec-literal parser that answers the
general question, and it is the next artifact.

Swept: `specs/index.md` (the row, under "Modules, tooling & implementation",
after `lexer.md` so the pair reads tokens-then-productions);
`associativity.md` (the header, naming this file the mechanical form and
itself the readable one — neither superseding the other, a tier's rationale
here and its derivation there — and §4's LR(1) sentence, narrowed to the
local claim it can support); `compiler.md` §1.3 (the grammar named, and the
`P` codes assigned to the file that owns them, the phase description
otherwise unchanged); `concurrency.md` §5.1 (`awaitAny`'s return type).


**R261 — `moduleof` is a keyword, the fiftieth.** R260 flagged it: modules
§7.1 and the types overview both specify it as "a unary, compile-time prefix
operator (not a function)" — the exact sibling of `declared`, which is
`KW_DECLARED` — while it appeared in **none** of the three inventories that
should carry it: keywords.md §3, lexer §0, and operators.md §0, "the master
catalogue of every operator". So `moduleof parse` lexed as `IDENT IDENT` and
derived nothing, and modules §7.1's own three examples were unparsable.

Ruled: it is a keyword. The argument is `declared`, which it matches in
every respect that decides the question — a compile-time unary prefix whose
operand is **exactly one binding name**, never an expression (modules §7.1's
own words: "`moduleof a, b`, `moduleof x.y`, and `moduleof expr` are
ungrammatical"). An operand that cannot be an expression cannot be spelled
as a call, which is what rules out the third candidate below; and two
operators with one shape should not have two lexical treatments.

Rejected. **A positional spelling-match**, as `from` (R223) and `get` / `set`
(R232) get: those work because each sits in a position where nothing else
may appear, and `moduleof x` sits in general expression position, where
recognizing `IDENT IDENT` would make the rule about adjacency rather than
place. **A predeclared comptime function**, `moduleof(x)`: it reads a
*binding*, not a value, so there is nothing for an argument to evaluate to —
modules §7.1 turns on that distinction, and §7.1's rejection of member
access (`moduleof strings.parse`) is the same point.

Two consequences accepted, both small. The word is **reserved**, so
`moduleof` is no longer usable as an identifier — no corpus site used it as
one. And the counts move: lexer §10 is now **134 tokens over 138 rows**,
**50** keyword (48 word-shaped plus the two compounds), which the
three-party inventory pin checks across §0's table, §10's prose, and
`token.Kind` — the check R232 exists because of.

Swept, and the sweep is what the pins make cheap: `keywords.md` §3;
`lexer.md` §0 (the row, beside `declared`), §3 and §10 (the counts);
`operators.md` §0; `associativity.md` §1 tier 12 (`declared` and `moduleof`
now named together as the two degenerate members); `grammar.md` §0.3, §0.9's
`Keyword` class, §10's pin, and the flag, which is discharged. In `src/`:
`token/kind.go`, `lexer/tables.go`, `highlight/highlight.go` — whose
`classOf` panics on an unmapped kind rather than defaulting, and did — plus
`cmd/gengrammar`'s three derived artifacts, regenerated. Goldens:
`kw-remaining.lex` extended, and **`kw-moduleof.lex`** added, covering the
operator form, the discard form modules §7.1 writes, the word boundary
(`moduleofx`, `moduleo`, `premoduleof` are all `IDENT`), and `moduleof` as a
path segment, which R252 admits now that it is a keyword at all.

**R262 — four corrections the grammar audit turned up, each in the spec that
owns it.** R260 landed `grammar.md`; auditing every production against its
source (rather than against the corpus that suggested it) found twenty-one
places where the file had assumed rather than derived. Seventeen were fixed
in the grammar itself. These four were not grammar bugs at all — they were
gaps and contradictions in the specs the grammar was reading, and they are
ruled here.

**`$name` interpolates inside `"""`.** lexer §1 says `TRIPLE_DQ_STRING`
"interpolates and escapes exactly as `DQ_STRING` does", while §0's row and
§6's attempt order both restricted `INTERP_IDENT` to "`DQ_STRING` only".
That is not a framing difference between lexer and grammar — it decides
whether `"""Hello $name"""` splices or prints four literal characters.
Ruled: it splices, and §1 was right. string §5 makes `$name` a
double-quoted form and R246 makes `"""` the multi-line double-quoted
literal, so the restriction had no source. The implementation already agreed
(`formTripleDq` carries `splicesIdent`), which is the tell: §0 and §6 had
drifted from both §1 and the code, and nothing caught it because **no golden
put a `$name` inside a triple**. One does now.

**Capture does not reach module scope, and saying "every binding" broke
recursion.** functions §2.1 defined capture over "every copyable binding it
references", with no scope qualifier, as a deep-`const` snapshot taken at
closure-creation time. Applied to module level that is not a restriction but
an impossibility: `const walk = fn (node: table): stream => { … yield from
walk(c); … }` (stream §1.5) would snapshot a `walk` that does not yet exist,
and enum §2.2 relies on the same property in as many words — "a recursive
function's name is in its body". Ruled: capture is over **enclosing function
and block scopes**; module-level bindings are ordinary references. Recursion,
mutual recursion and forward reference all need that, and nothing is lost,
because of the next item.

**Module level admits `const` only.** The two rules above compose into a
problem: if module bindings are referenced rather than snapshotted, a
module-level `let` or `var` is writable from any function in the module, and
therefore from any **task** that calls one — shared mutable state across
tasks, which concurrency §2 closes by construction. `let` is no safer than
`var` here, forbidding rebinding but not interior mutation, so `let cache =
[]; … cache[k] = v` is the same state by another spelling. Ruled: a top-level
`let` or `var` is a compile error; the §1 ladder exists inside functions and
blocks and collapses at module scope to its top rung.

Rejected: **allowing them as dormant**, on modules §1.1's precedent for an
inert `export` — the argument fails here because the form does not merely do
nothing, it *reads as* shared mutable state, which is the one thing the
concurrency model promises does not exist. And the refactoring-wall
objection does not apply either: moving a binding into a function is the fix,
not a cost. What the rule does not remove is the capability, only the
spelling — state that changes lives in a frame or under an owning task
(channels §5), and configuration-at-startup was never available regardless,
module initialization running under R257's empty grant. The rule is
**semantic**, not grammatical: grammar §9 admits all three keywords so the
diagnostic can name the rung.

**`if` had no section.** control-flow.md specified `foreach`, `while`,
`break`/`continue` and the postfix form, and never the conditional it names
in its own first sentence — the block form appeared once in an unlabelled
example and `else` only in never.md's prose, while `else if` appeared nowhere
in the corpus. Written as §4, and three things are pinned with it: the
condition is a `bool` and nothing else (bool §1, no truthiness); `else` takes
a block or another `if`, so **`else if` is an ordinary chain of two tokens**
and not a compound — a compound would buy no reservation, `if` already being
a keyword, and would inherit `yield from`'s hazard where a comment between
the words defeats the fold; and **`if` is a statement, never an expression**,
as the loops are, so a conditional *value* is `match`, `??`, or the tier-11
conditional. Sections renumbered: postfix §4→§5 (and §4.1→§5.1), resolved
§5→§6. The only citation outside the file was grammar.md's, which moved with
it.

Swept: `lexer.md` §0's `INTERP_IDENT` row, §1 (the "exactly" made explicit
and the correction noted) and §6's attempt order; `functions.md` §2.1 (the
scope qualifier, and a paragraph on why recursion forces it);
`variables.md` §4 (the module-level rule, its grounds, and where state goes
instead); `control-flow.md` (the new §4 and the renumbering);
`grammar.md` §3's citation. Golden added:
`triple-dq-dollar-forms.lex`, which covers `$name`, `${expr}`, an escaped
`\$` and the margin interaction in one triple — the case the specs
disagreed about and no test had reached.

**R263 — eight list productions put the comma on the item, which made the
separator optional altogether.** grammar.md carried two shapes for one job.
Seven lists were written `Item (COMMA Item)* COMMA?`, which is correct.
Eight — `TableEntry`, `MatchArm`, `GuardArm`, `VariantDecl`, `PayloadField`,
`AttrParam`, `TablePatEntry`, `DestrEntry` — were written `Item ::= … COMMA?`
*inside* an `Item*` repetition, and that admits the comma-less list: `[10 20]`,
`enum { a b c }` and `match (x) { 1 => "a" 2 => "b" }` all derived.

Ruled: one shape everywhere, `Item (COMMA Item)* COMMA?`, wrapped in a named
nonterminal and made optional by its parent where the list may be empty. The
rule is stated once in grammar.md's conventions rather than justified per
production, and it carries its own counterexample so the wrong shape is not
rediscovered as a simplification.

**Why this is worth a ruling rather than a quiet fix**: it is a
**wrong-accept**, not an ambiguity, so the corpus gate would have stayed
green over it forever — every real block still parsed. Nothing in the
apparatus R253 commissioned would have caught it. It was found by *scoping*
the spec-literal parser, before a line of that tool existed, which is the
argument for building it stated in miniature: the exercise of making a
grammar executable finds things that reading it does not.

Swept: `grammar.md` §0.4 (`TableEntries`, `MatchArms`, `GuardArms`), §0.5
(`VariantDecls`, `PayloadFields`, `AttrParams`), §0.7 (`TablePatEntries`,
`DestrEntries`), the conventions note, and §10's counts.

**R264 — the spec-literal parser exists, the grammar is unambiguous over the
corpus, and getting there took five ambiguity fixes and one correction to the
checker itself.** R253 commissioned this tool and R260 wrote the grammar it
runs. It is `src/internal/ebnf`: a reader for grammar.md's ` ```ebnf ` blocks,
a desugar to BNF, an Earley recognizer, and a driver that lexes every corpus
block with the **real** lexer and parses it from `File`. It has no content of
its own — that is the whole design constraint, and the reason lexer-testing-plan
§7's objection to a transcription does not transfer: there, a transcription
could only reach the RE2-expressible half of the lexer; here, the CFG is the
entire job.

**Earley, and not a generator.** An LL or LR tool demands left-factoring and
left-recursion elimination, and those rewrites would make the running artifact
structurally different from §0 — losing the one property that makes it worth
having. A PEG would be worse: ordered choice *resolves* ambiguity silently,
where detecting it is half the point. Earley takes the grammar unchanged.

**The desugar is the one place this can lie**, and it is tested first: if
`A B?` rewrites wrongly the tool measures a language grammar.md does not
describe, and every result after it is worthless — the same fail-open shape
lexer-testing-plan §1 guards for the spec reader. Each rewrite is pinned
against a hand-computed language, both the strings it must accept and the
strings it must reject, since a yes-only test passes a desugar that admits
too much.

**The checker was unsound on its first run, and the failure was silent.**
Ambiguity was measured by counting completed *start* items — but Earley
deduplicates items, so two derivations finishing through the same `File`
production are one item and the count reads "1". Only ambiguity at the very
top production was ever visible, and the test that was supposed to prove
otherwise passed because its toy grammar happened to have two `File`
productions. Rewritten to record **why** each item entered the chart and walk
back from the accepting item, which is parse-forest ambiguity and the real
question. Two tests now hold it: ambiguity one level below the start symbol,
which the old code could not see, and the converse — ambiguity in a subtree no
parse uses must *not* be reported, or the check cries wolf on ordinary
grammars.

**Six gaps in the grammar, found by running it.** `PrimaryType` was missing
the type-valued keywords (`KW_UNDEFINED`, `KW_NULL`, `KW_PROTO` — `fn (…):
undefined` alone is 20 corpus sites); `@P` took no postfix, so `@timezone!`
did not derive; `Binder` admitted `?` and not `!`, so errors §7's `let v!:
string` did not; `TestDecl` had lost its `UseClause?` in R260's own drafting;
**R256 was prose only** — §5 explained the `: type` rule and no production
implemented it; and `MemberDecl` demanded an annotation where the corpus
writes `const get append = fn (…)` without one.

**Five ambiguities, each fixed structurally rather than by a preference
rule.** `ConstraintLit` is braceless and was a `Primary`, so the expression
grammar stole its tail (`constraint i: int where f(i)` also derived as a call
on `constraint i: int where f`) — fixed by `Initializer`, which is R137's own
companion ruling, *"constraint literals are const-initializer-only"*, that the
grammar had failed to encode. Assignment accepted any expression as a target,
so `fn () => x = 5` derived both ways — fixed by `AssignTarget`, which encodes
associativity tier 13's existing rebindability rule. R256's encoding overlapped
the general form on bare names — fixed by `TypeOnly`, whose alternatives all
require a type-only constructor, with parentheses transparent (`LPAREN TypeOnly
RPAREN`) so grouping never changes what a form *is*. `x->P.m` competed with
`->P` then `.m` — whether `P` names a proto is symbol knowledge, so
qualification became semantic and the arrow takes one identifier. And the
largest: **the function literal.**

**`FnLit` is a word prefix** (tier 12), not a `Primary`. A literal with an
expression body is greedy — `fn () => n * 2` is `fn () => (n * 2)` — so
nothing may follow it, exactly as nothing follows `copy` or `try`. As a
`Primary` it gave every tier between there and assignment a second reading:
`(fn () => n) * 2`, `(fn () => t).count`, `(fn () => x) = 5`. Making it
non-postfixable was not enough, because binary operators steal a tail too;
only tier 12 has no competitor. And the position is right on its own terms —
`fn (…) =>` *is* a prefix taking the entire expression to its right, which is
associativity §3's definition of a word prefix. The cost is accepted and is a
language change: **an immediately-invoked literal is parenthesized**,
`spawn (fn () => { … })();`. That is the rule capabilities §5.2 already gives
the `use` clause one production above, and the corpus used the bare form once.

**One more, found only after those cleared**: a match arm's body may be a
`Block`. functions §3 pins the `{`-opens-a-block rule and says outright that
it "governs match arms", which holds only if an arm can carry a block; R258's
`=> {}` fill had been producing arms the grammar rejected. `ArmBody` is
`FnBody`'s twin, and a block-bodied arm yields `undefined`, which match §9
already admits into a match's result type.

**The result: 427 of 427 blocks derive, each exactly once.** That is the
question associativity §4 asserted and nothing had ever tested. It is a check
and not a proof — it speaks for the inputs the corpus holds — but it is the
strongest statement available, and it failed on 31 blocks before the fixes
above.

Swept: `grammar.md` §0.1, §0.3, §0.4, §0.5, §0.6, §0.7 (the productions), §4
(`AMP` and `FnLit`'s notes), §9 (three new admitted rows), §10 (counts and the
unambiguity claim), and the flagged list. Added: `src/internal/ebnf`
(`grammar.go`, `parse.go`, `earley.go`, `load.go`) with `desugar_test.go` and
`spec_test.go`; the latter carries the corpus gate lexer-testing-plan §9 named
as the strong one, and the static pins that replace the shell pipelines R260
was verified with by hand.

**R265 — the corpus made to parse: two API names that collided with keywords,
one block that was always a syntax error, and the rest that were never Luna.**
R264's gate reported 58 failures on its first run. None was a grammar gap after
the six above; the remainder were the corpus's own.

**Two std names collided with reserved words**, and both are renamed rather
than unreserved. `std.filesystem` exported **`copy`** (§3.3) while `copy` is
the deep-copy operator (keywords §3) — now **`copyFile`**, which also reads
better against `copyFile` being file-only in alpha. And protocols §4.1's
dynamic form was *"the free function `apply()`"* while `apply` is the
application operator — now **`applyDynamic()`**. A reserved word cannot be a
callee, so both were unwritable as specified. keywords §3 now records the
reason against `apply` itself, so the collision reads as a decision rather
than an oversight — the treatment R261 gave `moduleof`.

**`push` is a name no catalogue has.** Three sites called it (`tests.md` §3,
`functions.md` §2.1, `attributes.md` §4); the iterable catalogue's name is
**`append`**. The parse gate cannot see this — `push` is an identifier — so it
took reading. Recorded because it is the first finding that names what the
gate is *not*: syntax is checked, vocabulary is not.

**`var x: int;` is a syntax error, not a compile error.** variables §1.3
demonstrates the uninitialized declaration it forbids, and the initializer is
part of the production, so there is nothing left to reject downstream. The
block is fenced `text` and the prose upgraded, with the observation that this
is why the block cannot be a compiling example of its own subject.

**Three blocks were never Luna**, and are `text` now: protocols §2's member
skeleton (`<const | let | var> [get] [set] …`, a different notation, now
pointing at grammar §0.5's `MemberDecl` as authoritative for the form);
tests §3's `<tests>` placeholder — replaced by real Luna, since §4 specifies
the `tests` table it was standing in for, which also repaired `t()` to
`t.run()` and a list keyed by name; and `shape-type.md` §5, whose `shape […]`
is a **deferred construct**, so a `luna` fence asserted the opposite of the
page it sat on.

**And seventeen blocks were complete constructs missing a terminator.** These
were R258's unfinished business rather than a new class: that sweep's
classifier looked for unterminated *lines*, and `match (x) { … }` and `try { … }
catch (…) { … }` end in `}` while being expressions that need their `;`. Twelve
took a terminator, four took a wrapper (two bare match arms, a `} catch` that
wanted its `try`, a lone parameter that wanted its signature), and errors §2.1's
root `error { … }` shape became `text` — you do not *declare* the root type.

The word "fragment" is retired with them. R253 anticipated a class of blocks
that were Luna but not files, and R258 collapsed the label set on the bet that
the class could be emptied. It can: **427 of 427**, one label, no exceptions.

Swept: `filesystem.md` §0/§3.3/§5 and `index.md` (`copyFile`);
`protocols.md` §2/§4.1/§4.6/§8, `keywords.md` §3, `operators.md` §0,
`errors.md` §2, `functions.md` §5, `internal-representation-of-tables.md`
(`applyDynamic`); `tests.md` §3, `functions.md` §2.1, `attributes.md` §4
(`append`); `variables.md` §1.2 and §1.3; `control-flow.md`, `defer.md`,
`tables.md` §2.5 (reserved words used as ordinary names); `errors.md`,
`range.md`, `is.md`, `int.md`, `match.md`, `enum.md`, `type.md`, `json.md`,
`iterable-functions.md` (terminators and wrappers); `shape-type.md` §5.
Also `internal/highlight/markdown.go`, whose doc comment claimed fence
recognition required an unindented fence while the code three lines below
trimmed leading space — the corpus is **427** blocks, not the 426 an
unindented-only count reports.

**R266 — four new worked programs, and the `args()[0]` contradiction they
surfaced.** `examples/` held four programs and covered four things; the areas
with no worked program at all were the ones a reader most needs one for.
Added, each chosen for a hole rather than for a feature: **`disk-report.md`**
(std.filesystem — `walk` as a stream, `stat`'s `@fileInfo`, per-element `try`
so one unreadable entry does not lose the scan); **`tree-grep.md`**
(concurrency — `spawn` fans out, a channel fans in, and per-handle `finish`
does what a Go `sync.WaitGroup` does, which the 1BRC example's parallel
postscript deferred as "the exercise it genuinely is"); **`release.md`**
(std.exec and `command` — `run` versus `capture` chosen per call, a `secret`
that no frame in the file can reveal, `debugJson` redacting it in the failure
path); **`config.md`** (constraints and protocols — the loader's return type
*is* the validation, plus `???` for a JSON document that may spell "not set"
as either absent or `null`).

Writing them surfaced one real contradiction: **std.process §1 fixes
`args()[0]` as the program name (the C convention), and two examples indexed
from `args()[0]` as the first *argument*.** `one-billion-rows.md` then died on
exactly the invocation that was correct (`count() != 1`), and `log-scan.md`
opened its own executable. The §1 sentence even cites "the convention the
examples already use," which `index.md`'s taste program does and those two did
not. std.process is authoritative and `index.md` agrees with it, so the two
examples are the error: `arguments[1]`, `count() != 2`. No ruling was needed
for the *rule*, only for the sweep — recorded here because a convention that
two of five call sites got wrong is one worth a log entry.

Two observations, deliberately not ruled here. **A comparison operand is not a
target-typing site**: enum §3.2 lists the annotation, the parameter, and the
return type, so `info->kind == {file}` has nothing to infer from and
`disk-report.md` writes the qualified `{entryKind.file}` (§3.3's optional form).
Adding `==` to the list is a one-line ruling if the bare form is wanted; it is
not obviously right, since it would make the enum of a literal depend on the
*other* operand's type. And **std.crypto and std.http are both deferred**
(R140, R143), which is why neither the dedupe-by-hash nor the fetch-many
program anyone would expect in `examples/` is here: exec is the honest escape
hatch for both today, and a worked program built on it would read as an
endorsement.

Swept: `examples/disk-report.md`, `examples/tree-grep.md`,
`examples/release.md`, `examples/config.md` (new);
`examples/one-billion-rows.md` and `examples/log-scan.md` (the `args()` index);
`index.md`'s examples row. The corpus is **431** parsing blocks.

**R267 — the syntax-diagnostic space, measured before the parser rather than
guessed after it.** grammar.md §11 held the table `P` codes would land in and
nothing about how many there would be. The question turned out to have a
mechanical answer — three, in fact, because it is three questions — and the
numbers are now §11.1: **1,140 dot positions** over 561 desugared productions
(where a parser can be), **274 committed expect-sites over just 33 distinct
terminals** (where it writes `expect(X)`), **429 recursion sites** over 175
nonterminals (where it says "expected a *thing*"), and **50 distinct frontier
classes** over every prefix of every four-token program. All four are derived
from §0 by `internal/ebnf`, whose recognizer now reports the frontier at a
failure (`Result.Expected`).

**The finding that shaped the answer is that the frontier is bimodal.** Its
sizes run 1, 2, 4, 5, 6 — then a gap — then 11, 14, 15, 26 … 84, with the mass
at 26–62, and only three frontiers are singletons. Below the gap the expected
set *is* the message; above it, it is sixty-two ways to begin an expression and
the message has to name the nonterminal instead. Those are two different
diagnostics, and nothing but running the grammar would have said so — the
threshold in `Explain` is set at the gap the data shows rather than at a round
number.

Ruled: **an engine of five, plus a named rule wherever the language deliberately
excludes something and a spec sentence says why.** The alternatives were one
code per expected terminal (TypeScript's model — complete, mechanical, and the
code then says nothing the span does not) and a bare structural core (which
leaves `set get` reporting "expected `:`", technically right and useless). The
split earns its keep at exactly the six sites where the generic message would
misname the mistake: the three postfix-modifier exclusions and the chaining ban
(control-flow §5, §5.1), grant order (protocols §2.2), and the parenthesized
variant literal after `=>` (this file's Flagged section).

**No numbers are allocated, and that is the same rule R250 and R251 established**
— a code allocated before there is an implementation to raise it and a test to
pin it is a code nothing checks. §11.2 is therefore titles only, and explicitly
not in allocation order.

Two boundaries the count depends on are recorded with it: **import-after-the-
prelude is an `M`, not a `P`** (§1.2 rejects it before parsing, R250), and the
corpus's 204 "compile error" sites are overwhelmingly `S`, §9's table being the
explicit list of what the grammar admits and semantics rejects.

Also recorded: **what the grammar cannot supply.** A frontier is the union over
every live item, while a recursive-descent parser has a *stack* — the grammar
knows `RPAREN` is expected, only the parser knows which `(` is unclosed, and
"missing `;`" at the end of `let x = 1` is the parser preferring the innermost
incomplete production out of a frontier that also holds every operator. So §11
sizes and bounds the space and does not write the messages. What it does buy is
a completeness check worth building: the token a parser's diagnostic names must
appear in the grammar's frontier at that point, so a parser that invents an
expectation §0 does not have is caught by construction — the same shape as the
reject-set invariant the parse goldens carry.

Swept: `grammar.md` §11 (the new §11.1 and §11.2). Implementation side, no
ruling needed but recorded here for the trail: `Result.Expected` and its tests
in `internal/ebnf`, and the parse-golden corpus at
`oracle/parser/testdata/` — thirty cases seeded from §9 and §11, every one of
which derives exactly once, with trees written by `ebnf.Derive` from §0 itself
because the parser that will be held to them does not exist yet.

**R268 — a `{` opens a block wherever a block may appear, and a variant literal
there is parenthesized.** Four positions, one rule: after `FAT_ARROW` in a `FnBody`
and an `ArmBody`, after `KW_DEFER`, and at the head of a `Statement`. So
`fn () => ({read})`, `1 => ({read})`, `defer ({read});` and `({read});`, while
`{read}` needs nothing in any other expression position — `_ = {read};` is
untouched.

**The rule is not new; stating it in §0 is.** functions §3 and enum §3.3 already
fixed it after `=>`, and grammar.md's Flagged section called `FnBody ::= Block |
Expr` an ordered choice, "the only one in this file". A CFG has no ordered choice,
and the gap was measurable: the recognizer **derived** `const m = fn () => {read};`
and `_ = match (x) { 1 => {read}, };` as variant literals, exactly once each, while
the prose called them blocks. So §0 accepted two inputs the language rejects, at the
site the file itself flagged, and a parser obeying the prose would have diagnosed
inputs the grammar derives — which is the parse goldens' **reject-set invariant**
(`oracle/parser/testdata/golden.md` §0) already false, unnoticed because every
golden and every corpus site but one wrote the parenthesized form.

The statement head was the same collision with **no rule at all**, and it is the one
writing the parser found. `{}` derives as a block, `{read};` derived as a statement
over a variant literal, `{read}` and `{};` derive as neither — unambiguous to Earley
and undecidable for a recursive-descent parser without a look past the closing
brace. `defer` is the fourth. The alternative was a bracket-matched scan (fifteen
lines: after `{`, a non-`IDENT` means block, else a `;` at brace depth 1 means
block), rejected because it manages the problem where the rule removes it, and
because two contexts answering the same question differently is the defect rather
than the cost.

What it costs is one form nobody writes — an expression statement whose whole work
is to build a variant and discard it — and **one line in the corpus**: enum §3.2's
`const f = fn (): shape => {point};`, now `=> ({point});`. The corpus gate caught it
the moment the guard landed, which is the ruling checking itself. Swept:
`grammar.md` §0.2, §0.4, §3, §11.2's named-rule title and Flagged; `functions.md`
§3; `enum.md` §3.2 and §3.3; `defer.md` §4.

**R269 — `: type` decides the right-hand side, and `TypeOnly` is retired.** A
`COLON IDENT("type") ASSIGN` selects the type-alias production, whose right-hand
side is a `Type`; the value-binding production is guarded against that annotation.
Three fixed tokens, at the annotation, and the right-hand side is never consulted.

**This is R256's own rule, finally implemented.** type §2 states it outright — the
annotation "puts the right-hand side in **type position**, decided at one token and
before the `=` is even reached" — and §0 did not do that. It carried `TypeOnly`
instead: an alias's right-hand side had to hold at least one type operator, so
`const t: type = int;` fell to the *other* production and was a value binding
annotated with the type named `type`. Unambiguous, and it moved the deciding token
into the right-hand side where it can be arbitrarily far away and arbitrarily deep:
`(a)` is an expression and `(a|b)` is a type, parting at depth 1; `enum { a, b }`
and `enum { a, b } | null` part after the closing brace; and `fn (int): bool`
against `fn (a): bool => x` parts at the `=>`, past a return type that is itself
unbounded — so at `fn (` a parser cannot know whether it is in a `TypeList` or a
`ParamList`. No bounded lookahead decides that. The two implementations available
were a second, unpinned copy of the type grammar as a token-level recognizer (the
R232 defect class), or a speculative parse with rollback, which would have cost the
frontend the "no backtracking anywhere" property `parser-implementation.md` §7.3
rests on.

`TypeOnly` was what the ambiguity gate cost: R256's rule written as plain BNF makes
the two productions overlap on `const t: type = int;`, because a CFG cannot say "a
`Type` other than the bare identifier `type`". R270's guard says it, so the
production is gone — **129 nonterminals, down from 130**, and five alternatives with
it.

Three forms stop deriving, each with a spelling the language already prefers. A
**function literal** under the annotation (`const t: type = fn (a): b => x;`): a
literal is not a type, so drop the annotation. An **expression that computes a
type** (`const t: type = comptype x;`): type §2 already said these need none —
`comptype x`, `declared x`, `@x` and a bare name are expressions, and the last two
are type expressions as well, so `const p: type = @proto;` and
`const alias: type = number;` are untouched. And an **annotation whose type
expression begins with `type`** is parenthesized: `let x: (type | null) = 5;`. The
corpus needed no edit — all nine `: type =` sites were already type expressions.
Swept: `grammar.md` §0.1, §0.6, §5, §10; `type.md` §2.

**R270 — the metasyntax gains `!TERMINAL`, a zero-width guard.** It asserts that the
next token is not that terminal; it consumes nothing, derives nothing, appears in no
tree, and takes no quantifier. Five sites use it, and they are R268's four plus
R269's one.

**It is what lets §0 state a rule instead of a spec sentence stating it**, and that
is the general point rather than a convenience. Both rules above have one shape — *a
leading token is claimed by one reading* — and a grammar that cannot express it
over-accepts, which is precisely a hole in the reject-set invariant. Restricting a
nonterminal by its first token is an **intersection with a regular set**, so the
grammar stays context-free: Earley implements it as one check in the predictor, the
generator as one filter, and neither `Derive` nor the ambiguity search changes
meaning. A recursive-descent parser implements it as the dispatch it was going to
write anyway (`if p.at(token.LBrace)`), so the grammar's production and the parser's
branch become the same sentence.

**Rejected: ordered choice** (`/`, PEG). The obvious fit, and it leaves CFG-land —
Earley cannot express it, "derives exactly once" stops meaning what it means, and
`internal/ebnf` stops being a recognizer for §0. R253 already declined a PEG for
this reason: ordered choice *resolves* ambiguity silently, where detecting it is
half the point. **Rejected: a shadow grammar** (Rust's `ExpressionWithoutBlock`).
No metasyntax change, at the price of duplicating all sixteen expression tiers —
§0 would go to 145 nonterminals, half of them near-identical, to say one thing.
**Rejected: leaving it prose with a documented exception list**, which keeps the
parser and the grammar deliberately disagreeing — the one thing the spec-literal
parser exists to prevent.

Implementation, recorded for the trail: `Sym.Negate` and `carried` in
`internal/ebnf` (a guard is an assertion, not a symbol, so it is discounted wherever
arity is measured — `PureAlternations` above all, or `FnBody` would lose its
elision); the predictor, the derivation walk, the frontier reader, and the
generator's `build`, `suffixMins` and `minLens`; six hand-computed tests in
`desugar_test.go`, the file's own discipline. The generator and the recognizer agree
about the guarded grammar over all 12,558 four-token programs, which is the mutual
check that validates both halves at once.

**R271 — Flagged's "the grammar needs two tokens in exactly one place" was wrong,
and now says what is true.** Writing the parser's spine found a second junction that
no fixed lookahead decides: `Assignment ::= WordPrefix | AssignTarget AssignOp
Assignment`, whose two alternatives both begin with `IDENT` or `WILDCARD` and stay
identical for as long as the target runs — `a.b[c](d).e = 1` against
`a.b[c](d).e + 1` part at the token after the whole postfix chain.

**§0 is unchanged, and that is the ruling.** Nothing here is ambiguous and an LR
parser would need no help; this is the ordinary gap between LL and LR, and the
recursive-descent parser pays it with a bracket-matched scan that consumes nothing —
`(IDENT | WILDCARD) Postfix*` or a bracketed pattern, then "is the next token an
`AssignOp`". The scan is **exact in both directions**, `AssignOp` appearing in no
other production, so `a + b = c` and `&x = 1` are declined by the scan exactly as
they are by the grammar. Recorded rather than repaired because the repair — a cover
grammar, parse-the-expression-then-rename — breaks on `[a, b] = t`, where the
expression branch has built `TableLit → TableEntries → TableEntry` and the target
wants `DestructurePattern → DestrEntries → DestrEntry`: a different subtree over the
same tokens, which is how ES's cover grammars became what they are.

Also corrected with it: the prelude junction's note now says what factoring it
costs a parser (the two shapes are not prefix-identical in the *tree*), and the two
junctions R268 and R269 settled are named as settled **in §0** rather than in this
section. §11.1's four measurements were recomputed against the new grammar and every
one moved: **1,115** dot positions over **548** desugared productions, **271**
expect-sites over **31** terminals, **418** recursion sites over **170**
nonterminals, and **49** frontier classes. The widest frontier fell from 84 to 62 —
`const t: type =` no longer has both a type and an expression live after it — and
exactly one four-token program stopped deriving, `{read};`. A rule stated in §0 is a
rule that shrinks the language it describes.

**R272 — a variant literal is `.{variant payload}`, and R268 is retired.** The leading
dot is the whole change: `VariantLit ::= DOT LBRACE VariantName Expr? RBRACE` and
`VariantPattern ::= DOT LBRACE VariantName Pattern? RBRACE`. `Block` and `VariantLit`
therefore share no first token, `LBRACE` in an expression position derives nothing, and
**R268's four `!LBRACE` guards are deleted** along with the rule they enforced. A
variant literal needs no parentheses anywhere: `fn () => .{read}`, `1 => .{read}`,
`defer .{read};`, `.{read};`.

**R268 was correct and is superseded anyway**, which is worth separating. It ruled the
`{` collision for the block in all four positions a block may appear and parenthesized
the literal, and R270's guard put that rule inside §0 where the reject-set invariant
could see it. Nothing about that was wrong. Three things decided against keeping it:

- **One shape could not be diagnosed.** `=> {read}` failed at the `}` and a named rule
  could fire confidently on it. `=> {circle ['radius' => 5]}` failed at the `=>`
  **inside the payload**, six tokens past the mistake, because `circle [...]` had
  already committed to a subscript — so no diagnostic sitting on the brace could see
  it. A payload variant in a body position had no good message and could not be given
  one.
- **The rule was positional.** `_ = {read};`, `return {read};`, `f({read})` and
  `'k' => {read}` were all legal while `=> {read}` was not: the same expression, the
  same meaning, legal in four slots and illegal in the fifth. That is PHP's `new`
  shape, carried from 5.0 to 8.4 before being removed, and positional rules are not
  retired by better messages.
- **It required an enumerated list.** "Wherever a block may appear" was four
  productions, each with its own guard, so a fifth block-bearing form added later would
  have reintroduced the over-accept by omission. `.{}` has no list to maintain, which
  is the difference between removing a collision and adjudicating one.

**The alternatives were weighed and measured, not argued.** A bare leading dot
(`.read`, Swift's implicit member expression) reads best and was rejected on evidence:
`VariantLit ::= DOT IDENT (LPAREN Expr RPAREN)?` is **ambiguous** — `.circle(x)` derives
both as a payload and as a bare variant plus a call postfix — and
`VariantLit ::= DOT IDENT (DOT IDENT)?` is **ambiguous** too, `.hand.north` deriving both
as a qualified variant and as a variant plus field access. So `.name` forces *both* the
payload and the qualification out of the grammar and into semantics, splits construction
from patterns for the qualified case (a bare `hand` binds in pattern position), and makes
call syntax promise an argument list the language does not have — enum §1 gives a variant
exactly one payload and reuses tables for structure. `.{}` keeps the brace fence, so
juxtaposed payloads (`.{circle ['radius' => 5]}`), qualification (`.{hand.north}`), and
the construction-pattern symmetry all survive untouched. `.circle{…}` fixes the payload
and not the qualification, and reintroduces the glyph being escaped.

**Verified before adopting**, on the grammar built in memory: exhaustive generation from
`File` up to four tokens — 19,888 sentences with spellings, **0 ambiguous, 0
unrecognized, no truncated cells** — and the same from `Expr` (308,411 sentences),
`Statement` (18,988), `Type`, `Pattern` and `Primary`, all clean, plus 22 hand-written
hazards. Two results carry the design: **`x.{read}` does not derive**, because
`Postfix ::= DOT IDENT` wants an identifier and `.{` can never be read as an access; and
`.{read}.field`, `.{read}(x)` and `.{read}[0]` all derive unambiguously, a variant
literal being an ordinary `Primary` with no special-casing anywhere.

**The cost, stated fully.** In the grammar: **+4 expect-sites** (271 → 275) and **+4 dot
positions** (1,115 → 1,119), the `LBRACE` after `DOT` being a required terminal past
position 0 in two productions; one frontier class back, at 63. Against that: guard
**sites 5 → 1** and occurrences **7 → 2**, `Statement`, `DeferStmt`, `FnBody` and
`ArmBody` back to plain alternations, and §11.2 down from **six named rules to five** —
"variant literal here needs parentheses" no longer names a situation that can occur.

**Two adjacency corners, both maximal munch and both recorded in Flagged.**
`c ?.{on} : .{off}` does not parse, `?.` being `OPT_ACCESS`; `1...{b}` does not parse,
`...` being `SPREAD`. Neither is ambiguous and neither mis-parses — both are rejections
that a space fixes — and only the first is plausible to type, so its diagnostic should
name `?.` rather than report a missing identifier. `??` is unaffected:
`x ??.{fallback}` parses. This is whitespace mattering in one place in a language with
no significant whitespace, and it is the price of the dot.

**Nothing in the lexer or the tooling changed.** `.{` is `DOT` then `LBRACE`, two tokens
that already exist, so lexer §0 is untouched; and the tree-sitter grammar and the
highlighters are lexical, generated from lexer §0, so they need no regeneration.

Swept: `grammar.md` §0.2, §0.4, §0.7, §3, §11.1's four measurements, §11.2's named-rule
table, the conventions list and Flagged; `enum.md` §2, §3, §3.2, §3.3; `functions.md` §3;
`defer.md` §4; and **30 of the corpus's 431 blocks across 12 files** —
`iterable-functions.md` (10), `enum.md` (6), `io.md` (3), `indexable-functions.md` (3),
and eight files with one each — plus the prose mentions in `binary.md`, `datetime.md`,
`time.md`, `introspection.md`, `rational.md`, `decimal.md`, `string-api.md`,
`numeric-tower.md`, `compiler.md`, `stream.md` and both `examples/`. Parse goldens:
`variant-literal-needs-parens.parse` becomes `variant-literal-dot-brace.parse`, now
pinning all four body positions, a qualified literal, a payload literal, a pattern, and a
ternary.

---

**R273 — the backend is Rust and cranelift; Go is retired.** The compiler is written in
**Rust** and code generation is **cranelift**, linked in as a library: the Luna IR lowers to
CLIF and cranelift emits machine code. Targets are **`linux-x86-64` and `linux-arm64`**, 64-bit
only, with `linux-x86-64` the reference target the platform-relative surfaces are written
against. Nothing is hosted on another language any more — the collector, the scheduler, the
allocator, and the build cache are all ours.

**The claim this ruling makes is the spec/implementation separation, not "no semantics change."**
The stronger and truer statement is that a change of this size reached **no syntax and no
grammar at all** — `tooling/` is lexical and untouched, every Luna block in the corpus still
parses unchanged — and semantics moved only where lifetime became observable. The exhaustive
list of those places: the `&` slot-pointer correction (R274, and a pre-existing defect), the
string cost model (R274.2), the `previous` field and `secret` zeroization (R276), and the
channel drain rule (R277). A handful of blocks changed their stated complexity; none changed
their meaning. That separation is what made the sweep prose work rather than language work.

**LLVM rejected, on two grounds neither of which is peak performance.** Two optimizing backends
drift semantically and have disjoint bug surfaces, so one is not a second opinion on the other,
it is a second thing to debug — and the second opinion Luna actually wanted is supplied instead
by the IR interpreter (compiler §6.1) and by `cranelift-interpreter` as a differential partner.
And cranelift's **fast baseline compilation** is what preserves the scripting commitment that
`index.md` previously credited to Go: `luna someProgram` has to feel like running a script. The
accepted cost — optimized output below LLVM `-O2` — is the right trade for a language whose
performance story rests on **not emitting boxed values** (compiler §7.1.1) rather than on
backend optimization.

**Wasm is deferred and scoped as demo-and-teaching** (the browser playground, R278), never an
application target, and its two consequences defer with it, recorded rather than decided:
wasm32's 4-byte pointers versus `memory64`, and the second `lval` layout either implies. What
makes that deferral cheap is that **the IR is the codegen fork point**: it is a typed, lowered
*tree*, and control flow's ruling that Luna will never have `goto` means every IR construct is
already structured, so a wasm emitter would lower IR → wasm directly and never face the
relooper problem. A cranelift *ISA backend* for wasm is rejected symmetrically — cranelift's
backend abstraction assumes a register machine, wasm is a stack machine with structured control
flow, so three core assumptions are wrong at once.

**Panics and `defer` lower to explicit propagation, not host unwinding, on every target.** A
panic sets a per-task slot and takes the function's failure edge; emission inserts the check on
return edges that can observe one. Unwinding through cranelift frames is its own burden and wasm
would need separate machinery, so one mechanism serves both. Two consequences: the stack trace
`revealStackTrace` reveals (R113) comes from a shadow stack or frame walk rather than an
unwinder, and **R233's wrap-each-block-in-a-function `defer` lowering retires** — it existed
only to borrow a host's function-scoped machinery, so the zero-cost hybrid is now the single
lowering.

**The no-ICE contract is restated against a different oracle, and the new one is stronger.**
"A Go compile failure is always a compiler bug" becomes "**a CLIF verifier rejection is always a
compiler bug**" — same contract, and better, because the verifier is a library call in our own
process: the check runs in-process and on demand, enableable in debug builds, in the test suite,
and on every fuzz case, where a host compiler's accept/reject was a subprocess away.

**The dependency ledger — this ruling's real cost accounting.** Go supplied working parts for
free that are now ours to source or write, and each line needed an answer at landing or an
explicit deferral:

| Go gave us | now |
|-|-|
| GC | reference counting (R274) |
| the goroutine scheduler | ours |
| the build cache | ours, and now **one layer instead of two** |
| `regexp` (linear-time automaton, regex §6) | the Rust `regex` crate — same Thompson-NFA lineage, same linear-time guarantee, so a substitution rather than a rewrite |
| `math/big` (`big.Int`, `big.Rat`), which R163/R164 rest on | a **pure-Rust** bignum, required rather than merely chosen: a C binding would reintroduce per-platform variation into exactly the arithmetic comptime folds. `decimal` was already ours and stays ours |
| `time/tzdata` (embedded tzdb, datetime §4) | a bundled tzdb crate; the *bundling* is the commitment, the source is not |
| `complex128` arithmetic | Rust has no primitive complex, so the boxed representation stays and its arithmetic is ours or a crate's — the cheapest tower member to deliver became merely cheap |
| `math` (pure Go, bit-identical) | a pure-Rust `libm` (R278, where the determinism argument lives) |
| EINTR restart / would-block parking (io-errors §3) | ours, with the scheduler |
| the unclosed-handle GC backstop (io §5) | **replaced by something better** — RC makes handle release determinate, and R276 turns the backstop into a guarantee |
| PCG-64 (random §2) | unaffected: pinned algorithm, and R140 already declared the backend free |
| **`//line` directives**, free and doing **two** jobs — compiler §1.7's panic mapping and tooling §3's debugger mapping | ours: **DWARF emitted from IR positions**, plus a shadow-stack symbolizer. The Luna→Go→native double hop collapses to **one**, a real simplification; it is still new work, and §11 prices it |
| **no libc at all** on Linux — pure Go makes raw syscalls and links no C library, so it is static *by construction* | **deferred, with the option set named** (below) |
| **DNS**: `getaddrinfo` via cgo, the one thing that forced Go off its own no-libc position | a pure-Rust resolver, or a libc dependency. `net.md` half-decided this already: `dnsError` is specified as "not an errno; the resolver's own failure class" |
| codegen determinism | **ours to hold** (compiler §8): R149's content-addressed cache is only sound if the output is a function of the inputs, and where a borrowed toolchain supplied this as someone else's release engineering it is now a requirement on us |

**libc and static linking: deferred, with the option set named and the target end stated** — and
`index.md`'s claim was **wrong about Go before it was wrong about us**, which is why the sweep
scopes it rather than restating or quietly dropping it. "No dynamic dependence on libc or the Go
runtime (**both statically linked**)" is wrong twice over: pure Go statically links no libc, it
links *none*, and on darwin libSystem is forced always. The question also **decouples into three
artifacts and only one has a stake**: the `luna` binary is an ordinary Rust program, the wasm
playground is libc-free by definition, and only the **runtime linked into compiled programs**
matters — and that is our code, not Rust std's. The target end is **no libc**, which this
pivot's ledger already pays most of (scheduler, allocator, libm, `panic=abort`), leaving
**startup, syscalls, and DNS** — two with off-the-shelf crates. Ship glibc-dynamic; the eventual
rule is expected to be **per-program**, which is compiler §1.8's existing cgo fence re-grounded
onto libc: no FFI → no libc → unconditionally static; FFI → libc → dynamic.

**Seven rulings whose stated ground the pivot removes, each reaffirmed on the surviving
ground.** This is the ruling's most important work, because a closed question reopens *silently*
if the sweep only fixes prose — deleting the Go sentence and leaving the conclusion unsupported
is the defect. In every case the decision stands and the spec now says why:

- **R120, no task kill.** await §4 and concurrency §7 both foreclosed it because "the Go backend
  cannot kill a goroutine, and the model disfavors it regardless; **only a backend change**"
  would reopen it. This *is* that backend change, and owning the scheduler means we could now
  implement it. **Reaffirmed on the second ground alone**, which was always the real one: a
  killed task cannot run its defers, so killing is incompatible with structured lifetime and
  with deterministic destruction. The pivot does not weaken R120, it turns a limitation into a
  **consequence** — strictly better standing.
- **Per-task heap partitioning** (concurrency §8) was rejected because "the Go garbage collector
  is global and does not partition the heap per task." Owning the collector removes that ground
  entirely. **Reaffirmed on a new one**: reference counting is per-object and has no collection
  cycle, so **there is no global heap phase to partition** and partitioning has nothing left to
  buy. Rewritten, not deleted.
- **R159, unused bindings and unused imports** rested on "compiler §1.7 rules that a Go compile
  failure is always a compiler bug, and Go rejects unused imports." Cranelift has no opinion on
  unused anything, so the rule is no longer forced by the host. **Reaffirmed on the merits**,
  which variables §4.1 already stated first and in its own voice — dead bindings are bugs or
  noise — with the Go alignment demoted from cause to corroboration. Both boundary cases
  (unused *parameters* are not an error) are untouched.
- **R193, 64-bit-only targets and cheap cross-compilation.** The 64-bit rationale cited "the
  three-word `lval`," which R274 retires; **reaffirmed on the surviving half** — 8-byte words
  throughout, plus every target widening the §6.3 determinism-audit surface. Deleting the dead
  clause and leaving the conclusion hanging is exactly the defect this list guards against. The
  cross-compilation claim ("two environment variables") is a Go property and goes; cranelift
  cross-compiles by target triple with no sysroot for pure Luna, so the conclusion survives
  under a renamed mechanism, and the FFI fence attached to it re-grounds onto libc.
- **Escape analysis as the boxing policy** (compiler §7.1.1, chaining §1.4.1) rested on a
  division of labor: "Luna does type-directed representation; **Go does escape**." Cranelift
  performs no escape analysis, so that corroboration is gone. **Reaffirmed on better ground**:
  there is no stack-versus-heap *question* left, because the language's own rules answer it.
  Unboxed and lval-shaped locals are stack slots by construction; a capture environment is a
  deep-`const` snapshot that can outlive its frame, so it is a counted heap block
  unconditionally and no analysis could make it otherwise. What an escape pass *would* buy is
  R274's reserved count-elision mitigation — an optimization, not a requirement.
- **The generator lowering's forced move** (streams-internals §2.1, R208) chose the flattened
  dispatch loop because the textbook Duff-style emission is "**illegal in Go source**: `goto`
  may not jump into a block." CLIF is an unnested set of basic blocks, so that restriction is
  gone and direct resume branching is trivial. **Reaffirmed on target neutrality**: wasm is a
  *structured* machine that forbids exactly what Go source forbade, so direct branching would
  work on cranelift and need rebuilding for wasm, while the dispatch loop lowers identically to
  both. This also supplies the honest caveat to the fork-point claim above — generator lowering
  is the one place the *language* is structured and the *lowering* is not, and flattening here
  is what keeps that claim true.
- **The task-per-generator rejection** (streams-internals §3, R207) had four grounds, two
  mechanically Go's. Ground 1, "Go cannot kill it," becomes **"we will not"** by R120 — the
  objection moves from *cannot* to *must not*, which is stronger. Ground 4, no co-scheduling
  primitive, becomes "possible now, and still buys nothing." Ground 3 is recorded as explicitly
  **unaffected by R274**, which is the one most likely to be misread: making the *count* atomic
  did not make the runtime interiors thread-safe, so a hidden concurrent reader is exactly as
  unsound as it was.

**`std.platform`'s vocabulary is re-decided rather than inherited.** R138 chose Go's
`GOOS`/`GOARCH` names because they were canonical *and* free; the first reason survives the
pivot and the second does not, so the spellings are **frozen as our own documented vocabulary**
— churning a user-visible string value would cost every existing comparison for no gain. R138's
load-bearing half is what makes this invisible: `os`/`arch` are **strings with a wildcard arm,
never an enum**, so the target set can change without any `match` in existence noticing. Three
pre-existing defects folded in while there: platform §2 claimed the GOARCH vocabulary while §1's
example wrote `'x86-64'` and `'arm64'` (neither GOARCH nor Rust), and §4 settled `isValidPath`
"for the sole current target," which two ruled targets make false.

**Accepted costs, recorded.** Cranelift's optimized output sits below LLVM `-O2` (above). A
pure-Rust disassembler is required for any codegen display surface, since Capstone is C and would
drag a C toolchain into the wasm build. And `cranelift-interpreter` is adopted as a
**differential partner, not an execution engine** — its own positioning is "a separate and
machine-independent definition of the execution semantics of Cranelift's IR, useful primarily as
a comparison point," and it is "still a work in progress, as many instructions are
unimplemented."

**Supersedes / amends.** R233 (bundled Go toolchain retired — a distribution win, since owning
codegen delivers the one-binary property for a library dependency instead of a second language
distribution plus its licensing surface; R233's three excluded subtrees, its `go.mod` language
floor and its separate-attribution bundle all retire with it). R170's layout *constraint* (its
escape-hatch table survives as recorded history). R149 (determinism basis restated, and codegen
determinism added as ours). R192 (retired; R278 supplies the replacement). R138 (vocabulary
re-grounded). R191 (one cache layer, not two; the host-specific halves of its reasoning retire,
the conclusion stands). compiler §11's "native-runtime alternative (not chosen)" — **now
chosen**.

**Two pre-existing structural defects in `compiler.md`, fixed while rewriting it**, both found by
reading the file rather than grepping it: §7 **had no `## 7` heading** (§6.3 ran straight into
`### 7.1` with §7's intro prose orphaned above it), and **lines 1–5 were a stray earlier draft of
§3.1's every-prefix-is-its-stage's-initial paragraph, stranded above the `# Compiler
implementation` H1** — the real paragraph is at §3.1 and better worded, so the stray was deleted
rather than merged. Adding the missing heading was additive, so §7's subsection numbers survived
and all **12 inbound references across 9 files** still resolve; they were verified individually
rather than assumed. One grep lesson worth recording: the reference is spelled **two ways**,
`compiler §7.x` and `compiler spec §7.x`, so a single-spelling grep returns 6 of 12 and looks
complete.

**Swept.** 33 non-retired files mentioned Go; they were **not one category**, and sorting them
before editing is what kept the sweep from both missing sites and over-correcting innocent ones.

*Heavy, hosting claims now false:* `index.md` (Backend entire, the tradeoff paragraph, Using the
compiler, the libc claim, the `-d` note, and the stale "No implementation exists yet" — `src/`
exists); `build/compiler.md` (§0, §0.1, §1.0, §1.6, §1.7, §1.8, §2, §3.1, §4, §5, §7 **entirely**,
§8, §11); `build/tooling.md` (§5's two `//line` dependencies and §6); `build/incremental-compilation-build-cache.md`;
`build/lexer.md` (the regex dialect, re-grounded onto the RE2 *family* rather than a library);
`build/modules.md` §5; `concurrency/concurrency.md` (intro, §3, §8, and §5.1's R120 clause);
`concurrency/await.md` §1 and §4; `overview/high-level-overview.md` (the front-page GC claim).

*Light, a Go name in a claim that stays true once renamed:* `types/complex.md`,
`types/numeric-tower.md`, `types/string-api.md`, `types/enum.md`, `types/int.md`,
`types/stringBuilder.md`, `types/regex.md`, `std/platform.md`, `std/io.md`, `std/io-errors.md`,
`std/datetime.md`, `std/binary.md`. Two of these were **GC claims rather than Go names** and
needed wording true of reference counting: `types/int.md`'s "a garbage-collected, green-threaded
language" (justifying why auto-vectorization is not expected) and `types/enum.md`'s "traced by
the garbage collector like any other managed payload."

*No edit, and listed so the next sweep does not "fix" them:* comparative references to Go as a
language stay valid — `types/command.md` (`exec.Command` glossing `execve`), `types/bytes.md` (a
cross-language byte-buffer survey), `std/random.md`'s PCG-64 citation, `std/net.md` and
`std/time.md`, `build/modules.md`'s unused-import precedent once demoted to corroboration,
`build/lexer.md`'s `0x_FF` comparison, `build/compiler.md` §1.0's `parser.ImportsOnly`,
`concurrency/concurrency.md`'s Go-style-`select` discussion (R142), `index.md`'s inspiration
line, and compiler §1.4's borrow-checker-class disclaimer — which the pivot makes worth
*re-reading* rather than changing: the host language has a borrow checker, and the implemented
language still must not. Also innocent on the other grep axes: `types/stream-api.md` and
`types/iterable-functions.md` (a **stream** collector), `concurrency/await.md` §1 ("the collector
inherits the failure" — the task collecting *results*), and three unrelated senses of "borrow"
in `types/stream.md` (a file handle), `types/enum.md` and `bindings/wildcard.md`.

**Deliberately left stale for one session:** compiler §6–§6.3 are R278's, so until that ruling
lands the file says the evaluator calls Go's `math` while §1.7 emits CLIF. That is a known and
bounded inconsistency the sequencing buys; restating §6.1's four grounds is R278's whole job and
half-fixing it would be worse. Likewise compiler §6.1's self-hosting reasoning, which R273 amends
in principle and R278 applies.

---

**R274 — memory is atomic reference counting; the `lval` returns to 16 bytes.** There is no
tracing collector, no cycle collector, and no backup GC: every managed payload carries a count,
a copy increments, a drop decrements, and zero frees. The `lval` is **16 bytes, logically and
physically** — a `typeid`/flags word plus a payload word that is *either* an inline scalar *or*
a pointer.

**The corpus had already written this ruling's best argument, as a reservation, and it is quoted
rather than re-derived.** variables-internals §1.1 closed its R170 escape-hatch table with the
verdict:

> **forking the GC is the self-hosted runtime on an installment plan** — the moment this project
> owns the collector's invariants, it owns a collector. Declined now; reserved, deliberately,
> beside the string refcount-completeness theorem (string-representation §11.1, R169) for a
> future self-hosted backend, which would take the 16-byte union and string refcounting
> together.

R273 and R274 **are that reservation being drawn** — as a package, of exactly those two things,
in the order the spec predicted. R170's reasoning holds up in the way that matters: the
alternative it declined was not "a smaller value," it was "a collector," and it declined to buy
one on credit. Buying it outright, with the string theorem adopted in the same ruling rather
than left reserved, is the cheaper purchase and was always the real option.

**Why the punned payload word is legal now, which is the crux.** The question is the same; it is
asked somewhere it can be answered. A **tracing** collector must decide "is this word a
pointer?" at a moment of its own choosing, concurrently, with our code not running, from a
static per-type map — and our `typeid` cannot help, because nothing reads it. So the payload had
to be one field with one static pointer-ness, and both choices are fatal. **Reference counting
asks only at copy and drop sites**, which are *our* program points: the static type is known
there, or the `typeid` is in the adjacent word, and our code is the thing running. Nothing ever
interprets the payload at an arbitrary instant with no type context, which was the entire
difficulty. NaN-boxing and low-bit pointer tagging become ordinary options with it.

**Sub-numbered rulings are new to this log and adopted deliberately.** `R274.1`–`R274.6` have no
precedent here — the log uses flat numbers, with "Amendment A" where a ruling needed a named
part. They are taken because R274's pieces are genuinely **one decision about memory**, and
because R276's fixpoint-termination argument has to cite the acyclicity theorem *precisely*
rather than cite "R274" and leave a reader to find which half. The numbering is internal
bookkeeping, not a published surface.

**R274.1 — the value graph is acyclic by construction**, by three independent mechanisms, any one
of which suffices for the values it covers:

1. **Copy-on-write generation ordering.** A write to storage whose count exceeds 1 **splits** it,
   so closing a cycle is impossible: making X reference something that references X requires X
   to be aliased, aliasing forces the split, and the fresh storage points at the *old*
   generation. **Storage only ever references storage that existed before it.** The ordering is
   the invariant; the count is just how the runtime notices.
2. **Snapshot-at-creation.** A capture is a deep-`const` snapshot taken at creation (functions
   §2.1), so a closure's edges point only at values predating it. Three language rules reinforce
   rather than merely coexist with this: **no stateful closures** (an explicit non-goal, which
   deletes the ML/Scheme vector of a mutable cell captured by a closure stored in that cell);
   module bindings **referenced, not captured** (R262), so recursion goes through an immortal
   slot instead of a self-edge; and local recursion impossible for the same reason.
3. **Transfer linearity.** Stream composition transfers the upstream and marks the source
   *taken*, and a taken handle cannot be re-transferred, so a pipeline is a chain not a ring.

Two worked cases are named in the theorem rather than left to be re-derived, because other parts
of the design cite it. **R276's error `previous` chain** — the one place the design deliberately
builds a chain of heap edges — is covered by mechanism 1: attaching to an error whose count
exceeds 1 splits it, so the chain is generation-ordered like any other storage and cannot close.
Left implicit, the theorem would have been cited by the very thing that adds edges to it. And
**`&` creates no heap edge at all**: it exists only as an argument, cannot cross a spawn
boundary, and no closure can hold one, so it is never part of the value graph. The sole exception
to the theorem is the channel, which R277 breaks with a rule rather than a collector.

**Counts are atomic for every non-immortal value, chosen for simplicity, with the cost accepted
rather than mitigated away.** The reason is narrow and decisive: immutable values are exactly the
ones safe to share *by reference* across tasks, so two tasks can hold one payload and either may
drop it last. strings-internals §11.1 wrote the objection down years before this ruling proposed
to overrule it, in its sharpest form, and it is **conceded in full and answered rather than
denied**: a refcount is "an inc/dec on **every `lval` copy and drop**, the most frequent
operation in the runtime," *and* "because immutable strings are exactly the values safe to share
by reference across tasks, the counts would have to be **atomic**: cross-core contention on every
shared hot string." Both halves still bite. What changed is the other side of the ledger — the
collector those costs were being compared against is gone, so "purchased for a collector we do
not need" no longer applies, and counting is not an addition but the mechanism. The residual
contention is **purchasable later and per-object**, by techniques needing no language rules
(immortalization, count elision for non-escaping scope-local pairs, biased reference counting,
a small-string copy threshold), while the semantic complexity of a non-atomic scheme would have
had to be in the language from the start. Simplicity now, measurement later, in that order and
on the record.

**The immortal class is enumerated and uncounted:** module-level `const`s (module scope admits
only `const`), comptime-folded values, capabilities (zero-data), function descriptors and
capture-free closure blocks. These are never freed, and they are also most of what gets shared
across tasks — which makes immortalization the mitigation that actually reaches the contention
case, where biased reference counting pointedly does not (BRC gives the owner thread the fast
path and every other thread a slower one, so it does **not** help a `const` genuinely shared by
many tasks; that limit is recorded with it).

**The regression to price, stated as one fact because it is one.** tables-internals §3's
count-free citizens were "**const tables** (deeply immutable, never split — nothing to count,
which is why cross-task const sharing is free)" — *all* const tables. That is now true only of
the **immortal** ones. A `const` built at run time — every `const snapshot = original`, every
deep-`const` capture, every `const` handed across a spawn boundary — needs no COW discriminator
and still needs a **lifetime** count, so "cross-task `const` sharing is free" becomes "costs two
atomics." This is simultaneously R274's largest performance regression and its central
justification: `const` sharing by reference is **why** the counts must be atomic at all.

**The failure asymmetry inverts, so the count is signed and saturation is sticky.** Under a
tracing collector the count was only a COW discriminator and both failure directions were
survivable: an overcount meant a spurious split, and 31-bit saturation "degrades to exactly the
sticky behavior — safe" (R200). Now the count **is** the lifetime authority, so an overcount
**leaks**, saturation leaks by construction, and an undercount is a **use-after-free**.
Saturation must therefore be **sticky and never wrap** — R200 recorded that as a safety extreme
and it is now a soundness requirement — and the count is **signed**, so an over-release goes
0 → −1 and traps, where an unsigned count would wrap to a large positive value and the object
would silently never die, indistinguishable from a live one. One signed range check catches both
ends; the sign bit costs one bit of a field with a billion of headroom; and the choice is
forward-compatible with biased reference counting, whose shared counter is signed by
construction. R200's "when in doubt, count high" license is **withdrawn**, and what replaces it
is structural rather than advisory: a count whose only decrementer is a destructor the compiler
emits makes pairing an invariant of the type, and a thread-safety marker makes the
single-task discipline a compile error instead of a code-review item. The margin moved from the
arithmetic to the compiler.

**concurrency §2.1's crossing taxonomy survives verbatim, and the reasoning is the crux.**
Deep-copying mutable data at task boundaries is the **data-race** guarantee, independent of
counting; `const` sharing by reference was threatened only by *non-atomic* counting. With atomic
counts nothing in the taxonomy changes — no copy-on-send for const, no identity loss, no
provenance checks — and channels §4's `const`-shares clause stands. What did need fixing is that
channels §4 named "the non-atomic-refcount argument" as the thing *forcing* eager deep copy:
eagerness survives as the data-race guarantee, but its stated cause was exactly what this ruling
retires. The same shape appears at concurrency §2.3, where the taken mark's
write-once-then-read-only argument stands on its own and only its corroborating clause goes.

**R274.2 — strings have no borrowed tier: slicing copies.** The `borrowed` descriptor tier and
the `isBorrowed` flag are **deleted**. Every string is inline or a block; `slice` and every
extractor built on it allocate, O(n) in the result's length.

*Why, and why now.* Under a tracing collector the pin was invisible machinery — an interior
pointer, no count, and the collector kept the parent alive for free — so a slice cost one
descriptor and the retention was a documented footgun with `copy` as the escape hatch. Under RC
none of that holds: a borrowed tier would need an **explicit reference to the parent**, a count
on it, and a drop path, so it stops being free exactly when its hazard stops being theoretical.
And the hazard was always the motive: a slice keeps its *whole parent* alive for as long as it
lives, which under deterministic destruction becomes a retention bug a user can observe and
cannot fix without knowing to reach for `copy`. Specifying the tier costs more than deleting it.
The construction use case it partly served has a better answer already in the language:
`stringBuilder`.

*What it buys.* **R274.1 gets stronger, not merely preserved**: with no borrowed tier *and* the
fused block (R274.5 — the two are needed together, since a separate descriptor still holds an
edge to its buffer), the string value graph has **no heap edges at all**, so the
refcount-completeness theorem stops needing an acyclicity argument and becomes an observation.
R169's own phrasing — "an owned buffer references nothing" — turns out to have assumed this
shape. **`copy` loses its string role entirely** and becomes a universal no-op on strings,
deleting a required idiom from the user's vocabulary and dissolving R169's worry about
"promoting `copy` from optimization to memory-correctness obligation": there is no obligation
left to promote. A flag bit is freed. And unbounded parent retention, the one memory pathology
strings had, is gone **by construction**.

*What it costs, priced honestly.* `slice` goes **O(1) → O(n)**, and with it `before`/`after`/
`between`, the `trim` family, `split`, and `lines` over an in-memory string: each piece is now
an allocation and a copy. The worst realistic case is line- or field-oriented processing of a
large in-memory string, which goes from one buffer plus N descriptors to **N buffers**. Two
things bound the damage and both are recorded in the API: pieces at or under the **8-byte inline
tier allocate nothing**, which covers most delimiters, fields, and short tokens; and **streaming
sources were never borrowing** — `lines(fd)` reads from a descriptor and already materialized
each line, so the idiomatic large-input path (io §6, `examples/tree-grep.md`) is **unaffected**.
`trim` is the entry worth a second look, since trimming a large string was O(1) and is now a
full copy of what remains.

*One genuine improvement folded in, not a cost.* strings-internals §9 said `codepoints()` yields
"borrowed slices into the parent" for non-ASCII elements. That was always needlessly
pessimistic: a codepoint is at most **4** UTF-8 bytes and the inline tier holds **8**, so
*every* codepoint fits inline and the view is **allocation-free for all input**, not just ASCII.
`graphemes()`/`characters()` is the one view that genuinely regresses, a cluster having no
length bound — ASCII, Latin-with-combining and single CJK clusters fit inline, long ZWJ emoji
sequences allocate per element — and that is an acceptable place to pay, since grapheme
iteration already does break-table lookups per element and was never the cheap view. `bytes()`
is unaffected, and §9's wording calling its elements "borrowed views" was wrong even before this
ruling: a `byte` is an inline scalar with nothing to borrow.

**R274.3 — the table header: the layout tax comes off, and the accounting moves out.**
tables-internals §1.4 priced the header at "56 bytes → **Go size class 64** → the whole header is
one cache line," and every line item was a Go artifact: `entries: []entry` was a 24-byte Go slice
header, and `intIdx`/`strIdx` were spelled as Go `map` types. Giving the values column its own
inline `{len, cap}` — the move strings make by putting the count and length in the block —
reduces the table's values field to one pointer, so the header **shrinks even while gaining the
proto descriptor pointer**, still inside one cache line. The structural claim (one cache line)
and the derivation that empties the flag word stay; **the line-item sum moves to
`runtime-implementation.md`**, where a reader wanting arithmetic should find it and where it can
drift without falsifying a spec. Three consequences, each a changed claim rather than changed
wording:

- **The single packed flag word splits.** R200 packed an immortal bit, a 31-bit count and a
  32-bit hole count into one word to make its budget. The count must now be independently
  atomic, so it becomes its own `atomic i32` (signed, sign carrying immortality) with holes
  beside it as a plain `u32`. The soundness argument is COW's and is stated: holes are written
  only by a sole owner, because any write to storage with count > 1 splits first — so **the count
  must be atomic and the holes must not be**, and the discipline that makes that safe is the one
  R274 already relies on. Only the packing changed; the counts still fit a word pair and the
  header still fits its line.
- **§1.3's byte claims become mechanism.** "A list entry is **24 bytes, not 48**" becomes "**a
  list entry is one `lval`, not two**"; "Keys: 24 bytes where stored" becomes "keys cost an
  `lval` where stored, and nothing in the keyless modes." §1.4's PHP comparison becomes the
  structural one — **our list element is the value alone, where PHP's packed `Bucket` carries a
  value plus a hash plus a key pointer even for a pure list**. All three are *better* claims than
  the figures they replace: they are true of any future `lval` width, where the byte figures
  needed rewriting on this pivot and would need it again. The byte-figure rule the sweep followed
  throughout: where a sum appears, ask what claim it was supporting and write *that*.
- **§1.5 was in no earlier plan and has three sites.** R201's fingerprint-word revival condition
  cited "the header's 64-byte size class holds one spare word of allocation slack (§1.4 is 56
  bytes)" — a derived sum that both changes and should not have been there; the claim it supports
  ("cycles only, zero marginal memory") *survives and strengthens*, since the new header leaves
  more slack, so the slack is now stated structurally. The map **hysteresis** rule rested on "Go
  maps release nothing anyway," which dissolves — a swiss table of our own can shrink — so
  no-shrink-back now stands on thrash avoidance alone, which it does. And R274.4's null payload
  **adds a rung above the nil-ness ladder**: the dispatch tests the payload before it tests
  `keys`. The swiss-group argument for the ≤8 linear scan is **unaffected and vindicated**.

**R274.4 — the empty table is a null payload, and R199's singleton is subsumed.** An empty
table's `lval` has no payload at all. This delivers all three properties the global singleton was
built for and deletes the machinery that bought them: **zero allocations** because there is
nothing to allocate rather than because one object is reused; **`[] == []`** as a register
compare of two zero words rather than a shared-storage pointer compare; and **nothing to count**
because nothing exists, where the singleton had to be flagged count-free and always-shared with
every write path treating it as shared and no count write ever permitted — the "immortal-refcount
trick," which goes entirely. The honest trade: the singleton let empty tables flow through R200's
ordinary nil-ness dispatch where a null payload needs an explicit test *before* it, but the test
is a register compare against zero replacing a **dependent load**, so the branch is not a
regression. Null means **no entries and no protos**; a table bearing even a stateless protocol
still needs its header, because the applied set has to be recorded. The singleton does not
survive into the immortal class — it is subsumed, which is the better outcome.

**R274.5 — an owned string is one allocation: a count, a byte length, and the bytes.** Today's
§2 makes an owned string **two** heap objects: a 16-byte descriptor `{length, ptr}` behind
`dataPtr`, plus the buffer. Under RC that is wrong twice: **the count has no home** — the split
named no field for one — and **R274.2's headline claim is false as written**, since with the
borrowed tier gone the descriptor still holds one edge to its buffer, making the string graph a
two-level tree rather than edgeless. Fusing fixes both: the block is `{count, length, bytes…}`,
the payload points at it directly, and a **dependent load disappears from every long-string
read**. **No capacity is stored, because strings never grow** — stated as that invariant rather
than as a field list, because the one exception needs it.

*The exception is a stated guarantee.* stringBuilder §5 specifies `build()` as **O(1), sharing
the buffer under COW**, and **R99 retired `take()` on exactly that ground** ("redundant under
copy-on-write"). But a builder's buffer **grows geometrically**, so its allocation exceeds the
built string's length and that string cannot derive its extent from its length. The premise holds
for every string born of interpolation, `join`, or slicing; it fails for the one born of
`build()`. **The O(1) guarantee is kept and the mechanism is deferred to implementation** —
several routes work (recording the extent or its size class in the header's existing padding,
which costs nothing and keeps `build()` flat; a right-sizing realloc within a size class; or an
exact-size copy, the one route that costs R99 its stated rationale and should be taken only
deliberately). What the ruling *does* is name the guarantee as load-bearing and the
derive-from-length rule as having this one exception, so whoever picks a route knows what must be
preserved. Letting the spec assert derive-from-length flatly is how R99's reasoning would get
quietly invalidated later.

*Two deferrals this opens, both recorded with reasons rather than decided.* The fused header's
padding is the natural home for §6's **cached hash** — a 32-bit hash fits, a 64-bit one does not
— so it **competes with the `build()` extent byte for one slot, and picking either decides the
other**, a coupling §6 was deferring the hash without knowing existed. And **descriptor-SSO
reopens**: §2 rejected it for adding "a fourth representation to branch on," and with the
descriptor gone there is no fourth representation, so the 9..15-byte band's second allocation
could disappear for free. Both had grounds this ruling removes, so both want re-deciding rather
than inheriting.

**R274.6 — the calling convention: arguments borrow, returns transfer.** A tracing collector made
argument and result ownership a non-question; removing the Go notation from
functions-internals §4 exposed that nothing in the corpus answered it. **Argument transport
borrows**: calls are synchronous, so every reference the caller holds outlives the call, and
neither the call site nor the uniform entry adjusts a count to move arguments *in*. **A parameter
is counted when the callee writes, stores, or returns it**; otherwise the binding is a borrow.
The write case is load-bearing and an unqualified "arguments borrow" is **unsound** without it:
variables §5 makes a non-`&` parameter mutable with value semantics supplied by copy-on-write,
and COW's split decision reads the count, so an uncounted written parameter would leave the count
under-reporting live references and the callee would write **in place**, mutating the caller's
value. **Returns transfer**, borrowing a result being unavailable since the callee's frame is
gone. And the obligation that falls out and is easy to miss: **a function returning one of its
parameters must increment it**, since it is handing out a reference held only for the call's
duration — omitting it is an *undercount*, a use-after-free rather than a leak, which is why it
reads like a missing optimization. Because the uniform entry is generated **per literal**, it
knows which of its own parameters need the increment, so the dynamic path costs no more than the
static one: no descriptor bit, no runtime test. None of this is user-visible — "borrow" is a
statement about count traffic, never about mutability.

**The proto axis fuses into the table block, and the applied set is interned.** §4 described the
protocol axis as "a small vector of `(protoId, *stateStruct)` pairs," which is N+1 allocations
for N protos — routine given §7's transitive requirements — and N+1 counted objects to tear
down. Because §1.4's header is fixed-size and the columns are separately allocated, the per-table
proto state lives **inline in the block after the header**, at a constant offset, with `apply`
rebuilding the block rather than growing it; what the header points at is an **interned
applied-set descriptor** (ordered protoIds, state offsets, total size, and a **drop list** of
counted field offsets for teardown), a compile-time `.rodata` constant for the static `apply`
operator since that form's set is statically known including §7's expansion, with runtime
interning needed only on the `applyDynamic`/`unapply` paths. Four consequences each needed a
sentence of spec rather than an implementation note:

- **Ordering is observable, so the descriptor interns ordered sequences.** protocols §8 yields
  `@@tab` as "an application-ordered list" and json §2.1 emits `@@` sections in application order
  as "the requirement-safe replay order, a requirer never preceding its requirement," while §8
  also says the order is "**not** semantically load-bearing… nothing dispatches on order." So
  order never reaches a hot path but cannot be canonicalized by protoId: the descriptor's array
  order *is* the application order, an observable property at zero extra storage.
- **Reaching the state costs no chase; learning its offset sometimes does.** The offset is a
  compile-time constant wherever the concrete applied set is known; at a polymorphic `@P`
  boundary it needs the descriptor plus §4's existing tiny scan, cacheable per site by
  descriptor-pointer compare.
- **Applying to a shared table splits it**, and this is the unstated mechanism behind a promise
  protocols §6.3 already makes. `&tab.applyDynamic(p)` is an ordinary mutation requiring a `var`,
  so count > 1 splits first and the split deep-copies the proto state and increments its counted
  members. §6.3's "no `@P` promise can be broken by someone else's later apply" is *true because
  of* this.
- **§1.4's one-cache-line claim needs qualifying** to proto-free tables; a proto-bearing table
  spans two or more lines. A correct trade against a dependent load, but false unqualified.

**§4 asserted a density and now states the mechanism.** "Protocol state gets C-struct density"
was a claim with one datapoint. The fix is not arithmetic but the invariant the arithmetic stood
in for: **a protocol member costs its declared width, where the same fact held as a table entry
costs a key `lval` beside a value `lval`** — so a scalar member is one unboxed word against two
boxed ones, in one allocation against the header-plus-two-columns the entry form needs, and the
ratio follows from the mechanism on any future layout. Stated in §4 as the structural form of
R194's rationale, and in `types/tables.md` as well, because together they say what the corpus
previously only implied: **protocols are the record mechanism and tables are the collection
mechanism**, and the representation is what makes that true rather than stylistic advice. One
width question §4 left unanswered is settled with it: **an unboxed `string` member is a full
string `lval`**, since "unboxed" means "not behind an `any` box," not "narrower than the value
needs" — narrowing it to a pointer would cost every short `name: "Lucas"` its inline tier.

**Table keys reopen, and the ruling disposes of them.** tables-internals §1.3 rejected a 16-byte
key on two grounds and this ruling kills exactly one: "**16 bytes is the forbidden union** — a
`{meta, word}` key needs `word` to be sometimes an int scalar and sometimes a string pointer,
exactly the maybe-pointer word Go's precise GC forbids (value-representation §1.1's theorem,
**striking a second time**)." That is the theorem retired here, so a punned key word is legal —
and since an `lval` is itself 16 bytes, the shrink it guarded has already happened. The second
ground **survives untouched**: "8 bytes died by our own ruling" rests on R195 pinning the cap to
entry count and "**never key magnitude**," a *language* ruling no backend change can reach. So
§6's deferred side-array-index scheme is **obsoleted rather than answered** — its entire selling
point was "an index, not a pointer, so the GC objection vanishes," and with no objection left the
simpler union dominates it. Whether to shrink a key *below* an `lval` is now a narrower,
measurement-driven question.

**tables-internals §2 re-grounds, and comes out stronger.** An entire section — *"Why Go's map is
trusted with the lookup half"* — rested on facts that were Go's: the Swiss Table over extendible
hashing, AES hashing with a per-process seed, "pointer-free key/value groups are noscan to the
GC," and "the pinned toolchain inherits map improvements for free." It was in no earlier sweep
list, and it is the re-ground-don't-delete class at its clearest, because **the section's lesson
is its last sentence**: "a restrictive API is what buys the fast implementation," drawn from
C++'s `unordered_map` being slow *by standard-committee contract* while the no-interior-pointers
bet left a runtime free to move entries. That argument transfers to a `hashbrown`-class table
intact, and it **strengthens**, because our index is more restrictive still: it stores *positions
into the columns*, never keys, so nothing can point into it, nothing may iterate it, and a key is
never stored twice. The C++ cautionary tale and the eat-our-own-cooking conclusion both stay;
only the vendor changes — and the vendor being an implementation detail is the test the section
passes, since when the backend changed its conclusion did not.

**Two further invariants the index's restrictiveness buys, which look unrelated and are not.**
Because nothing may ever iterate an index, the hash can be **randomly seeded per process**, which
it should be — `fromJson` builds string-keyed tables from foreign documents, a hash-flooding
surface PHP learned about the hard way — and **R278's comptime determinism is safe for the same
reason**, needing no seed pinning, because no comptime result can observe a seeded order. The
invariant both rest on is one line and worth an explicit test: *nothing may ever iterate an index
map.*

**Two corrections folded in, the first genuinely semantics-adjacent.** `&` is a pointer to the
**binding slot for every type**, not just scalars — because a COW split through a reference must
repoint the caller's binding, and a callee holding only the storage pointer physically cannot
publish the fresh block back. This is a **pre-existing defect, not a pivot consequence**: it was
equally wrong under Go hosting, and `&` was never safe to implement the way variables-internals
§1 and variables §5.1 described. Second, the stale phrase "or a `use`-capture of a `var`" (that
capture having been deleted, functions §2.2) had **three** live sites — variables-internals §1
twice, including the claim that an escaping capture **boxes** the scalar, and
functions-internals §3's "one deliberate exception is unchanged from value-representation §1" —
while concurrency §2 already recorded the capture as gone and needed no edit.

**"noscan" needed replacement vocabulary, chosen once and applied uniformly.** The Go GC term
appeared 7 times across the three internals files. The replacement is the property plus its
consequence: a block is **pointer-free**, and what that buys under counting is **no per-element
count traffic** — nothing to decrement, nothing to walk, a `memcpy` to copy and one deallocation
to free. That is a stronger claim than "zero GC scanning," because scanning was work a collector
did on its own schedule where this is work that does not exist.

**One recorded cost disappeared, and is noted as such so nobody hunts for it.** R170's "honest
residue" was that heterogeneous dynamic arrays fit fewer `lval`s per cache line than specialized
ones, "paid only on data that is actually mixed." With the union restored a mixed array has the
same per-element width as a specialized one, so the penalty is **gone**. The flip side is stated
honestly: homogeneous specialization no longer buys anything for a merely heterogeneous array,
and what it still buys — halving a monotyped numeric list to 8 bytes per element — was always the
case that mattered.

**Rejected alternatives, recorded.** *Non-atomic counts with a copy-at-task-boundary discipline*:
sound, and it costs a chain of semantic rules (const copied at spawn, share-only-when-provably-
dominated, a special atomic class for stream referents, a borrow-domination analysis, identity
not preserved across boundaries) *all* of which exist solely to keep the counts non-atomic, and
all of which atomic counts dissolve. *Mixed atomic/non-atomic by object class*: possible (Rust's
`Rc` and `Arc` coexist) but requires per-object agreement, hence a header bit and a branch at
every inc/dec, plus a soundness obligation spanning the whole compiler whose failure mode is a
race or a use-after-free.

**Supersedes / amends.** R170 (the 24-byte layout retired; the escape-hatch table kept as
history). R199 (**subsumed**, not generalized, by R274.4). R200 (the count's purpose and failure
asymmetry invert; the share field becomes signed; the count-high license withdrawn). R169 (the
refcount theorem **adopted** rather than rejected, and its separate-string-heap rejection
**re-grounded** — its premise was that a tracing collector had already solved the problem for us,
and its two backup grounds were equally host-specific, arenas being "experimental, stalled" and
manual memory meaning "the first unsafe memory anywhere in the system," neither true of Rust;
the new ground is that R274.2 and R274.5 already bought most of what a private heap would. Its
close-packing rejection survives untouched, being about *pinning*, and is moot from the other
direction too). R194 (unaffected and vindicated; gains the descriptor's drop list and the string
width answer). R196 (unaffected; refined by making the undefined `lval` all-zeros, so a
zero-filled column is already a valid tombstone array and reserving `typeid` 0 for `undefined`).
R197/R198 (unaffected and vindicated; both byte figures improve). R201 (unaffected and
strengthened; the slack must be stated structurally). R195 (unaffected and **load-bearing** — it
is what keeps the 8-byte key dead after the 16-byte one revives). R99 (unaffected and newly
load-bearing). R228/R229 (decisions stand; string-api's `slice` **cost model** amended).
R102/R105 (unaffected: views stay streams, restart stays free, both resting on immutability
rather than on borrowing). R205, R250, R254, R262, R115, R117, R119, R142 (unaffected —
language-level and backend-independent).

**Swept.** `internals/internal-representation-of-variables.md` §1, §1.1, §6, §6.1 — the heaviest
single file, and the one holding the retired theorem nine other sites cite.
`internals/internal-representation-of-tables.md` **§1 through §6, which is the whole file**: §1
(the shape), §1.1 (the all-zeros tombstone), §1.2 (the recovery citation and the R202
accounting), §1.3 (first bullet dies, second survives, both byte claims become mechanism, the
deferred key scheme obsoleted), §1.4 (rebuilt per R274.3 and R274.4), §1.5 (three sites), §2
(re-grounded entire), §3 (the asymmetry inversion), §4 (the proto axis), §5 (the boxing
sentence), §6 (the retired knob). `internals/internal-representation-of-strings.md` §1, §2, §3,
§6, §7, §9, §10, §11, §11.1 — §7 deleted and rewritten, §2 losing a tier and gaining the fused
block, §11 moving two entries. `internals/internal-representation-of-functions.md` §1, §1.1, §2,
§3, §4 (which also retires "trampoline" as a term — see below).
`internals/internal-representation-of-streams.md` §1, §2, §2.1, §3.
`concurrency/concurrency.md` §2, §2.3 and §7 — §7's three refcount sentences sit in the
*guarantees* section, the worst place in the corpus to leave this wrong.
`concurrency/channels.md` §4; `concurrency/await.md` §2 (a never-awaited promise's result was
"dropped when the promise is collected by the GC"); `declarations/protocols.md` §6.3;
`bindings/variables.md` §4.1 and §5.1; `expressions/defer.md` (all three GC sites);
`types/tables.md`; `types/functions.md` §1; `types/string-api.md`; `types/string.md`;
`types/stringBuilder.md` §5; `types/stream.md` §4; `types/enum.md`; `index.md`'s rows for the
table, function and stream representation specs.

**`expressions/defer.md`'s preamble was the single clearest case of this pivot invalidating a
spec's own rationale while leaving its conclusion correct**, and it belonged to R274 rather than
R276 — the invalidation is this ruling's and the replacement motive needs nothing from R276, so
leaving it would have left a false claim standing for a session for no reason. `defer` opened by
explaining itself: "because garbage collection is non-deterministic (value-representation §6):
the GC eventually frees memory, but it does not promise *when*…". Under RC destruction *is*
deterministic, so the motive argued for something that no longer holds. The replacement is
better and is now written: **`defer` orders actions, not releases.** Releases are automatic and
prompt; closing, finishing, committing, flushing where a failed flush must be reported, and
logging are not, and no count can infer them from a reference graph. Two more GC sites in the
same file were swept with it — §7's "unlike GC finalization," which survives as a comparison to
other languages but no longer contrasts with *our* backend, and "needs nothing (the GC handles
it)," which goes false and is restated as "the release is already exact."

**"Trampoline" is retired as a term.** functions-internals called the second call entry a
trampoline, which named a mechanism it does not have — a trampoline is a thin stub that *jumps*
— while the entry does substantial work: binding, defaults, named resolution, boxing and
unboxing. The two entries are now **native** (the function's own typed signature) and **uniform**
(the one signature every function in the program shares, which is exactly what makes an unknown
callee callable); `dynEntry` becomes `uniformEntry`. §4 gains a **§4.0 motivating the split**,
since a spec that names two entries should say why one cannot serve. One unrelated use of the
word survives at compiler §7.3, for the wrapper around a task body that resolves its promise and
drains defers; that one is genuinely a wrapper, and the collision is itself an argument for
dropping the term.

**Descriptors are immortal because the literal set is closed at compile time, exactly like the
type universe.** Every function literal is visible to the compiler, including literals nested
arbitrarily deep inside conditionals, loops and other literals — a literal is *syntax*, and
syntax is enumerable even when its evaluation is not. How many closures a literal mints at run
time is unknowable; *which literals exist* is not. So descriptors are static read-only data with
no maintained count, which is also what lets `names` and `defaults` hold managed values: a
read-only object cannot carry a maintained count, and both arrays' contents are immortal by
construction (parameter names are literals, defaults are ruled comptime-known constants).
Capture-free closure blocks are immortal for the same reason, and **keep the count field anyway**
with immortality carried in the sign, so every copy and drop path stays branch-free on block
shape. Dead-stripping the unused entry is now **ours**, where a host linker did it before.

**Not changed, and recorded so it stays that way.** Atomic counts (decided for simplicity, cost
accepted). No borrowed string slices. Task kill (R120, reaffirmed). Per-task heaps (reaffirmed).
The GOOS/GOARCH spellings (frozen). 64-bit-only targets (R193, reaffirmed on its surviving half).
tables-internals §2's API lesson (re-grounded onto a borrowed swiss table). R169's
separate-string-heap rejection (re-grounded onto R274.2/R274.5). protocols §8's ordering
sentences, which were **checked against the new descriptor and confirmed correct** — worth
recording so the next sweep leaves them alone. Each of these has a *removed* Go rationale and a
*retained* decision, which is exactly the shape that invites accidental reopening by a later
reader who finds the old ground deleted.

**Still open, deliberately.** Biased reference counting, bounded by the limit recorded with it.
The small-string copy threshold. Whether to *take* the 16-byte table key this ruling makes legal.
`build()`'s route against the derive-from-length rule (the guarantee is not open; only the
mechanism is). Descriptor-SSO and the cached hash, which now compete for one slot. The per-shape
size table, the index-map choice, the allocator, and the string block's padding tenant all live
in `runtime-implementation.md` beside the code, not in `specs/` — per the byte-figure rule, the
spec carries the mechanism and that file carries the arithmetic.

---

## Still open (out of scope of these rulings)

The F-series is **closed** (audited by R124): F4 (`list` drift vs panic) was resolved
by R9/R10, F9 (union subtyping vs the interval test) by R18, and F22 (`any` pipelines)
by R34 — this list had simply gone stale while carrying them — and F6 (the `as` algebra
exceptions) is resolved by R124 itself: **lossless is the criterion**. Also closed along
the way: view interior mutability (F25, **mooted by R95** — views no longer exist) and
the builtin error types' casing (**resolved by R122** — camelCase everywhere). Still
genuinely open from that review era: *(none — the last one, R88's function-value
capability query, is **closed by R130**: `capabilitiesOf`, introspection §4.6.)*

From R89 and R90, once the largest flag in this file, now closed:

- **Variadic parameter declaration and named arguments: resolved by R108** (functions
  §3.3.1–§3.3.3). The R35 unification holds after all — the variadic is the positional
  sublist's trailing rest, post-variadic parameters are defaulted and named-only, the
  `*,` marker and the undefined `name?` form are retired/defined, and named arguments
  landed on the PHP rules with `NamedArgumentError` as the binding panic. (The R90
  audit's other half, the `preserveKeys` defaults, was discharged by R92.)

And from R91–R93, the two big flagged remainders:

- **The R91–R93 and R95–R98 sweeps are COMPLETE** (R99–R101). Every site the two
  remainder lists named is done: the catalogue split and its retirements (R99: tables,
  builder, secret, keywords, operators, spread, concurrency; R100: coalescing, toString,
  json, functions; R101: equality, stream, stream-api, range, control-flow,
  associativity, lexer, wildcard, regex, constraints §7's cross-ref), the `?->` token
  landed (R101), and the examples verified clean. The retired-spelling greps
  ("built-in protocol", "meta fn", "values-only", "asStream", "onNoGet", "canGet",
  "ViolationError", "enumerate", the old `->` call shapes) return only deliberate
  historical mentions. The one discovery that pass recorded — `strings.md`'s eleven
  `asStream` flags — is **resolved by R102** (producers produce streams), which also
  settled the string/bytes-iterability question it raised (R104: `foreach` yes for
  `bytes`, `iterable` stays `table | stream` exact). Future edits: iterable-functions
  §3's retired-spellings table is the guard against reintroduction.
- **Opens from R95–R98: all closed.** (`@@`'s type surface is **closed by R126** —
  total over `any`, `[]` off tables, protos const-declared identity-class brands; the
  JSON nesting shape is **closed by R125** — the `"@@"` section, off
  by default; removal/`unapply` is **closed by R123** — the free function, refusal where
  an applied requirer still requires,
  wrong-write checks for the rest, the §6.3 condition repaid as stated; the `?->` token landed in R101;
  the initializer-grammar spelling closed with R108; and **mutable protocol-level state
  closed with R119** — the task-ownership story exists now, the owner-task pattern of
  channels §5, so "statics stay inexpressible" is an answer with a referent, not a
  deferral.)
- **Opens from R102–R105: all resolved.** The conversion-family unification by R106
  (three prefixes, three contracts; the policy verbs; `parseInt` / `parseDouble`); the
  `toBytes`-over-iterable repack by R107 (the union arm, constraint-panic-checked per
  element and therefore `!`-free; `parseBytes` rejected by R106's own table).
- **Opens from R111: both resolved by R113** — the trace's gate is the dedicated
  `revealStackTrace` capability (the `reveal*` convention), and `toJson` renders secrets
  as `'<secret>'` with explicit, call-site-delegated revealed serialization
  (`revealSecrets` + `use` on the call, R112). No `skipSecrets` flag exists; the
  placeholder is the graceful default.

One small deferral tracked here (reclassified from "open" with the spread.md validation,
R168): spread of `bytes` / `string` — whether `[...someBytes]` yields `byte` elements or
errors waits on a use case, not a decision, and `toList(b)` (R167) already spells the
explicit form (spread §7).

Two R233 deferrals sit outside the corpus and are tracked here so they are not lost, both
pre-ship rather than pre-freeze: the **contents of the third-party notice artifact** that
must accompany the `luna` distribution, and **trademark clearance** — the Go marks may be
retained on a substantially *unmodified* redistribution, and R233's three exclusions make
this bundle modified, so it is a `trademark@go` question to settle before any binary is
published, not one the spec can answer.

R234's two deferrals, likewise tracked: **when** the bootstrap happens (the ruling fixes the
order — after the oracle, after the surface freezes, after std grows — not a date), and
**whether Phase 1's Go-written compiler is kept alongside the interpreter** as a second
independent reference. The second is a real choice with a real cost: it is the faster and more
complete of the two Go artifacts and the more expensive to maintain, and R234 commits only to
keeping the interpreter.

*(The `@P` value-position contradiction R174's validation surfaced here is **ruled:
R175** — the static-protohood steer extends to value position, `@P` on a proto yields the
induced refinement everywhere, the alias idiom legal by construction.)*

*(The two-headed json spec R179 flagged here is **resolved: R180** — merged into
`std/json.md`, the orphan retired as `retired/json-duplicate.md`, one index row, no
cite renumbered.)*

*(R182's two match.md flags are **ruled: R183** — signed numeric literal patterns, the
parser-level fold, LL(1)-clean because patterns admit no operators — and **R184** —
match is inline, no capture, no `use` clause, the enclosing frame's grant; §11
rewritten.)*

*(R208's try-spanning-yield item is **ruled: R210** — the parse restriction, on the
abandonment argument: a spanning catch never had power, only grouping; the handler-range
table recorded as the road not taken.)*
