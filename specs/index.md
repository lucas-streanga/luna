# The Luna Programming Language

Luna is a data-focused language that closes whole classes of bugs by construction, not by
discipline. It pairs the immediacy of a scripting language with the guarantees of an ahead-of-time
compiled one: run a file directly like a script, or compile it to a self-contained native binary,
from the same source, with the same semantics. Its wager is that most of what makes robust programs
hard, silent coercions, data races, hidden control flow, wraparound, null confusion, uninspectable
values, comes from operators and types quietly doing more than they say. Luna makes them do exactly
what they say: strict equality, explicit conversion, panics instead of silent wrong values,
concurrency with no shared mutable state, and a small surface where keywords are reused rather than
multiplied. It is heavily inspired by Raku, Lua, PHP, and Go.

## A taste

```luna
import std.io;
import std.json;
import std.process;

const exitCode = ['success' => 0, 'usage' => 64];

const main = fn () use (io, argv): int! => {
  let arguments = args();                        // argv is a capability
  die("usage: ${arguments[0]} <config.json>") if (arguments.count() != 2);

  var fd = openFile(arguments[1] as path);      // file!: error propogates out of main
  defer close(fd);

  let config = fromJson(readAll(fd) as json);    // table!: bad JSON propagates too

  match (config['server']) {
    ['host' => h: string, 'port' => p: int] => println("serving on $h:$p"),
    ['port' => p: int]                      => println("serving on localhost:$p"),
    undefined                               => die('config has no server section'),
    _                                       => die('unrecognized server shape'),
  };

  return exitCode.success;
};
```

Note the shapes on display: functions are values bound to names; effects (`io`) and program
inputs (`argv`) are reached only through explicit `use` clauses; an errorable `main` lets
`openFile` and `fromJson` propagate bare, no ceremony on the happy path; `as` narrows at
boundaries (`path`, `json`); `defer` pairs the close with the open; and `match` dispatches
on the data's **shape**, structural patterns naming the keys they require (absent key, arm
fails; extra keys, nobody's business, match §4) with typed binders inside (`h: string` tests the
key's value *and* binds it narrowed, match §2.2), a literal `undefined` arm for the missing
section, and `_` because this match chooses to be exhaustive. First matching arm wins, top to
bottom.

The intended distribution is a single `luna` binary that is the whole toolchain, runner, compiler,
formatter, and language server, and a static library for embedding. Code generation is linked
**into** that binary (R273, compiler §0.1), so installing Luna means installing nothing else: no
host language's toolchain, no C compiler. This repository is the language's design; a reference
frontend has begun under `src/`, and it implements the spec rather than leading it.

## Backend

Luna compiles **to machine code**, through its own code generator. The compiler is written in
**Rust** and codegen is **cranelift** (R273); the targets are `linux-x86-64` and `linux-arm64`,
64-bit only. Cranelift is the chosen backend because:

- Its compilation is **fast**, which is what lets Luna also be a scripting language — the property
  the whole run-or-compile commitment rests on.
- It is an embeddable **library**, so there is no external toolchain to discover, bundle, or
  version, and its IR verifier runs in-process (compiler §1.7) as a check on our own emitter.
- It cross-compiles by target triple, with no sysroot for a pure Luna program.

**LLVM was rejected**, and the reason is worth stating because it is not performance: two
optimizing backends drift semantically and have disjoint bug surfaces, so one is not a second
opinion on the other, it is a second thing to debug. The accepted cost is that cranelift's
optimized output sits below LLVM's, which is the right trade for a language whose performance story
rests on **not emitting boxed values in the first place** (compiler §7.1.1) rather than on backend
optimization.

The runtime is Luna's own. **Memory is atomic reference counting** (R274), which makes destruction
deterministic — a property the language spends elsewhere, in `defer`, in `secret` zeroization, and
in prompt handle release. Green threads run on our own scheduler. Nothing about the value
representation, the collector, or the task model is inherited from a host language, which is what
lets each of them be chosen for Luna rather than accommodated: the `lval` is a **16-byte** tagged
value precisely because a reference count reads its tag only where the tag can be read (see the
internal-representation specs).

## Using the compiler

```
$ luna myprogram.luna
```

Runs the program. Imports are filesystem-based, so one file may pull in many Luna modules. Build
artifacts are cached under `$HOME/.lunalang/` — one cache, ours end to end, with no host
toolchain's cache layered beneath it (R273) — and rebuilds are incremental, so after the first run
there is no start-up cost, which is what keeps direct execution scripting-fast.

```
$ luna -c myprogram.luna        # or --compile
```

Compiles the program to a native binary, with the Luna runtime linked in statically — one file to
copy, no Luna installation required to run it. Same caching and incremental rebuilds.

**What is honest to promise about libc, today**: a compiled binary links the system C library
**dynamically**, so "self-contained" means self-contained *with respect to Luna* and not fully
static. The intended end state is **no libc for a pure Luna program**, which the design already
pays most of the way toward — the allocator, the scheduler, and the math functions are Luna's own
(R273, R278) — leaving process startup, raw syscalls, and DNS. The expected rule is therefore
**per-program rather than global**: a program using no FFI needs no C library and links fully
static, while the future FFI surface pulls one in (compiler §1.8 carries the same fence against
cross-compilation). This is deliberately recorded as a direction rather than a guarantee, because
a static-linking promise is the kind that gets quoted back.

```
$ luna -d myprogram.luna        # or --debug
```

Builds in debug mode, emitting debug symbols; release mode is the default. Debug builds skip the
Luna-level optimizations that destroy the value representation — static unboxing, constraint
elision, comptime folding — and run codegen unoptimized, so every Luna value is a real, findable
value in the frame and a debugger maps native frames straight back to Luna source (see the tooling
and compiler specs).

```
$ luna -f myprogram.luna        # or --format
```

Runs the built-in formatter over the program and, recursively, its imported modules.

## Spec index

Every spec in this repository, grouped by area. Each spec is authoritative for its own topic; this
table is a map.

### Orientation

| Spec | File | What it is |
|-|-|-|
| High-level overview | `high-level-overview.md` | A map of the language's shape, commitments, and full type set. |
| Types | `types.md` | The compact index of every type and where each is specified. |

### Value & primitive types

| Spec | File | What it is |
|-|-|-|
| Int | `int.md` | The 64-bit signed integer primitive (inline, overflow panics). |
| Double | `double.md` | The 64-bit IEEE 754 float primitive (inf/nan, never panics). |
| Bool | `bool.md` | The two-valued `true`/`false` primitive, with no truthiness. |
| String | `string.md` | The immutable UTF-8 `string` type: binding, the units doctrine, no concat operator, the builder's place, interpolation + the R150 escape table. |
| String API | `string-api.md` | The function catalogue over `string`: construction, search, slicing, transformation, splitting, views, C-interop. |
| Bytes | `bytes.md` | The packed, mutable, growable byte buffer type. |
| Regex | `regex.md` | The compiled regular-expression type and its `~"…"` literal (R237). |
| Command | `command.md` | The structured, inert program/pipeline type built from a backtick literal. |
| Secret | `secret.md` | The self-redacting sensitive-payload type, read only via `reveal`. |
| Type | `type.md` | The `type` type: a type as a first-class, comparable value. |
| Undefined | `undefined.md` | The language-produced absence sentinel (missing key / void return). |
| Numeric tower | `numeric-tower.md` | The complete numeric type set and the widening/conversion rules relating them. |
| Decimal | `decimal.md` | The exact radix-10 type (R161, post-alpha delivery): exact `+`/`-`/`*`, no `/` operator (`div` names scale and rounding), normalized equality, text boundaries. |
| Rational | `rational.md` | The exact-fractions type (R162, post-alpha delivery): all four operators exact — division included, `%` omitted (no remainder exists); canonical reduced pair; the `exactDecimal!`/`toDecimal(scale)`/`toRational` trio. |
| Complex | `complex.md` | The complex-plane type (R164, post-alpha delivery): a pair of doubles, IEEE per component; four operators, **no ordering** (a theorem); `complex(re, im)` comptime constructor as the literal story; `real`/`imag`/`conj`/`magnitude`. |

### Structured & composite types

| Spec | File | What it is |
|-|-|-|
| Tables | `tables.md` | The core concepts of the table type: keys, value semantics, constraints, propagation. |
| Iterable functions | `iterable-functions.md` | Built-in free functions over `iterable` (tables and streams): traversal, transform, aggregate, bridges. |
| Indexable functions | `indexable-functions.md` | Built-in table-only free functions: keyed access, mutation, and the whole-input (sort) family. |
| Functions | `functions.md` | The `fn` value: capture, errorability, and comptime-eligibility. |
| Stream | `stream.md` | The lazy, single-pass sequence type: generators, `gen` blocks and `yield from` (R221, R223), single-pass enforced via the `useAfter` family (R222), pipelines. |
| Stream API | `stream-api.md` | The stream-only surface: producing, `peek`/`isConsumed`, `foreach`, restart; the shared catalogue is iterable-functions. |
| String builder | `stringBuilder.md` | The mutable string accumulator that avoids O(n²) concatenation. |
| Enum | `enum.md` | The discriminated union (tagged sum) declaration form. |

### Declaration forms & the type system

| Spec | File | What it is |
|-|-|-|
| Protocols | `protocols.md` | Luna's object model: the closed `->` member space, the ladder + grants, machinery application, `@P` types, `@@`. |
| Constraints | `constraints.md` | Refinement types: a base type narrowed by a pure runtime-checked predicate. |
| Errors | `errors.md` | The sealed error type hierarchy and the error model. |
| Capabilities | `capabilities.md` | Unforgeable authority tokens gating outside-reaching effects. |
| Attributes | `attributes.md` | Static, comptime-only declaration metadata tags. |
| Never | `never.md` | The bottom type: no values, the identity for `|`, the non-returning result type. |

### Type operators & narrowing

| Spec | File | What it is |
|-|-|-|
| `as` | `as.md` | The checked narrowing operator (runtime-checked, panics on mismatch). |
| `is` | `is.md` | The total boolean type-test operator (never panics, never narrows). |
| Match | `match.md` | The pattern/guard selection expression, in valued and open-ended forms. |
| Equality | `equality.md` | Strict `==`: same type and same value, no coercion. |
| Conversion | `conversion.md` | Value conversion via functions, and how it differs from `as`. |

### Values, bindings & access

| Spec | File | What it is |
|-|-|-|
| std.io errors | `io-errors.md` | The `ioError` hierarchy, errno-grounded for linux-x86-64. |
| Keywords | `keywords.md` | The reserved-word inventory, contextual keywords, predeclared names, and flagged definition gaps. |
| Any | `any.md` | The top type: universal operations vs narrow-first, the F22 rule. |
| Examples | `examples/` | Worked programs: the one-billion-row challenge, log scanning, serialization, testing, a disk report, a parallel grep, a release script, a config loader. |
| Tests | `tests.md` | The `test` declaration, the runner, isolation via tasks, the capability-shaped test table. |
| Await | `await.md` | Collecting a task: parking, move-out results, consumed promises, cancellation deferred. |
| Associativity | `associativity.md` | The two binding tables the parser implements — expression tiers and type-position tiers — word-prefix binding, and the positional rules that decide which table applies. |
| std.introspection | `introspection.md` | The introspection module (R127): principles, the two query tiers, `comptype`; capability-free by theorem. |
| std.io | `io.md` | The first standard module: the `io` capability, files, printing, streams. |
| std.json | `json.md` | The `json` type, `toJson` / `toJsonDynamic`, `fromJson`. |
| std.csv / std.yaml / std.xml | `csv.md`, `yaml.md`, `xml.md` | Per-format constraint + reader modules; csv also carries its writer (`toCsv`, the R157-family comptime generator, R173). |
| std.time | `time.md` | The time module (R132): built-in `duration`/`instant` with dimensional operators, the one monotonic clock, `sleep`, the `time` capability. Date-less by design. |
| std.datetime | `datetime.md` | The calendar module (R133): the immutable `datetime` protocol (timestamp + mandatory timezone), `timezone` (IANA zones vs fixed offsets, bundled tzdb), the two arithmetic families with ruled DST policies, ISO 8601 text. |
| std.platform | `platform.md` | The smallest module (R138): one export, the `const` target-facts table (`os`/`arch` as strings over a documented vocabulary, never enums, R273; `lineEnding`, `pathSeparator`); comptime access is conditional compilation, not a host leak. |
| std.process | `process.md` | The process-self module (R134): `args()` under `argv`, `envVars()` under `env` (secret-valued, relocated from exec); no `chdir`, no `exit()`. |
| std.filesystem | `filesystem.md` | The structure module (R135): the `path` constraint + pure path ops, `exists`/`stat`/`entries`/`walk`, create/delete/rename/copyFile, temp files — under `filesystem`; the ioError family extended. |
| std.random | `random.md` | Randomness (R139): seeding is the effect (`entropy`: `randomSeed`/`randomBytes`/`randomStream`), generation is pure (`prng` = a PCG-64 stream, `next*`); restart is replay; every run replayable from one logged seed. |
| std.crypto | `crypto.md` | Deferred in full, deliberately (R140): crypto surfaces are tight stuff and poor decisions last decades — designed as its own effort, never in passing. Today: `randomBytes` + `secret` + the exec hatch. |
| std.math | `math.md` | Scalar mathematics (R141): `pi`/`e`, `abs`/`sign`/`clamp`/`lerp`, `sqrt`/`hypot`/`pow`/`exp`/`ln`/`log2`/`log10`, trig in radians with the `to*` degree pair, statistics split by the retention rule. Pure throughout; everything folds. |
| std.net | `net.md` | The socket module (R143, closing the alpha): TCP/UDP under `egress`/`ingress`; connections wear `fileDescriptor` (io's byte surface free); accept is a stream; zero timeout parameters (R142 composes); plaintext — the crypto → tls → http chain recorded. |
| std.exec | `exec.md` | The command-running module (relocated from concurrency/, R172): the `exec` capability + free `run`/`capture` over the built-in `command` type — built-in type, std-module effect, the `secret`/`revealSecret` shape; pipefail always; the `@commandResult`/`commandError` split. |
| std.binary | `binary.md` | The binary-encoding module (R187): the exported `endian` enum + six endian-explicit fixed-width reads over `bytes` (`readI16`…`readU64`, width in the name, no size enum); pure, comptime-eligible; pulls `uint` (né `u64`, R226) + the 16/32 constraints into alpha; writes deferred. |
| std.http | `http.md` | Deferred by decision (R143): a whole other beast atop net; its secure half gated by the crypto → tls → http chain. Today: hand-spoken HTTP/1.1 over net, or the exec hatch. |
| Variables | `variables.md` | The `var`/`let`/`const` binding ladder, passing semantics, and scoping. |
| Destructuring | `destructuring.md` | Binding several variables from a table by position or key. |
| Spread | `spread.md` | `...x`: the table-literal fold, streams, call arguments, interpolation; one level, always. |
| Optional access & coalescing | `optional-access-and-coalescing.md` | Semantics of `?.`, `??`, `???` and their compound-assignment forms. |
| Wildcard | `wildcard.md` | The `_` operator: a deliberate unnamed blank, resolved by context. |
| Range | `range.md` | The `lo..hi` syntactic construct (a stream, a slice bound, a match test). |

### Operators & control flow

| Spec | File | What it is |
|-|-|-|
| Operators | `operators.md` | The master catalogue of every operator and the rules governing all of them. |
| Numeric operators | `numeric-operators.md` | The arithmetic operators in detail (`+ - * / %`, unary `-`) and their edges. |
| Control flow | `control-flow.md` | The `foreach`, `while`, and `if` constructs. |
| Defer | `defer.md` | Deterministic block-exit cleanup on any exit path, including panic. |

### Concurrency & effects

| Spec | File | What it is |
|-|-|-|
| Concurrency | `concurrency.md` | Green threads: `spawn`, `promise`, `await`, and shared-nothing isolation. |
| Channels | `channels.md` | Task communication: `channel()`, the stream receive end, the shared `sink`, the owner-task pattern. |

### Modules, tooling & implementation

| Spec | File | What it is |
|-|-|-|
| Lexical structure | `lexical-structure.md` | Source encoding, identifiers, and comments — the rules that apply before tokenizing. |
| Lexer | `lexer.md` | The token inventory: lexer modes, per-lexeme RE2 patterns, and maximal-munch ordering. |
| Grammar | `grammar.md` | The context-free grammar over those tokens: the expression, type and pattern grammars as productions, the closed sub-grammars, and what the parser deliberately admits. |
| Modules | `modules.md` | The file-is-a-module system: static, DAG-shaped imports bringing names into scope. |
| Compiler | `compiler.md` | The compiler's phase pipeline, IR, optimization passes, and cranelift codegen. |
| Incremental compilation & build cache | `incremental-compilation-build-cache.md` | The per-module artifact cache and its correctness/reuse rules. |Fir
| Tooling | `tooling.md` | The compiler-provided formatter, language server, and debugger. |

### Internal representation

| Spec | File | What it is |
|-|-|-|
| Value representation | `internal-representation-of-variables.md` | Runtime storage: the `lval`, the `typetable`, and where per-value/type/binding state lives. |
| String representation | `internal-representation-of-strings.md` | Runtime storage of the `string` payload an `lval` points at. |
| Table representation | `internal-representation-of-tables.md` | Runtime storage of tables (R194): ordered columns + key→index side hash maps (zend_array shape); protocol state unboxed inline after the header, behind an interned applied-set descriptor (R274); const tables as one block, two paths. |
| Function representation | `internal-representation-of-functions.md` | Runtime storage of fn values (R204): one pointer to a counted closure block (the classic `funcval` shape); the per-literal descriptor, immortal because the literal set is closed at compile time (typeid, capability bitmask, names→positions); the two entries — **native** (the function's own signature) and **uniform** (the one shape every function shares, for calls through an `fn`-typed slot); arguments borrow, returns transfer. |
| Stream representation | `internal-representation-of-streams.md` | Runtime storage of streams (R207): the stream block (state, one-lval peek slot, flags) with generator bodies compiled to state machines; a task per generator and push iterators both rejected with full grounds; restart = two stores. |

### Deferred constructs (`deferred-constructs/`)

Deferred **core-language** constructs — as distinct from deferred std libraries (recorded in
their modules) and deferred decisions (recorded where they arose). Each file is a full design
analysis: the case both ways, the forced design if revived, and the revival condition.
Nothing here is part of the language.

| Construct | File | State |
|-|-|-|
| Shape types | `shape-type.md` | Deferred (R212): protos are the records trajectory; the forced design (const-only `shape` sugar over a table constraint + retained structure, exact/closed) recorded with the static-only-checking impossibility result. |

### Retired (tombstone pointers, `retired/`)

Each file below is a **retirement stub** — a was→is map preserving where the retired
concept's pieces went. No content in `retired/` is authoritative.

| Was | File | Retired by |
|-|-|-|
| The built-in table protocol | `retired/table-api.md` | R91–R93 (the iterable/indexable catalogue) |
| The `view` type | `retired/views.md` | R95 (the protocol member model) |
| The `\|>` pipeline operator | `retired/pipeline.md` | R146 (stream half redundant post-R91; commands get `pipe()`, command §4) |
| The reflection spec | `retired/reflection.md` | R127 (moved: `std/introspection.md`) |
| `std.system` | `retired/system.md` | R134 (split: `std.filesystem` + `std.process`) |
