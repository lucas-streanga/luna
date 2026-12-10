# pivot-ruling-plan

The work plan for **R273–R278**: the Rust/cranelift backend pivot and the reference-counted memory
model. Every decision below is **settled**; nothing here is open for rediscovery. This file exists
so the sweep can be executed without re-deriving the reasoning, and it is consumed by the work and
deleted when R278 lands.

Scope note: **no syntax or grammar changes**, and `tooling/` (tree-sitter, VSCode, Zed, Shiki) is
lexical and untouched. That is the spec/implementation separation paying off, and R273's rationale
should say so. **Semantics change only where lifetime becomes observable**, and the exhaustive list
of those places is: the `&` slot-pointer correction (R274, a pre-existing defect), the string cost
model (R274.2, slicing copies), two new compile errors (R275), the `previous` field and `secret`
zeroization (R276), and the channel drain rule (R277). Every Luna block in the corpus still parses
unchanged; a handful change their stated complexity. Do not claim "no semantics change" in R273's
rationale — claim the separation, which is the true and stronger statement.

**Byte figures: the line, stated once, because the sweep hits both sides of it.** The spec carries
**architectural sizes and mechanisms**; `runtime-implementation.md` carries **derived sums**. A
size is architectural when the language, a ruling, or a user-visible guarantee depends on it: the
8-byte inline string tier, the 16-byte `lval` (R274's own subject), R195's 2³¹ entry cap, and "the
header is one cache line" (a real hardware constant, and the claim is structural). Everything
reached by addition is implementation and will drift: the 56-byte header breakdown, the per-shape
size table, bytes-per-element at n=100. This is not merely a constraint — in two places it
produces a **better** spec, because the mechanism is the invariant the number was standing in for:
tables-internals §1.3's "a list entry is 24 bytes, not 48" becomes **"a list entry is one `lval`,
not two"** (true of any future `lval`, where the byte figure needed rewriting on this pivot and
would need it again), and §1.4's PHP comparison becomes **"our list element is the value alone;
PHP 7.4's packed `Bucket` is a value plus a hash plus a key pointer, carried even for a pure
list"** — which is the actual win, where "24 against 32" reads like a tuning difference. Sweep
rule: where a byte sum appears, ask what claim it was supporting and write *that*.

---

## 0. The six rulings, in dependency order

Each ruling resolves one question. Write them in order: later ones use earlier vocabulary, and
R276 cites R274's acyclicity claim by number.

**Decimal sub-numbers (`R274.1`–`R274.5`) are new to the log and adopted deliberately.** `CHANGES.md`
has no precedent for them — it uses flat numbers, with "Amendment A" where a ruling needed a named
part. They are taken here because R274's five pieces are genuinely **one decision about memory**
(splitting them into R275–R279 would misrepresent that and renumber the rest of the session), and
because R276's fixpoint-termination argument has to cite the acyclicity theorem *precisely* rather
than cite "R274" and leave a reader to find which half. The numbering is internal bookkeeping for
tracking decisions, not a published artifact, so the cost of the new form is low; R274's entry should
still say in one line that it is introducing it.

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
  than answered — both were artifacts of hosting on Go. §11's **third** open item
  (static-unboxing boundaries, §7.1.1) is **retained** and gains weight: it is now the whole
  performance story, not one of two.
- **The no-ICE contract is restated against cranelift** (compiler §1.7). "A Go compile failure is
  always a compiler bug" becomes "a CLIF verifier rejection is always a compiler bug" — the same
  contract, a different oracle, and the stronger one for being checkable in-process. This matters
  beyond §1.7 because two language rules lean on it; see the amends below.
- **The dependency ledger.** Go supplied working parts for free that are now ours to source or
  write. Recording the whole list is this ruling's real cost accounting, and each line needs an
  answer at landing or an explicit deferral:
  | Go gave us | now |
  |-|-|
  | GC | reference counting (R274) |
  | goroutine scheduler | ours (above) |
  | build cache | ours (above) |
  | `regexp` (linear-time automaton, regex §6) | the Rust `regex` crate — same Thompson-NFA lineage and the same linear-time guarantee, so this is a substitution rather than a rewrite |
  | `time/tzdata` (embedded tzdb, datetime §4) | a bundled tzdb crate; the "bundled with the runtime" promise is the commitment, the source is not |
  | `complex128` arithmetic | Rust has no primitive complex; the boxed representation stays but its arithmetic is ours or a crate's |
  | **`math/big` (`big.Int`, `big.Rat`), which R163/R164 rest on** — pure Go and therefore platform-deterministic *for free*, which is what made comptime folds and R149's cache keying sound over `decimal` and `rational` | a **pure-Rust** bignum, required rather than merely chosen: a binding to a C bignum would reintroduce per-platform build and tuning variation into exactly the arithmetic comptime folds. Same requirement as R278's libm and for the same reason, so the two move together. `decimal` was already ours (`{unscaled, scale}` over the bigint) and stays ours; `rational`'s normalized form and `parseRational`'s zero-denominator-is-an-error obligation are language rules and survive the library change |
  | `math` (pure Go, bit-identical) | a pure-Rust `libm` (R278, where the determinism argument lives) |
  | EINTR restart / would-block parking (io-errors §3) | ours, with the scheduler |
  | the unclosed-handle GC backstop (io §5) | **deleted and replaced by something better** — RC makes handle release deterministic (R276), so the backstop becomes a guarantee |
  | PCG-64 (random §2) | unaffected: the algorithm is pinned and R140 already declares the backend free |
  | Capstone-class disassembly | a pure-Rust disassembler (above) |
  | **`//line` directives**: Luna→Go source mapping, free, and doing **two** jobs — compiler §1.7's runtime-panic mapping and tooling §3's debugger mapping, which says so outright ("`//line` directives are therefore load-bearing for debugging, not only for panic stack traces") | ours: **DWARF emitted from IR positions**, plus — because panics do not use host unwinding (above) — a **shadow-stack or frame-walk symbolizer** to produce the trace `revealStackTrace` reveals (R113). The Luna→Go→native double hop collapses to **one**, a real design simplification; it is still new work, and the ledger is where it gets priced |
  | **no libc at all** on Linux: pure Go makes raw syscalls through its own layer and links no C library, so it is static *by construction* rather than by static-linking a libc | **deferred with the option set named** — see the static-linking bullet below |
  | **DNS resolution**: `getaddrinfo` via cgo — the one thing that forced Go off its own no-libc position | a pure-Rust resolver, or a libc dependency. `net.md` has half-decided this already without meaning to: `dnsError` is specified as "resolution failure — **not an errno**; the resolver's own failure class," so the error surface is resolver-shaped rather than `getaddrinfo`-shaped |
- **libc and static linking: deferred, with the option set named and the target end stated.** The
  decision is deliberately **not** taken here; what R273 must do is stop promising what we may not
  keep. Five things carry it, and the first collapses most of the problem.
  - **The question decouples into three artifacts, and only one has a stake.** The **`luna`
    compiler binary** is an ordinary Rust program — link glibc for distro packages, build it on
    musl for the portable tarball, exactly as every Rust CLI already does; zero architectural
    commitment, and R233's single-binary claim is unaffected. The **wasm playground** (R278) is
    libc-free by definition. Only the **Luna runtime linked into every compiled program** matters,
    and that is *our* code, not Rust std's. So "write the compiler without libc" is a question we
    never have to answer — which is fortunate, since it would cost the frontend `std::fs`,
    `std::process`, and threads for no user-visible gain.
  - **Go's position is "no libc," not "a pinned libc," and `index.md` currently misstates it.** A
    pure-Go program on Linux makes raw syscalls and links no C library; cgo (which `net` and
    `os/user` pull in) links glibc *dynamically*, and `CGO_ENABLED=0` turns it back off; macOS
    forces libSystem always, Apple offering no stable syscall ABI. So the promise was **never
    OS-uniform even under Go** — and `index.md`'s "no dynamic dependence on libc or the Go runtime
    (**both statically linked**)" is wrong twice over: pure Go statically links no libc, it links
    none, and on darwin the claim is false outright. A **pre-existing defect in the same sentence
    the sweep is already touching.** Scope the claim per-OS and per-FFI; do not restate it and do
    not quietly drop it.
  - **What no-libc would actually cost, and why it is smaller than it sounds.** Rust's std reaches
    libc for: program startup (`crt1.o` → `__libc_start_main`: TLS, auxv, stack guard — the one
    genuinely fiddly piece), thread creation and `thread_local!` destructors (**not** the locks —
    std's `Mutex`/`Condvar`/`RwLock` are already futex-based on Linux), the `System` allocator,
    syscall wrappers, DNS, libm, unwinding (`_Unwind_RaiseException`), and odds and ends
    (`std::env`, the sigaltstack stack-overflow guard, `dl_iterate_phdr` symbolization,
    `std::process`). **The pivot's own ledger already buys four of those**: we own the scheduler,
    so thread creation and parking are ours; we own the allocator; R278 rules a pure-Rust libm;
    and panics do not use host unwinding, so `panic=abort` on the runtime side is the position
    already taken. That leaves **startup, syscalls, and DNS** — syscalls being `rustix` (mature,
    stable, `no_std`-capable), startup being a few hundred arch-specific lines or `origin` (same
    author as `rustix`; `eyra` is the std-on-origin glue, and is explicitly experimental). So the
    framing is not "ship our own libc," which is a large commitment, but **"need one as little as
    Go does,"** which is three items, two with off-the-shelf crates.
  - **The conditional rule is already in the corpus and re-grounds unchanged.** compiler §1.8
    states the FFI fence against cross-compilation: "**cgo breaks it** — a C cross-compiler per
    target — and the future FFI surface rides cgo, so a program using FFI forfeits trivial
    cross-compilation; a recorded cost of that surface, not a surprise." The same fence points at
    libc: **no FFI → no libc → unconditionally static; FFI → libc → dynamic.** Same shape, same
    recorded-cost framing, and it is literally Go's `CGO_ENABLED=0` rule. Which makes the eventual
    answer **per-program, not global** — a better answer than a blanket promise, because it is the
    true one. This is a re-ground, not a new decision; record it as such.
  - **The deferral is legitimate by this plan's own test**: purchasable later, no language rules,
    the same shape as biased reference counting and the small-string option (§3). Ship
    glibc-dynamic for both artifacts and move the runtime later without touching the language. The
    three things to do *now* are the scoping, the two ledger rows, and the fence's re-grounding.
- **`std.platform`'s vocabulary is re-decided: GOOS/GOARCH spellings are frozen as a documented
  vocabulary, not inherited from a toolchain.** R138 chose Go's names because they were canonical
  and free; the first half survives the pivot and the second does not. Keeping them avoids churning
  a user-visible string value for no gain, and R138's load-bearing half — that `os`/`arch` are
  **strings with a wildcard arm**, never an enum — is what makes the target-set change invisible to
  every `match` in existence. Fold in a pre-existing defect while there: platform §2 claims the
  GOARCH vocabulary but platform §1's example writes `'x86-64'` and `'arm64'`, which is neither
  GOARCH (`amd64`) nor Rust (`x86_64`). Pick the spellings the table actually ships and make the two
  sections agree. **A third site, and it is a claim rather than a spelling**: platform §4 settles
  `isValidPath` "for the sole current target (`linux-x86-64`, compiler §0)", which compiler §0's own
  "targets **`linux-x86-64` only, for now**" supplies — and R273 makes the target set two, so the
  singular framing goes false in both files at once. §4's substance survives (the linux rule is
  still the linux branch; "other targets add branches when they land" was already written for this);
  what changes is that there is now a second ruled target, and the §1 example's `arch` comment is
  the place a reader learns both.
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
its replacement). R138 (vocabulary re-grounded, above). compiler §11's "native-runtime alternative
(not chosen)" — now chosen. compiler **§6.1**'s self-hosting reasoning — deprioritized by
decision, so the oracle's role as "the only surviving independent implementation" is no longer the
argument for keeping it (R278 supplies the replacement argument). *(An earlier draft of this plan
cited §10 for that reasoning; §10 is the no-exposed-IR rule and is backend-neutral. All three
self-hosting sentences are in §6.1, which is R278's section — so this amendment lands in session 3,
not session 1.)*

**Seven rulings whose stated ground the pivot removes.** These are the ruling's most important
work, because each is a closed question that reopens *silently* if the sweep only fixes prose. In
every case the decision is **reaffirmed on the surviving ground**, and the ruling must say so
explicitly rather than leaving the Go sentence deleted and the conclusion unsupported.

- **R120 — no task kill.** await §4 and concurrency §7 both foreclose it because "the Go backend
  cannot kill a goroutine, and the model disfavors it regardless; **only a backend change**" would
  reopen it. This *is* that backend change, and owning the scheduler means we could now implement
  it. **Reaffirmed on the second ground alone**, which was always the real one: a killed task
  cannot run its defers, so killing is incompatible with R275's structured lifetime and R276's
  deterministic destruction. The pivot does not weaken R120, it makes it a *consequence* instead of
  a limitation — strictly better standing. Delete the capability clause, keep and promote the model
  clause.
- **Per-task heap partitioning** (concurrency §8) is rejected because "the Go garbage collector is
  global and does not partition the heap per task." Owning the collector removes that ground
  entirely. **Reaffirmed on a new ground**, and RC supplies it: there is no global heap phase to
  partition in the first place — reference counting is already per-object and thread-local except
  at the atomic increment, so partitioning has nothing left to buy. Rewrite, do not delete.
- **Escape analysis as the boxing policy** (compiler §7.1.1, chaining §1.4.1's "no Luna-level
  escape analysis is required") rests on a division of labor — "**Luna does type-directed
  representation; Go does escape**", the host backend deciding stack-versus-heap for free.
  **Cranelift performs no escape analysis**, so that corroboration is gone. **Reaffirmed on a new
  and better ground**: there is no longer a stack-versus-heap *question*, because the language's
  own rules answer it. Unboxed and lval-shaped locals are stack slots by construction; a capture
  environment is a deep-`const` snapshot (functions §2.1) that can outlive its frame, so it is a
  counted heap block unconditionally and no analysis could make it otherwise. What an escape pass
  *would* buy is R274's reserved count-elision mitigation — an optimization, not a requirement —
  so what stays rejected is escape analysis as the **representation policy**. This one was in no
  earlier draft of this list and is the fifth member of the class; it sits inside the section R273
  rewrites entirely, so it cannot be deferred.
- **The generator lowering's forced move** (streams-internals §2.1, R208). The flattened
  dispatch loop was chosen because the textbook Duff-style emission is "**illegal in Go
  source**: `goto` may not jump into a block." CLIF has no such restriction — it is an unnested
  set of basic blocks — so the constraint is **gone**. **Reaffirmed on target neutrality**: a
  future wasm target is a *structured* control-flow machine that forbids exactly what Go source
  forbade, so direct resume branching would work on cranelift and need rebuilding for wasm,
  while the dispatch loop lowers identically to both. Same one-mechanism-serves-both-targets
  shape as panics and `defer`. This also supplies the **honest caveat to R273's claim** that a
  structured IR spares a wasm emitter the relooper problem: generator lowering is the one place
  the language is structured but the lowering is not, and flattening here is what keeps that
  claim true. Found in session 1; in no earlier draft of this list.
- **The task-per-generator rejection** (streams-internals §3, R207). Four grounds; R273 removes
  the *mechanical* half of two. Ground 1 ("Go cannot kill it") becomes **"we will not"** — R120
  forecloses killing on the merits, so the objection moves from *cannot* to *must not*, which is
  stronger. Ground 4 (no co-scheduling primitive) becomes "possible now, and still buys
  nothing." Ground 3 is worth an explicit **unaffected** note: making the *count* atomic (R274)
  did not make the interiors thread-safe, so a hidden concurrent reader is exactly as unsound
  as it was. Ground 2 (cost) stands.
- **R159 — an unused local binding is a compile error** (variables §4.1), and the unused-import
  rule (modules §7). Both rest on "compiler §1.7 rules that a Go compile failure is always a
  compiler bug, and Go rejects unused imports." The *mechanical* half dissolves: cranelift has no
  opinion on unused anything, so the rule is no longer forced by the host. **Reaffirmed on the
  merits**, which variables §4.1 already states first and in its own voice — "dead bindings are
  bugs or noise" — with the Go alignment demoted from cause to corroboration. Both boundary cases
  (unused *parameters* are not an error) are unaffected.
- **R193 — targets are 64-bit only, and cross-compilation is cheap** (compiler §1.8). Two halves
  needing different treatment. The **64-bit rationale** rests on "the value representation assumes
  8-byte words throughout (**the three-word `lval`**, 48-bit typeids, the string-inline field,
  §7.1)" — and R274 retires the three-word `lval`. **Reaffirmed on the surviving half**: 8-byte
  words throughout, plus every supported target widening the §6.3 determinism-audit surface.
  Delete the dead clause and the conclusion is left hanging, which is exactly the defect this list
  exists to catch. The **cross-compilation claim** ("two environment variables") is a Go property
  and goes; cranelift cross-compiles by target triple with no sysroot for pure Luna, so the
  *conclusion* survives under a renamed mechanism — and the **FFI fence attached to it re-grounds
  onto libc** rather than cgo, per the static-linking bullet above.

**Sweep.** 33 non-retired files mention Go. They are **not one category**, and sorting them first is
what keeps the sweep from both missing sites and over-correcting innocent ones. Work the four groups
in order.

*(a) Heavy — hosting claims that are now false.*

- `index.md` — "Backend" (all four bullets, including "a high-quality garbage collector, which Luna
  uses directly"), the "tradeoff Go imposes" paragraph, "Using the compiler" (R233's bundled-cache
  sentence, **and the "no dynamic dependence on libc… (both statically linked)" claim** — scoped,
  not restated, per the static-linking bullet; it is wrong about Go today). Also "unoptimized at
  both the Luna and **Go** levels" under `-d`, and the stale "No implementation exists yet; this
  repository is the language's design" immediately above §Backend: `src/` exists.
- `build/compiler.md` — §0 ("Generate Go, not VM bytecode… Luna's runtime *is* Go"), §0.1, §1.x
  where Go-specific, **§1.7** (the no-ICE contract **and the `//line` source-mapping mechanism**,
  above), **§1.8** (R193's two halves, above; the one-Go-module paragraph; the target vocabulary),
  §7 **entirely**, §11 (two items retired, one retained, and the "Resolved: the `lval` under Go's
  precise GC" entry belongs to R274). Also **§8**, which needs one addition rather than a fix:
  codegen determinism was inherited from a borrowed toolchain's release engineering and is now a
  requirement on ours, which is what R149's content-addressed cache actually rests on. **Two
  pre-existing structural defects to fix while in the file**, both found by reading it rather than
  grepping it: §7 **has no `## 7` heading** (§6.3 runs straight into `### 7.1` with §7's intro
  prose orphaned above it), and **lines 1–5 are a stray earlier draft of §3.1's
  every-prefix-is-its-stage's-initial paragraph, stranded above the `# Compiler implementation`
  H1** — the real paragraph is at §3.1 and is better worded, so the stray is a delete, not a
  merge. Check `index.md`'s row for the file afterward.
  **Deliberately left stale for one session**: §6/§6.1/§6.2/§6.3 are R278's, so between session 1
  and session 3 this file says the evaluator calls Go's `math` while §1.7 emits CLIF. That is a
  known, bounded inconsistency the sequencing buys; R278 closes it. Do not half-fix it in session
  1 — restating §6.1's four grounds is R278's whole job.
- `build/tooling.md` — including §3's **two** `//line` dependencies (the debugger's address
  mapping *and* panic traces, which the spec names together) and "unoptimized at both Luna and Go
  levels"; `build/incremental-compilation-build-cache.md`; `build/lexer.md`.
- All five `internals/` specs — the bulk of this is R274's; here only the Go-hosting framing.
- `concurrency/concurrency.md` — intro ("goroutines under the hood"), §3 (scheduler deadlock
  claim), §7 (R120 **only** — §7's three refcount sentences are R274's, see below), §8 (per-task
  heaps; "emitted Go"; "runtime tasks allocate through Go's GC").
- `concurrency/await.md` — §1 ("the Go runtime underneath"), §4 (R120).
- `overview/high-level-overview.md` — "Luna is garbage collected (via the Go backend's collector)".
  **The orientation layer's front-page claim, contradicted by R274**; do not leave it for last.

*(b) Cross-reference repairs — R273 rewrites compiler §7 entirely, and 12 inbound references point
into it* (across **9** files, not the 11 an earlier draft said — the refs cluster). Renumbering
without these is the partial application this process exists to prevent.

- §7.1.1 → `build/tooling.md`; §7.2 → `std/introspection.md`, `types/type.md`; §7.3 →
  `concurrency/concurrency.md` (×2), `internals/internal-representation-of-streams.md`,
  `expressions/defer.md`; §7.5 → `internals/internal-representation-of-functions.md` (×2),
  `types/complex.md`, `types/numeric-tower.md`; §11 → `concurrency/concurrency.md`.
- **The reference is written two ways, and one grep finds half of them.** Six sites spell it
  `compiler §7.x` and six spell it `compiler spec §7.x` — so `grep 'compiler §7'` returns 6 of 12
  and looks complete. Grep `§7` and filter, or grep both spellings. This is check 1 one level down:
  a term can be a hypothesis too.
- `std/introspection.md` and `types/type.md` appear in **no other sweep list** in this plan.
  (`types/complex.md` does — group (c) below, for its own Go name.)

*(c) Light — a Go name in a claim that stays true once renamed.* `types/functions.md` (the 24-byte
sentence — R274's, but it lives here and in no other file R274 lists), `types/complex.md`,
`types/numeric-tower.md`, `types/string-api.md` ("implemented in Go"), `types/enum.md` (×2,
including "traced by the garbage collector"), `types/int.md`, `types/stringBuilder.md`
("Go-backed"), `types/regex.md`, `bindings/variables.md` §4.1 and §5.1 ("no Go-side box"),
`build/modules.md`, `std/platform.md`, `std/io.md`, `std/io-errors.md`, `std/datetime.md`,
`std/binary.md`, `std/time.md`, `std/net.md`, `std/random.md`, `examples/tree-grep.md`.

Two in this group are **GC claims, not Go names**, and want a word that is true of reference
counting rather than a rename: `types/int.md` ("Luna, a garbage-collected, …", justifying why
auto-vectorization is not expected) and `types/enum.md`'s "traced by the garbage collector like any
other managed payload". And `expressions/defer.md` has **three** GC sites, not one: the preamble
(R276's, below) plus §4's "unlike GC finalization" and "needs nothing (the GC handles it)" — the
second of which is the same invalidated-rationale shape as the preamble and should be swept with
it.

*(d) No edit — comparative references to Go as a language, which stay valid and must not be
"fixed".* `types/command.md` (Go's `exec.Command`, glossing `execve`), `types/bytes.md` (a survey
of byte buffers across languages), `std/random.md`'s PCG-64 citation, `build/modules.md`'s
unused-import precedent once demoted to corroboration (above), `concurrency/concurrency.md`'s
Go-style-`select` discussion (R142 — a comparison to Go's language feature, twice), and
`build/compiler.md` §1.4's borrow-checker-class-analysis disclaimer, which is about *our* compiler
and mentions no backend (and which the pivot makes worth re-reading, not changing: the host
language has a borrow checker, the implemented language still must not).

Also innocent, and worth naming because the *other* grep axes catch them. A `collector` sweep hits
`types/stream-api.md` and `types/iterable-functions.md` (×3), where "collector" means a **stream
collector** (`collect`, the retired `values` spelling) and has nothing to do with memory — and
`concurrency/await.md` §1, where "the collector inherits the failure it was waiting on" means the
task collecting *results*. A `borrow` sweep (run for R274.2) hits three more: `types/stream.md` §4's
"`lines(fd)` borrows it", which is **handle** ownership and not a string slice — in the same file
and two hundred lines above a site R274.2 does change, so this is the one most likely to be
mis-swept; `types/enum.md`'s "borrows `match`'s per-field rules"; and `bindings/wildcard.md`'s
"borrows assignment syntax". State this group in the ruling. An unlisted innocent reference is how
the next sweep creates a defect while fixing one.

---

## R274 — Memory is atomic reference counting; the `lval` returns to 16 bytes

**Question.** What owns lifetime, and is it sound without a tracing collector?

**Lead with the corpus's own anchor.** variables-internals §1.1 closes its R170 escape-hatch table
with the verdict already written, and R274 should quote it rather than argue the point fresh:

> **forking the GC is the self-hosted runtime on an installment plan** — the moment this project
> owns the collector's invariants, it owns a collector. Declined now; reserved, deliberately,
> beside the string refcount-completeness theorem (string-representation §11.1, R169) for a future
> self-hosted backend, **which would take the 16-byte union and string refcounting together**.

R273 and R274 *are* that reservation being drawn — as a package, of exactly those two things, in
the order the spec predicted. This is the strongest ground available for the ruling, it costs one
quotation, and per this plan's own check 4 a ruling that does not quote its own corpus is not
finished. The same paragraph is also the one being rewritten, so the quotation has to be lifted
before the edit, not after.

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
  immortal-refcount trick" generalizes into this class). Atomicity is chosen **for simplicity, and
  the cost is accepted** — not mitigated away. strings-internals §11.1 already states the
  objection in its sharpest form and the ruling must quote and answer it rather than answer only
  its first half: a refcount costs "an inc/dec on **every `lval` copy and drop**, the most frequent
  operation in the runtime," *and* "because immutable strings are exactly the values safe to share
  by reference across tasks, the counts would have to be **atomic**: cross-core contention on every
  shared hot string." Both are conceded. The answer is that the contention is **purchasable later
  and per-object**, by techniques needing no language rules (the mitigations below, plus the
  small-string option in §3), while the semantic complexity of the non-atomic alternative is
  **not** purchasable later — it would have to be in the language from the start. Simplicity now,
  measurement later, in that order and on the record.
- **Non-immortal `const` is now counted, and this is the regression to price.** tables-internals
  §3's count-free citizens are "**const tables** (deeply immutable, never split — nothing to count,
  which is why cross-task const sharing is free)" — *all* const tables, not the module-level ones.
  The immortal class above covers only module-level, comptime-folded, capability, and singleton
  values. So a `const` built at run time — every `const snapshot = original`, every deep-`const`
  capture (functions §2.1), every `const` shared across a spawn boundary — moves from **zero
  bookkeeping to atomic bookkeeping**. It needs no COW discriminator (deeply immutable, never
  splits) but it needs a lifetime count, and merging the two counts is exactly what makes the
  previously-free case cost. "Cross-task const sharing is free" becomes "costs two atomics," and
  since `const` sharing by reference is *the* reason the counts must be atomic at all, this is both
  R274's largest performance regression and its central justification. State it as one fact, not
  two.
- **The count is signed, and saturation is sticky.** Two decisions, one comparison. Under Go the
  count was a COW discriminator, so both failure directions were survivable: overcount meant a
  spurious split and 31-bit saturation "degrades to exactly the sticky behavior — safe" (R200).
  Under RC, overcount leaks and **undercount is a use-after-free** — so saturation must be
  **sticky and must never wrap**, which R200 recorded as a safety extreme and R274 promotes to a
  soundness requirement. A **signed** count then buys the matching guard at the other end: an
  over-release goes 0 → −1, trappable, where an unsigned count goes 0 → 2³¹−1 and the object
  silently never dies, indistinguishable from a live one. One signed range check catches both ends,
  the sign bit costs one bit of a field with a billion of headroom, and the choice is
  forward-compatible with biased reference counting, whose shared counter is signed by
  construction. R200's flag word (immortal bit + 31-bit share + 32-bit holes) keeps its shape; the
  share field is reinterpreted as signed.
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
  taught to read the tag). Note the 24-byte claim lives in **three** files, not the two the
  internals sweep suggests: `build/compiler.md` (§7.1's heading and body, §11's resolved entry),
  `internals/internal-representation-of-variables.md` (§1, §1.1), and `types/functions.md` §1 —
  the last of which appears in no other sweep list in this plan.
- **The proto axis fuses into the table block, and the applied set is interned.** §4 currently
  describes the protocol axis as "a small vector of `(protoId, *stateStruct)` pairs," which is N+1
  allocations for N protos — routine with §7's transitive requirements — and N+1 counted objects to
  tear down. Because §1.4's header is fixed-size and the entry columns are separately allocated,
  the per-table proto state can live **inline in the table block after the header**, reached at a
  constant offset, with `apply` rebuilding the block rather than growing it. What the block points
  at is an **interned applied-set descriptor** (ordered protoIds, state offsets, total size, and a
  **drop list** of counted field offsets for RC teardown) which is a compile-time `.rodata`
  constant for the static `apply` operator, since that form's set is statically known including
  §7's expansion; runtime interning is needed only on the `applyDynamic`/`unapply` paths. Four
  things follow, each needing a sentence in the spec rather than an implementation note:
  - **Ordering is observable, so the descriptor interns ordered sequences.** protocols §8 yields
    `@@tab` as "an application-ordered list," json §2.1 emits `@@` sections in application order as
    "the requirement-safe replay order, a requirer never preceding its requirement," and §8 adds
    that the order is "**not** semantically load-bearing… nothing dispatches on order." So order
    never reaches a hot path but cannot be canonicalized by protoId, and the descriptor's array
    order *is* the application order — an observable property costing zero extra storage, with
    `@@` and JSON both walking it.
  - **Reaching the state costs no chase; learning its offset sometimes does.** The offset is a
    compile-time constant wherever the concrete applied set is known, and at a polymorphic `@P`
    boundary — where `@person` may be satisfied by `[] apply employee(…)` at a different offset —
    it needs the descriptor plus §4's existing tiny scan, cacheable per site by descriptor-pointer
    compare.
  - **Applying to a shared table splits it.** `&tab.applyDynamic(p)` is an ordinary mutation
    requiring a `var`, so count > 1 splits first and the split deep-copies the proto state and
    increments its counted members. §6.3's "no `@P` promise can be broken by someone else's later
    apply" is *true because of* this, and the mechanism is not currently stated.
  - **§1.4's one-cache-line claim needs qualifying** to proto-free tables; a proto-bearing table
    spans two or more lines. Correct trade against a dependent load, but the sentence goes false
    unqualified.
  - **§4 asserts the density and should state the mechanism, not a sum.** "Protocol state gets
    C-struct density" is currently a claim with one datapoint (datetime sized at ~24 bytes, R133).
    Per the byte-figure rule above, the fix is not arithmetic but the invariant the arithmetic was
    standing in for: **a protocol member costs its declared width, where the same fact held as a
    table entry costs a key `lval` beside a value `lval`.** So a scalar member is one unboxed word
    against two boxed ones, in one allocation against the header-plus-two-columns the entry form
    needs — and the ratio follows from the mechanism on any future layout rather than being
    recomputed on each one. Worth stating in §4 as the structural form of R194's rationale, and
    worth stating in `types/tables.md` as well, because together they say what the corpus currently
    only implies: **protocols are the record mechanism and tables are the collection mechanism**,
    and the representation is what makes that true rather than stylistic advice. (An earlier draft
    of this plan computed the comparison and got it wrong, mixing the retired 56-byte Go header
    into the post-pivot side — which is the byte-figure rule earning itself inside this document.)
  - **One question to settle: how wide is an unboxed `string` member?** §4 unboxes fields to
    declared types, giving `duration` an `int64` rather than an lval. A string's inline-vs-pointer
    discriminator has to live somewhere, so the field wants a full 16-byte string lval; narrowing
    it to a pointer costs every short `name: "Lucas"` its inline tier. "Unboxed" should mean "not
    behind an `any` box," not "narrower than a string lval" — but §4 does not say so.
- **Table keys reopen, and the ruling must dispose of them.** tables-internals §1.3 rejects a
  16-byte key on two grounds, and R274 kills exactly one: "**16 bytes is the forbidden union.** A
  `{meta, word}` key needs `word` to be sometimes an int scalar and sometimes a string pointer —
  exactly the maybe-pointer word Go's precise GC forbids (value-representation §1.1's theorem,
  **striking a second time**)." That is the theorem this ruling retires, so the 16-byte key union
  becomes **legal**, and §6's deferred side-array-index scheme loses its entire reason for being —
  its selling point was "an index, not a pointer, so the GC objection vanishes," and with no
  objection left the simpler union dominates it. The second ground **survives untouched**: "8 bytes
  died by our own ruling" rests on R195 pinning the cap to entry count and "**never key
  magnitude**," which is a language ruling no backend change can reach. So: 24 → 16 becomes
  available for keys, 8 stays dead, and §6's knob is retired rather than answered. Whether to
  *take* the 16-byte key is measurement-driven and may stay on the shelf — but it cannot stay on
  the shelf for the reason currently written there.
- **R274.3, the table header: Go's layout tax comes off, and §1.4's accounting moves out.** §1.4
  prices the header at "56 bytes → **Go size class 64** → the whole header is one cache line," and
  every line item in that sum is a Go artifact: `entries: []entry` is a **24-byte Go slice header**,
  and `intIdx`/`strIdx` are spelled as Go `map` types. Giving the values column its own inline
  `{len, cap}` header — the same move strings make with count-and-length — reduces the table's
  entries field to one pointer, and the header shrinks even while gaining the proto descriptor
  pointer, **still inside one cache line**. Per the byte-figure rule, §1.4 keeps the structural
  claim (one cache line) and the derivation that empties the flag word; **the line-item sum moves
  to `runtime-implementation.md`**, which is where a reader who wants the arithmetic should find
  it and where it can drift without falsifying a spec. Three further consequences the sweep must
  carry, because each changes a claim and not merely its wording:
  - **The single packed flag word splits.** §1.4 packs immortal bit + 31-bit count + 32-bit holes
    into one word to make its budget. Under RC the count must be independently atomic, so it
    becomes its own atomic i32 (sign carrying immortality, per the signed-count decision) with
    holes beside it as a plain u32. The soundness argument is COW's and should be stated: holes are
    written only by a sole owner, because any write to storage with count > 1 splits first — so
    **the count must be atomic and holes must not be**, and the discipline that makes that safe is
    the one R274 already relies on. Note the *structural* claim survives the split (the counts
    still fit a word pair, the header still fits a line); only the packing changes.
  - **§1.3's entry and key claims become mechanism.** "A list entry is **24 bytes, not 48**"
    becomes **"a list entry is one `lval`, not two"**; "Keys: 24 bytes where stored" becomes "keys
    cost an `lval` where stored, and nothing in the keyless modes." §1.4's PHP comparison becomes
    the structural one (our element is the value alone; PHP's packed `Bucket` carries a value, a
    hash, and a key pointer even for a list). All three are *better* claims than the figures they
    replace — see the byte-figure rule — and none of them needs recomputing on the next layout
    change.
  - **§1.3's deferred 16-byte key scheme is obsoleted rather than retired.** Its goal was to reach
    one word per key from one-and-a-half by an index into a side array; the `lval` shrinking
    reaches it directly, and the punned `{meta, word}` union it was working around is now legal
    (see the keys bullet above). The 8-byte key stays dead by R195.
  - **§1.5 is in scope too, and was in no earlier list.** Three sites. R201's fingerprint-word
    revival condition cites "the header's 64-byte size class holds one spare word of allocation
    slack (§1.4 is 56 bytes)" — a derived sum that both changes and, per the byte-figure rule,
    should not be there at all; the claim it supports ("the cost would be cycles only, zero
    marginal memory") *survives and strengthens*, since the new header leaves more slack, so state
    the slack structurally. The map **hysteresis** rule rests on "Go maps release nothing anyway,"
    which dissolves — `hashbrown` can shrink — so no-shrink-back has to stand on thrash avoidance
    alone, which it does. And R274.4's null payload **adds a rung above §1.5's nil-ness ladder**:
    the dispatch now tests the payload before it tests `keys`. The swiss-group argument for the ≤8
    linear scan is **unaffected and vindicated** (a ≤8-entry table is still one group, and
    `hashbrown` is the same lineage) — leave it alone.
- **tables-internals §2 re-grounds, and comes out stronger.** An entire section — *"Why Go's map is
  trusted with the lookup half"* — rests on facts that are now ours: Go 1.24's Swiss Table over
  extendible hashing, AES hashing with a per-process seed, "pointer-free key/value groups are
  noscan to the GC," and "the pinned toolchain (compiler §0) inherits map improvements for free."
  It was in **no earlier sweep list**, and it is the plan's own re-ground-don't-delete class: the
  section's **lesson is its last sentence** — "a restrictive API is what buys the fast
  implementation," drawn from C++'s `unordered_map` being slow *by standard-committee contract*
  while Go's no-interior-pointers bet left its runtime free to move entries. That argument
  transfers to `hashbrown` intact (same abseil lineage, same freedom), and it **strengthens**,
  because our index is more restrictive still: it stores *indices into the columns*, never keys, so
  nothing can point into it and nothing may iterate it (§2 of this plan). The C++ cautionary tale
  and the Luna-eats-its-own-cooking conclusion both stay; only the vendor changes.
- **R274.4, the empty table is a null payload, and R199's singleton is subsumed.** §1.4's singleton
  exists so `[]` costs zero allocations, `[] == []` hits the shared-storage pointer fast path, and a
  block shared by every task carries no maintained count — and it pays for those with the
  "count-free, flagged always-shared… immortal-refcount trick" machinery. A null payload word
  delivers all three properties and deletes the machinery: zero allocations because there is no
  object, `0 == 0` as the equality fast path, and nothing to count because nothing exists. The
  honest trade to record: the singleton let empty tables read through R200's ordinary nil-ness
  dispatch, where null needs an explicit test — but a register compare against zero is cheaper than
  the dependent load it replaces, so the branch is not a regression. Null means **no entries and no
  protos**; a table bearing only a stateless protocol still needs its header. This rewrites §1.4's
  R199 paragraph and amends the audit row below: the singleton does not survive into the immortal
  class, it is subsumed, which is the better outcome.
- **R276's error chain is covered by mechanism 1, and R274.1 must say which.** R276 attaches
  cleanup failures through a `previous` field on `error` — the one place the design deliberately
  builds a chain of heap edges — and then cites R274.1 for the termination of its fixpoint drain.
  Left implicit, the theorem is cited by the thing that adds edges to it. It is in fact covered by
  COW generation ordering: attaching to an error whose count exceeds 1 splits, so the chain is
  generation-ordered like any other storage and cannot close. Say so in R274.1 as a worked case, so
  R276's citation stands on something.
- **Mitigations recorded, in reach-for order.** (1) Aggressive immortalization — which is also the
  mitigation that actually targets the shared-hot-string case, since literals and comptime-folded
  strings are immortal and those are most of what gets shared. (2) Count elision for scope-local
  inc/dec pairs with no escape. (3) **Biased reference counting held in reserve** — explicitly
  because it is a per-object *implementation* technique needing **no language rules**, so
  non-atomic performance stays purchasable later without buying back semantic complexity; the
  signed count above keeps this reachable. One honest limit to record with it: BRC gives the owner
  thread the fast path and every other thread a slower one, so it does **not** help a `const`
  genuinely shared by many tasks — the case the previous bullet prices. For that case the levers
  are immortalization and, if measurement demands it, the small-string copy option (§3). Do not
  present BRC as the answer to contention it cannot reach.
- **R274.2, strings have no borrowed tier: slicing copies.** The `borrowed` descriptor tier and the
  `isBorrowed` flag are **deleted**. Every string is inline or `owned`; `slice` and every extractor
  built on it allocate.

  *Why, and why now.* Under Go the pin was invisible machinery — interior pointers, no count, and
  the GC kept the parent alive for free, so a slice cost one descriptor and the retention was a
  documented footgun with `copy` as the escape hatch. Under RC none of that holds: the borrowed
  tier would need an **explicit reference to the parent**, a count on it, and a drop path — so it
  stops being free exactly when its hazard stops being theoretical. And the hazard is the real
  motive: a slice keeps its whole parent alive for as long as the slice lives, which under
  deterministic destruction becomes a retention bug users can actually observe and reason about,
  and cannot fix without knowing to reach for `copy`. Specifying the borrowed tier under RC costs
  more than deleting it. The construction use case it was partly serving has a better answer
  already in the language: `stringBuilder`.

  *What it buys.* (1) **R274.1 gets stronger, not merely preserved**: with no borrowed tier *and*
  the fused block (R274.5 — the two are needed together, since a separate descriptor still holds
  an edge to its buffer), the string value graph has **no heap edges at all** — an inline string
  references nothing, an owned string *is* its bytes, and nothing else exists. The
  refcount-completeness theorem stops needing an acyclicity argument and becomes trivial, and
  strings-internals §11.1's own phrasing ("an owned buffer references nothing") turns out to have
  assumed this shape all along. (2) **`copy` loses its string role entirely**
  and becomes a universal no-op on strings, which deletes a required idiom from the user's
  vocabulary; R169's worry about "promoting `copy` from optimization to memory-correctness
  obligation" dissolves because there is no obligation left to promote. (3) A descriptor flag bit
  is freed. (4) Unbounded parent retention, the one memory pathology strings had, is gone by
  construction.

  *What it costs, priced honestly — the ruling must not undersell this.* `slice` goes **O(1) → O(n)
  in the slice length**, and with it `before`/`after`/`between`, `trim` and family, `split`, and
  `lines` over an in-memory string: each piece is now an allocation and a copy. The worst
  realistic case is line- or field-oriented processing of a large in-memory string, which goes from
  one buffer plus N descriptors to N buffers. Two things bound the damage and both should be
  recorded. First, pieces at or under the 8-byte inline tier allocate **nothing** — which covers
  most delimiters, fields, and short tokens outright. Second, streaming sources were never
  borrowing: `lines(fd)` reads from a descriptor and already materializes each line, so the
  idiomatic large-input path (io §6, and `examples/tree-grep.md`) is **unaffected**.

  *One genuine improvement to fold in, not a cost.* strings-internals §9 currently says
  `codepoints()` yields "borrowed slices into the parent" for non-ASCII elements. That was always
  needlessly pessimistic: a codepoint is at most **4** UTF-8 bytes and the inline tier holds
  **8**, so *every* codepoint fits inline. `codepoints()` becomes allocation-free for all input,
  not just ASCII. `graphemes()`/`characters()` is the one view that genuinely regresses, since a
  cluster has no length bound — ASCII, Latin-with-combining, and single CJK clusters all fit
  inline, while long ZWJ emoji sequences allocate per element. That is an acceptable place to pay:
  grapheme iteration already does break-table lookups per element and was never the cheap view.
  `bytes()` is unaffected — its elements are `byte` scalars, and the stream holds its immutable
  source the way every string-derived stream does (stream §4, R105), which is not a slice. (Fix
  §9's loose wording while there: it calls `bytes()`'s elements "borrowed views," which they are
  not and never were.)

- **R274.5, an owned string is one allocation: a count, a byte length, and the bytes.** Numbered
  after R274.4 but placed here, because R274.2 is what makes it possible and the two are one
  decision about strings under RC. Today §2 makes an owned string **two** heap objects: a 16-byte
  descriptor `{length, ptr}` behind `dataPtr`, plus the buffer. Under RC that is wrong in two ways
  at once. **The count has no home** — the plan named no field for it anywhere — and **R274.2's
  headline claim is false as written**: with the borrowed tier gone the descriptor still holds one
  edge to its buffer, so the string graph is a two-level tree, not "no heap edges at all." Fusing
  them fixes both. The block is `{count, length, bytes…}`, the `lval`'s payload points at it
  directly, the descriptor-as-separate-object disappears, and with it a **dependent load on every
  long-string read**. The theorem then becomes literally true, and strings-internals §11.1's own
  phrasing already assumed the fused shape ("an owned buffer references nothing").

  **No capacity is stored**, because strings never grow: the allocation's extent is recoverable
  from the header. State the spec sentence as that invariant rather than as a field list, because
  it is what the one exception needs.

  *The one exception, and it is a stated guarantee.* stringBuilder §5 specifies `build()` as
  **O(1), sharing the buffer under COW** — the builder stays usable, and the copy happens only on a
  later append — and **R99 retired `take()` on exactly that ground** ("redundant under
  copy-on-write"). But a builder's buffer **grows geometrically**, so its allocation exceeds the
  built string's length, and that string cannot derive its extent from its length. The premise
  holds for every string born of interpolation, `join`, or slicing; it fails for the one born of
  `build()`. **The O(1) guarantee is kept and the mechanism is deferred to implementation** —
  several routes work (recording the allocation's extent or its size class in the header's existing
  padding, which costs nothing and keeps `build()` flat; a right-sizing realloc within a size
  class; an exact-size copy at the cost of reopening R99). What R274.5 must *do* is name the
  guarantee as load-bearing and the derive-from-length rule as having this one exception, so the
  implementation that picks a route knows what it must preserve. Do not let the spec assert
  derive-from-length flatly — that is how R99's reasoning gets quietly invalidated later.

  *Two deferrals this opens, both for §11 with a reason rather than decided here.* The fused
  header's padding is also the natural home for §6's **cached hash** (a 32-bit hash fits; a 64-bit
  one does not, so the two compete for the space — worth saying, since §6 defers the hash without
  knowing a competitor exists). And **descriptor-SSO** reopens: §2 rejected it for adding "a fourth
  representation to branch on," and with the descriptor gone there is no fourth representation, so
  the 9..15-byte band's second allocation could disappear for free. Both are implementation-shaped
  and neither is decided now; the point is that R274.2 and R274.5 together *move* two §11 entries
  whose stated grounds they remove.

- **R274.6, the calling convention: arguments borrow, returns transfer.** Decided in session 1,
  and in no earlier draft of this plan — a tracing collector made argument and result ownership
  a non-question, and removing it from `functions-internals` §4 exposed that nothing in the
  corpus answered it. Three rules plus one obligation:
  1. **Argument transport borrows.** Calls are synchronous, so every reference the caller holds
     outlives the call; neither the call site nor the uniform entry adjusts a count to move
     arguments *in*, and the boxed positional array is the caller's to own and release.
  2. **A parameter is counted when the callee writes, stores, or returns it**; otherwise the
     binding is a borrow. The write case is the load-bearing one and an **unqualified "arguments
     borrow" is unsound without it** — variables §5 makes a non-`&` parameter mutable with value
     semantics supplied by copy-on-write, and COW's split decision reads the count
     (tables-internals §3), so an uncounted written parameter would leave the count
     under-reporting live references and the callee would write **in place**, mutating the
     caller's value. (An earlier form of this decision said only "arguments borrow"; the hole
     was found while applying it, which is check 5 earning itself — the spec's own
     pass-by-value sentence was the counterexample.)
  3. **Returns transfer.** Borrowing a result is unavailable: the callee's frame is gone.
  - **The obligation**: a function returning one of its parameters **must increment it**, since
     it is handing out a reference it held only for the call's duration. Omitting it is an
     *undercount* — a use-after-free, not a leak — and it reads like a missing optimization,
     which is why it needs writing down.
  - Being per-literal, the **uniform entry knows which of its own parameters need the
    increment**, so the dynamic path costs no more than the static one: no descriptor bit, no
    runtime test. And none of this is user-visible — "borrow" is about count traffic, never
    about mutability.
- **"Trampoline" is retired as a term; the two call entries are `native` and `uniform`.** The
  word named a mechanism this thing does not have (a trampoline is a thin stub that *jumps*),
  while the entry does substantial work — binding, defaults, named resolution, boxing. "Uniform"
  names the defining property instead: its signature is identical for every function in the
  program, which is exactly what makes an unknown callee callable. `dynEntry` → `uniformEntry`;
  4 sites in `functions-internals` plus one `index.md` row. `functions-internals` §4 gains a
  **§4.0 motivating the split** (why one typed entry cannot serve a call through an `fn`-typed
  slot). **Still open, one word**: `compiler.md` §7.3 uses "trampoline" for an unrelated thing —
  the wrapper around a task body that resolves its promise and drains defers — and that one is
  genuinely a wrapper, so "task-entry wrapper" would fit if it is ever worth the edit.
- **Two corrections folded in.** First, `&` is a pointer to the **binding slot** for every type,
  not just scalars, because a COW split through a reference must repoint the caller's binding: a
  callee holding only the storage pointer physically cannot publish the fresh block back to the
  caller's `lval`. This is a **pre-existing defect, not a pivot consequence** — it is equally wrong
  under Go hosting — and the ruling should say so, since it is one of the few genuinely
  semantics-adjacent edits in the session. Second, the stale phrase "or a `use`-capture of a `var`"
  (that capture having been deleted, functions §2.2) has **three** live sites, not one:
  variables-internals §1 twice, including the claim that an escaping capture **boxes** the scalar,
  and functions-internals §3's "one deliberate exception is unchanged from value-representation
  §1." concurrency §2.1 and §2.2 already record the capture as gone and need no edit.

**Rejected alternatives, recorded.** Non-atomic counts with a copy-at-task-boundary discipline:
sound, and it costs a chain of semantic rules (const copied at spawn, share-only-when-provably-
dominated, a special atomic class for stream referents, a borrow-domination analysis, identity not
preserved across boundaries) *all* of which exist solely to keep the counts non-atomic — and all of
which atomic counts dissolve. Mixed atomic/non-atomic by object class: possible (Rust's `Rc` and
`Arc` coexist) but requires per-object agreement, hence a header bit and a branch at every inc/dec,
plus a soundness obligation spanning the whole compiler whose failure mode is a race or a
use-after-free.

**Superseded text to find and replace** (grep targets, so the sweep needn't hunt). Two of these
**span a line break** in the source and will not match a single-line grep: the
value-representation §1 "stable object" phrase wraps after "already names a", and the strings
§11.1 "hottest path" phrase wraps after "costs on the". Grep the first half.

- tables-internals §3: "**It is not garbage collection.** Lifetime and freeing are Go's GC's,
  entirely"; "an **overcount is safe**"; "when in doubt, count high" is always legal"; "Saturation
  of the 31-bit field degrades to exactly the sticky behavior — safe."; "**The arithmetic is plain
  and non-atomic**"; "**Two count-free citizens**" (the const half, per the pricing bullet above —
  the singleton half survives as immortal). Plus §1.3's first bullet and §6's 16-byte key knob, per
  the keys bullet above.
- tables-internals **§2 entire** ("as of **Go 1.24 a Swiss Table** implementation"; "pointer-free
  key/value groups are noscan to the GC"; "The pinned toolchain (compiler §0) inherits map
  improvements for free") — re-grounded, not deleted, per the §2 bullet above. And **§1.5**: the
  "§1.4 is 56 bytes" slack figure, and "no shrink-back thrash; **Go maps release nothing anyway**".
- concurrency **§7**, three sentences in the *guarantees* section — the worst place in the corpus
  to leave this wrong, and listed under R273 in an earlier draft when it is R274's: "copy-on-write
  refcounts are touched single-threaded and are **non-atomic**"; "frozen `const`s, which are
  immutable and carry **no refcount** (§2), so they are safe to read concurrently with no
  synchronization"; "the runtime interiors need no atomic refcounting or locks". The first and
  third become atomic; the second is **the exact claim the const-counting regression prices**, so
  it must be rewritten there and not merely softened.
- value-representation §6: "`lval`s are collected by the Go garbage collector."; §6.1 entire
  ("**Copy-on-write sharing bookkeeping is non-atomic**"); §1.1 entire (the 24-byte argument);
  §1's "shares the `lval`'s pointer, which already names a stable object".
- strings-internals: §1's "**Go GC owns lifetime.** There is no manual refcounting and no manual
  free"; §2's tier table, whose lifetime column reads "Go GC" and "Go GC via the parent (§7)" and
  whose `borrowed` row is deleted outright (R274.2) — **and whose `owned` row's `{length, ptr}`
  layout is replaced by the fused block, R274.5**, which also rewrites §2's "a pointer to a
  16-byte **descriptor** behind `dataPtr`" framing and the inline-or-pointed-to branch that follows
  it (the branch survives; what it points at changes); §3's no-refcount stance and its "Go's GC keeps
  [the parent] reachable, so a slice never dangles"; §7 entire (R274.2); §9's "borrowed slices into
  the parent" for `codepoints()` and `graphemes()`; §10's "No refcount (immutable), no COW" and its
  slice/`copy` rows; §11.1's "**The refcount-completeness theorem — true, kept, and rejected.**"
  and "It is rejected today because it buys nothing and costs on the hottest path". Note §11.1
  itself names the sites — "'No refcount' (§1, §3) stays load-bearing" — so §1 was always in scope.
- compiler §7.1 ("The `lval`: a three-word Go struct") and §11's "**Resolved: the `lval` under Go's
  precise GC**" entry, which R273's section list covers but this target list must name, since the
  16-byte claim is what changes.
- concurrency §2: "copy-on-write refcounting is **non-atomic** (value-representation §6.1)". And
  **§2.3**, which no earlier list named: the taken mark needs "**no atomic**… the same discipline
  that lets the eager copy **skip atomic refcounting** (§2)". The mark's write-once-then-read-only
  argument stands on its own and is untouched; the clause that leans on non-atomic counts for
  corroboration is the half that goes.
- **channels §4**, in no earlier list and the same re-ground-don't-delete shape: the sent value
  crosses "by the spawn taxonomy (concurrency §2.1), unchanged: copyables are **eagerly
  deep-copied** in (**the non-atomic-refcount argument**, concurrency §2, forces eagerness here
  exactly as at spawn)". Eagerness survives — it is the data-race guarantee, per the taxonomy
  bullet above — but the thing named as *forcing* it is exactly what R274 retires. The `const`
  shares / streams transfer / promises forbidden clauses in the same bullet are untouched.
- **await §2**, likewise unlisted: a never-awaited promise's "result is dropped when the promise is
  **collected by the GC**". Under RC the drop is deterministic — the result is released with the
  promise binding — and R275 then supplies the precise timing (phase 3 of scope exit, the join
  having happened in phase 1). Write the minimal true replacement here in session 1 and let R275
  refine it with the phase cross-reference in session 2; do **not** leave "GC" standing through a
  session on the theory that session 2 will reach it. The error-elevation rule in the same sentence
  is untouched.
- **Do not** delete value-representation §1.1's *recovery* where it is cited for homogeneous
  pointer-free storage (tables-internals §1.2 and §1.3's third bullet cite it that way, not as the
  theorem). Re-ground it: under RC the argument becomes stronger and simpler — a pointer-free block
  carries no per-element count traffic at all — but "noscan", a Go GC term appearing seven times
  across the three internals files, needs replacement vocabulary chosen once and applied uniformly.

**Sweep.**

- `internals/internal-representation-of-variables.md` — §1, §1.1, §2.1, §6, §6.1. The heaviest
  single file, and the one holding the retired theorem nine other sites cite.
- `internals/internal-representation-of-tables.md` — **§1.1 through §6, which is the whole file.**
  §3 substantially, plus **§1.1** (the `isUndefined` tombstone, which should be the all-zeros lval
  so a zeroed column is a valid tombstone array — reserving typeid 0 for `undefined`; and the
  derivable-mode framing survives intact), **§1.2** (the recovery citation), **§1.3** (first bullet
  dies, second survives, both byte claims become mechanism, the deferred key scheme is obsoleted),
  **§1.4** (rebuilt per R274.3 and R274.4: the Go slice header, the two Go `map` types, the
  56-byte sum and Go size class *moving out* rather than being recomputed, the list-mode waste
  figure, the PHP comparison restated structurally, the split flag word, and the R199 paragraph),
  **§1.5** (three sites, per R274.3's last sub-bullet — in no earlier list), **§2**
  (re-grounded entire, per its own bullet — in no earlier list), **§4** (the proto axis), and **§6**
  (the 16-byte key knob retires). An earlier draft listed §3 alone, then §1.1–§1.4 + §4 + §6; the
  honest answer is that **every section of this file is in scope**, and it is the second-heaviest
  in the sweep. §5 (const tables, two paths) is the one section that needs only its boxing
  sentence re-read against the new `lval`.
- `declarations/protocols.md` — §4's applied-set vector claim and §6.3's unstated split mechanism;
  §8's ordering sentences are **confirmed correct** and need no edit, which is worth noting so the
  sweep leaves them alone.
- `internals/internal-representation-of-strings.md` — **§1, §2, §3, §7, §9, §10, §11.1**, and §6
  gains a deferral note (R274.5's padding competitor). The plan previously listed §3, §7, §11.1;
  §11.1's own cross-reference ("§1, §3") was the tell. §7 is deleted and rewritten by R274.2, §2
  loses a tier **and gains the fused block** (R274.5), and §11's deferred list moves two entries.
- `internals/internal-representation-of-functions.md` — including §3's stale `use`-capture
  exception.
- `internals/internal-representation-of-streams.md`.
- `concurrency/concurrency.md` §2, **§2.3** and **§7** — §2's non-atomic citation, §2.3's
  skip-atomic-refcounting corroboration, and §7's three refcount sentences in the guarantees section
  (reassigned from R273, per the grep targets above). §3, §8 and the intro belong to R273,
  §3.1/§6/§6.1 to R275. Four different rulings touch this file in two sessions, so **do it in one
  pass per session** and reconcile, rather than four drive-by edits.
- `concurrency/channels.md` §4 and `concurrency/await.md` §2 — both per the grep targets above, and
  both unlisted until the `non-atomic`/`GC` axes were run against the file list rather than the
  reverse. `channels.md` is also R275's (§5) and R277's (§3, §5, §6), and `await.md` is also
  R273's (§1, §4): same one-pass-per-session rule as `concurrency.md`.
- `types/tables.md`; `bindings/variables.md` §5.1; `types/functions.md` §1 (the 24-byte sentence).
- `types/stringBuilder.md` §5 — R274.5's exception. The `build()`-is-O(1)-under-COW guarantee and
  R99's `take()` retirement that rests on it both stand; what the sweep adds is that the guarantee
  is now load-bearing for the string block's layout, so neither can be weakened casually. (The
  file is also in R273 group (c) for "Go-backed" and in R276's sweep — one pass.)
- **R274.2 adds three files no other ruling in this plan touches**: `types/string-api.md` (§2's
  position/offset note, §6 `slice` and the `before`/`after`/`between` extractors, §8's splitting
  pieces, §9's views, and §11's resolved `slice` entry — every "the result borrows" and every O(1)
  that is now O(n)), `types/string.md` (its one-line pointer at the representation spec names
  "borrowed slices"), and `types/stream.md` §4, whose restart discussion reaches for "a string
  slice borrowing its parent's buffer (string-api §6)" and loses its referent. That last one is an
  analogy, not a rule — replace it rather than deleting the sentence it supports. In string-api the
  affected entries are `slice`, `before`/`after`/`between`, `trim`/`trimStart`/`trimEnd`, `split`,
  and `lines`; `trim` is the one worth a second look, since trimming a large string was O(1) and
  is now a full copy.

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
Two additions:

- **`expressions/defer.md`'s preamble belongs to R274, not R276 — done in session 1.** This entry
  was filed under R276 because R276's sweep touches the file, but the *invalidation* is R274's and
  the replacement motive needs nothing from R276, so leaving it would have left a false claim
  standing for a session for no reason. All three GC sites were swept together in pass 1: the
  preamble, §7's "unlike GC finalization," and §7's "needs nothing (the GC handles it)." The
  record of what was wrong and what replaced it, for the ruling's prose:
  "because garbage collection is non-deterministic (value-representation §6): the GC eventually…".
  Under RC, destruction *is* deterministic, so the opening sentence of the spec that this ruling
  most depends on argues for something that no longer holds. The replacement motive is good and
  must be written: `defer` orders **actions**, not releases — releases are now automatic and
  prompt, while closing, finishing, committing, and logging are not, and no count can infer them.
  This is the single clearest case in the pivot of a ruling invalidating a spec's own rationale
  while leaving its conclusion correct. **Two more GC sites in the same file**, not just the
  preamble: §4's "running at a known point (block exit), **unlike GC finalization**" — which
  survives as a comparison to other languages but no longer contrasts with *our* backend — and
  "needs nothing (**the GC handles it**)," which is the same invalidated-rationale shape as the
  preamble and the one that actually goes false. Sweep all three together or the preamble's fix
  reads as contradicted two screens later.
- **`std/io.md` §4's handle backstop upgrades to a guarantee.** "A handle not closed explicitly is
  released by the runtime eventually (the Go collector), a **backstop, not** [a contract]" becomes
  deterministic release at scope exit — the same change `secret` zeroization gets, and arguably
  more valuable, since file-descriptor exhaustion is a real failure mode where delayed
  zeroization is a theoretical one. Keep `close` as the explicit early-release path, exactly as
  R275 keeps `finish`.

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
| R120 | **ground removed, decision reaffirmed** on the model argument alone (R273) |
| R138 | platform vocabulary re-grounded as frozen-and-documented; the strings-not-enums half is untouched and load-bearing (R273) |
| R140 | unaffected: PCG-64 is pinned and the backend was already declared free |
| R148 | unaffected, and R276's per-resume-state cleanup entry point rides its lowering |
| R149 | determinism basis restated (R273, R278) |
| R99 | unaffected, and newly load-bearing: `take()`'s retirement rests on `build()` being O(1) under COW, which R274.5 must keep rather than quietly cost (R274) |
| R193 | **ground partly removed, both conclusions reaffirmed** (R273): the 64-bit rationale loses its three-word-`lval` clause and stands on 8-byte words plus the determinism-audit surface; cross-compilation stays cheap under a renamed mechanism, and its FFI fence re-grounds from cgo onto libc |
| R201 | unaffected and strengthened: the fingerprint word stays rejected, and its revival condition's "zero marginal memory" gets *more* slack from the new header — but the slack must be stated structurally, not as a byte figure (R274.3) |
| R159 | **ground removed, decision reaffirmed** on the merits; Go alignment demoted to corroboration (R273) |
| R169 | the refcount theorem is **adopted** rather than rejected, and R274.2 strengthens it to an edgeless graph; **the other two bullets of the same review need re-deciding**, see below (R274) |
| R170 | 24-byte layout retired; escape-hatch table kept as history (R274) |
| R192 | FMA hazard retired, replaced by the libm requirement (R278) |
| R195 | unaffected, and load-bearing: it is what keeps the 8-byte table key dead after R274 revives the 16-byte one |
| R198 | unaffected: the keyless modes are a mode invariant, not a GC consequence |
| R194 | unaffected, and vindicated: unboxed struct state is ~4× denser than entry storage for scalar members. Gains an RC obligation (the descriptor's drop list) and one unstated width question (R274) |
| R196 | unaffected: the `isUndefined` tombstone, no free list, and "the tombstone is its own correct return value" all survive. Refined only by making the undefined lval all-zeros (R274.3) |
| R197, R198 | unaffected, and vindicated: the parallel keys column is what makes `keys()` and `foreach (k => v)` order-correct without interleaving, and the rejected 48-byte interleaved entry would have halved list iteration bandwidth. Both byte figures improve with the lval (R274.3) |
| R199 | **subsumed, not generalized**: a null payload delivers all three of the singleton's properties and deletes its immortal-refcount machinery (R274.4) |
| R200 | the count's purpose and failure asymmetry invert; the share field becomes signed (R274) |
| R228, R229 | string-api's resolved `slice` entries need their cost model amended (R274.2) |
| R233 | bundled Go toolchain retired (R273) |
| R102, R105 | unaffected: views stay streams, restart stays free, both resting on immutability rather than on borrowing (R274.2) |
| R205, R250, R254, R262, R115, R117, R119, R142 | **unaffected** — language-level, backend-independent |

**R169 needs more than the theorem.** The audit row above is not enough, because R169 rejected
*three* optimizations and the plan previously addressed only the third. The other two rest on
Go-specific ground:

- **"A separate string heap solves a problem Go has already solved"** — its premise is that
  "strings are expensive to GC… mostly dissolves on this backend: a pointer-free `[]byte` buffer
  lives in a **noscan span**, so the collector never scans string bytes." Go has not solved it for
  us anymore; the noscan argument evaporates entirely. The rejection's two backup grounds are also
  Go-specific and also gone: arenas being "experimental, stalled," and manual memory meaning "the
  first unsafe memory anywhere in the system" — in Rust an arena is safe, ordinary library code.
  **This rejection must be re-decided or re-grounded, not inherited.** The recommendation is to
  re-ground rather than reopen: R274.2 deletes the borrowed tier, so every string buffer is
  independently owned and freed at a deterministic point, and R274.5 fuses it with its header so a
  string *is* one allocation — between them, most of what a private heap was going to buy is
  already bought. Record that as the new ground and keep the rejection.
- **"Deliberate close packing"** survives untouched, and the ruling should say why: its argument is
  about *pinning* ("packed into an arena it pins the whole arena, promoting `copy` from
  optimization to memory-correctness obligation"), which is backend-independent. R274.2 makes it
  moot from the other direction as well, there being no pinning left to worsen.
- The fourth candidate, tier-1 inline, "was never a proposal" and is unaffected.

---

## 2. Non-ruling work

**CLAUDE.md.** "What this repository is" (the reference frontend is Rust), the `src/` layout, the
gate commands (`check.sh` → a cargo-based equivalent), and the `src/specs`/`src/tooling` symlink
note (the reason survives, and transfers: a test reading the spec by its real path would cache a
pass over a file it never opened — `cargo`'s fingerprinting has the same blind spot as Go's test
cache, so the symlinks stay load-bearing for the same reason, not merely by inertia).

**Runtime layout decisions that are implementation, not spec.** These came out of the same design
pass as R274.3/R274.4 but are choices *below* the internals specs, so per the house rule they go in
a new `runtime-implementation.md` beside the code, not in `specs/`. Recorded here only so the pass
that writes them does not re-derive them:

- **The index maps are `hashbrown::HashTable<u32>` side indexes**, boxed so the header holds one
  nullable pointer rather than a 32-byte table struct inline. They store *indices into the columns*,
  not keys — hash and eq dereference the keys column, the way `IndexMap` is built — so a key is
  never stored twice. R200's swiss-group argument is **vindicated rather than revised**: the
  ≤8 linear scan is the degenerate one-group swiss table, and above that it is a real one. Keep the
  two maps monomorphic per R200's "populate only existing key spaces' maps."
- **The index maps never determine observable order**, which is what makes the hasher choice
  semantically free: iteration order comes from the columns and `keys()` from the keys column.
  Consequences worth writing down together, because they look unrelated and are not: the hash can
  be **randomly seeded per process**, which it should be, since `fromJson` builds string-keyed
  tables from foreign documents and that is a HashDoS surface PHP learned about the hard way; and
  R278's comptime determinism is safe **for the same reason**, no seed pinning required. The
  invariant both rest on is one line and worth an explicit test: *nothing may ever iterate an index
  map.*
- **No precomputed key hashes.** Per-process seeding is incompatible with a hash baked into
  `.rodata`, and the conflict dissolves rather than needing resolution: most table keys are short
  enough to be **inline** strings, which have no buffer to cache a hash in, and an inline key is
  one already-loaded word, so hashing it is a multiply-xor with no memory access. Hash caching pays
  only for long heap keys and stays an optional lazily-filled field (strings-internals §6).
- **The keys column needs no header of its own.** It is index-parallel, so its length is the values
  column's and its capacity can be defined to match; one pointer suffices, with the dealloc size
  computed as `cap × sizeof(key)`.
- **Table literals have statically known entry counts**, so they allocate exactly rather than at a
  default capacity — which matters most at the small sizes where the fixed header dominates.
- **We own the allocator interface anyway** (Rust's `dealloc` wants the `Layout` back), so a
  size-class allocator with no per-chunk header is available, and the per-object 8–16 bytes a
  libc-style malloc header would cost is avoidable.
- **Record the per-shape size table there**, since it is the thing every later layout argument will
  want to cite and the thing a regression test can pin: `[]` at 0 bytes; `[] apply person(name:)`
  at 64, one cache line; a list converging on ~16.6 bytes per element at n=100 (keys column and
  both maps null), which is **2× denser than PHP 7.4's 32-byte packed buckets** and is the figure
  §1.3's comparison should be rewritten against; small string-keyed tables at 39–51 bytes per entry
  where the fixed header still dominates; mapped string-keyed tables at ~39.5 per entry at n=100,
  roughly level with PHP's ~37. One caveat worth writing down beside the numbers: the map term is
  lumpy because hashbrown's bucket count is a power of two, so it swings between ~6 and ~10 bytes
  per entry across a resize, and any benchmark that reports a single figure is reporting where in
  that cycle it happened to land. **None of these numbers goes in `specs/`** — not even the two
  comparisons an earlier draft exempted. Per the byte-figure rule at the top of this plan, the spec
  carries the mechanism and this file carries the arithmetic; §4 and §1.3 state the invariant the
  numbers were standing in for, and a reader wanting the sums is sent here. The table's job is to
  be citable by later layout arguments and pinnable by a regression test, which are both
  implementation jobs.
- **The string block is one allocation** (R274.5): a count, a byte length, and the bytes, with no
  capacity field because strings never grow. Three implementation notes the ruling deliberately
  leaves here. The header's padding has **two candidate tenants** and room for one — §6's cached
  hash (32-bit fits, 64-bit does not) or the allocation-extent/size-class byte that keeps
  `build()` O(1) — so picking the extent byte also decides the hash's width, and that coupling is
  easy to miss. **`build()`'s route is this file's choice**, among: the extent byte; a right-sizing
  realloc that is free when length and capacity land in the same size class; or an exact-size copy,
  which is the one route that costs R99 its stated rationale and should be taken only deliberately.
  And the builder must allocate its buffer **with the block header's prefix reserved** from the
  start, or the handoff cannot be a handoff.
- **The allocator's input is known, which is the ground for owning it rather than a hope.** Fused
  string blocks sized from their length, fixed-size table headers, columns at geometric caps, proto
  blocks sized by an interned descriptor: the shapes are enumerable and the lifetimes are
  deterministic under RC. That is a size-class allocator's ideal input, and it is also why the
  system-malloc question is nearly moot — **no Luna value ever reaches `malloc`**, so a libc's
  allocator quality bears only on the compiler's own Rust allocations. Worth stating beside the
  libc deferral (R273), because the two questions look coupled and are not.

**Implementation docs** (beside code, never rulings). `parser-implementation.md` keeps its design —
kind-tagged tree, arena, events/splice/builder, the elision rule, the four junctions including
§4.7.4 — with a header noting the host-language change and its Go-specific references corrected.
Same treatment for `driver.md`, `lexer-testing-plan.md`, `testing-strategy.md`, and
`parser-recovery-plan.md`. New docs arrive with their code: the RC runtime, the IR→CLIF lowering,
the evaluator.

**Testing infrastructure.** Goldens survive as **data** (the `.parse` files: source + tree +
diagnostics). The spec-block corpus survives, extracted from `specs/` at run time. Rewritten: the
corpus harness, the invariant battery, the fuzz targets, and the hand-written mutants (keyed to
literal Go source strings, so a total loss). Three differential modes become available and should be
planned deliberately: interpreter versus native, CLIF-interpreted versus compiled, and later native
versus wasm. *(Counts deliberately omitted: the earlier draft said 41 goldens and 431 blocks where
the tree now holds 42 and 433. Derive them at landing or leave them out — a number in a plan is a
number that drifts.)*

**Go retention** (decided). `internal/ebnf`, `internal/spec`, and `cmd/{ambiguity,gengrammar}` stay
**for now** and may be recreated in Rust later — deleting `internal/ebnf` would take the Earley
recognizer, the exhaustive-generation ambiguity gate, the derivation oracle, `-update`, and the
two-tool reject-set invariant with it, reopening the §4.10 decision. The Go frontend is **frozen**
as a differential oracle and deleted once the Rust frontend passes the same corpus.

---

## 3. Still open, deliberately

- **Biased reference counting** (R274's reserved mitigation), if measurement demands it — bounded
  by the limit recorded there: it does not reach genuinely multi-task-shared `const`.
- **Small-string copy instead of counting.** Below some byte threshold, copying a shared string's
  buffer is cheaper than the atomic traffic of sharing it. A per-object implementation choice
  needing no language rules, so it is purchasable at any time; deliberately not decided now,
  because the threshold is a measurement and R274 chose simplicity first.
- **Whether to take the 16-byte table key** that R274 makes legal (tables-internals §1.3). The
  old knob retires with its GC rationale; a new, narrower one may replace it.
- **libc and static linking** (R273, deferred with the option set named). The three artifacts
  decouple — only the runtime linked into compiled programs has a stake — so the decision is
  glibc-dynamic now and movable later with no language change. The target end is **no libc**, which
  is Go's own position and which the pivot's ledger already pays most of (scheduler, allocator,
  libm, no host unwinding), leaving startup, syscalls, and DNS. The eventual rule is expected to be
  **per-program**: no FFI → no libc → unconditionally static; FFI → libc → dynamic, which is
  compiler §1.8's existing cgo fence re-grounded.
- **How `build()` stays O(1)** against the fused string block's derive-the-extent-from-length rule
  (R274.5). The guarantee is **not** open — R99 rests on it; only the mechanism is, and it is an
  implementation choice recorded in §2.
- **Descriptor-SSO and the cached hash** (strings-internals §11, §6). Both had grounds R274.5
  removes — SSO's "a fourth representation to branch on," the hash's silence about where it would
  live — so both want re-deciding rather than inheriting. Neither is urgent.
- **Wasm**, and with it wasm32-versus-`memory64`, the second `lval` layout, and task suspension
  without stack switching.
- **The doubly-pathological channel leak** stays accepted (R277); revisit only if real cases appear.
- Recovery (`parser-recovery-plan.md`) is unaffected in design and must be re-landed in Rust.
- **Not open, recorded so it stays closed:** atomic counts (R274, decided for simplicity, cost
  accepted), no borrowed string slices (R274.2), task kill (R120, reaffirmed), per-task heaps
  (reaffirmed), the GOOS/GOARCH spellings (R273, frozen), 64-bit-only targets (R193, reaffirmed on
  its surviving half), the Go-map section's API lesson (tables-internals §2, re-grounded onto
  `hashbrown`), and R169's separate-string-heap rejection (re-grounded onto R274.2). Each of these
  has a *removed* Go rationale and a *retained* decision, which is exactly the shape that invites
  accidental reopening by a later reader who finds the old ground deleted.

---

## 4. Sequencing

Three sessions, each ending in a reviewable diff:

1. **R273 + R274** (including R274.1 through R274.5), **split into two passes — table work first,
   then string work.** The session is the large sweeps, and they share most of their files
   (`compiler.md`, the five `internals/` specs, `index.md`). It also carries, via R274.2 and R274.5,
   `types/string-api.md`, `types/string.md`, `types/stringBuilder.md`, and `types/stream.md` §4;
   tables-internals has grown from §3 alone to the whole file; and `types/string-api.md` is a long
   file of per-function complexity claims. That is **materially bigger than the original estimate**,
   so the split is decided rather than contingent:
   - **Pass 1 — R273 and R274's table and value work.** `index.md`, `compiler.md`, `tooling.md`,
     the four non-string `internals/` specs, tables-internals entire, the concurrency and
     cross-reference repairs, groups (c) and (d).
   - **Pass 2 — the string work (R274.2 + R274.5).** `internals/internal-representation-of-strings.md`
     §1/§2/§3/§6/§7/§9/§10/§11.1, `types/string-api.md`, `types/string.md`,
     `types/stringBuilder.md` §5, `types/stream.md` §4.
   The seam is clean because pass 2 depends on the borrowed tier and the separate descriptor already
   being gone from strings-internals §2, and nothing in it touches the table sweep. Both passes land
   in one R273/R274 entry in `CHANGES.md`; the split is how the work is done, not how it is
   recorded.
2. **R275 + R276 + R277.** `concurrency.md`, `channels.md`, `stream.md`, `defer.md`, `errors.md`
   interlock, so they want one pass.
3. **R278**, plus the CLAUDE.md revision and the implementation-doc header pass.

Discipline for each: grep the corpus for the claim being changed before editing (partial application
is the defect this process guards against), keep the "Not changed / still open" tail honest, and
leave the working tree dirty — the user reviews diffs and owns git.

Six checks that each caught a real defect in this plan's own drafts, worth running per
session rather than per ruling:

1. **Grep the term, not the file list.** The original R273 sweep named 11 files; the corpus has 33
   mentioning Go. A file list is a hypothesis; the grep is the fact.
2. **Grep more than one term, and run each axis against the file list rather than the reverse.** The
   Go-name grep and the `collector`/`garbage`/`GC` grep return *different* sets: `types/int.md`,
   `expressions/defer.md` §4, and `types/stream-api.md` appear only in the second, and the last of
   those is an innocent (a stream collector). One axis is not a sweep. The later review found three
   more sites this way — `concurrency.md` §2.3 and `channels.md` §4 on the `non-atomic` axis,
   `await.md` §2 on the `GC` axis — all three in files the plan already listed, under sections it
   did not. A listed file is not a swept file, and `grep -l` is what hides that: grep with line
   numbers and read every hit, including the ones in files you think you have already accounted for.
3. **Sort the hits into change / re-ground / leave.** The dangerous class is the middle one — a
   ruling whose stated ground the pivot removes but whose conclusion stands (R120, R159, R193,
   per-task heaps, R169's string heap, tables-internals §2's map lesson). Deleting the Go sentence
   and leaving the conclusion is how a closed question silently reopens.
4. **Chase inbound cross-references before renumbering.** compiler §7 has 12 of them from 9 files,
   four in files no sweep list named.
5. **Read what the spec already says against the ruling.** strings-internals §11.1 had the atomic
   contention objection written down years before R274 proposed to overrule it, and
   variables-internals §1.1 had R274's own best argument written down as a reservation. A ruling
   that does not quote its own corpus's best argument — for *or* against — is not finished.
6. **Follow a layout change into the guarantees, and into the sections that cite a number.** The
   two sites this plan missed longest were both of that shape: concurrency §7 stating "no refcount"
   as a *guarantee*, and tables-internals §1.5 citing §1.4's byte sum inside an unrelated
   rejection. A number written down in one place is read in another.
