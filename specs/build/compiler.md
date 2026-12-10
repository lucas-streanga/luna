# Compiler implementation

This document specifies the high-level structure of the Luna compiler: its phase pipeline, where
work parallelizes, the typed intermediate representation (the **Luna IR**), the optimization
passes that run on it, how compile-time evaluation (comptime) fits, and how the IR is lowered to
**machine code** through cranelift. It is an implementation blueprint, not a user-facing language
spec; it refers throughout to the language specs that fix the semantics it implements.

The two load-bearing choices:

- **Compile to machine code ourselves, not to another language's source and not to VM bytecode**
  (R273). The compiler is written in **Rust** and codegen is **cranelift**: the backend lowers the
  Luna IR to CLIF, cranelift's IR, and cranelift emits native code. The runtime is **ours** —
  reference counting owns lifetime (value-representation §6, R274), and green threads run on our
  own scheduler (§7.3). Nothing about the value representation, the collector, or the task model
  is inherited from a host language, which is what lets each of them be chosen for Luna rather
  than accommodated.
- **Keep a typed IR between analysis and codegen.** The compiler does **not** emit CLIF straight
  from the AST. It lowers the typed AST to a **Luna IR** (a typed, lowered tree, not a linear SSA
  instruction stream), runs Luna-semantic optimization passes there, and emits CLIF from the
  optimized IR. This is where the language specs' optimizations live (constraint-check elision,
  const-table specialization, protocol-member resolution — R144) and where **comptime** is
  evaluated, none of which a general-purpose backend can do, because by the time it sees CLIF the
  Luna semantics are gone. The IR is also **the codegen fork point**: a future wasm target would
  lower IR → wasm directly rather than reaching cranelift at all (§7, R273).

---

## 0. Target

The ruled target set is **`linux-x86-64` and `linux-arm64`** — 64-bit only, §1.8 — and
`linux-x86-64` is the one against which platform-relative surfaces are specified concretely.
That asymmetry is a sequencing decision, not a design one: pinning a *reference* target lets
`std.platform`, the `path` predicate, and the errno grounding of `std.io`'s error hierarchy
(io-errors spec) be written against one ABI instead of abstractly against all of them, while the
second architecture keeps the target set from being secretly singular — a portability claim with
one target is untested by construction. Widening further revisits exactly those named surfaces
and nothing else.

Two targets rather than one also widens the determinism-audit surface §6.3 enumerates, which is
the point: every channel through which the host could leak into a comptime result now has two
architectures to be identical across, so the audit is checked rather than asserted.

## 0.1 The `luna` binary: flags and composition

One binary, the complete suite. Known flags:

| Flag | Long | Function |
|-|-|-|
| *(none)* | | `luna someProgram`: **run**, via the binary cache (below) |
| `-c` | `--compile` | AOT compile to a binary artifact |
| `-o` | `--output` | output path for `-c`; an error without `-c` |
| `-t` | `--test` | run the program's tests (tests spec §5); accepts a name filter |
| `-f` | `--format` | format every file discovered by module resolution (formatter spec pending) |
| `-l` | `--lsp` | run the language server on stdio |
| `-d` | `--debugger` | run the program under the debugger |

**One binary, no external toolchain (R273, retiring R233).** The `luna` binary contains the whole
pipeline — frontend, IR, evaluator, and `cranelift-codegen` linked in as a library — so a user
compiling a Luna program installs **nothing else**: no C compiler, no linker shipped separately,
no host language's toolchain discovered on the machine. R233 bought this property by bundling a
pinned Go toolchain *inside* `luna`, which worked but priced the one-binary claim at a second
language distribution plus its licensing surface; owning codegen delivers the same property for
the cost of a library dependency, and that is a distribution win rather than a lateral move. R233's
three excluded Go subtrees, its `go.mod` language floor, and its separate-attribution bundle all
retire with the toolchain.

The build cache is **Luna's own**, under `$HOME/.lunalang/` (incremental-compilation spec), and is
now ours end to end rather than layered over a host cache — which is what lets its key be exactly
the inputs R149 names (below) instead of those inputs plus whatever a borrowed cache keyed on.

**Run mode and the binary cache.** `luna someProgram` compiles (if needed) and runs. Builds
are **content-addressed**: the cache key is a hash over the resolved module set's sources
plus the compiler version **and the compile target** (R149 — platform facts are target
facts that fold at comptime, R138, so per-target artifacts differ by design; the build-cache
spec §3 carries the same dimension), so unchanged programs skip straight to execution, and the
determinism that comptime already guarantees (§ the comptime evaluator; functions §5.5) is
what makes the cache sound, same inputs, same binary, always.

**`-c` and the output name.** With `-o`, the artifact goes exactly there. Without it, the
output name is the program name (extension dropped). If that path already exists, it is an
**error, never a silent overwrite**, with one refinement: a Luna-built binary embeds a build
marker, and an existing file *bearing the marker* is fair to replace (otherwise every
recompile would trip on its own previous output); a foreign file is never clobbered.

**Composition.** Flags compose where the composition means something, and the canonical
pipeline order is fixed regardless of flag order on the command line:

```
format  ->  build  ->  test  ->  (on success) artifact / run / debug
```

- **`-t`, `-f`, `-c` compose freely**: `luna -f -t -c prog` formats, builds, tests, and
  emits the artifact only if the tests pass (tests spec §5, `luna -t -c`).
- **`-d` composes with `-c`** (a debug session compiles first anyway; `-c` additionally
  keeps the artifact, built with debug info) and excludes `-l`. Debugging a single test
  (`-d -t 'name'`) is attractive and deferred with the debugger spec.
- **`-l` composes with nothing.** The language server is a long-running JSON-RPC process
  that **owns stdio** and never terminates on its own; it is launched by an editor, not by
  people, and combining it with any batch-mode flag is incoherent, an error. (The server
  itself is a large deferred spec; the phase pipeline's error-tolerant analysis, §1.4, is
  its foundation.)

Both `-l` and `-d` details, and the formatter, are pending their own specs; this table is
the stable surface they will slot into.

## 1. The phase pipeline

```
source roots
  -> discover            (imports-only lexing: file set, edges, prelude ends) [BFS, §1.0]
  -> lex                 (tokens)                   [parallel per file]
  -> import validation   (DAG + topological order; cycles, the prelude rule)  (§1.2)
  -> parse               (lossless CST -> AST)     [parallel per file]
  -> semantic analysis   (typed AST)               [parallel by DAG layer]
  -> lower to Luna IR    (typed IR)
  -> optimize IR         (comptime, elision, specialization, member resolution)
  -> emit CLIF           (cranelift IR per module) [parallel per module]
  -> assemble + build    (cranelift -> objects -> link -> binary)
```

Each phase is described below. The parallelism structure (§2) and the error model (§3) cut across
all of them.

The compiler is structured as a **library of reusable passes**, not a monolith, because the
developer tools (formatter, LSP, debugger) are provided by the compiler itself and each is a driver
that calls the passes it needs (tooling spec §1). This, the **lossless, error-tolerant** frontend
(§1.3, §3), and the **unoptimized debug build** mode (§7.1.1, tooling spec §5) are foundational
choices made from the start because they shape the whole frontend and cannot be retrofitted cheaply.

### 1.0 Discovery (R190)

The pipeline's bootstrap problem, resolved: full lexing cannot start without knowing *which
files* to lex, and the file set is written in imports — which only lexing can read. The answer
is a **stage 0**: from the source roots, an **imports-only** pass reads each file's imports,
follows them breadth-first with a visited set, and yields the **file set** plus two free
byproducts: the **raw edge list** (each `from → to` pair it followed) and each file's **prelude
end**, the offset it stopped at. Both cost nothing — the walk already knows them — and §1.2
consumes both (R250). Rejected alternatives, recorded: building the full DAG "before lexing" is
this stage under another name (reading an import path *is* lexing); and lex-and-follow
interleaving serializes on graph depth, entangles the R149 per-file cache with traversal order,
and smears two phases together.

Three rules make the stage sound:

- **Discovery is the real lexer in an imports-only mode — never a second scanner.** A naive
  scan false-positives on `// import x` and `"import x"` in strings, and strings nest through
  interpolation (`${'…'}`, lexer §6), so correct skipping *is* the lexer's own mode machine.
  The mode is the same implementation stopping early; a divergent second scanner would be a
  miscompilation seed (a file whose imports the two passes read differently). This is Go's own
  design (`parser.ImportsOnly` shares the parser).
- **The stage is sound by module-system construction, not luck**: imports are static, top-level
  statements whose paths are literals (modules §4; the path never becomes a name, R136; no
  dynamic loading, modules §11/R151), so **the file set is decidable by lexing alone**. This is
  a recorded dependency and a fence: any future dynamic-import proposal breaks stage 0 and must
  answer to it.
- **Imports precede all other top-level declarations** (the prelude rule, R190; modules §4).
  Motivation: discovery then stops at each file's first non-import declaration — O(file head),
  not O(file) — and there is no use for a late import besides hurting readability. A violating
  late import is an **import-validation error** (§1.2, R250), which is what licenses
  discovery's early stop: a file discovery under-scanned cannot survive to analysis, because
  §1.2 rejects it from the token stream first. The prelude is **all four cells** of modules
  §5's grid, assignment forms included (R250), so the stopping condition is a parse decision
  rather than a token test: `const` and `export` need lookahead to `= import` before discovery
  knows whether the prelude has ended.

A file whose bytes **ingress rejects** — invalid UTF-8, a leading BOM (lexical-structure §1) —
stays in the file set (R251). Its prelude cannot be read, so it contributes no edges; but
dropping it would mean §1.1 never lexes it, and §1.1 owns the lexical codes, so the bad byte
would be reported by no phase at all and would then surface at §1.2 as an unresolved import
naming a file that plainly exists. The file set is *the files the program consists of*, not the
files discovery could parse.

**Discovery raises no diagnostic** (R250). It answers *which files* and nothing else: a path
resolving to no file is skipped, not reported, and §1.2 reports it from the retained edges.
Cycles likewise do not trouble it (the visited set terminates them); their *diagnosis*, with
the cycle path in the error, belongs to §1.2. Keeping the cheapest phase free of a diagnostic
surface is what lets it stay cheap — and it is what keeps a commented-out `// import
std.experimental` from failing a valid build. An I/O failure on a file that exists is not an
import error and is not covered by this rule.

Per-file discovery results (a file's import list) cache on the file's content hash
(build-cache §1), so the stage is incremental for free: the graph recomputes from cached
lists.

### 1.1 Lex

Tokenizes each file in the discovered set, **all files in parallel** — no symbol knowledge
exists at this phase, so nothing orders it (§2). Invalid tokens are **collected**, not aborted
on individually (§3): the lexer scans the whole file, accumulates every lexical error, and the
compile aborts at the phase boundary if any occurred. Output is a token stream per file —
including the **trivia** tokens (whitespace, comments, shebang; lexer §2, R236), which §1.3's
parser filters out and only the formatter reads. Tokens carry **byte spans**; line and rune
column are computed on demand at the diagnostic boundary, never stored (lexer §9).

### 1.2 Import validation

Validates discovery's retained edge list into the **module dependency DAG** (modules spec):
resolves each path to a module identity (relative to the root, empty path for the root, modules
spec §3), diagnoses **cycles** — with the full cycle path in the error, from the edges §1.0
kept — and unresolved imports, either aborting the compile (modules spec §2), and produces the
**topological order**.

Three rules on what it reports (R251). **Every** cycle is reported, not the first: §3 has a
phase run to completion and collect, and the required cycle path constrains the algorithm to
one that produces a path rather than one that merely detects that a cycle exists. An edge
resolving to the **root's file** is its own error rather than a cycle (modules spec §3). And a
**`std.*` edge is never an unresolved import**: modules spec §10 makes `std` a virtual root
with no tree behind it and discovery follows nothing there (R250), so those edges reach no file
by construction and are excluded before reporting.

It is also where the **prelude rule** is enforced (R250, superseding R190's placement of it in
§1.3): any `KW_IMPORT` past a file's prelude end (§1.0) is invalid. The check needs no
structure, because both violations modules §4 names — a late top-level import, and an import
inside a function, a block, or a conditional — are errors, so detection never has to tell them
apart; soundness comes from the reader, the lexer's mode machine already guaranteeing that no
`KW_IMPORT` arrives from `// import x` or from `"import x"`. It lives here rather than in the
parser because the rule is the module system's and codes are owned by the package that raises
them (R240), and rather than in discovery because detecting a late import means reading past
the prelude — spending the O(file-head) property that is the prelude rule's own dividend, in
the one phase that gates everything.

This phase runs **after §1.1** and may proceed alongside §1.3 (R250). The DAG half needs
nothing beyond discovery's output and may be computed as early as an implementation likes, but
the phase *reports* after lex, because the prelude check reads token streams. The distinction
from the old "module resolution" phase is deliberate: discovery *finds*, this phase *judges* —
and every import diagnostic is this phase's, discovery having none (§1.0). The DAG gates only
**semantic layering** (§1.4, §2); the file *set* — discovery's half — is what gates lex/parse
parallelism.

### 1.3 Parse

A pure **context-free** pass: tokens to a syntax tree, per module, with no type knowledge and no
name resolution. **The grammar is `grammar.md`** — that file is authoritative for the shape of
the language and owns the `P` codes this phase raises; this section owns the phase's behaviour.
Parsing is **fully parallel** across modules (§2): each module's tokens are
independent given only the discovered file set (§1.0) — the DAG is not needed here. The
grammar admits an `import` only in the prelude, so a misplaced one is a syntax error — but
§1.2 enforces the prelude rule first and aborts at its boundary (R250), so that rejection is a
structural invariant rather than a path taken, and is not dead code to be tidied away.
Parse errors are accumulated per module; the batch driver
aborts at the phase boundary (§3), but the parser itself is **error-tolerant** and produces a
best-effort partial tree, which the tooling drivers consume (tooling spec §3).

The parser produces a **lossless concrete syntax tree (CST)**: full-fidelity, retaining all trivia
(comments, whitespace, original spelling) so the exact source is reconstructable. The compiler
ignores trivia and works from the AST view of this tree; the **tools** (formatter, LSP) require the
trivia, so the lossless CST is the shared root (tooling spec §2). Producing a lossless,
error-tolerant tree is a frontend property fixed from the start because it cannot be retrofitted
cheaply.

Parsing is *only* syntax. It does not consult imports, resolve names, or assign types; those are
semantic analysis (§1.4). Keeping parse free of semantics is what lets it run before any
cross-module information is available, and what keeps the grammar context-free.

### 1.4 Semantic analysis

Turns the untyped AST into a **typed AST** by **name resolution** followed by **type checking**.
This is the one phase with a cross-module ordering constraint: a module needs its imports' **public
signatures** (the types of the names it imports) before it can resolve and check its own uses of
them. So analysis proceeds **in DAG order, parallel within each topological layer** (§2).

Two sub-steps, per module:

- **Name resolution.** Bind every identifier to its declaration: locals to their block scope
  (variables spec §4), imported names to the exporting module's bindings (modules spec), builtins
  to the ambient set, `std` names to the reserved virtual root (modules spec §10). Collision and
  unresolved-name errors are raised here.
- **Type checking.** Assign each expression its type (a `typeid`, value-representation §3), check
  every assignment against its location's declared type (variables spec §1), check `as`/`is`
  narrowings (as spec), constraint entry points (constraints spec §7), protocol application and
  member contracts (protocols spec), function compatibility (functions spec §3), match
  exhaustiveness (match spec §9), enum payload shapes (enum spec §3.1), capability `use` clauses
  and comptime-eligibility (functions spec §2, §5). No warnings are ever produced; every
  diagnostic is an error (§3).

To widen parallelism, analysis may run a lighter **signature-extraction** sub-pass first (resolve
and type only the *exported* surface of each module), so dependents can begin on signatures before
their dependencies' *bodies* finish checking. Signature extraction is itself DAG-ordered but
cheaper, so it unblocks more modules sooner.

The output is a **typed AST**: every node annotated with its resolved type, every name bound to a
declaration, every dispatch site classified (element vs meta, static vs dynamic key, tables spec
§3.2).

#### 1.4.1 No control-flow analysis (a hard implementation guarantee)

Luna's compiler performs **no control-flow analysis**. No pass tracks facts along execution paths
within a function, and no pass tracks facts across function boundaries beyond reading declared
signatures. This is a firm implementation guarantee, not an aspiration, and it is what keeps the
compiler free of whole-program and borrow-checker-class analysis. Concretely, none of the following
is performed:

- **No definite-assignment analysis.** "Is this variable assigned before use?" is never asked,
  because an uninitialized binding cannot exist: every declaration must be initialized (variables
  spec §1.3), and "not set yet" is an explicit optional `null`, not an uninitialized slot. There is
  no unassigned state to track.
- **No flow-narrowing.** A binding's type is fixed at its declaration and never changes based on the
  branch it is in. `is` is a boolean test that does **not** narrow the tested binding (as spec §7);
  narrowing happens only by producing a **new binding** via `as` or a `match` arm. So a narrowed type
  is always a property of a fresh binding at its declaration, never a path-dependent fact about an
  existing one.
- **No definite-return analysis.** "Does every path return a value?" is not checked; a function that
  falls off the end returns `undefined` (undefined spec), and using that result where a real value is
  required fails at the use site (a compile error if statically `undefined`, a panic otherwise), so
  the missing return surfaces without path analysis.
- **No reachability or divergence analysis.** A `fn (): never` that actually returns is not caught
  statically (that would be the halting problem in general); it panics at runtime (never spec).
- **No move, linearity, or use-after-consume analysis.** Single-pass stream consumption, builder
  transfer, and promise use are **runtime** properties: an exhausted stream, a **taken** stream
  or builder (transferred across a spawn boundary, concurrency §2.3), or a spent promise fails at
  runtime, not through static move-tracking. Ownership transfer marks the value's **referent**
  taken (value-representation §2.1) and any later access through any alias panics, a runtime
  referent check, precisely because proving "the spawner stopped using it on this path" would be the
  move-tracking this guarantee forgoes. (Optional, purely additive lints over obvious straight-line
  cases may be added later; they are never required for the core compile and never gate it.)

The positive principle underneath: **every static fact Luna checks lives in a type**, errorability
(`!`), capabilities (`use`), nullability (`?`), union and constraint membership, established by
structural rules, by **local per-function checks** (errorability and nullability, both declared
type suffixes verified against the body, not inferred, functions spec §4), or by **call-graph
fixpoints** (comptime-eligibility and capabilities) that read declared signatures, never by
path-sensitive analysis. Every fact that *would* require path-sensitivity is instead either
**dissolved by construction** (mandatory initialization removes the unassigned state; new-binding
narrowing removes the path-dependent type) or made a **runtime property** checked at the point of
violation (divergence, stream consumption, the branch-dependent write-once flag, variables spec
§1.2). Facts live in **types** or in **runtime state**, never in "what is true on this path," which
is precisely the thing control-flow analysis computes and Luna does not.

The call-graph fixpoints for **comptime-eligibility and capabilities** are **not** an
exception to this. They are monotone least-fixpoint computations over the static call graph that read
each callee's declared signature; they do not track intra-function paths or path-sensitive state, so
they are ordinary type-level propagation, not flow analysis. **Errorability is not among them:** it is
**declared, never inferred**, and verified by a **local, syntactic containment check** per call site
(functions spec §4, errors spec §7), which reads callee signatures but performs no propagation,
simpler than a fixpoint and equally free of path-sensitivity.

### 1.5 Lower to Luna IR

The typed AST is lowered to the **Luna IR** (§4): a typed, explicit, lowered tree. Lowering makes
implicit semantics explicit, coalescing operators become branches, `match` becomes decision
logic, ranges-as-streams become stream constructors (range spec), string interpolation becomes
builder calls (string-builder spec), UFCS calls are resolved to their targets, `.`/`[]`/`->`
become concrete access operations. After lowering, the IR contains no syntactic sugar and no
unresolved dispatch: every operation is a concrete, typed node.

Lowering is **local** (R191): every transformation above reads only the module's own typed
AST, so a module lowers the moment its own analysis finishes — **unordered parallel across
modules, pipelined behind §1.4** with no layer barrier. Nothing in this phase consults
another module.

### 1.6 Optimize IR

The Luna-semantic optimization passes (§5) run on the IR: **comptime evaluation** (§6),
**constraint-check elision**, **const-table specialization**, **protocol-member
resolution** (R144), and ordinary constant folding and dead-code elimination where Luna semantics
make them safe. These are the optimizations **no general-purpose backend can perform**, because
they depend on Luna-level invariants (a constraint predicate, a frozen table's shape, a
statically-known protocol set) that are erased by the time CLIF exists.

This phase is **DAG-ordered, on bodies** (R191): comptime evaluation *executes* imported pure
functions — `sqrt(2.0)` folds by running `sqrt` — which needs the **dependency's IR**: bodies,
not signatures, a requirement one notch stronger than §1.4's (and exactly why the R149 cache
interface includes const values and everything comptime-observable). Const-table
specialization and protocol-member resolution chase imported consts the same way. So modules
optimize **in DAG layers**, like analysis; the purely local passes (elision, dead code, local
folding) run freely within each module.

### 1.7 Emit CLIF

The optimized IR is lowered to **CLIF**, cranelift's IR, per module, **fully parallel** (§2): a
module's emission reads only its **own** optimized IR — every cross-module fact was resolved
*into* the IR by §1.6 — so a module emits the moment it finishes optimizing, pipelined, with no
phase barrier (R191). Emission maps the IR onto CLIF and runtime calls (§7): the `lval` onto a
two-word value, the `typetable` onto emitted static data, green threads onto our scheduler,
Luna's error model onto returned lvals and explicit propagation, `defer` onto scoped cleanup
(defer spec).

**Valid IR implies valid CLIF, so a verifier rejection is always a compiler bug.** By the time
emission runs, the IR has passed semantic analysis (§1.4) and is well-typed by construction. So
every user error, lexical, syntactic, semantic, has already been reported *before* emission, and
the emitted CLIF is guaranteed to pass cranelift's verifier. This fixes a clean error-domain
split:

- **All user errors live before emission** (lex, parse, analyze). Users never see a backend error.
- **A CLIF verifier rejection is an internal compiler error (ICE)**, never surfaced as if the user
  did something wrong. If valid IR produces CLIF that cranelift rejects, the emitter is wrong, and
  it is reported as a compiler bug.

This is the **same contract against a different oracle** (R273), and the new oracle is the
stronger one: the CLIF verifier is a library call in our own process, so the check runs
**in-process and on demand** — enableable in debug builds, in the test suite, and on every fuzz
case — where a host compiler's accept/reject was a subprocess away. Two language rules lean on
this contract and are re-grounded rather than inherited: R159's unused-binding error and the
unused-import rule, which under R233 were corroborated by the host rejecting unused imports and
now stand on their own merits (variables §4.1, modules §7).

A consequence is that user-facing **source mapping is only needed for runtime positions**, not
compile-time ones: there are no user-visible backend compile errors to map back, only runtime
panics. Mapping them is now **ours to emit**, and it replaces a mechanism that was doing two jobs
for free. The host's line directives previously mapped emitted source back to Luna, serving both
the panic traces here and the debugger's address mapping (tooling §3). Both are now served by
**DWARF emitted from IR positions**, which cranelift consumes directly — and because panics do
not use host unwinding (§7.3), the trace `revealStackTrace` reveals (R113) is produced by a
**shadow stack or frame walk** rather than by an unwinder. The Luna → host-source → native double
hop collapses to **one** hop, Luna → native, which is a real simplification of the mapping; it is
also new work, and §11 prices it.

### 1.8 Assemble and build

The emitted CLIF is assembled into one program: the **deterministic module-init order** (modules
spec §2) is emitted as an explicit ordered init sequence (§7.4), the **builtin runtime** is
included, and **only the opted-in `std` modules** that the program actually references are linked
(tree-shaken, modules spec §10). Cranelift compiles each function to machine code and the object
is linked to a binary. The compiler's job is to emit correct, self-contained CLIF with the right
init order and the right std subset; nothing here consults the host for a language toolchain.

**One compilation unit per Luna module** (R191, re-grounded). The emitted program mirrors the
module DAG, and **incremental builds remain the deciding argument** — but there is now **one
cache layer, not two**. R191 chose per-module units partly because a host toolchain supplied a
free per-package cache beneath R149's Luna-side cache; owning codegen means the per-module
artifact cache is R149's own, keyed on the module's content (incremental-compilation spec). The
conclusion is unchanged and the mechanism is simpler: an unchanged Luna module's object is
reused, a changed one is recompiled alone, and nothing recompiles a program because one line
moved. The flat alternative stays rejected for its surviving reason — one compilation unit for a
whole program means any edit recompiles everything and the backend holds the entire program at
once — and the *host-specific* halves of R191's reasoning retire with the host: no package-name
capitalization, no `go.mod`, no distinction between a host language's "packages" and "modules".
§7.4's explicit init sequence stands unchanged; it never depended on a host's init order, which
is why it was explicit in the first place.

**Cross-compilation stays cheap, by target triple** (R193, re-grounded). Cranelift selects its
ISA backend by target triple at run time, in-process, with **no second toolchain and no sysroot**
for a pure Luna program — the conclusion R193 recorded, under a renamed mechanism. The fence
survives and **re-grounds from cgo onto libc**: a pure Luna program links no C library and
cross-compiles freely, while the future FFI surface pulls in a libc and a C cross-compiler per
target, so **a program using FFI forfeits trivial cross-compilation**. That makes the eventual
rule **per-program rather than global** — no FFI → no libc → unconditionally static; FFI → libc
→ dynamic — which is a better answer than a blanket promise because it is the true one. Whether
the runtime itself can shed libc entirely is deliberately **open** (§11).

**Targets are 64-bit only** (R193, reaffirmed), and the honest rationale is representation and
audit scope, *not* comptime arithmetic: `int` is spec-fixed i64 and is emulated correctly on
32-bit hardware, so comptime portability never forces this. What forces it is that the value
representation assumes **8-byte words throughout** — 48-bit typeids, the string-inline field,
the tagged payload word (§7.1) — and that every supported target widens the §6.3
determinism-audit surface. R193's original clause cited the *three-word* `lval` here; R274
retired the three-word layout, and the 8-byte-word assumption it was one instance of is what the
conclusion actually rests on. Nobody should later "fix" comptime to enable 32-bit targets; it
would not help.

---

## 2. Parallelism model

Two artifacts make the compiler parallel, and they gate different phases (R190): the **file
set** (discovery, §1.0) unlocks everything symbol-free, and the **module DAG** (modules spec
§2) orders only what needs signatures. The parallel structure is **not** uniform across phases:

- **Lex and parse: unordered parallel.** Every discovered file lexes and parses independently
  and simultaneously — no cross-module dependency exists at the lexical or syntactic level
  (the context-free-parser investments, type §1.1, match §2.1, pay here).
- **Semantic analysis: DAG-layered parallel.** A module analyzes only after its imports'
  signatures are available, so modules at the same topological depth analyze in parallel, and the
  layers proceed in dependency order. Signature extraction (§1.4) widens this by unblocking
  dependents on signatures before bodies complete.
- **Lower: unordered parallel, pipelined.** A module lowers when its own analysis finishes
  (§1.5); nothing at this phase reads another module.
- **Optimize: DAG-layered parallel, on bodies.** Comptime evaluation executes imported
  functions, so a module optimizes after its dependencies' IR exists (§1.6) — analysis's layer
  structure, one requirement stronger (bodies, not signatures).
- **Emit CLIF: unordered parallel, pipelined.** A module emits when its own optimization
  finishes (§1.7); every cross-module fact was already resolved into the IR.
- **Codegen: unordered parallel, per function.** Cranelift compiles a function at a time from a
  `Context` that holds no cross-function state, so codegen parallelizes at a **finer grain than
  the module** and needs no scheduler of its own beyond a work queue — which is a modest
  improvement on the per-package parallelism R191 was borrowing, and the reason R191's conclusion
  survives its change of mechanism (§1.8).

So the shape is **free / layered / free**: parse and codegen are embarrassingly parallel, and the
one ordering constraint lives in analysis, where cross-module types must flow along the DAG. This
is the concrete payoff of the no-cycles rule (modules spec §2): a cyclic module graph would defeat
the topological layering and force whole-program analysis; the acyclic graph gives clean parallel
layers and deterministic ordering.

---

## 3. Error model: accumulate within a phase, abort at the boundary

Each phase **accumulates** all the errors it finds and aborts at the **phase boundary**, rather
than stopping at the first error. Lexing reports every bad token, parsing every syntax error,
analysis every type error, before aborting. This is a deliberate developer-experience choice:
one-error-at-a-time compilation is painful, so each phase surfaces as many independent errors as
it safely can.

- **No warnings, ever.** Every diagnostic is an error (a firm language-project rule): there is no
  warning severity to ignore. A condition is either an error that stops the build or it is not
  reported.
- **Abort at boundaries, not mid-phase.** A phase runs to completion collecting diagnostics; if it
  produced any, the compile stops before the next phase (a phase cannot meaningfully consume the
  broken output of the previous one). Within a phase, error recovery is best-effort to find more
  independent errors (e.g. resynchronizing the parser at statement boundaries).
### 3.1 Diagnostic codes and spans (R240)

**Every diagnostic carries a code**: a one-letter prefix naming the stage that defined the check,
then four digits. `L0003`, `S0143`, `M0011`. The prefix is a **separate numbering space** — `L0001`
and `P0001` are unrelated — which is what lets each stage allocate without a central registry, the
property that matters most when slices are implemented in parallel (claude-agent-plan §C).

| Prefix | Owns | Where |
|-|-|-|
| `L` | Lexical | §1.1 |
| `P` | Parse | §1.3 |
| `S` | Semantic | §1.4 |
| `M` | Modules | §1.0 discovery, §1.2 import validation |
| `C` | Comptime | §6 |
| `B` | Build | §1.8 assemble, toolchain invocation, the incremental cache |
| `F` | Format | `luna -f` |
| `T` | Tooling | LSP, debugger, test runner |
| `I` | Internal | an invariant violated — "this is a compiler bug" |

**Every prefix is its stage's initial**, which is what makes the letter guessable from the name and
the name recoverable from a code. `P` is the one that had to be chosen rather than derived — `S`
was already Semantic — so the stage is named **Parse**, not "Syntax": under the older name the
mnemonic held for eight rows and broke on the ninth, and nothing in the corpus expanded `P`.

Discovery and import validation share `M` because a user cannot tell which of them noticed that an
import does not resolve. There is deliberately **no prefix for lowering or emission**: §1.7
guarantees the emitted CLIF passes the verifier, so a failure there is not a user diagnostic but a
compiler bug, and belongs to `I`. No severity axis exists either, because of the rule above — every
code is an error.

**Allocation is append-only.** Numbers start at `0001` (`0000` is never allocated; too much tooling
reads zero as "no error"). A retired check's code is **retired, never reused** — search results and
answers outlive the check that prompted them. Numbers carry no meaning: no reserved ranges by
topic, because a range always overflows and then lies. And **a code never changes prefix**: when a
check migrates to an earlier phase, as checks do, it keeps its original code and is simply reported
by the phase that now runs it. The prefix records where a check was *defined*, not where it lives —
stability beats taxonomy, and renumbering would collide with codes already allocated.

**A code is not an error type.** They are different axes and both are needed. A **code** identifies
a *diagnostic*: a message about a program that will not be built, uncatchable, with no runtime
existence. A **type** identifies a *value*: `useAfterConsumed` (errors §2) is catchable because the
program ran and the check failed dynamically. The same condition often has both — the compiler
proves what it can and defers the rest (variables §7's "compile (runtime when branch-dependent)"),
so a static use-after-consume is `S0143` and its dynamic twin is `useAfterConsumed`. Where a code
has a runtime counterpart, its entry names it, so `luna explain` can say so. Runtime panics need no
codes; their type name is already the stable referent.

**A diagnostic's prose has two halves with different lifetimes.** The **title** is fixed per code
and is part of its identity ("Use-after-consume"); the **description** is per-instance and volatile
(naming the binding, the type, the file). Only the title is documentable, which is what makes a
page per code possible while instance text churns.

**Spans.** A diagnostic carries **exactly one primary span** — the caret site, mandatory, so "the
location" is never ambiguous — and **zero or more labeled secondary spans** ("declared here",
"consumed here") that carry the narrative. A span is `(file, byte offset, length)`: the file
identity is required, not optional, because a secondary span routinely lives in another module.
Byte offsets fall out of R236 — the diagnostic layer stores offsets only, and lexer §9's lazy line
index resolves line and rune column at render time, so this model needs no machinery of its own.
**Notes and hints are prose and never load-bearing**; a hint may optionally carry a *structured
suggestion* (a span plus replacement text), which is what lets `luna -l` surface code actions
without every hint being rewritten later.

Existing error-summary tables predate this scheme (variables §7 names its errors without codes);
they acquire codes as their specs are next revisited. lexer §11 is the worked example.
- **Tolerance is a pass property; aborting is a driver policy.** The passes recover from errors and
  produce a best-effort partial result (a partial CST, a partial typed AST); the **batch driver**
  chooses to discard that partial result and abort at the boundary, but the **tooling drivers** (the
  LSP especially) consume it and never abort (tooling spec §3). So the same error-tolerant frontend
  serves both: a binary is never built from broken input, yet the LSP still gives types and
  completions for the valid parts of half-edited code.

---

## 4. The Luna IR

The Luna IR is a **typed, lowered tree**, not a VM bytecode and not a linear SSA instruction
stream. It is the AST after lowering (§1.5), with all sugar removed and every node carrying full
type and representation information. It exists to (a) hold Luna-semantic optimizations (§5), (b) be
the thing comptime evaluates (§6), and (c) be a clean lowering target for codegen (§7) — and,
being a structured tree rather than a linear SSA stream, the **fork point** at which a second
target would branch (§7).

What every IR node carries and makes explicit:

- **A resolved type**, the node's `typeid` (value-representation §3), so representation decisions
  (§7.1) and type-directed lowering are local.
- **A representation classification**, whether a value is an inline scalar (`int`, `double`,
  `bool`), an inline short string, or a pointer-to-managed payload (`table`, `stream`, long
  `string`, error), following the `lval` layout (value-representation §1). This lets emission
  choose the machine representation without re-deriving it.
- **Explicit dispatch sites.** Element access (`.` static-key, `[]` dynamic-key) and meta dispatch
  (`->`) are distinct node kinds (tables spec §3.2, §3.3), and protocol-member accesses carry
  their resolved protocol and, where statically known, the applied-set fact (enabling static
  member resolution, §5, R144).
- **Explicit constraint boundaries.** Every point where a value *enters* a constrained type
  (construction, assignment to a constrained slot, `as`, constraints spec §7) is a marked node
  carrying the predicate, so the optimizer can elide the check where it is provably satisfied
  (§5) or emit it otherwise.
- **Comptime-eligibility marks.** Subtrees that are comptime-eligible (functions spec §5) are
  marked so the comptime evaluator (§6) knows what it may evaluate.
- **Explicit control and cleanup.** `match` is lowered to decision logic (match spec), coalescing
  to branches (coalescing spec), loops to their consuming form over streams/ranges (control-flow
  spec), and `defer` registrations to explicit scoped-cleanup nodes (defer spec; the lowering is §7.3 below, R148).
- **Capability threading.** `use` clauses and the resulting reference captures (functions spec §2)
  are explicit, so emission can thread captured references and so the comptime sandbox can verify
  the absence of capability use (§6).

The IR is **not** a place where new *types* appear: the type universe is fixed at compile time
(value-representation §4.1), so the IR references the already-interned `typetable` entries and
never mints a type. Lowering and optimization only rewrite *expressions and operations*, never the
type set.

---

## 5. Optimization passes on the IR

These run on the Luna IR (§1.6). Each depends on a Luna-level invariant that a general-purpose
backend cannot see, which is the reason the IR must exist.

- **Comptime evaluation** (§6). Evaluate comptime-eligible subtrees and replace them with their
  computed constants (folded values, fully-built `const` tables). This is both an optimization and
  a language feature (functions spec §5).
- **Constraint-check elision** (constraints spec §11). At a constraint boundary (§4), if the
  compiler can trivially prove the value already satisfies the predicate, a literal in range, a
  value freshly produced as that constrained type, drop the runtime predicate call. This never
  changes meaning (it removes a check that would always pass); it is distinct from the rejected
  static-verification model, which would *replace* runtime checking with proof obligations.
- **Const-table specialization** (tables spec Amendment A). A `const` table gets frozen-storage
  benefits; a *compile-time-shaped* `const` table (built via comptime) additionally gets the
  contiguous-struct layout with a perfect hash, and static `.` accesses on it lower to direct
  offset loads rather than hash probes. This pass chooses the representation and rewrites the
  access nodes.
- **Protocol-member resolution** (protocols spec). Where a table's applied set is statically
  known at a `->` site (a `@P`-typed binding, protocols §6.2), resolve the member to a direct
  access instead of a runtime applied-set check. Where it is not known, emit the dynamic
  check (protocols §3.2). (Pre-R95 this pass spoke of views and meta-function lookups; the
  member model has no virtual dispatch to devirtualize — protocols §2.1 — so the pass is
  resolution, not devirtualization.)
- **Ordinary folding and dead-code elimination**, applied where Luna semantics make them sound
  (pure expressions, unreachable arms). Cranelift's own mid-end repeats much of this on the
  emitted code, but doing the Luna-level cases here is what enables the passes above (e.g. folding
  a constant key so a const table access can specialize).

Representation selection (inline vs pointer, §7.1) is driven off the type annotations the IR
already carries and is applied during or just before emission.

---

## 6. Comptime evaluation

Comptime (functions spec §5) runs Luna code **at compile time**, over the Luna IR, inside the
capability sandbox. The compiler includes an **IR evaluator** (an interpreter over the typed IR)
that executes comptime-eligible subtrees and substitutes their results back into the IR as
constants.

- **It evaluates the IR, not generated Go.** Because comptime runs *during* compilation, it is far
  cleaner to interpret the IR than to generate-and-run Go mid-compile. This is an independent
  reason the IR must exist: comptime needs something evaluable before any Go is emitted.
- **The capability sandbox is enforced statically and dynamically.** Comptime forbids using
  any **non-comptime** capability (functions spec §5.5): a comptime-eligible subtree provably
  reaches no outside authority (checked in analysis, and vacuously true besides, since no
  non-comptime capability instance exists before runtime, capabilities spec §8), so it can
  touch no outside world. The evaluator additionally runs under the liveness
  guards, deterministic execution budget (fuel, not wall-clock), stack-depth limit, and allocation
  ceiling (functions spec §5.5), each aborting with a compile error rather than hanging the build.
- **It is deterministic.** The budget is a step counter, not wall-clock time, so comptime results
  are reproducible and cacheable across machines (functions spec §5.5). Determinism across runs is
  complemented by **phase invariance** across phases (functions spec §5.5): a comptime-eligible
  function yields the same result at comptime as it would at runtime, which is what makes
  substituting the folded result behavior-preserving.
- **Comptime-produced values splice as constants, functions included.** The evaluator substitutes
  a comptime result into the IR as a constant. A **`fn` value** is spliceable exactly when its
  captured environment is **confinement-free plain data**: the code pointer references a literal
  already in the program, and the environment is a `const` snapshot (functions spec §2.1) of
  ordinary values. A `comptype` value, or any environment containing one, cannot be spliced,
  lowering erases comptime provenance and confined values may not survive it (introspection spec
  §4.2), so a generator that tried to capture its descriptor fails to compile at the capture,
  and what reaches the runtime program is always plain data (attributes spec §4). Determinism here is what
  keeps builds reproducible.
- **Its main product is `const` data.** Comptime-built `const` tables become the
  compile-time-shaped tables that get the perfect-hash struct layout (§5, tables Amendment A), so
  comptime and const-table specialization compose: comptime builds the table, specialization lays
  it out.

### 6.1 Evaluator and oracle: two duties, two artifacts (R192, split by R234)

The IR evaluator has **one duty**: comptime evaluation (§6). It is a **component of the
compiler** — in-process, consuming and producing the compiler's own IR and typetable — and when
the compiler is written in Luna (R234) the evaluator is written in Luna with it. It is
**unoptimized on purpose**: simple evaluation gives comptime errors rich, unreordered positions.

The **conformance oracle** is a *separate artifact*: a Go tree-walk interpreter over the same
lowered IR, the reference implementation of Luna semantics, used for **differential testing** of
the compiled path (testing-strategy §3) — any capability-free, deterministic program runs through
the oracle and through its emitted Go, and the results are diffed. It too is unoptimized on
purpose, for a different reason: an oracle you optimize is an oracle you doubt.

R192 made these **one artifact with two duties**, and bounded the two-implementations cost by
structure: evaluator and emitter consume the **same lowered IR** (§1.5), so the divergence surface
was two backends' data operations, never two readings of Luna. **R234 splits the artifact**,
because a self-hosted compiler cannot hold both — the evaluator follows the compiler into Luna,
while the oracle's entire value is being an implementation the compiler under test did not
produce. What survives unchanged is §6's phase-invariance requirement as a **test harness by
construction**: evaluator and emitter must still agree, and that agreement is still patrolled by
running the same program both ways. What does not survive is the cost bound — the duplication is
now deliberate, purchased for **independence**, and it carries a permanent obligation. Once the
compiler is self-hosted the oracle is the *only* surviving independent implementation
(testing-strategy §3's script-vs-compiled pair degenerates when both paths run one compiler), so
the oracle is maintained for the life of the language, never retired.

**The compiler may never import the oracle** — gated mechanically on the build graph, not left to
intention. An oracle the compiler depends on is not a check on the compiler: a bug in it would
become a *production miscompilation* instead of a failed test, and the project would pay for two
implementations while getting one implementation's worth of testing. The **Go-FFI route** — a
Luna-written compiler calling the Go oracle for comptime — is rejected on that ground first, and
on three mechanical ones: `unsafeFfi` is a **C** FFI riding cgo, so it would forfeit §1.8's
two-environment-variable cross-compilation (R193) for the one program that most needs both
targets; it is not even a foreign boundary, since Luna compiles *to* Go and both sides would share
one runtime and one GC; and `unsafeFfi`'s design is deferred to its own spec (functions spec),
which would put an unwritten spec on the critical path of self-hosting.

The alternative — generate Go for comptime subtrees and run it mid-compile — is rejected on
four grounds, recorded so it is never half-reopened:

- **The marshaling wall.** Comptime results must land back *inside the compiler's data
  structures* (the IR, the typetable). The generator pattern makes an external process fatal:
  a comptime-produced `fn` value (attributes §4) is a code pointer plus const-captured
  environment — unserializable across a process boundary — so the rejected path would need
  the evaluator's data model anyway, at its edge.
- **Cross-compilation.** With host ≠ target, comptime code would need a second toolchain
  configuration mid-build; the evaluator instead runs in-process with **target facts
  injected**, which is what R138's conditional-compilation story (std.platform §1) already
  assumes.
- **Pipeline serialization.** §1.6 is DAG-ordered (R191); a Go toolchain invocation inside
  that loop would gate every layer on the slowest external compile.
- **Sandbox by construction, not verification.** The evaluator simply does not implement
  effect operations, so comptime's unreachability of the outside world is structural — the
  language's own safe-by-construction stance applied to its compiler. Compiled comptime code
  would make the sandbox a property to *prove* of an artifact instead.

### 6.2 Float folds must be fusion-proof (R192)

A genuinely evil portability landmine, recorded so it is never met in a debugger: **Go permits
FMA contraction** — on some architectures (arm64, ppc64) the compiler may fuse `x*y + z`
*within a single expression* into one fused multiply-add, which rounds **once** where the
unfused pair rounds **twice**. An evaluator whose float paths were written as single Go
expressions could therefore fold the same Luna expression to *different bits on different
host machines* — silently poisoning §8's determinism and the R149 cache keying (§6's own
reproducible-across-machines bullet). The Go spec's escape is exact: rounding is **guaranteed
at explicit assignments and conversions**. So:

- **The evaluator's float arithmetic is fusion-proof, by discipline in Go and by construction in
  Luna (R234).** While the evaluator is Go, this is a hand-discipline: an explicit intermediate
  assignment between every multiply and add. A Luna-written evaluator inherits it *structurally*
  from the bullet below — per-node emission never places two float operations in one Go
  expression — so the rule stops being something to remember and becomes something the emitter
  guarantees. The **oracle**, permanently Go (§6.1), keeps the hand-discipline permanently.
  Either way every comptime float fold is bit-identical on every host, and evaluator and oracle
  must fold **to the same bits**: a float disagreement between them is indistinguishable from a
  real differential failure, so it is a defect in the harness, not a finding.
- **The emitter is fusion-proof by shape, and the shape is now load-bearing.** Per-node
  emission (one IR operation, one Go operation, explicit intermediates) already prevents
  contraction, since Go fuses only within one expression — but that is now a *recorded
  invariant*, not an accident: phase invariance (§6) requires the runtime float result to
  equal the comptime fold, so no future emitter optimization may combine float operations
  into single Go expressions without answering to this section.

### 6.3 Comptime portability: the host-independence audit (R193)

Comptime runs on the **host** while its results are baked into a build for the **target**, so
every channel through which the host could leak into a result is enumerated, with what closes
it — and the striking fact is that most were closed by rulings made for other reasons:

| Channel | Closed by |
|-|-|
| integer width | the **spec**: no platform-sized integer exists anywhere in the surface — `int` is i64, `uint` is u64, the smalls are constraints; Go computes int64 identically on every architecture. The classic 32-vs-64 poison has no channel to flow through |
| float arithmetic | **IEEE + §6.2**: correctly-rounded operations (`+ − * /`, `sqrt`) are bit-identical on every target Go supports (amd64 is SSE2 — Go removed x87, the historical double-rounding villain); §6.2 closed contraction |
| endianness | **R187**: no endian-implicit byte read exists — `readI32(b, off, .{little})` folds identically on any host *because* endianness has no default. The host's byte order is simply unobservable |
| word-size / platform observables | **R138**: no `sizeof` exists in the surface; `platform.*` are *target* facts injected into the evaluator |
| iteration order | **the table spec + one discipline rule**: Luna tables are insertion-ordered, so Go's randomized map order cannot leak into results — provided the evaluator never iterates a bare Go map anywhere a result depends on it. That is an implementation rule of this section |

**The one genuinely remaining channel: non-correctly-rounded math functions.**
Transcendentals (`sin`, `exp`, `ln`, `pow`) are implementation-defined in the last bit. Both
the evaluator and emitted programs call Go's `math` package — a Luna-written evaluator (R234)
reaches it through `std.math`, which lowers to the same calls, so the chain is longer but the
callee identical — and *pure-Go* math produces
identical float64 results on any architecture (same algorithm, same IEEE ops, §6.2) — but Go
carries **per-architecture assembly overrides on some exotic ports** (s390x notably), which
could split a comptime fold from the same call at runtime there. The determinism contract is
therefore **scoped to the ruled target set** (§1.8: `amd64`, `arm64` — where the math paths
are the shared pure-Go implementations), and any future port must re-audit exactly this
point.

Two fences, permanent:

- **No endian-implicit byte function may ever be added** (an "int to native-order bytes"
  would reopen the endianness channel; std.binary §3 records the same fence from its side).
- **The evaluator's own data structures may not leak order**: no bare Go-map iteration where
  a comptime result could observe it. R234 splits this fence by artifact: it binds the **oracle**
  (permanently Go) as a standing discipline, and becomes *unviolatable* for a Luna-written
  evaluator, which has no bare Go map to reach for — Luna tables are insertion-ordered by spec
  (tables §2.2). The safe-by-construction stance applied to the compiler's own internals.

## 7. Emission: the runtime mapping

Emission maps the optimized IR onto **CLIF plus calls into the Luna runtime**. The mapping is
direct because the runtime is designed against the language rather than the reverse: every
construct below lowers to something we own, so where the mapping is awkward the runtime is the
thing that changes.

**The IR is the codegen fork point** (R273), and that is a structural property worth stating
because it is what keeps a second target cheap. The IR is a typed, lowered **tree**, not a linear
SSA instruction stream, and control flow's ruling that Luna will **never** have `goto` (nor
unlabeled `break`/`continue`) means every IR control construct is already structured. Native
lowering goes IR → CLIF → cranelift; a future wasm target would lower **IR → wasm directly**, and
because the source is structured it never faces the relooper/stackifier problem that unstructured
IRs hit on a stack machine. A cranelift *ISA backend* for wasm is rejected for the symmetric
reason: cranelift's backend abstraction assumes a register machine (ISLE → VCode → regalloc2 →
machine bytes), and wasm is a stack machine with structured control flow, so three core
assumptions are wrong at once. Forking at the IR is one emitter; forking inside cranelift is a
rewrite of someone else's.

### 7.1 The `lval`: a two-word value, with static unboxing

The `lval` (value-representation §1) is a **16-byte discriminated union**, logically and
physically: a `typeid`/flags word plus a payload word that is *either* an inline scalar *or* a
pointer to a counted block. The single punned payload word is legal because **reference counting
reads the tag at known points, where tracing read the word at arbitrary ones** (R274). A tracing
collector must answer "is this word a pointer?" during a scan it schedules itself, with no type
context available, which is why the earlier Go-hosted layout had to split the payload into two
separate fields and pay 24 bytes; a reference count is adjusted only at copy and drop sites, where
the static type is known or the `typeid` is in the adjacent word either way. The question is the
same, asked somewhere it can be answered.

Two consequences recorded. **NaN-boxing and low-bit pointer tagging become available** — the
LuaJIT/JSC classics, foreclosed under a collector that could not be taught to read the tag
(value-representation §1.1's escape-hatch table) and now ordinary options. And the layout assumes
**8-byte words**, which is one of the things keeping targets 64-bit (§1.8).

The 16-byte value appears only where a value is **genuinely dynamic**; where its type is
statically known, emission does **not** materialize an `lval` at all (§7.1.1).

### 7.1.1 Static unboxing

Static unboxing is **the** value-performance mechanism — not one of two (§11) — and the whole
performance story rests on it: wherever the IR's per-node type (§4) is a concrete type rather than
`any`, emission produces the **raw machine representation** and no `lval`, an `int` becoming an
i64, a `double` an f64, a `bool` a one-byte flag, a table a pointer to its block. Arithmetic,
comparisons, and calls on statically-typed values are then ordinary CLIF operations on machine
types, with no tag checks and no boxed value. This is also where the accepted cost of cranelift's
optimized output sitting below LLVM `-O2` is paid back (R273): the lever that matters is **not
emitting** the boxed form, which is a frontend decision no backend optimizer can make, because by
the time either sees the IR the choice is already in it.

The `lval` is materialized only at **dynamic sites**: `any`-typed values, heterogeneous table
elements (element type `any`), and union values before narrowing (`as`/`is`). Boxing (scalar into
an `lval`) happens at the boundary where a typed value flows into an `any` slot; unboxing (`lval`
back to a machine type) happens where an `any` is narrowed to a concrete type. Because the type
system is precise (most hot code is monomorphic, not `any`), the boxed `lval` is off the hot path,
and its byte count is not the lever that matters — which is why R274 halving it to 16 bytes is a
welcome improvement to the dynamic paths and **not** a change to this argument.

The policy has a name and a boundary, ruled (R203): **type-directed boxing** — representation
follows the **static type**, nothing else. The box boundary is **entry into a
dynamically-typed slot**, never a function call as such: an `int` passed to `fn (n: int)`
travels as a raw `int64` through any number of calls, forever unboxed, while the same `int`
stored into an `any` slot or passed to `fn (v: any)` boxes at that entry, greedily. Four
clarifications carry the ruling:

- **Boxing is not allocation.** The Java instinct does not transfer: an `lval` is a *value* —
  boxing writes two words in place (the `typeid`/flags half a **compile-time constant** at every
  box site), allocates nothing, and adds no indirection (scalars stay inline within the box). The
  cost being stores, not heap objects, is why the greedy boundary box needs no cleverness around
  it. Under reference counting one thing is added and it is not an allocation: boxing a *managed*
  payload into an `lval` is a count increment, boxing a scalar is still pure stores.
- **Escape analysis as the boxing policy: still rejected, on new ground.** §1.4.1's ruling that
  "no Luna-level escape analysis is required" was corroborated under Go hosting by a division of
  labor — Luna did type-directed representation and the host backend did escape, deciding
  stack-versus-heap for free. **Cranelift performs no escape analysis**, so that corroboration is
  gone and the conclusion needs its own footing (R273). It has one, and it is better: there is no
  longer a stack-versus-heap *question* to answer, because the language's own rules answer it
  structurally. Unboxed locals and lval-shaped union locals are **stack slots** by construction,
  their lifetime being the frame's. A **capture environment is a deep-`const` snapshot** (functions
  §2.1) that can outlive the frame whenever the function value does, so it is a counted heap block
  unconditionally — no analysis could make it otherwise, and under R274 its release is
  deterministic rather than deferred to a collector. What an escape pass *would* buy is R274's
  reserved **count-elision** mitigation (eliding scope-local increment/decrement pairs that
  provably do not escape), and that is an optimization held in reserve, not a requirement: the
  rejection here is of escape analysis as the **representation policy**, which it remains.
  Representation stays type-directed, which keeps it local and obviously deterministic — properties
  the cache keying (build-cache §1, R149) and the evaluator/emitter agreement (§6.1) both depend
  on, and which an escape-directed policy would have cost either way.
- **Introspection never forces a box the type system didn't already force** — the worry that
  reflection breaks unboxing is dissolved as a theorem: `@x` on a statically-typed binding
  folds to a *constant* typeid (type knowledge is compile-time), and the only introspection
  that reads a runtime typeid is introspection on an `any`-typed value, which the type rule
  boxed before introspection arrived. Reflection is a consumer of boxes, never a creator.
- **The honest residue** is `any`-heavy code (heterogeneous tables, the dynamic serialization
  walks), where lvals mass-materialize because dynamism requires them — inherent, not a
  policy failure, and the table representation already carries the mitigation
  (the values column as the boxes' home; homogeneous-storage specialization recovering
  scalar lists, table-representation §1).

**Debug builds disable static unboxing** (and the other representation-destroying optimizations,
constraint elision, comptime folding), so that **every Luna value is a real, findable `lval`** in
the frame and matches the exported `typeinfo` the debugger reads (tooling spec §5). Cranelift is
likewise run with optimization off in debug mode, and the **DWARF we emit from IR positions**
(§1.7) describes Luna directly rather than describing an intermediate source that then needs its
own mapping. Debug builds trade performance for a frame that exactly matches the Luna source;
release builds unbox freely.

### 7.2 The `typetable`

The `typetable` (value-representation §4) is emitted as **static read-only data**: a global array of
`typeinfo` values built at compile time, holding nullability, attributes, error ancestry with the
preorder `enter`/`size` interval numbering (value-representation §4.2), and protocol metadata.
Because the type universe is closed at compile time (value-representation §4.1), this table is
fully known during emission and never grows at runtime: subtype tests **over the nominal tree**
compile to the two integer comparisons of the interval check, unions and intersections decompose
over their statically tiny member lists, and function **signatures** index a pairwise assignability
table folded at link time, their relation being a DAG the interval numbering cannot encode
(value-representation §4.2).

### 7.3 Control, errors, and cleanup

- **Green threads on our own scheduler.** Luna's green threads run on a scheduler that is part of
  the Luna runtime (R273); the enforced-copying discipline (value-representation, functions specs)
  is realized by the IR inserting copies at task boundaries, so tasks share no mutable state. (The
  concurrency model is **complete** — R115–R119, R142: cancellation, channels, the timeout family
  — and the runtime obligations it places here are the per-task state the defer lowering already
  enumerates: the cancellation flag, the promise, the defer list, the shield bit.) Owning the
  scheduler is what makes R149's determinism argument ours to keep rather than ours to inherit,
  and it is also why concurrency §8's rejection of per-task heaps is now a consequence rather than
  a limitation (R274: reference counting is per-object, so there is no global heap phase to
  partition).
- **Error model, and panics do not use host unwinding** (R273). Luna panics (errors §9) propagate
  ambiently, and `try` recovers them at the boundary, converting one to a value — but the
  mechanism is **explicit propagation that we emit**, not a host unwinder. A panic sets a
  per-task panic slot and takes the function's failure edge; emission inserts the check on return
  edges that can observe one, which is why the cost lands on calls that can panic rather than on
  every frame. The decision is recorded with its reason: unwinding through cranelift frames is its
  own substantial burden, and a future wasm target would need entirely separate machinery for it,
  so **one mechanism serves both targets** instead of two mechanisms serving one each. It also
  means the stack trace `revealStackTrace` reveals (R113) comes from a shadow stack or frame walk
  rather than from an unwinder, which §1.7 records.

  Errorable results (`!`, value-representation §3.1) need **no special calling convention**: an
  errorable value is just an `lval` whose **`typeid`** is a concrete error subtype — there is
  **no error flag** (value-representation §2.1: error-ness is derived, `currentType <: error`, the
  O(1) interval test of §4.2, never a stored bit that could disagree with the id). Errors are
  lvals like every other value, so an errorable return is returned as an ordinary `lval`, and
  `try` is that subtype test. There is no tagged tuple, interface, or side channel; the
  representation is the same **16-byte** `lval` (value-representation §1) used everywhere.
- **`defer` to scoped cleanup — one lowering, ruled (R148).** Luna's `defer` is **block-scoped**
  (defer spec §1), and because the runtime is ours there is no host `defer` granularity to
  reconcile it with: R233's wrap-each-block-in-a-function lowering existed only to borrow a host's
  function-scoped machinery and **retires with it** (R273). The zero-cost hybrid — always the
  target — is the lowering:

  On normal exit edges, *no runtime machinery* — the pending-defer set at each edge is statically
  known modulo conditionals, so emission inlines guarded cleanup calls (a registered-flag per
  conditional defer, the destructor-flag lowering). Failure paths use a **per-task defer list
  with block-depth markers**, drained at recovery sites — and the constraint that decides *where*
  is `catch (p: panic)` (errors §8): panics are catchable mid-stack, so defers between the throw
  and an intervening catch must run **before** the catch body. Each catch is a propagation
  boundary the emitter already materializes (above), so its handler **drains the list down to the
  catch's depth marker** first; the task-entry trampoline — which already exists, because a task
  panic must resolve its promise (concurrency §4.1) — drains the remainder.

  **Task composition is free by construction**: the defer list is per-task state beside the
  cancellation flag and promise; scope-bounding means defers never outlive their task and
  const-snapshot capture means they never reference another task's frame. Cancellation is
  delivered as a panic-class unwind at suspension points (concurrency §6.1, R115), so defers run
  on cancellation through the *same* machinery — plus the one addition R115 demands, the
  **shield flag**: a per-task in-defer bit suppressing `cancelled` delivery at suspension points
  inside defer bodies (cleanup is io and must not be re-cancelled mid-close), checked exactly
  where delivery already checks. A task leaked on an uncancellable loop (concurrency §5.1's
  bounded-waiting contract) runs its defers when it eventually reaches a suspension point and
  unwinds — consistent, not special.

  Because the propagation is explicit rather than an unwinder's, this lowering is **target-neutral**:
  the same emitted structure works on cranelift and on a future wasm backend, where a host
  unwinder would not exist to borrow.

  One carve-out, discovered by the generator lowering (R208): the per-*task* defer list
  assumes frames that do not outlive their activation, and a **generator frame suspends** —
  its pending defers must survive across pulls (and a stream handoff to another task). So a
  generator frame's defer state lives in its **stream block**, not the task, and the R207
  exhaustion states drain the block's list (stream-representation §2.1).

### 7.4 Module initialization

Module init order is **deterministic** (modules spec §2): the compiler emits an explicit,
topologically-ordered init sequence that runs each module's top-level initialization exactly once,
in dependency order, so a module's imports are initialized before it. This was always explicit
rather than delegated — under Go hosting it had to bypass that toolchain's package-init order,
and now there is nothing to bypass — which is why §1.8's change of backend leaves it untouched.

### 7.5 Builtins, std, and capabilities

- **Builtins** are ambient (modules spec §10) and compiled into the runtime the emitted program
  links against.
- **`std`** modules live under the reserved virtual root (modules spec §10); only those the program
  references are included in the emitted program (tree-shaken), so unused std costs nothing.
- **Capabilities** are zero-data and reached only through `use` (capabilities spec); at runtime
  they carry no payload, so they erase to nothing (or a zero-size token). Their entire force is
  compile-time: the type system checks that only `use`-ing functions reach them, and the comptime
  sandbox that comptime reaches none. The backend emits no runtime capability representation beyond
  what threading a reference requires.
- **The exact numeric types rest on a pure-Rust bignum** (R163; decimal spec, rational spec).
  The requirement is the one that mattered under the previous backend and is unchanged: the shared
  internal bignum must be **arbitrary-precision, sign-and-magnitude, and
  platform-deterministic**, because comptime folds and the cache keying (build-cache §1, R149)
  are only sound if the same expression folds to the same bits on every host. What changes is that
  determinism is no longer free: it must be **chosen**, by requiring a pure-Rust implementation
  rather than a binding to a C bignum whose build and tuning vary by platform. This is the same
  requirement R278 imposes on transcendentals and for the same reason; the two should move
  together. **`rational`** is a bignum rational in its always-normalized form (gcd-reduced,
  denominator positive, sign on numerator) — verbatim rational §1's canonical form — with the
  text forms `parseRational` accepts and the no-`/1` display rule. **`decimal` has no off-the-shelf
  counterpart** and remains ours: a runtime struct `{unscaled: bignum, scale: i32}` with `div` and
  the `roundingMode` conversions implemented over quotient/remainder, which is the shape every
  serious decimal library converges on. Two obligations survive the change of library, because
  they were never properties of the old one: a zero denominator must surface as a Luna **error**
  rather than a host panic (`parseRational("1/0")`, one validation at the boundary), and the
  `roundingMode` enum (`.{halfEven}` default) is implemented over quotient/remainder primitives
  rather than inherited from whatever rounding the library's formatter happens to offer.
  **`complex` is `complex128`, boxed** (R164; complex spec §1) — and here the pivot costs
  something concrete: Rust has no primitive complex type, so the IEEE-per-component arithmetic
  that was the host compiler's own is now ours or a crate's. The *representation* is unchanged and
  the semantics are unchanged; the cheapest tower member to deliver became merely cheap.

---

## 8. Determinism

Two determinism guarantees run through the pipeline and must be preserved by emission:

- **Deterministic module initialization** (§7.4, modules spec §2), the same program initializes
  its modules in the same order every run.
- **Deterministic comptime** (§6, functions spec §5.5), comptime uses a step budget, not
  wall-clock time, so compile-time evaluation produces identical results and identical
  pass/fail outcomes on any machine, which is what makes builds reproducible and comptime results
  cacheable.

Parallelism (§2) must not perturb either: parallel analysis and emission may interleave freely,
but the *emitted* init order and comptime results are fixed by the DAG and the step budget, not by
scheduling.

A third guarantee was previously inherited and is now **ours to hold** (R273): **codegen itself
must be deterministic**, the same CLIF producing the same machine bytes on every run and every
host. R149's content-addressed cache depends on it — a key over the inputs is only sound if the
output is a function of the inputs — and where a borrowed toolchain supplied this as a property of
someone else's release engineering, it is now a requirement on our own: no iteration over
hash-ordered collections anywhere a decision reaches the emitted bytes, and no address- or
time-dependent choices in codegen. It is the same discipline §6.3's second permanent fence imposes
on the evaluator, applied one phase later, and it is testable the same way: compile twice, compare.

---

## 9. Incremental compilation and caching

The compiler caches **per-module compiled binary artifacts** so an unchanged module is not
recompiled and only linking remains, and it keys the cache on each module's **public-interface
hash** (not a whole-file checksum) so that a body-only change to a widely-imported module
recompiles just that module and relinks its dependents, rather than recompiling the whole
dependency cone. The full design, the interface-hash cache key, `stat()`-first change detection,
version namespacing, and the eviction and sharing model, is specified separately in the
**incremental-compilation spec**. The assemble-and-build phase (§1.8) consults that cache before
emitting and building.

---

## 10. Distribution: no exposed IR

The Luna IR (§4) is an **internal, unstable implementation detail and is never a public
artifact.** It is deliberately *not* exposed as a compilation or distribution target, because
doing so would make the IR a permanent compatibility surface: distributed IR artifacts would have
to keep working across compiler versions, which would ossify the IR and prevent the optimizer and
lowering from evolving. That is the same trap that freezes bytecode formats and their VMs, and
the language avoids it by keeping the IR private.

So distribution has exactly two supported forms:

- **Source distribution (now).** A library is distributed as Luna **source**, which the consuming
  build compiles (and caches, incremental-compilation spec) like any other module. This keeps the IR entirely internal.
- **Opaque compiled binaries / dynamic module loading (later).** A future mechanism may distribute
  **compiled binary artifacts** (opaque, compiler-version-stamped, incremental-compilation spec §3) or load compiled modules
  dynamically. These distribute *compiled output*, not IR, so the IR stays private and free to
  change; the versioned binary is the compatibility unit, not the IR. Such an artifact can carry
  its **interface hash** (incremental-compilation spec §1) as a compatibility fingerprint, so a consumer verifies the binary's
  interface matches what they compiled against, the same extracted interface the cache and tooling
  already use.

The rule to hold: the IR is never a distribution or interchange format. Source is the portable
form today; opaque versioned binaries are the portable form later. Neither exposes the IR.

---

## 11. Resolved and open

**Resolved: the native runtime, chosen (R273).** The alternative this section recorded as an
escape hatch — generating native code with a self-owned collector instead of hosting on another
language — **is the committed design**. Codegen is cranelift, memory is atomic reference counting
(R274), and the scheduler, the allocator, and the build cache are ours. The 16-byte single-word
`lval` arrives with it (§7.1), since the constraint that forbade it was a tracing collector's and
reference counting reads the tag only where the tag can be read. The previously-recorded cost is
the actual bill and it is itemized in R273's dependency ledger: the collector, the scheduler, the
build cache, the source-to-native mapping, a pure-Rust bignum and libm, and a resolver — each of
which the old host supplied for free.

**LLVM, rejected, recorded** (R273). Two grounds. Two optimizing backends drift semantically and
have disjoint bug surfaces, so one is not a second opinion on the other, it is a second thing to
debug — and the second opinion Luna actually wanted is supplied instead by the IR interpreter
(§6.1, R278) and by `cranelift-interpreter` as a differential partner. And cranelift's **fast
baseline compilation** is what preserves the scripting commitment: `luna someProgram` must feel
like running a script, which an optimizing-backend-shaped compile time does not. The accepted cost
is that cranelift's optimized output sits below LLVM `-O2`, which is the right trade for a language
whose performance story rests on static unboxing (§7.1.1) rather than on backend optimization.

Open:

- **Static-unboxing boundaries (§7.1.1).** The precise rules for where boxing and unboxing occur
  (the `any` boundary, table-element access, union narrowing), and how to minimize box/unbox churn
  across those boundaries, pending implementation measurement. **This is now the whole performance
  story**, not one open item among three: the two items beside it were artifacts of hosting on
  another language and retired with the host (`defer` lowering, which no longer has a host
  `defer` granularity to reconcile with — §7.3 states the one lowering; and green-thread mapping,
  which is no longer a mapping, since the scheduler is ours). Its weight goes up accordingly.
- **libc and static linking (§1.8).** Deliberately deferred, with the option set named. The
  question decouples into three artifacts and only one has a stake: the `luna` **compiler binary**
  is an ordinary Rust program (glibc for distro packages, musl for the portable tarball — zero
  architectural commitment), the wasm playground (R278) is libc-free by definition, and only the
  **runtime linked into every compiled program** matters — and that is our code, not Rust std's.
  The target end is **no libc**, which was the previous host's own position and which this pivot's
  ledger already pays most of: we own the scheduler, so thread creation and parking are ours; we
  own the allocator; R278 rules a pure-Rust libm; and panics do not use host unwinding (§7.3), so
  the runtime takes `panic=abort`. That leaves **startup, syscalls, and DNS** — two of which have
  mature off-the-shelf crates. Ship glibc-dynamic now; the move costs no language change, and the
  eventual rule is expected to be the per-program one §1.8 states.
- **Wasm (§7).** Deferred and scoped as demo-and-teaching — the browser playground (R278) — never
  an application target. Two consequences defer with it, recorded rather than decided: wasm32's
  4-byte pointers versus `memory64`, and the second `lval` layout either choice implies.

(Open questions specific to the build cache, canonical interface serialization and eviction tuning,
are in the incremental-compilation spec.)
