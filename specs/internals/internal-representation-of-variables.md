# Value Representation

How Luna stores variables at runtime: the `lval`, the `typetable`, and where each
piece of per-value, per-type, and per-binding state lives.

---

## 1. The `lval`

Every variable is an `lval`: **16 bytes, logically and physically** (§1.1).

```
struct lval {
  uint64_t typeAndFlags;   // 8 flag bits + 8 string-inline bits + 48 typeid bits
  void*    dataPtr;        // pointer to payload, the payload itself, or up to 8 inline string bytes
};
```

- **`typeAndFlags`** packs the per-value flags (low 8 bits, §2), an 8-bit
  string-inline control field (§2.2), and the `typeid` (high 48 bits, §3).
- **`dataPtr`** either points to the payload or *is* the payload. `int`, `double`,
  and `bool` are stored inline in the 8 bytes, no allocation, no indirection. A short
  `string` is stored inline too, up to 8 UTF-8 bytes across `dataPtr` with its length
  in the string-inline field (see string-representation, tier-1 inline). Longer
  strings and other managed types (`table`, `stream`) point to their own memory.

Copying a variable copies the `lval`, 16 bytes, and nothing else — plus, for a managed payload,
one **increment** of the payload's reference count (§6). The payload is duplicated only when
copy-on-write is triggered by a mutation.

**A reference is a pointer to the binding slot, for every type** (R274, correcting a
long-standing error in this section). `&x` (variables §5.1) is always a **pointer to the
binding's `lval` slot**, never a pointer to the payload — and the reason is copy-on-write, not
the payload's shape. A write through `&t` to storage whose count exceeds 1 must **split**
(table-representation §3), producing a fresh block; the callee then has to publish that new
block back to the caller, and a callee holding only the old storage pointer **physically cannot
do so**. Only the slot pointer can be repointed. So the rule is uniform: inline scalars need the
slot because they have no separate object to point at, and heap-backed values need it because
their object can be replaced underneath them. This section previously said the slot pointer was
the *scalar* case and heap-backed references shared the payload pointer, which was wrong before
this ruling and is wrong independently of it; `&` was never safe to implement that way.

This needs **no allocation and no escape analysis**, and the reason is now structural rather
than delegated (compiler §1.4.1, §7.1.1): a `&` **cannot escape**. It exists only as an
argument, it cannot cross a spawn boundary, and a closure cannot hold one (variables §5.1), so
the slot it names is always a live frame of a caller below it on the same task's stack. There is
no stack-versus-heap decision to defer to anyone. A reference **shares** the slot, it never
**moves** it: a scalar is copyable and so is never *taken* (§2.1, concurrency §2.3), so a
referenced value is always confined to one task.

### 1.1 Why the single punned word is legal (R274)

The struct above is the layout, logically **and** physically: a 16-byte value whose second word
is a *discriminated union*, either an inline scalar or a pointer, chosen by the `typeid`. It is
both the right way to think about the value semantically and the way it is laid out.

This was not always available, and the reason it is now is worth stating precisely, because the
constraint that forbade it was real and the thing that dissolved it is one specific property of
reference counting. **The question is the same; it is now asked somewhere it can be answered.**

A **tracing** collector must decide, for every word of every heap object, "is this a pointer to
follow?" — and it decides at a moment of its own choosing, concurrently, with our code not
running, from a static per-type map fixed at compile time. Our `typeid` cannot help, because
nothing reads it: a tag helps whoever reads it, and a collector scanning on its own schedule does
not. So the second word would have had to be *one field with one static pointer-ness*, and both
choices are fatal — traced, the collector follows an integer as an address; untraced, it fails to
trace a live pointer. There was no third choice, which is why a 16-byte punned word is impossible
under tracing and why nan-boxing and pointer tagging are the exclusive property of runtimes that
own their collector.

**Reference counting asks the question only at copy and drop sites.** Those are *our* program
points: the static type is known there, or the `typeid` is in the adjacent word, and our code is
the thing running. Nothing ever has to interpret the payload word at an arbitrary instant with no
type context — which was the entire difficulty. So the punned word is sound, and with it
**NaN-boxing and low-bit pointer tagging become ordinary options** rather than foreclosed ones
(R170's table below recorded them as "available only where the collector is taught to read the
tag"; we are now that runtime).

Two things follow for the rest of this document. The 16-byte size changes no semantics here — the
flags, the string-inline field, the `typeid`, and copy-on-write all hold identically — and
performance still comes primarily from **static unboxing** (compiler §7.1.1), not from the byte
count: where a value's type is statically known the compiler emits a raw machine value and never
materializes an `lval` at all, so the boxed form appears only at genuinely dynamic sites (`any`,
heterogeneous table elements, un-narrowed unions). What the smaller value buys is that those
dynamic sites got cheaper, which is a welcome improvement to the paths that were already the
expensive ones and not a change to the argument.

**The escape hatches, pressure-tested (R170) — recorded history.** Every known way around **Go's
precise collector** was reviewed, and each failed for a specific, checkable reason. The table is
kept because the reasoning is still instructive and because it is the record of a question closed
honestly rather than abandoned. Read it as history: these are the routes around *somebody else's*
tracing collector, and the verdict below is the one that worked.

| Candidate | Why it fails |
|-|-|
| scalars in an `unsafe.Pointer` word | actively fatal, not merely risky: the runtime's `invalidptr` check throws on a non-pointer value in a traced slot — and a `double` whose bit pattern aliases a live span address **silently retains arbitrary objects**, a leak-by-coincidence that never reproduces |
| pointers in a `uintptr` word | the GC frees the referent under you unless something else holds it; Go's GC being non-moving *today* is explicitly non-contractual |
| NaN-boxing / low-bit pointer tagging | the LuaJIT/JSC classics are the two rows above in costume: they work only where the collector is taught to read the tag — which is the fork (below), and which **R274 settled by not having a collector to teach**: counting reads the tag at drop sites, so both techniques are now available (above) |
| Go's own `any` interface value | *is* a 16-byte tagged union, but its payload word is always a pointer (Go ≥ 1.4): every stored `int`/`double` **allocates and boxes** (bar the runtime's 0..255 cache) — an allocation plus a pointer chase per scalar, catastrophic for numeric-heavy dynamic slots; and 48 bits of `typeid` plus flags plus the string-inline field do not fit a Go type word |
| handle/slab indirection (payload word = index into a GC-visible slab) | GC-sound at 16 bytes, but the slab pins everything it holds: freeing slots requires tracking liveness yourself — a memory manager built to avoid a memory manager, plus a double-hop on every read |
| off-heap memory (cgo / mmap) | pointers from off-heap into the Go heap are invisible to the GC — forbidden without handles (row above), with cgo overhead throughout |

**Homogeneous storage specialization for tables survives, and its argument gets simpler.** This
recovery was never about the collector's bitmap; it is about a *per-slot* problem vanishing when a
whole array is provably one class, and the sites that cite it cite it for that (table-representation
§1.2, §1.3). A list whose elements are all inline scalars is stored as **pointer-free** parallel
words — 8 bytes per element for a monotyped numeric list, one header serving all — and list-ness
and element type are maintained O(1) facts (tables §2.2), with Amendment A the compile-time
version of the same idea. What changes is *what the specialization buys*, and both halves are now
cleaner:

- **Teardown is one deallocation.** A pointer-free block holds nothing counted, so freeing it
  costs **no per-element count traffic** — nothing to decrement, nothing to walk — and copying
  it is a `memcpy`. This replaces the old "zero GC scanning" claim with a stronger one: scanning
  was work the collector did on its schedule, where this is work that does not exist.
- **The density win narrows to the case that mattered.** A mixed column is now 16 bytes per
  element, the same as a specialized scalar column, so the specialization no longer buys
  anything for a merely heterogeneous array. What it still buys, and is the reason it exists, is
  **halving** a monotyped numeric list to 8 bytes per element — which is where bulk data
  actually lives.

**The honest residue R170 recorded is gone.** It read: heterogeneous dynamic arrays fit fewer
`lval`s per cache line than specialized ones, "paid only on data that is actually mixed." With
the union restored there is no such penalty — a mixed array has the same per-element width as a
specialized one. A recorded cost that disappears is worth noting as such, so nobody looks for it
later.

**The verdict that was drawn (R170, resolved by R273/R274).** R170 scoped and declined forking a
host collector to get the conditional-pointer slot the 16-byte union needs, on the ground that the
fork permeates the hottest and most safety-critical code in a language we did not own — the
per-type bitmaps, the scan iterator, the write barrier, stack scanning and liveness maps, the
span classes — rebased every release, and damaging both the "hand the backend to someone else's
toolchain" premise and the determinism R149's cache keying leans on. Its verdict was:

> **forking the GC is the self-hosted runtime on an installment plan** — the moment this project
> owns the collector's invariants, it owns a collector. Declined now; reserved, deliberately,
> beside the string refcount-completeness theorem (string-representation §11.1, R169) for a
> future self-hosted backend, which would take the 16-byte union and string refcounting together.

**R273 and R274 are that reservation being drawn** — as a package, of exactly those two things,
in the order this section predicted. The reasoning holds up in hindsight in the way that matters:
the alternative it declined was not "a smaller value," it was "a collector," and it declined to
buy a collector on credit. Buying one outright, with the string theorem adopted in the same
ruling (string-representation §11.1) rather than left reserved, is the cheaper purchase and the
one that was always the real option.

---

## 2. Flags (low 8 bits)

The flag byte holds **only per-value dynamic state**, properties that can differ
between two `lval`s of the same type, and that change over a value's lifetime:

| Flag | Meaning |
|-|-|
| `isNull` | This value is currently null. |
| `isUndefined` | This slot currently holds `undefined` (absent). |

`isNull`, `isUndefined`, and "holds a real value" are mutually exclusive, together
they are a 3-state condition, so they cost far less than the byte allotted. The
remaining bits are reserved for future per-value state.

### 2.1 What deliberately is *not* a flag

Four properties that look flag-like belong elsewhere, because they are not
per-value:

- **Nullability** (declared `T?`) is a property of the **declared type**, identical
  for every value of that type. It lives in `typeinfo` (§4), not the `lval`. Keeping
  it in the flag byte would let it drift out of sync with the type.
- **Mutability** (`var` vs. a fixed binding) is a property of the **binding**, not
  the value. It lives in the symbol/slot. If it rode in the `lval`, copying a value
  by value would wrongly carry mutability across into a fixed slot.
- **Error-ness** is **derivable** from the `typeid`: a value is an error iff its
  current type descends from the error type. Storing it as a flag denormalizes that
  and invites disagreement with the id.
- **Moved-from** (a stream or builder transferred across a spawn boundary, concurrency
  §2.3) is a property of the **shared referent**, not of an individual `lval`. A stream
  can be aliased by several `lval`s at once, a binding and a table slot both referring to
  the one stream (stream §6.1), and a transfer must invalidate **all** of them; a
  per-`lval` flag would mark only the slot handed to `spawn` and leave the aliases live and
  dangling. So taken lives in the referent's heap state (beside the stream's cursor or
  the builder's buffer), where every alias dereferences it, the same reason error-ness lives
  in the `typeid` rather than a flag: one shared fact must not have per-slot copies that can
  disagree. `taken(x)` (concurrency §2.3) reads this referent state; **using** a taken
  value panics. This is distinct from `isUndefined`, which is a genuine per-slot fact (one
  binding is absent) and so *does* belong in the flag byte.

This keeps the flag byte to genuinely dynamic, non-derivable, per-value bits, which
is a small and slow-growing set.

### 2.2 The string-inline field (next 8 bits)

Eight bits above the flag byte are taken from the `typeid` (which drops from 56 to 48
bits, still 281 trillion types, comfortably overkill). They are meaningful only when
the `typeid` is `string`, and they encode the **tier-1 inline** case: a bit marking
the string as inline-in-`lval` rather than pointed-to, plus a 4-bit length (0..8) for
the bytes held in `dataPtr`. A short string therefore lives entirely in the `lval`
with no allocation; `""` is simply an inline string of length 0. The full mechanics
are in string-representation; the only fact the `lval` layout fixes is that these 8
bits exist and cost 8 bits of `typeid` headroom.

---

## 3. The `typeid` (high 48 bits)

The 48 id bits hold a **single** id: the value's **current** (concrete) type. A value
in motion carries only what it currently *is*, `int`, `string`, a specific error
subtype, never a union. (`string` is one `typeid` regardless of how a given string
value is represented; inline-versus-pointed-to is a representation detail carried in
the string-inline field of §2.2, not a separate type.) Unions exist only as
*declared* types, and a declared type is a property of the **location** a value
occupies, not of the value:

- **Slots, parameters, and fields** carry their declared type statically; the
  compiler knows it at every assignment site.
- **Typed containers** (e.g. a table under a protocol) carry their element
  declared-types in their own `typeinfo`.
- **Untyped containers** impose no declared type; a value dropped into an untyped
  cell simply *is* its current type there.

Because every assignment is checked against the location's declared type, always
known at compile time or from the container, the `lval` never carries a declared
union. This keeps the id a single full-width id, and lets the current field point at
the shared, plain entries for `string`, `int`, and so on, instead of minting a
narrowed variant for each declared union a concrete type appears in.

Membership is a subtype check: a current type `ioError` satisfies a declared
`string | error` because `ioError <: error`. The concrete subtype is what the value
stores; the union is what the location declares.

### 3.1 Errors are declared, not dynamic

`try` converts a thrown exception into a value, and the binding must declare that it
may hold an error, explicitly as `string | error`, or with the `!` suffix, the
error-analogue of `?`:

```luna
let myVal: string|error = try someFunc();
let myVal!:  string      = try someFunc();   // identical; ! means "or error"
```

Either way the declared type is written down and **static**. At runtime `myVal` holds
either a `string` or a concrete error subtype as its current type; asking "is it
currently an error?" is the derived check `currentType <: error` (§2.1), not a flag,
and not a stored declared union.

This mirrors nullability exactly. `?` and `!` are both **declared** capacities that
live with the type and location, while the **current** state is read per value:

| Capacity | Declared as | Current-state check | Why |
|-|-|-|-|
| nullable | `?` | `isNull` flag | a null has no content to carry a type |
| errorable | `!` | derived: `currentType <: error` | an error *has* content, a real error-typed payload |

The asymmetry, flag for null, derived check for error, is exactly why §2.1 keeps
error-ness out of the flag byte: an error value's current `typeid` genuinely *is* an
error type, so the information is already there to read.

`try` into a type that cannot hold an error, no `!`, no `| error`, is a **compile
error**, exactly as assigning `null` to a non-`?` type is. The two capacities compose
freely and order-independently: `string?!` and `string!?` both denote
`string | null | error`.

The concrete error subtype is stored the way any current type is, **as the value's
current `typeid`** in the high 48 bits. The location declares the coarse
`string | error`; the value carries the precise subtype (`ioError`, …). Because
every type is statically declared, that subtype id already exists in the `typetable`;
a throw introduces no new type (§4.1).

**The error arm of a `try` result is always the root `error`**, written `error` or
`!`, never a specific subtype. `let myVal: string | ioError = try someFunc()` is a
compile error. `try` is **not total**: it converts every **declarable-error** throw
(anything outside the `panic` subtree, errors §2) into the value, and a **`panic`
unwinds through it** untouched (errors §8.1), so a panic never dynamically lands in
the arm even though the arm's spelling, root `error`, statically includes `panic`,
the declarable category has no type of its own, so the root is the tightest honest
spelling (errors §7). Within the caught category, Luna keeps throw types opaque, a
call is known to throw, but not *what* (precise throw-set inference would have to
chase transitive calls and dies at dynamic dispatch). The compiler cannot prove
`someFunc` throws only `ioError`, so a `string | ioError` result would assert an
exhaustiveness it cannot verify.

No precision is lost. The thrown value's exact subtype is its runtime current
`typeid`, recovered by narrowing, `catch (e: ioError)`, `is ioError`, via the O(1)
subtype test (§4.2). Coarse in the declared type, precise in the value: the same split
as everywhere else.

The restriction is scoped strictly to `try`. Error subtypes are otherwise
**first-class**: declarable ones may be constructed (`ioError('disk full')`; `panic`
types are runtime-minted only, errors §9), and any error value may be stored and named
in ordinary declared types, `let e: ioError = ioError('disk full')`, or a function
that returns `ioError`. Only the arm *introduced by catching a throw* is pinned to the
root `error`, because only there is the thrown type unknown. The two `try` rules
together make that arm **exactly** `| error` (or `!`): it must be *present*, a `try`
into a non-errorable type is a compile error, since the error must be handled, and it
may not be *narrower*, since the thrown subtype cannot be known. Neither less nor
more specific than the root.

There is no `void`. Every function returns a value; a function with no `return`, or one that
specifies no return type, returns **`undefined`** (undefined spec §4), the absence sentinel, because
a void function has no meaningful result and using a result that does not exist is a bug (which
`undefined` reports by panicking on use). A void call needs no `_ =` discard, since there is nothing
to drop, and the compiler knows this statically from the `undefined` return type (undefined spec
§4.1). A throwing function whose success carries nothing therefore has success type `undefined`, and
`try f()` on it collapses the error arm as usual. This keeps a single answer to "what did this
give back?" and two distinct absences: **`undefined` for a structural absence (missing key, void
return), `null` for an explicit, chosen nothing.**

---

## 4. The `typetable` and `typeinfo`

The `typetable` is a global array of `typeinfo` structs. A `typeinfo` says how to
interpret the `dataPtr` of any `lval` bearing its id, and carries the type-level
properties:

- **Nullability.** Whether the declared type admits null. (The *current* null state
  is the `lval`'s `isNull` flag; the *capacity* to be null is here.)
- **What is *not* here: attributes.** Attributes have **no runtime existence** and are
  **not** part of a `typeinfo` or a `typeid` (attributes spec §1, §5): they are a
  compile-time sidecar on the *declaration*, consumed by comptime and then gone. Two
  declarations that differ only in attributes intern to the **same** id, an attributed
  `int` *is* `int`, and `@a == @b` is never perturbed by tags. (Consequence for
  reflection: a bare `type` value identifies attributes only where typeid and declaration
  are 1:1, named declarations; anonymous shapes are reached through the `comptype`
  operator, which reads comptime provenance, introspection spec §4.2.)
- **`valueBase`.** One precomputed `typeid`: the type's **constraint-erasure**. For a
  constraint type (constraints §9.1) it is the base's `valueBase`, so chains collapse
  transitively to the plain root (`byte` → `int`, `port` → `int`, `list` → `table`);
  for **every other** type, plain types, unions, enum variants, error types, function
  types, it is the type's **own id**, nominal identity never erases. Computed once at
  interning (the universe is closed, §4.1), immutable, one word per entry. This is what
  makes constraint-transparent `==` cheap (equality spec §1): same-typeid comparisons
  never touch it, and a typeid mismatch resolves with two indexed loads and one compare,
  or at compile time outright when the operands' static types are known. Hashing for
  `==`-keyed structures hashes (`valueBase`, payload) for the same reason (equality §1).

### 4.1 The type universe is static; interning bounds the table

**The type universe of a program is finite and fixed at compile time, and there is no
runtime type creation.** Every type any value can ever bear is written in the source or
derivable from what is written, all before execution: primitives, named declared types
(enums, constraints, protocols, error types, capabilities, each a compile-time `const X
= <form>`), and anonymous structural types (anonymous enums, function types, unions),
which are enumerable by scanning the program. Luna has **no** mechanism that manufactures
a type at runtime: no `eval`, no runtime type definition, no reflection that *creates*
types, and no generics (parametric types are out of scope), so nothing generates types
combinatorially. The set of distinct types a program uses is therefore a finite set known
after compilation.

This is the property that makes the `typeid` cheap, and it has two consequences worth
stating plainly:

- **A `typeid` is an index, not stored structure.** The 48-bit id is a small integer
  pointing into the `typetable`; the type's actual structure (a function type's
  parameters, an enum's variants, an error's ancestry) lives **once** in its `typeinfo`,
  not in any value. A million values of one type all carry the same integer id pointing at
  the same one table entry. Copying a value copies an integer; comparing types compares
  integers (or does an O(1) `typeinfo` lookup, §4.2). So a rich type system with many
  *kinds* of type (enums, constraints, protocols, capabilities, unions, refinements) costs
  nothing per value: many kinds is compile-time richness, not runtime count, and any single
  program instantiates only a small, finite, statically-known set of actual types. The
  48-bit id space (over 2^48 distinct types) dwarfs any real program's needs by many orders
  of magnitude.

- **Interning happens at compile time and the table does not grow at runtime.** Any type
  placed in the `typetable` is **interned**: the same structural type resolves to the same
  id every time (so `fn (int): string` written in fifty places, or `enum {a, b}` and `enum
  {b, a}`, each intern to one id). This deduplication is a compile-time pass; at runtime the
  table is fixed. No runtime operation appends to it, because no runtime operation creates a
  type. In particular, **throwing is not a source of new types**: `try` surfaces an error
  into a *declared* result type (§3.1), `T | error`, static and written at the binding,
  while the value's current type is a concrete error subtype, itself a statically-defined
  class. Neither is synthesized on throw. So a value's current type is always one that
  already exists in the table.

The implementation must therefore **never** perform runtime type interning (a runtime
hash of type-structure to id, with per-new-type allocation and lookup): there is nothing
to intern at runtime, because the type universe is closed at compile time. Runtime type
interning would only be needed in a language with runtime type creation or generics, which
this is not. The one bounding obligation is compile-time: intern structurally so duplicates
collapse to one id, which is cheap and bounded because programs write shallow, finitely
many types (no generics means no generative, deeply-nested type families to compare).

---

### 4.2 Inheritance and subtype tests

Errors are their own type, **not** tables, and support inheritance. Because
inheritance is a property of the *type*, it lives entirely in the `typetable`, never
in the value: each error `typeinfo` records its supertype. A value carries only its
concrete error `typeid`; every `<: error`, `catch (e: ioError)`, or `is` test is a lookup
over `typeinfo` ancestry.

Since the hierarchy is statically known, subtype tests over the **nominal tree** are
made **O(1)** by numbering the tree once at load: give each type a preorder index
`enter` and its subtree `size`, stored in its `typeinfo`. Then, for tree nodes,
`a <: b` holds iff `b.enter <= a.enter < b.enter + b.size`, two integer comparisons,
no pointer chasing.

**The interval test is scoped to the tree, and unions are deliberately not in it.**
The intervals of one preorder numbering are laminar (any two nest or are disjoint), so
they can encode only single-parent relationships, and union membership is exactly not
one: `int <: int | double` and `int <: int | string` both hold while the two unions are
incomparable, so no interval assignment can satisfy all three facts, this is the
multiple-supertype DAG the parenthetical below warns about, arising for every type with
two union supertypes. Unions therefore decide by **member decomposition** over the flat,
canonicalized member list already stored in the union's `typeinfo` (type spec §3, §5,
"union members"): `T <: (A | B | ...)` iff `T <:` some member, each an interval check;
a union on the left distributes, `(A | B) <: U` iff both members are. Canonicalization
flattens union-of-union, so members are always non-union and the decomposition never
recurses. **Intersections** (type spec §3.1) decompose dually, by **conjunction**: `x` is a
member iff it is a member of every compound atom's parts, tree atom by interval, constraint
conjunct by predicate, protocol set by the applied-set test, and **protocol-application refinements**
intern typeids exactly as unions do (identity in the table, membership never by interval;
their `typeinfo` records the canonical protocol set, their `valueBase` is `table`, type spec
§5). Honest cost: **O(1) for tree edges, O(members) for unions and intersections**, over
statically tiny lists, with pairs between statically-known types foldable at compile time
(§4.1).

**Function signatures are the second DAG, and they take the parenthetical's other escape.** The
wildcard tier stays in the interval test: function typeids occupy **one contiguous region**,
non-errorable signatures numbered before errorable ones, so `fn!` is the whole region and `fn` its
non-errorable prefix (functions §3.1's ladder is a tree: `fn (A): R <: fn <: fn!`, with
`fn (A): R! <: fn!` alone). `is fn` and `is fn!` are therefore ordinary interval checks. The
**leaves** are the problem. Signature subtyping is structural and **contravariant in the parameters**,
so `fn (int | string): (int | string)` is a subtype of both `fn (int): (int | string)` (narrow the
parameter) and `fn (int | string): any` (widen the result), and those two are incomparable: two
supertypes, no single parent, exactly the shape laminar intervals cannot encode, for exactly the
reason a union cannot be. So an interval check must **never** decide a signature target; among the
leaves the sibling relation carries no subtype information at all.

The resemblance to errors is superficial and worth refusing outright. Errors carry subtype rules too,
but they are **single inheritance by construction** (errors §2), a nominal tree declared node by node,
which is precisely why the interval numbering serves them to the leaves. Nothing about a function type
is declared: signatures are interned structurally, so there is no tree to number.

Function signatures therefore take the other option this section's parenthetical names, a **pairwise
table**. It is affordable because the type universe is closed at compile time (§4.1) and function types
are interned: a program's distinct function typeids form a finite set **F**, enumerable at link time,
and `S <: T` over them is decided once, structurally, by functions §3.2's per-position assignability,
errorability (an errorable `S` demands an errorable `T`), arity against defaults (functions §3.3.1),
each parameter **contravariantly**, each `&` position by **identity**, the result **covariantly**,
recursing into nested function positions and bottoming out on the tiers above. Store the `F × F` bits,
or memoize lazily on `(S, T)`. `F` counts *distinct written signatures*, not call sites, so it is in the
hundreds; a thousand of them is 10^6 bits, 125 KB. Runtime `x is fn (A): R` is then a single indexed
load.

Honest cost, restated: **O(1) for tree edges and for function signatures** (the latter after a link-time
`O(F² · arity)` fold), **O(members) for unions and intersections**.

Under **single inheritance** a subtype's fields are laid out as a **prefix** of its
supertype's, so a pointer to an `ioError` is already a valid pointer to `error`:
upcast to the declared type is a no-op, and the `typeid` discriminates for downcast.
(Both this layout and the interval numbering above assume a single-inheritance tree;
a multiple-inheritance DAG would require ancestor sets or a pairwise table instead.)

## 5. The `type` type and `@`

The typeof operator `@` returns the **type of a value** as a `type` value. A `type` is its own
**primitive**: an inline value that *is* a `typeid` (§3), carried in the scalar word, not a table.
So `@a == @b` is a single integer compare on the `typeid`, and a `type` is inherently const (the
type universe is closed, §4.1). The runtime facts a `type` exposes (name, kind, subtype tests,
nullability, union members) are reads of the statically-emitted `typetable` (§4) indexed by that
`typeid`; deeper structural introspection (fields, attributes, enum variants) is comptime-only. The
full model, declaration (`const number: type = int | double`), the `declared` companion (a binding's
declared type), structural type equality, and protocol matching via `@P` refinements, is in the type
spec.

---

## 6. Memory management: reference counting, and nothing behind it

**Every managed payload carries a reference count** (R274). Copying an `lval` whose payload is
managed increments it; dropping one decrements it; reaching zero frees the payload and
decrements whatever it referenced in turn. Types that own internal allocations — `string`,
`table`, `stream` — free them at that point. An error is likewise a counted value: `dataPtr`
points to a counted error block (its own layout, not a table), and the managed fields it holds
are released through their own counts. Because an ordinary copy duplicates only the `lval`, and
payloads stay shared until a write splits them, a payload's release point is exactly the moment
its last holder lets go.

**Reference counting is the only collector.** There is no tracing collector behind it, no cycle
collector beside it, and no backup GC. That is a strong claim and it rests on a theorem rather
than on hope.

**R274.1 — the value graph is acyclic by construction.** Three independent mechanisms each
forbid a cycle, and any one of them would be enough for the values it covers:

1. **Copy-on-write generation ordering.** A write to storage whose count exceeds 1 **splits**
   it (table-representation §3). So closing a cycle is impossible by construction: to make X
   reference something that references X, X must be reachable from two places, which means X is
   aliased, which forces the split — and the fresh storage the writer gets points at the *old*
   generation. **Storage only ever references storage that existed before it.** The ordering is
   the invariant; the count is just how the runtime notices.
2. **Snapshot-at-creation.** A capture is a deep-`const` snapshot taken at creation (functions
   §2.1), so a closure's edges point only at values that predate it. Three language rules
   reinforce this rather than merely coexisting with it: there are **no stateful closures** (an
   explicit non-goal, which deletes the ML/Scheme cycle vector of a mutable cell captured by a
   closure stored in that cell); module bindings are **referenced, not captured** (R262), so
   recursion goes through an immortal slot instead of a self-edge; and local recursion is
   impossible for the same reason.
3. **Transfer linearity.** Stream composition **transfers** the upstream and marks the source
   *taken* (concurrency §2.3), and a taken handle cannot be re-transferred, so a pipeline is a
   chain and never a ring.

Two worked cases, both of which exist because something else in the design cites this theorem:

- **The error `previous` chain** (errors spec, R276) is the one place the design deliberately
  builds a chain of heap edges, and it is covered by **mechanism 1**: attaching to an error whose
  count exceeds 1 splits it, so the chain is generation-ordered like any other storage and cannot
  close. R276's cleanup drain cites this theorem for its termination, so the case is named here
  rather than left to be re-derived.
- **`&` creates no heap edge at all.** A reference is a pointer to a binding slot (§1.1), it
  exists only as an argument, it cannot cross a spawn boundary, and no closure can hold one
  (variables §5.1) — so it is never part of the value graph and never needs counting.

**Strings are the same theorem, and it is adopted rather than reserved.** The
refcount-completeness theorem for strings (string-representation §11.1, R169) was recorded as
true and declined; R274 adopts it, and R274.2/R274.5 strengthen it to the degenerate case — with
no borrowed tier and a fused block, a string has **no heap edges at all**, so its acyclicity is
not an argument but an absence.

**The one exception is the channel**, whose buffer can be made to reference a handle to its own
channel; R277 breaks it with a rule rather than a collector (the buffer drains when the receive
stream dies).

### 6.1 One count, two duties: sharing and lifetime

Copy-on-write needs to know, at each mutation, whether a table's storage is **shared** (so a
write must split it) or **sole-owned** (so a write may proceed in place). Lifetime needs to know
when the last holder has let go. **These are one count** (R274), and merging them is what makes
the asymmetry below invert.

**The count is atomic for every non-immortal value.** The reason is narrow and decisive:
immutable values — `const` tables, strings — are exactly the values safe to share *by reference*
across tasks (concurrency §2.1), so two tasks can hold the same payload and either may be the
one to drop it last. Which task frees a shared `const` is not known in advance, so the count
must be safe to adjust from both. Atomicity is chosen **for simplicity, and the cost is
accepted**, not mitigated away:

- The cost is real and was written down before it was incurred (string-representation §11.1): an
  increment and decrement on **every `lval` copy and drop**, the most frequent operation in the
  runtime, *and* cross-core contention on every shared hot value.
- It is accepted because the contention is **purchasable later and per-object**, by techniques
  that need no language rules — aggressive immortalization, count elision for scope-local pairs
  that provably do not escape, biased reference counting, a copy-instead-of-share threshold for
  small strings. The semantic complexity of the non-atomic alternative is **not** purchasable
  later: it would have to be in the language from the start. Simplicity now, measurement later,
  in that order and on the record.

**The immortal class is uncounted**, enumerated, and closed: module-level `const`s (module scope
admits only `const`), comptime-folded values, and capabilities (zero-data). These are never
freed, so they need no count, and they are also most of what gets shared across tasks — which
makes immortalization the mitigation that actually reaches the contention case.

**The regression to price, stated as one fact.** A `const` built at **run time** — every `const
snapshot = original`, every deep-`const` capture, every `const` shared across a spawn boundary —
was previously **count-free** and is now **atomically counted**. It still needs no COW
discriminator, being deeply immutable and never split; it needs a lifetime count, and merging the
two counts is exactly what makes the previously-free case cost something. So "cross-task `const`
sharing is free" becomes "costs two atomics." This is both R274's largest performance regression
*and* its central justification — `const` sharing by reference is **why** the counts must be
atomic at all — which is why it is one fact and not two.

**The failure asymmetry inverts, so the count is signed and saturation is sticky.** Under a
tracing collector the count was only a COW discriminator, and both failure directions were
survivable: an overcount meant a spurious split, and saturation degraded to exactly the sticky
always-shared behavior — safe (R200). Now the count **is** the lifetime authority:

- An **overcount leaks**, and saturation leaks, so saturation must be **sticky and must never
  wrap**. R200 recorded that as a safety extreme; it is now a soundness requirement.
- An **undercount is a use-after-free**, which is the direction that forces the other guard: the
  count is **signed**, so an over-release goes 0 → −1 and is trappable. An unsigned count would
  go 0 → a huge positive value and the object would silently never die, indistinguishable from a
  live one.

One signed range check therefore catches both ends. The sign bit costs one bit of a field with a
billion of headroom, and the choice is forward-compatible with biased reference counting, whose
shared counter is signed by construction. R200's flag word keeps its shape (table-representation
§1.4); the share field is reinterpreted as **signed**.

**What replaces the withdrawn margin is the host language.** R200's "when in doubt, count high"
license is gone, and the discipline that takes its place is structural rather than advisory: a
count whose only decrementer is a destructor makes pairing an invariant of the type rather than a
code-review item, and a thread-safety marker on the non-atomic interiors makes the
single-task discipline a **compile error** instead of a convention. The margin moved from the
arithmetic to the compiler.

**The contract that keeps the interiors single-threaded**: the spawn-boundary copy must be
**transitively deep for mutable data** (concurrency §2). A shallow copy that left a nested
*mutable* sub-table aliased across the boundary would put a COW split, hole bookkeeping, and
index maintenance in two tasks at once — none of which is atomic, and none of which needs to be
given this contract. Const sub-tables may stay shared, which is precisely the case the atomic
count pays for. So the division is: **the lifetime count is atomic; everything else in the
runtime interior is sole-owned and plain.**
