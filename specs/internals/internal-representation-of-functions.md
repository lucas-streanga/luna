# Function Representation

How Luna stores function values at runtime. The fourth internals sibling
(value-representation, string-representation, table-representation): it describes the payload
an `fn`-typed `lval`'s `ptr` points at (R204). The semantics are owned elsewhere — the value
model and captures by the functions spec (§2), calling and named arguments by functions §3.3
(R108), the capability check by capabilities §3.1, the introspection surface by introspection
§4.5–§4.6 (R130), signature identity by functions §3.1–§3.2 and value-representation §4.2
(R131). This file records how the runtime realizes them, and why.

---

## 1. The shape: one pointer, two halves

A function value is **one pointer** to a **closure block**:

```
fnValue:      pointer to closureBlock
closureBlock: { count, desc, captures... }      // one allocation
              count   atomic i32                // signed; sign carries immortality (§1.1)
              desc    pointer to fnDescriptor   // the per-literal half (§2)
```

This is the standard closure representation — Go spells it `funcval`, and the shape predates
both of us — adopted deliberately: one word boxes into the `lval`'s payload trivially, `==` on
functions is the ruled identity compare (equality §2) as a pointer compare, and R203's
type-directed rule applies with nothing fn-specific — a statically-typed `fn` binding passes
the raw pointer, an `fn` in an `any` slot boxes.

The deep structure is the **per-literal / per-value split** — the shared-static-descriptor
pattern's third use (protocol descriptors and const-table metadata being the others,
table-representation §4, §5): everything that is a fact of the *literal* is identical for
every closure minted from it and lives once, in an emitted-const descriptor; a value carries
only *which literal* (`desc`) and *this instance's captures*.

### 1.1 Capture-free literals: a static block, and per-literal identity (R205)

A literal with an **empty capture set** (`const somefn = fn () => {};`) has nothing
per-value at all, so its closure block is **emitted as const data** — one static block in
read-only memory, every use of the value the same pointer. **Zero allocations, ever**: not
at creation, not at passing, not at boxing (the pointer enters the `lval`'s payload as any fn
does). This is the standard representation for capture-free closures.

Such a block joins value-representation §6.1's **immortal class**: nothing frees it, so no
count is ever maintained. It **keeps the count field anyway**, with immortality carried in the
sign exactly as a table's is (table-representation §1.4) — not as a concession to uniformity
but because it is what lets every copy and drop path stay branch-free on the *shape* of the
block. A drop reads the field, sees the immortal marking, and does nothing; the alternative
would be a second block layout and a test to tell which one it has. The field is present and
unmaintained, which is the cheaper of the two.

The observable consequence is **ruled, not accidental**: identity canonicalizes **per
literal**. N evaluations of one capture-free literal yield N pointer-equal — hence
`==`-equal — values, where a *capturing* literal mints a distinct identity per evaluation
(each evaluation snapshots, §3). Nothing in the equality spec promises distinct identities
per evaluation; the languages that canonicalize this way (Go among them) behave identically;
and the clinching argument is **phase invariance**
(compiler §6): a comptime-folded capture-free literal and its runtime evaluation are
trivially the same value under canonicalization, and awkwardly different values otherwise.
The ruling in one line: **a capture-free literal denotes one value; its evaluations are
identical.**

## 2. The descriptor: per literal, emitted const

```
fnDescriptor:
  nativeEntry                  // the function's own typed signature (§4)
  uniformEntry                 // the one shape every function shares (§4)
  typeid                       // the interned signature-plus-errorability (R131)
  requirementMask              // capability bitset (below)
  paramCount   u32             // length of `names`
  defaultCount u32             // length of `defaults`
  names        array of lval   // the name of parameter i at index i; immortal strings (R206)
  defaults     array of lval   // default values, trailing-aligned; immortal (R206)
  flags       u32              // two live bits: generator, hasVariadic (R206)
```

**The descriptor universe is closed at compile time, exactly like the type universe** — and
this is what makes the whole section possible, so it goes first. Every function literal in a
program is visible to the compiler, including literals nested arbitrarily deep inside
conditionals, loops, and other literals: a literal is a piece of *syntax*, and syntax is
enumerable even when its evaluation is not. How many closures a literal mints at run time is
unknowable; *which literals exist* is not. So the set of descriptors is fixed before the
program starts, in the same way and for the same reason the `typetable` is
(value-representation §4.1).

Descriptors are therefore **static read-only data and immortal** (value-representation §6.1):
no count is maintained, nothing frees them, and they need no startup initialization pass.

**That immortality is what lets `names` and `defaults` hold managed values.** Under reference
counting a read-only object cannot carry a maintained count — there is no writer to maintain
it — so a `.rodata` array may hold a managed `lval` only if that `lval`'s payload is itself
immortal. Both arrays qualify by construction: parameter names are compile-time string
literals, and defaults are ruled **comptime-known constants** (functions §3.3.1, R206), so
every element is already a member of §6.1's immortal class. A *short* name needs nothing at
all, being an inline string with no block to count (string-representation §2) — which is also
what makes the word-compare binding below work.

The field representations are ruled, each by a lesson this file's siblings taught (R206):

- **`names` is a positional array, never a hash map**, for two independent reasons: parameter
  counts are tiny, and table-representation §1.5 *just ruled* that ≤8-entry name lookup is a
  scan, not a hash — a map for three parameters would be the small-table mistake imported
  into our own runtime (named-argument binding scans the array; short names are inline-string
  word-compares) — and, disqualifying on its own, **a hash map cannot be emitted as static
  data**: its bucket layout depends on a per-process seed (table-representation §1), so it is
  necessarily runtime-initialized, which would break descriptor-as-`.rodata` outright. The
  position mapping needs no storage at all: the name of parameter `i` *is* `names[i]`.
- **`defaults` holds values, not code**, because defaults are ruled **comptime-known
  constants** (functions §3.3.1, R206) — an emitted-const array, trailing-aligned with the
  parameter list. Fn-valued defaults cost nothing special: a named function's default is a
  pointer to its static block (§1.1).
- **The two array lengths are stored; everything else derivable is not.** The arrays are bare
  — no per-array header, since a `.rodata` array's extent is a compile-time fact, not a runtime
  one — so `paramCount` and `defaultCount` are two words in the descriptor rather than two
  headers beside the data. From there it is derive-don't-cache (table-representation §1.5)
  the rest of the way: `minArity` = `paramCount − defaultCount`;
  **comptime eligibility ⇔ `requirementMask & NON_COMPTIME_CAPS == 0`** — the R43 theorem
  doing representation work (ineligibility sources are *exactly* capabilities, and `use`
  propagates transitively by declaration, capabilities §5/R33, so the mask already carries
  transitive effect-freedom), refined by R213: **comptime capabilities exist** (functions
  §5.5, capabilities §7.1) and occupy mask bits, so the test masks them out first —
  `NON_COMPTIME_CAPS` is a link-time constant, and the read stays one masked compare (an
  earlier form said `mask == 0`, forgetting the comptime-capability bits); errorability is
  in the `typeid`; post-variadic named-only-ness follows from `hasVariadic` plus the
  trailing-rest rule (R108).
- **`flags` has exactly two live bits**: `generator` (the evaluator and emitter need
  "calling this constructs a generator machine") and `hasVariadic` (load-bearing for §4's
  binder). Thirty bits honestly reserved.

- **The capability requirement set is a bitmask, not a list**: capabilities are a closed
  compile-time universe (each declaration an index), and the ruled dynamic check is already
  phrased as "requirement set ⊆ the executing frame's granted set, **one bitmask compare**"
  (match §2.3). What is deliberately *not* stored: **grants** — capability tokens erase to
  nothing at runtime (compiler §7.5); the value carries requirements only, and the grant
  side of the compare is the executing frame's.
- **The descriptor is introspection's backing store**: `params(f)`, `paramTypes(f)`,
  `capabilitiesOf(f)` (R130) read exactly these fields — the introspection surface and the
  call machinery share one source of truth by construction.
- **Comptime eligibility needs no runtime read**: comptime never runs at runtime, so the
  flag serves the IR evaluator (compiler §6) and no emitted path ever consults it.

## 3. The environment: const-snapshot captures

The captures in the closure block are the functions-spec model realized (§2.1): implicit
deep-`const` snapshots taken at creation, read-only thereafter. Representation follows R203
inside the block too — a captured `int` is an `int64` field, not an `lval`.

**A capture-bearing block is a counted heap allocation, and that needs no analysis to decide**
(R274). Such a closure can outlive the frame that created it whenever the function value does,
so its block is allocated on the heap and carries a maintained reference count like any other
managed payload; when the last holder of the `fn` value drops it, the block is freed and its
counted captures are released. (A capture-*free* literal's block is static and immortal
instead — §1.1 — which is the only place the two differ.) There is nothing here for an escape
analysis to determine —
which is the current form of the standing no-Luna-escape-analysis division (compiler §1.4.1,
§7.1.1): the division used to be that a host backend decided placement for us, and it is now
that the language's own capture rules decide it. **The old carve-out is gone**: this section
once recorded one deliberate exception, an escaping `use`-capture of a mutable scalar boxed so
that binding and closure shared one cell. That capture form no longer exists (functions §2.2,
variables §5.1) — closures capture `const` snapshots only — so there is no shared mutable cell
anywhere in a closure block, and nothing that could alias a binding.

Captured capability references erase (zero-data, §2), so authority in a closure costs no
bytes — the requirement mask is the whole runtime record.

## 4. The two entries: native and uniform

Each literal is emitted **twice** — two doors into one body, not two copies of it. This is the
R203 two-tier economics applied to calls instead of values, and the reason it is *necessary*
rather than merely economical is worth stating before the mechanics.

### 4.0 Why there must be two

A function's natural entry point takes its parameters at their real machine widths. `fn (n:
int): int` wants a raw 64-bit integer in and a raw 64-bit integer out — no tag word, no box,
no indirection. Where the compiler can see which function is being called, which is most
calls because most calls name their callee, that is exactly what it emits.

The difficulty is the call where the compiler **cannot** see the callee:

```luna
const someFunc = fn (f: fn (int): int, n: int): int => f(n);
```

Inside `someFunc`, `f` is some function value that arrives at run time. The call `f(n)` must
compile to **one** instruction sequence that works for every function that could ever land in
that slot — and those functions do not agree on anything a machine signature is made of. They
differ in parameter count, in parameter types, in which parameters have defaults, in whether
the caller passed arguments by name, in whether the last parameter is variadic. There is no
single typed signature that fits all of them, so a call site facing an unknown callee has
nothing to call.

The second entry exists to be that thing: **one shape every function in the program shares.**
Because the shape is identical across all functions, an unknown callee is still a callable
one. The cost of making the shapes agree — boxing, binding, defaults, named lookup — is paid
inside the shared entry rather than imposed on every call in the language.

### 4.1 The two entries

- **The native entry** has the function's **own typed signature** — unboxed parameters and
  result, with the closure block passed where captures exist. Every statically-resolved call
  compiles to a direct call of this entry: an ordinary native call, no boxing and no dispatch,
  which is the devirtualization the compiler spec's optimization passes lean on.
- **The uniform entry** has the **one signature shared by every function**: it takes the
  closure block, the positional arguments as boxed `lval`s, and the named ones, and returns a
  boxed `lval`. It is reached **only** where a call goes through an `fn`-typed slot. In order,
  it **binds** — the first `paramCount` positional entries in order, `defaults` filling the
  deficit tail (an unfillable deficit is the `arityError`, R108), named arguments resolved
  through `names` (`namedArgumentError` on unknown or double-bound, R108) — then unboxes to
  the native parameter types, **calls the native entry**, and boxes the result.

So the body is emitted once and reached two ways. The uniform entry is a per-literal adapter
in front of the native one, not a second implementation, which is what keeps the two from
being able to disagree.

**Dead-stripping the unused half is ours to do** (R273). A literal that never reaches an
`fn`-typed slot never needs its uniform entry, and a literal only ever called dynamically
never needs a direct caller — while under a host toolchain an unused entry was dead-stripped
by someone else's linker, that is now the compiler's own obligation. Reachability is decidable
here for the same reason §2's descriptor set is closed: whether any `fn`-typed slot can hold a
given literal is a static question.

### 4.2 The calling convention under reference counting

Who owns an argument, and who owns a result, was a non-question under a tracing collector and
is a real one now (R274). Three rules, and then one obligation that falls out of them and is
easy to miss:

- **Argument transport borrows.** Calls are synchronous, so every reference the caller holds
  outlives the call. Neither the call site nor the uniform entry adjusts a count to move
  arguments *into* a call, and the boxed positional array is the caller's to own and release.
- **A parameter is counted when the callee writes it, stores it, or returns it**; otherwise
  the binding is a borrow. The write case is the one that matters, and it is what keeps **value
  semantics** intact: a non-`&` parameter is mutable, and passing by value means
  copy-on-write (variables §5), so a write through a parameter must **split** rather than
  modify the caller's storage. The split decision reads the count
  (table-representation §3), so a written parameter must be counted or the count would
  under-report the live references and the callee would write in place. Being per-literal, the
  uniform entry knows which of *its own* parameters need the increment, so the dynamic path
  pays no more than the static one, with no descriptor bit and no runtime test.
- **Returns transfer**, the callee handing over a reference the caller then owns. Borrowing a
  result is not available: the callee's frame is gone, so there is nothing left to borrow from.

**The obligation to write down: a function that returns one of its parameters must increment
it.** It is handing out a reference it held only for the call's duration, and the caller will
release what it receives. Omitting that increment is an undercount, which is the direction
value-representation §6.1 identifies as a use-after-free rather than a leak — the asymmetry
worth knowing precisely because it reads like a missing optimization.

Nothing above is visible to a program. "Borrow" is a statement about count traffic, never about
mutability: a parameter still behaves as a by-value copy, and `&` remains the only way to reach
a caller's binding (variables §5.1).

### 4.3 The capability check

**It sits at the call site, not in the uniform entry, and its frame operand
is a compile-time constant** (R205). A frame's granted set is **lexical**: its function's
own `use` clause, plus any R112 call-site delegation — both static — and no runtime grant
state exists anywhere (no capability stack, no frame walking; tokens erase, compiler §7.5).
So the emitter knows every dynamic call site's grant as an **immediate**, and the entire
runtime capability system compiles to, at fn-slot call sites only:

```text
if (desc.requirementMask AND-NOT SITE_GRANT_CONST) != 0  ->  panic
```

One load, one and-not, one branch — and the and-not is **one instruction**, not a source-level
convenience: CLIF carries `band_not` as an opcode (compiler §1.7).

Direct calls pay **nothing**: a by-name call to a `use`-requiring function from an
ungranted frame is a *compile error* (capabilities §5's static propagation), so the check
exists only where the callee is statically unknown. The audit backbone of the language has
a runtime footprint of one masked compare on the rare path — free precisely because grants
were designed lexical (no `implicit`, R33; no dynamic capability creation), which is what
lets the constant fold.

### 4.4 Surplus arguments

**They are dropped by never being consulted** — the ruled drop (functions
§3.3, spread §4) needs no mechanism: binding is callee-driven, the binder reads
`paramCount` entries, and later positional entries simply never bind. **Unless `hasVariadic`**
(R206): a variadic callee's surplus positional arguments are not surplus at all — the
binder branches on the flag and collects them into the trailing rest list (functions
§3.3.3), which is exactly why that flag is stored rather than derived. In static calls the
same rules apply at compile time. In both paths, surplus argument *expressions* are
evaluated as any argument is (they are expressions, evaluated in call order) — dropping is
a binding fact, never an evaluation fact, so effects cannot vanish based on callee arity.

## 5. Signature tests and identity

`@f` reads the descriptor's `typeid` — the interned signature — and `f is fn (A): R`
dispatches per value-representation §4.2: the `fn`/`fn!` ladder by interval, signature
leaves by the link-time pairwise table (R131).

**The optimistic-`as` claim is representable today, for free** (R213, closing functions
§3.2's loop): after `f as fn (int): int`, the **claimed** signature rides the value's
`lval` typeid — re-typing the lval is what `as` *is* — while the **real** signature stays
in the descriptor. The two-sided per-call checks then read their natural sources: the
contravariant argument checks and the binder consult the **descriptor** (the real
parameters, §4), and the covariant result check consults the **lval's claimed** typeid.
No new state, no claim table: the claim travels wherever the value does, exactly as `as`
semantics require. `==` is identity: one pointer compare on the
closure block (equality §2 — extensional function equality is undecidable, so identity is
the only sound answer, already ruled). Two *capturing* closures from one literal are unequal
(distinct blocks, one per evaluation); one closure aliased twice is equal to itself; and a
**capture-free** literal's evaluations are all equal — one static block, per-literal
identity (§1.1, R205).
