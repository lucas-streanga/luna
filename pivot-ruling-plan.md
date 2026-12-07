# pivot-ruling-plan

The work plan for **R273–R278**: the Rust/cranelift backend pivot and the reference-counted memory
model. Every decision below is **settled**; nothing here is open for rediscovery. This file exists
so the sweep can be executed without re-deriving the reasoning, and it is consumed by the work and
deleted when R278 lands.

Scope note: **no syntax, grammar, or semantics of the language change.** The corpus's 431 Luna
blocks are unaffected, and `tooling/` (tree-sitter, VSCode, Zed, Shiki) is lexical and untouched.
That is the spec/implementation separation paying off, and R273's rationale should say so.

---

## 0. The six rulings, in dependency order

Each ruling resolves one question. Write them in order: later ones use earlier vocabulary, and
R276 cites R274's acyclicity claim by number.

---

## R273 — The backend is Rust and cranelift; Go is retired

**Question.** What compiles Luna, to what, for which targets?

**Decisions.**

- The compiler is written in **Rust**. Codegen is **cranelift**.
- **LLVM rejected**, two grounds: two optimizing backends drift semantically and have disjoint bug
  surfaces (one is not a second opinion on the other, it is a second thing to debug); and
  cranelift's fast baseline compilation is what preserves the scripting commitment that `index.md`
  currently credits to Go ("Its compiler is fast, which is what lets Luna also be a scripting
  language").
- Targets: **x86-64 and aarch64**. 32-bit out of scope.
- **Wasm deferred**, scoped as demo-and-teaching (the browser playground, R278), never an
  application target. Its two consequences are deferred with it and recorded, not decided: wasm32's
  4-byte pointers versus `memory64` (shipped in Wasm 3.0, Chrome 133+, Firefox 134+, Wasmtime 45+,
  Safari pending, with a bounds-check cost), and the second `lval` layout either choice implies.
- **The Luna IR is the codegen fork point.** §4's "typed, lowered **tree**, not a linear SSA
  instruction stream" plus control-flow's "Luna will **never** have `goto`" (and unlabeled
  `break`/`continue`) mean a future wasm emitter never faces the relooper/stackifier problem.
  Native lowers IR → CLIF → cranelift; wasm would lower IR → wasm directly. A cranelift *ISA
  backend* for wasm is rejected: cranelift's backend abstraction assumes a register machine
  (ISLE → VCode → regalloc2 → machine bytes), and wasm is a stack machine with structured control
  flow, so three core assumptions are wrong at once.
- **Panics and `defer` lower to explicit error propagation, not host unwinding**, on every target.
  Unwinding through cranelift frames is its own burden and wasm would need separate machinery; one
  mechanism serves both.
- **The build cache and the task scheduler become ours.** R149's determinism argument is restated
  against the new toolchain; compiler §11's two open items ("Block-scoped `defer` lowering… on top
  of Go's function-scoped `defer`" and "Green-thread mapping and copying") are **retired** rather
  than answered — both were artifacts of hosting on Go.
- **`cranelift-interpreter` is adopted as a differential partner**, not as an execution engine: its
  own positioning is "a separate and machine-independent definition of the execution semantics of
  Cranelift's IR, useful primarily as a comparison point against Cranelift's backends," and it is
  "still a work in progress, as many instructions are unimplemented."
- **Accepted costs, recorded.** Cranelift's optimized output sits below LLVM `-O2`, which is the
  right trade for a language whose performance story rests on static unboxing (compiler §7.1.1).
  A pure-Rust disassembler is required for any codegen display surface, since Capstone is C and
  would drag a C toolchain into the wasm build.

**Supersedes / amends.** R233 (bundled Go toolchain retired — a distribution win, and the
single-binary claim now means a Rust binary with cranelift linked in). R170's layout *constraint*
(its escape-hatch table survives as recorded history — every route around Go's precise GC, each
rejected for a checkable reason). R149 (determinism basis restated). R192 (retired; see R278 for
its replacement). compiler §11's "native-runtime alternative (not chosen)" — now chosen. compiler
§10's self-hosting reasoning — deprioritized by decision, so the oracle's role as "the only
surviving independent implementation" is no longer the argument for keeping it (R278 supplies the
replacement argument).

**Sweep.** `index.md` ("Backend" — all four bullets, "Using the compiler"); `build/compiler.md`
(§0, §0.1, §1.x where Go-specific, §7 entirely, §11); `build/tooling.md`;
`build/incremental-compilation-build-cache.md`; `build/lexer.md`; the Go-hosting notes in all five
`internals/` specs. Light: `types/numeric-tower.md` (`complex` is "Go's native `complex128`,
boxed"), `types/regex.md`, `types/bytes.md`, `std/platform.md`, `examples/tree-grep.md`.

---

## R274 — Memory is atomic reference counting; the `lval` returns to 16 bytes

**Question.** What owns lifetime, and is it sound without a tracing collector?

**Decisions.**

- **Reference counting is the only collector.** No tracing, no cycle collector, no backup GC.
- **R274.1, the acyclicity theorem** (numbered so R276 can cite it). The value graph is acyclic by
  three independent mechanisms:
  1. **COW generation ordering.** A write to storage with count > 1 splits (tables-internals §3), so
     closing a cycle is impossible: reaching X means X is aliased, aliasing forces the split, and the
     fresh storage points at the *old* generation. Storage only ever references storage that existed
     before it.
  2. **Snapshot-at-creation.** Capture is a deep-`const` snapshot taken at creation (functions
     §2.1), so a closure's edges point only at values predating it. Reinforced by: no stateful
     closures (explicitly a non-goal, which deletes the ML/Scheme cycle vector of a mutable cell
     captured by a closure stored in that cell); module bindings **referenced, not captured**
     (R262), so recursion goes through an immortal slot rather than a self-edge; and local recursion
     being impossible for the same reason.
  3. **Transfer linearity.** Stream composition transfers the upstream and marks the source
     **taken**, and a taken handle cannot be re-transferred.
  R169's string theorem is the same shape and is **adopted** rather than rejected. The sole
  exception is the channel (R277). `&` creates no heap edge at all: variables §5.1 has it existing
  "only as an argument," unable to cross a spawn boundary, and "a closure cannot hold one."
- **Counts are atomic for every non-immortal managed value.** The **immortal** class is
  enumerated and uncounted: module-level consts (module scope admits only `const`), comptime-folded
  values, capabilities (zero-data), and the empty-table singleton (R199's "flagged immortal… the
  immortal-refcount trick" generalizes into this class).
- **concurrency §2.1's crossing taxonomy survives verbatim**, and the ruling must say why, because
  the reasoning is the crux: deep-copying mutable data at task boundaries is the **data-race**
  guarantee, independent of counting, while `const` sharing by reference was threatened only by
  *non-atomic* counting. With atomic counts nothing in the taxonomy changes — no copy-on-send for
  const, no identity loss, no provenance checks, and channels §4's `const`-shares clause stands.
- **The asymmetry inversion.** tables-internals §3's license is **withdrawn**: the count is now the
  lifetime authority, so overcount leaks and 31-bit saturation leaks. The COW sharing count and the
  lifetime count are one count. What replaces the withdrawn margin is the host language: a count
  whose only decrementer is a `Drop` impl makes pairing structural, and `Send`/`!Send` makes the
  single-thread discipline a compile error rather than a code-review item.
- **The 16-byte single-word `lval` is restored**, since we own the collector; NaN-boxing and
  pointer tagging become available (R170 foreclosed them only under a collector that cannot be
  taught to read the tag).
- **Mitigations recorded, in reach-for order.** (1) Aggressive immortalization. (2) Count elision
  for scope-local inc/dec pairs with no escape. (3) **Biased reference counting held in reserve** —
  explicitly because it is a per-object *implementation* technique needing **no language rules**,
  so non-atomic performance stays purchasable later without buying back semantic complexity. This
  ordering is the ruling's answer to R169's cost objection ("an inc/dec on **every `lval` copy and
  drop**, the most frequent operation in the runtime").
- **Two corrections folded in.** `&` is a pointer to the **binding slot** for every type, not just
  scalars, because a COW split through a reference must repoint the caller's binding; the same
  sentence's "or a `use`-capture of a `var`" is stale, that capture having been deleted (functions
  §2.2). Borrowed string slices crossing a task boundary are **materialized** rather than pinning a
  foreign-owned parent buffer.

**Rejected alternatives, recorded.** Non-atomic counts with a copy-at-task-boundary discipline:
sound, and it costs a chain of semantic rules (const copied at spawn, share-only-when-provably-
dominated, a special atomic class for stream referents, a borrow-domination analysis, identity not
preserved across boundaries) *all* of which exist solely to keep the counts non-atomic — and all of
which atomic counts dissolve. Mixed atomic/non-atomic by object class: possible (Rust's `Rc` and
`Arc` coexist) but requires per-object agreement, hence a header bit and a branch at every inc/dec,
plus a soundness obligation spanning the whole compiler whose failure mode is a race or a
use-after-free.

**Superseded text to find and replace** (grep targets, so the sweep needn't hunt):

- tables-internals §3: "**It is not garbage collection.** Lifetime and freeing are Go's GC's,
  entirely"; "an **overcount is safe**"; "when in doubt, count high" is always legal"; "Saturation
  of the 31-bit field degrades to exactly the sticky behavior — safe."; "**The arithmetic is plain
  and non-atomic**"; "**Two count-free citizens**".
- value-representation §6: "`lval`s are collected by the Go garbage collector."; §6.1 entire
  ("**Copy-on-write sharing bookkeeping is non-atomic**"); §1.1 entire (the 24-byte argument);
  §1's "shares the `lval`'s pointer, which already names a stable object".
- strings-internals §11.1: "**The refcount-completeness theorem — true, kept, and rejected.**" and
  "It is rejected today because it buys nothing and costs on the hottest path"; §3's no-refcount
  stance.
- concurrency §2: "copy-on-write refcounting is **non-atomic** (value-representation §6.1)".

**Sweep.** `internals/internal-representation-of-variables.md` (§1, §1.1, §2.1, §6, §6.1 — the
heaviest single file); `internals/internal-representation-of-tables.md` (§3 substantially);
`internals/internal-representation-of-strings.md` (§3, §7, §11.1);
`internals/internal-representation-of-functions.md`; `internals/internal-representation-of-streams.md`;
`concurrency/concurrency.md` §2; `types/tables.md`; `bindings/variables.md` §5.1.

---

## R275 — Structured lifetime: the join point, the four-phase scope exit, and what they forbid

**Question.** Which scope joins a task, and in what order does a scope tear down?

**Decisions.**

- **A task is bounded by the scope that owns its promise.** This resolves a latent ambiguity
  between concurrency §6 ("bounded by the scope that spawned it") and §3.1 ("confined to the scope
  that created it"). The motivating case is §5's fan-out —
  `await (xs.toStream().map(fn (x) => spawn expensive(x)))` — which under an innermost-block reading
  would join each task when the hook returns, making "fan out: each element on its own task" fully
  **sequential** and killing §5's composition story. So a stream-hook invocation is **not** a
  bounding scope, and a function whose return type carries `promise` propagates the join obligation
  to its caller. Implementable statically (promise flow is traceable precisely *because* §3.1 makes
  promises nocopy, confined, and non-storable) plus a dynamic current-task-group pointer; the hook
  runs on the puller's stack, so the current group is already the awaiting scope's.
- **Scope exit is four phases**: (0) finish the scope's sinks → (1) join or cancel tasks → (2) run
  defers LIFO, draining pending cleanups → (3) release bindings, draining to fixpoint.
- **Phase 0 exists to prevent a deadlock**, and the ruling should show it: channels §5's "scope exit
  finishes a sink automatically… so the common case needs no explicit call" means the consumer task
  loops until the sink dies, while the sink is a binding released in phase 3 — so the scope waits
  for the task, the task waits for the sink, and the sink drops after the wait. **Finishing is a
  liveness signal in the channel's handle count, not a memory release**, so it is safe before the
  join and the sink object survives to phase 3.
- **"Cancel" means fully unwound**, not "cancellation delivered": cancelled tasks run defers
  uncancelled (§6.1) and those defers can touch data the exiting scope owns. §6.1's "cancellation
  and completion are atomic per task… a single, clean terminal state" supports the reading; it just
  needs stating.
- **Forbidden: `defer finish(tx);`** Phase 0 subsumes it and a second `finish` panics. Explicit
  `finish` exists to finish **early**; in a defer it is a mistake the runtime reports.
- **Forbidden: `spawn` inside a `defer`.** It would create a task after the join, unjoined,
  breaking structured lifetime. Same shape and rationale as the existing `await`-in-a-defer ban —
  whose justification is now **structural** rather than prudential, since no tasks are live when
  defers run.
- Both new checks are **named and unnumbered**, per R250's allocate-on-landing discipline.

**Sweep.** `concurrency/concurrency.md` §3.1, §6, §6.1, §7; `concurrency/channels.md` §5;
`expressions/defer.md`; `build/compiler.md` §3.1 (two new diagnostic rows).

---

## R276 — Deterministic destruction: abandoned streams unwind, cleanup drains at scope exits, secrets are zeroized, and cleanup failures aggregate

**Question.** What happens when a stateful value is dropped rather than consumed, and what happens
when cleanup itself fails?

**Decisions.**

- **Dropping an unconsumed stream unwinds its generator at its current yield**: the defers
  registered at that resume state run LIFO, the body is **never resumed**, and the stream is never
  exhausted — which is precisely why an **infinite** generator is safe to drop. This reuses
  cancellation's existing shape, a yield being a suspension point and §6.1 already having "defers
  run uncancelled, unconditionally." Implementation: a **cleanup entry point per resume state**, one
  extra dispatch target in the switch the generator already is, which R148's defers-into-resume-
  states lowering already structures. No unwinder, no stack walking — which is also why it works
  identically on cranelift and on a future wasm target.
- **Drop-triggered cleanup is deferred to scope exits and suspension points**, not run at the drop
  site, so **drops are infallible** and no new panic origins appear anywhere. Both drain sites
  already exist (phase 2; cancellation delivery), so this costs **zero** new codegen in
  straight-line code and requires **no analysis** — notably not the `mayHoldGenerator` type
  attribute, which would be conservative exactly where Luna code lives (bare `table`, `any`) and
  whose real cost is an optimization barrier scattered through straight-line code. Promptness is
  bounded by the enclosing block, the same bound as locals.
- **The drain runs to fixpoint**, since cleanup can itself drop streams, and **terminates because
  the value graph is acyclic (R274.1)**. That citation is load-bearing: without it, "drain to
  fixpoint" is an unbounded loop.
- **The exhaustion path is unchanged.** Defers running at natural exhaustion or explicit consumption
  execute inside the consumer's dynamic extent and propagate normally, exactly as today.
- **`secret` gains a zeroization-on-drop guarantee**, newly expressible because destruction is
  deterministic. One caveat recorded: a secret inside an immortal structure is never dropped, hence
  never zeroized, at program exit.
- **Cleanup failure aggregates.** The mechanism:
  1. **No error in flight** → the cleanup error propagates normally and is catchable. (No
     composition.)
  2. **An error in flight** → the cleanup error is **attached** rather than replacing it or being
     dropped; one composite propagates, `catch (e)` binds the primary, and the attached chain is
     reachable through a **`previous` field on the root `error`** (PHP's shape). Chain insertion is
     O(1) at the head of the non-primary portion.
  3. **Primacy is by severity**: genuine `panic` > declarable error > `cancelled`, with
     first-in-flight as the tiebreak inside a tier. The justifying argument, which the ruling must
     lead with: without severity, a panic raised during cleanup of a thrown `ioError` would stay
     secondary, so `try` would fold a **bug** into a value arm — the one outcome the
     panic/declarable split exists to prevent. `cancelled` ranks last because it is routine (every
     scope exit cancels siblings), so leaving it primary would hide real failures behind an outcome
     people deliberately catch.
  4. **Cleanup is never skipped because cleanup failed.** Remaining defers still run and further
     failures append; otherwise one bad defer leaks every resource below it in the LIFO chain.
  5. **Never abort.** A cleanup failure never terminates the process without a catchable error.
- **Severity is not API.** No accessor, no user-facing ordering: it governs exactly one thing, so it
  belongs in `errors.md` as the rationale for one sentence, not as a new dimension of the error
  model. The user-visible addition is one field and one sentence.
- **Requirement on the default report**: the crash/diagnostic report prints the whole `previous`
  chain automatically. Without that, every user must walk the chain by hand and the field becomes a
  tax.
- **Two consequences recorded rather than solved.** A cleanup bug in a sibling cancelled by §4's
  fail-fast now surfaces as a real panic rather than being masked as `cancelled`, which adds noise
  to an already-bad shutdown and is the intended direction. And severity can change which handler
  matches mid-unwind — which needs **no new rule**, because value-representation §3.1 already
  specifies that "`try` is **not total**… a **`panic` unwinds through it** untouched."

**Supersedes / amends.** streams-internals' "**Abandonment is just garbage.** A dropped stream is an
unreferenced block; the collector reclaims it. The generator-leak problem is not solved — it never
exists"; stream §4/§6 on abandonment; `secret.md`; the remaining half of compiler §11's
"panic-composing LIFO cleanup" open item (R273 retired the `recover` half).

**Sweep.** `types/stream.md`; `internals/internal-representation-of-streams.md`; `types/secret.md`;
`types/stringBuilder.md`; `expressions/defer.md`; `declarations/errors.md` (the `previous` field, the
severity sentence, the report requirement); `concurrency/concurrency.md` §6 (phase cross-reference).

---

## R277 — Channel lifetime is a property of its handles; the buffer drains when the receiver dies

**Question.** What owns a channel, and how is the one cycle in the value graph broken?

**Decisions.**

- A channel is **handle-counted** (atomically, inside runtime machinery, which channels §5 already
  sanctions: "the runtime counts handles internally (atomics inside runtime machinery, outside the
  value model)"), and **not scope-owned**.
- **Scope-ownership is rejected** because it would forbid the channel-factory pattern — returning a
  `sink` from the function that created the channel — which is legal today, sinks carrying no
  confinement rule where promises do.
- **When the receive stream dies, the buffer drains immediately**, nothing being able to read it
  again. This breaks the sole cycle: `tx.send(['reply' => tx])` makes buffer → table → sink →
  channel, and under counting that is a leak rather than merely the hang channels §5 already
  records. The break composes from rules already present: the self-referential sink parks its owner
  task forever, R275's scope exit **cancels** it, cancellation unwinds it, `rx` drops, the drain
  fires, the buffered table is released, the sink is released, the handle count falls to zero.
- channels §5's "One leak shape to know" note is amended: it was a hang under tracing; it is a hang
  **and** was a cycle under counting, now broken by the drain rule.
- **The doubly-pathological case is accepted as a logic-bug leak** (decided): send *both* ends into
  the buffer and neither trigger fires, since the handle count stays above zero on the buffered sink
  and `rx` never dies because it is itself buffered. The channel is then permanently unreachable and
  unusable, so this joins the family §5 already accepts — "classed with logic-bug hangs… the same
  shape exists in every channel system." A creating-scope backstop would close it at the cost of
  factories and is **rejected** on that trade.

**Sweep.** `concurrency/channels.md` §3, §5, §6; `concurrency/concurrency.md` §7.

---

## R278 — Determinism and the evaluator: comptime stays interpreted, float results are platform-independent

**Question.** What evaluates comptime, and what makes its results reproducible?

**Decisions.**

- **The IR interpreter remains the comptime engine.** compiler §6.1's four grounds restated
  post-pivot: the **marshaling wall** survives completely (comptime must splice *Luna* values,
  "functions included" — a code pointer plus const-captured environment — which is also why
  `cranelift-interpreter` is unsuitable, yielding CLIF-level values that would have to be
  reconstituted through the evaluator's data model anyway); **cross-compilation with target facts
  injected** survives and is *strengthened* by having two native targets plus a future wasm layout;
  **sandbox by construction** survives and is the strongest ground; **pipeline serialization**
  weakens honestly, in-process JIT being milliseconds rather than a toolchain invocation.
- **A comptime JIT fast path is rejected and recorded**: a second implementation of Luna's semantics
  reachable from one source program, which is the drift LLVM was rejected to avoid, and the fuel and
  cross-machine determinism requirements fight it regardless. `cranelift-jit` stays in reserve for a
  REPL or `--eval`, where those constraints do not apply.
- **The evaluator is parameterized over a capability provider, and comptime passes the empty one.**
  This is what preserves §6.1's "the evaluator simply does not implement effect operations" as a
  structural fact rather than a flag to be checked. A browser configuration maps `io` to a console
  sink; native maps it to syscalls.
- **The same evaluator is the reference interpreter**, serving three masters: comptime, **differential
  testing** of the cranelift backend (necessary because LLVM was declined as a second opinion), and
  the **browser playground** (the compiler compiled to wasm32 — frontend, evaluator, and
  `cranelift-codegen` for CLIF/disassembly display, all pure Rust; the interpreter route sidesteps
  the stack-switching proposal, still Phase 3 and absent from Wasm 3.0, which would otherwise force
  an Asyncify-style transform on task suspension). **Phase invariance (functions §5.5) becomes a
  tested property** over the corpus rather than an unverified assertion.
- **All transcendentals use a pure-Rust `libm`**, in both the evaluator and the runtime. This
  replaces R192's retired hazard with the one the pivot creates: Go's `math` is pure Go and
  bit-identical everywhere, while Rust's `f64::sin` calls the platform libm, which would break both
  phase invariance and R149's cross-machine comptime caching. R192's FMA concern itself retires —
  Rust performs no contraction and cranelift's `fma` is an explicit opcode.
- **`std` splits into two tiers**: pure (portable, wasm-safe, comptime-usable) and
  capability-bearing (platform-backed). The split pays again when wasm lands and is the natural
  shape given that capabilities already partition the library.
- The fuel/budget machinery (deterministic step counter, stack-depth limit, allocation ceiling) is
  **double-use**: comptime's guard and the playground's sandbox, same mechanism, different constants.

**Sweep.** `build/compiler.md` §6, §6.1, §6.2; `types/functions.md` §5.5; `std/math.md`;
`declarations/capabilities.md` §8; light notes across `std/`.

---

## 1. Rulings audit

| Ruling | Fate |
|-|-|
| R149 | determinism basis restated (R273, R278) |
| R169 | string refcount theorem **adopted** rather than rejected (R274) |
| R170 | 24-byte layout retired; escape-hatch table kept as history (R274) |
| R192 | FMA hazard retired, replaced by the libm requirement (R278) |
| R199 | immortal singleton survives; its trick generalizes to the immortal class (R274) |
| R200 | the count's purpose and failure asymmetry change (R274) |
| R233 | bundled Go toolchain retired (R273) |
| R148, R205, R250, R254, R262, R115, R117, R119, R142 | **unaffected** — language-level, backend-independent |

---

## 2. Non-ruling work

**CLAUDE.md.** "What this repository is" (the reference frontend is Rust), the `src/` layout, the
gate commands (`check.sh` → a cargo-based equivalent), and the `src/specs`/`src/tooling` symlink
note (the reason survives: a test reading the spec by its real path would cache a pass over a file
it never opened).

**Implementation docs** (beside code, never rulings). `parser-implementation.md` keeps its design —
kind-tagged tree, arena, events/splice/builder, the elision rule, the four junctions including
§4.7.4 — with a header noting the host-language change and its Go-specific references corrected.
Same treatment for `driver.md`, `lexer-testing-plan.md`, `testing-strategy.md`, and
`parser-recovery-plan.md`. New docs arrive with their code: the RC runtime, the IR→CLIF lowering,
the evaluator.

**Testing infrastructure.** Goldens survive as **data** (41 `.parse` files, source + tree +
diagnostics). The 431-block spec corpus survives (extracted from `specs/`). Rewritten: the corpus
harness, the invariant battery, the fuzz targets, and the 106 hand-written mutants (keyed to literal
Go source strings, so a total loss). Three differential modes become available and should be planned
deliberately: interpreter versus native, CLIF-interpreted versus compiled, and later native versus
wasm.

**Go retention** (decided). `internal/ebnf`, `internal/spec`, and `cmd/{ambiguity,gengrammar}` stay
**for now** and may be recreated in Rust later — deleting `internal/ebnf` would take the Earley
recognizer, the exhaustive-generation ambiguity gate, the derivation oracle, `-update`, and the
two-tool reject-set invariant with it, reopening the §4.10 decision. The Go frontend is **frozen**
as a differential oracle and deleted once the Rust frontend passes the same corpus.

---

## 3. Still open, deliberately

- **Biased reference counting** (R274's reserved mitigation), if measurement demands it.
- **Wasm**, and with it wasm32-versus-`memory64`, the second `lval` layout, and task suspension
  without stack switching.
- **The doubly-pathological channel leak** stays accepted (R277); revisit only if real cases appear.
- Recovery (`parser-recovery-plan.md`) is unaffected in design and must be re-landed in Rust.

---

## 4. Sequencing

Three sessions, each ending in a reviewable diff:

1. **R273 + R274.** The large sweeps, and they share most of their files (`compiler.md`, the five
   `internals/` specs, `index.md`).
2. **R275 + R276 + R277.** `concurrency.md`, `channels.md`, `stream.md`, `defer.md`, `errors.md`
   interlock, so they want one pass.
3. **R278**, plus the CLAUDE.md revision and the implementation-doc header pass.

Discipline for each: grep the corpus for the claim being changed before editing (partial application
is the defect this process guards against), keep the "Not changed / still open" tail honest, and
leave the working tree dirty — the user reviews diffs and owns git.
