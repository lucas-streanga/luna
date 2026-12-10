# Table Representation

How Luna stores tables at runtime. This is the third internals sibling (value-representation,
string-representation): it describes the payload a `table`-typed `lval`'s `dataPtr` points at.
Table *semantics* — insertion order, key types, list-ness, COW value semantics — are the tables
spec's; this file is how the runtime realizes them (R194). Like the string file, nothing
here changes an observable behavior; it records the representation and the reasoning so it is
not re-derived.

Where this file states a **byte figure**, it states the figure only when something depends on
it — the architectural sizes, like one cache line for the header. The arithmetic that merely
*follows* from a layout (per-shape sums, bytes-per-element at a given size) lives in
`runtime-implementation.md` beside the code, because it will drift and a spec that carries it
goes stale silently. Where a figure used to stand in for a claim, this file now states the
claim: it survives the next layout change, which the figure would not.

---

## 1. The shape: ordered columns, plus key→index maps

A table is **one data block with two faces**:

```
values:   column of lval     // insertion-ordered; the table's real contents
keys:     column of lval     // index-parallel; absent in the keyless modes (§1.3)
intIdx:   hash index → u32   // key → index into the columns
strIdx:   hash index → u32   // key → index into the columns
```

- **The columns are the table.** Every value `lval` lives in the values column in insertion
  order — iteration, `foreach`, spread, equality's ordered walk, and list-ness tracking (tables
  §2.2, an O(1) maintained property) all read the columns and nothing else.
- **The indexes hold only small integers.** No key or value is ever stored *in* an index; an
  index maps a key to a **position in the columns**, and hashing and equality dereference the
  keys column to get there — so a key is never stored twice. Two indexes rather than one
  dynamically-keyed index, because Luna keys are exactly `int | string` (tables §3.1), so each
  gets a monomorphic hasher with no dispatch and no boxing. The `u32` index width is
  **contractual, not incidental** (R195): tables §1.1 guarantees at most 2³¹ − 1 entries — one
  cap, since both indexes address the one column pair — so 4-byte positions are legal forever,
  half the memory of an 8-byte scheme.
- **Deletion tombstones; compaction is a policy knob.** Removing a key marks its slot dead and
  drops the index entry; the columns compact lazily (on a dead-ratio threshold, or when an
  operation re-lists anyway). This is the **zend_array design** — PHP's array has been exactly
  this shape (hashtable over an ordered entry vector with lazy compaction) for decades, and it
  is the ancestor of Luna's table semantics: the layout is validated by the same workloads the
  semantics came from.
- **The indexes are never iterated, and this is an invariant worth testing.** Iteration order is
  the columns' — always — so an index's internal order **cannot** leak into any observable
  result. This satisfies compiler §6.3's no-order-leaking discipline *structurally* rather than
  by care: the index is incapable of contributing order. Two consequences follow from the one
  invariant and look unrelated until it is stated. The hash may be **randomly seeded per
  process**, which it should be — `fromJson` builds string-keyed tables out of foreign documents,
  which is a hash-flooding surface PHP learned about the hard way — and R278's comptime
  determinism is safe **for the same reason**, needing no seed pinning, because no comptime result
  can observe a seeded order.
- **Tiny tables may skip the indexes entirely.** Most tables are small; below a threshold a
  linear scan of the keys column beats a hash lookup and allocates two fewer structures. Ruled,
  not deferred: §1.5.

### 1.1 The three storage modes, and the two header flags (R196)

Two flags — **`isList`** and **`isContiguous`** — select among a one-way ladder of three
modes:

1. **List** (`isList`, which implies `isContiguous`): keys are exactly `0..n-1` (the ruled
   O(1) semantic property, tables §2.2 — this flag *is* its implementation), the keys column
   and both indexes are **unallocated**, and `t[i]` is the values column at `i` directly: list
   access is bounds-checked array access, **zero hashing**. This is what "lists are stored
   contiguously" means operationally.
2. **Contiguous-with-holes** (`isContiguous` only), governed by one invariant:
   > for every live entry, **key ≡ entries index**; holes are tombstones; iteration order ≡
   > index order.
   Deleting from a list lands here (`isList` clears, identity addressing survives), which is
   the filter-by-delete workload staying fast. Preserving operations: delete (mark the hole),
   overwrite a live key, append at key > max — including sparse appends that create
   intermediate holes (legal; they spend hole budget). **Breaking operations flip to mode 3
   immediately, regardless of hole count**: re-inserting a previously deleted key (insertion
   order demands it iterate *last*; refilling its old slot would iterate it in the middle —
   the order-violation trap), any string-key insert, any out-of-order int insert. The flip —
   also triggered lazily by the hole-ratio threshold (§6) — is one O(n) compact-and-populate
   pass. This is PHP's **packed array** design (`IS_UNDEF` holes, hash on violation), the
   zend precedent a second time.
3. **Mapped**: the general §1 shape (the tiny-table linear knob lives inside this mode).

**The flags live on the table's heap header, not in the `lval`** — and the corpus had
already ruled this in disguise: value-representation §2.1's principle for `taken` ("one
shared fact must not have per-slot copies that can disagree") applies verbatim, since
several lvals alias one COW-shared table and a mutation through any alias changes the mode
for all. (The header's final shape is §1.4's; the mode "bits" themselves turned out to be
**derivable** and are not stored at all, §1.5.) `is list` stays O(1): two loads off one
cache line.

**Tombstones are in-line and cost nothing; no tombstone list exists** (R196):

- The dead-slot marker is the entry value's own **`isUndefined` flag** — unambiguous
  *because* `undefined` is unstorable in a table (the semantic rule doing representation
  work), so no dedicated bit or key sentinel is needed.
- **The undefined `lval` is all zeros**, which is a refinement R274 adds rather than a change
  of rule: reserving `typeid` 0 for `undefined` (value-representation §3) and leaving the
  payload word zero means a **zero-filled column is already a valid tombstone array**. Fresh
  capacity therefore needs no initialization pass beyond the zeroing the allocator can do in
  bulk, a sparse append's intermediate holes cost no writes, and — the part that matters under
  reference counting — a zeroed slot holds no counted payload, so growing a column adds nothing
  to release. There is no competing use for typeid 0.
- The closure that falls out: in contiguous mode, reading a deleted key returns the
  tombstone itself — `t[2]` on holed key 2 reads position 2 of the values column, an
  undefined-flagged `lval`, and an absent key is *supposed* to read `undefined`. **The tombstone
  is its own correct return value**; the read path has no special case.
- A tombstone free-list would serve nothing **by semantics, not by optimization**: the only
  thing free-lists buy is slot *reuse*, and insertion order makes reuse illegal — a new
  entry must iterate last, so it can only append. Which slots are dead is never needed;
  *how many* (the threshold input) is the header's hole counter.
- The honest iteration cost: one well-predicted branch per slot, and dead slots pollute
  cache lines until compaction — bounded by the threshold knob (§6).

### 1.2 Iteration is contiguous; sorting pays the honest price (R197)

The layout's quiet crown jewel: **in-order iteration is a linear memory walk.** Values are
stored in-line, **one `lval` per element** — plus a second `lval` for the key in mapped mode,
and none at all in the keyless modes (§1.3) — so several elements share a cache line and the
prefetcher gets its ideal case. For the hot element types the walk dereferences **nothing at
all**: `int`, `double`, and `bool` are inline scalars, and a string of ≤ 8 bytes is
string-representation's **tier-1 inline**, living entirely inside the value `lval`. A table of
ints or short strings iterates as one sequential memory stream. Contrast the node-per-element
world (C++ node maps, any hashmap storing values in its buckets): a guaranteed cache miss per
element.

The flip side, accepted with its accounting: **sorting moves whole entries, not pointers** —
and the trade is safer than it first looks, three ways:

1. **Sort was never cheap in this representation.** Sorting changes the *order*, and order
   is the load-bearing axis: every entry's index changes, so the key→index maps rebuild
   wholesale regardless of how bytes move. Entry movement is a constant factor riding an
   operation that is already an O(n) index rebuild.
2. **The common case dodges even that**: sorting a *list* renumbers `0..n-1` by definition
   and a list has no indexes allocated (§1.1) — list sort is a pure column permutation, no
   index rebuild at all. The expensive shape (sort-by-value keeping string keys) is the rare
   one. And under COW value semantics a sort that *produces* its result is ordinary table
   construction in sorted order — no in-place movement exists to complain about.
3. **The implementation escape is standard and free until needed**: sort an 8-byte index
   permutation, apply it to the columns in one pass — each element moves exactly once instead
   of O(log n) times. Sort-internals only; no representation change.

The rejected alternative gets its full indictment: a pointer per element (double-boxing) would
voluntarily import the `unordered_map` disease §2 exists to warn against — an allocation per
element, a **reference count to maintain per element**, a cache miss per access, **paid on
every iteration forever to subsidize the rare sort** — and it would kill the homogeneous
pointer-free storage path (value-representation §1.1's recovery) the moment elements became
pointers. Under reference counting the indictment gets one count heavier: inline storage means
a pointer-free column is torn down as **one deallocation with no per-element traffic**, where
a pointer per element would mean a decrement per element.

### 1.3 Keys cost an `lval` where stored — and nothing at all in the keyless modes (R198)

Keys are only ever `int | string`, which invites shrinking a stored key below a full `lval`.
Two reasons were recorded against it, and **R274 killed exactly one of them**:

- **~~16 bytes is the forbidden union.~~** This read: a `{meta, word}` key needs `word` to be
  sometimes an int scalar and sometimes a string pointer, which was the maybe-pointer word a
  precise tracing collector forbids. **That theorem is retired** (value-representation §1.1):
  counting reads the tag at drop sites, so a punned key word is now perfectly legal. Since an
  `lval` is itself 16 bytes, the shrink this objection guarded has **already happened** — a
  stored key is one `lval`, and a narrower-than-`lval` key is a separate question (below).
- **8 bytes died by our own ruling, and stays dead.** A tagged single word needs at least one
  bit stolen from int keys — and R195 deliberately pinned "the cap is on entry count, **never
  key magnitude**": full-range `int64` keys are legal, so there is not one bit to take. This is
  a *language* ruling, which no change of backend can reach, and it is why the 8-byte key does
  not come back with the 16-byte one.

**The deferred side-array scheme is obsoleted, not answered.** §6 previously parked a scheme
whose payload word held an int, inline string bytes, *or* a scalar **index** into a side array
of heap-string descriptors — and whose entire selling point was that an index is not a pointer,
"so the GC objection vanishes." With no objection left, the simpler punned union dominates it
outright, and the extra hop and the side-array lifecycle it cost buy nothing. Whether to shrink
a key *below* an `lval` is now a narrower and purely measurement-driven question; the old knob
retires with its rationale.

**The real optimization is that the common key costs zero bytes** (R198): in the list and
contiguous modes, key ≡ entries index is the mode invariant (§1.1) — the key column is
*derivable data*. So entries split into a **values column** and a **keys column**, and the
keys column is **nil in the keyless modes** — the third instance of the allocate-on-flip
pattern (the two maps, and now the keys). Consequences:

- A list entry is **one `lval`, not two**: iteration density doubles for the most common table
  shape in existence, and `foreach (k => v)` yields the index as `k` — the shape the
  implicit-key machinery already has (R93). Stated as the mechanism rather than a byte figure
  on purpose: it is true of any `lval` width, so it survives the next layout change, where the
  figure needed rewriting on this one and would need it again.
- The **homogeneous pointer-free composition completes**: a list of ints is *one* pointer-free
  block — no keys column exists to spoil the classification (value-representation §1.1's
  recovery, reachable for every scalar list). Under reference counting this is also what makes
  such a list's teardown a single deallocation with no per-element count traffic.
- The flip to mapped mode **materializes the keys column** in the same O(n)
  compact-and-populate pass that builds the maps (§1.1); mapped-mode iteration reads two
  parallel sequential streams (prefetch-friendly), and sort permutes both.

(Where §1 and §1.2 say "entries," read the pair of parallel columns — one column, in the
keyless modes.)

**Interleaved entries: considered and rejected** (R202). The alternative — two entry
layouts, a compact values-only array for lists and a key-beside-value array for mapped
tables — was reviewed against the columns and loses. First, the premise correction that
decides most of it: the keys column is **not an indirection** — `keys[i]` is direct
parallel indexing, and the only pointer-follow anywhere (a heap >8-byte string key reaching
its descriptor) is **layout-invariant**, since an interleaved entry stores the same key
representation and follows the same pointer. Interleaving changes exactly one thing: stream
count for keyed iteration. The accounting:

| Access | Parallel columns | Interleaved |
|-|-|-|
| list iteration (any form) | perfect — values only | same |
| mapped `v`-only iteration | **pure values stream** | keys dragged through cache: **2× bandwidth** |
| mapped `k => v` iteration | two streams (prefetchers eat this) | one stream — the sole win, marginal |
| small-state key scan (§1.5) | **keys contiguous: one `lval` of stride** | key-beside-value: two `lval`s of stride, **2× the lines touched** |
| random lookup | map → `values[i]`, key untouched | same, key adjacent but unneeded |

One marginal win against two 2× losses — and iteration, the stated first priority, is where
the columns are strongest. The structural cost seals it: two entry layouts **fork every
value-touching operation by mode** (the equality walk, the COW split copy, the
serialization walk, spread's fold — all mode-blind today over the uniform values column),
and mixing key representations into the value block spoils the pointer-free classification
for value-homogeneous mapped tables. The same two-representations-of-one-thing smell §1.5's
derive-don't-cache ruling guards against.

### 1.4 The header: one cache line; and the empty table (R199, R274.3, R274.4)

The header holds, in this order of importance:

```
count:    atomic i32   // signed; sign carries immortality (value-representation §6.1)
holes:    u32          // plain; written only by a sole owner
values:   pointer      // the values column, with its own inline {len, cap}
keys:     pointer      // the keys column; absent in the keyless modes (§1.3)
intIdx:   pointer      // hash index; absent until needed (§1.5)
strIdx:   pointer      // hash index; absent until needed
protos:   pointer      // interned applied-set descriptor; absent when proto-free (§4)
```

**The whole header is one cache line**, and that is the architectural claim this section
exists to make — every discriminant the dispatch needs (§1.5) is on one line, so mode
resolution costs no second fetch. Two facts earn the room. The counts are small *because*
R195 caps entries at 2³¹. And two of §1.1's apparent header fields are **derivable** rather
than stored: the live count is `len − holes`, and the next-append position is `len`
(contiguous mode only ever appends; sparse appends extend `len` through the holes). Giving
the values column **its own inline `{len, cap}`** — the same move strings make by putting
the count and length in the block — is what reduces the header's values field to a single
pointer, which is how the header gains the proto descriptor and still fits. The line-item
arithmetic lives in `runtime-implementation.md`; what belongs here is that it fits and why.

**Against the zend precedent, per element** — the comparison that matters, since §1's layout is
zend's: **our list element is the value alone.** PHP's packed `Bucket` is a value *plus a hash
plus a key pointer*, carried even for a pure list where both are dead weight by construction.
That is the structural win, and it is a different claim from "ours is a few bytes smaller": no
future change to either layout makes a value-only element stop being narrower than a
value-plus-two-dead-fields element. The pre-7.4 PHP disaster — on the order of a hundred bytes
per element — is avoided *by construction* rather than by tuning, since it was the
double-boxing §1.2 indicts. Below this header there is no meaningful floor: the remaining
fields are load-bearing.

**The packed flag word splits, and the soundness argument is copy-on-write's.** R200 packed
an immortal bit, a 31-bit sharing count, and a 32-bit hole count into one word to make its
budget. Under reference counting the count must be **independently atomic**, so it becomes
its own `atomic i32` (signed, with the sign carrying immortality —
value-representation §6.1) and the hole count sits beside it as a plain `u32`. The division
is the interesting part and it is exactly §3's discipline: **holes are written only by a
sole owner**, because any write to storage whose count exceeds 1 splits first, so **the count
must be atomic and the holes must not be**. Note that only the *packing* changed — the two
counts still occupy one word pair, and the header still fits its line.

**The empty table is a null payload** (R274.4, subsuming R199). An empty table's `lval` has
**no payload at all**: the payload word is zero, and there is no block. This delivers all
three of the properties R199's global singleton was built for, and deletes the machinery that
bought them:

- **Zero allocations** for `[]` until first write — because there is nothing to allocate,
  rather than because one shared object is reused.
- **`[] == []` on the fast path** — a register compare of two zero words, where the singleton
  needed a shared-storage pointer compare.
- **Nothing to count** — because nothing exists, where the singleton had to be flagged
  count-free and always-shared, with every write path treating it as shared and no count write
  ever permitted (the "immortal-refcount trick"). That whole mechanism goes. The singleton
  does not survive into value-representation §6.1's immortal class; it is subsumed by having
  no object to make immortal.

The honest trade, recorded: the singleton let empty tables flow through §1.5's ordinary
nil-ness dispatch, where a null payload needs an explicit test **before** that dispatch. But
the test it adds is a register compare against zero, replacing a **dependent load** of the
singleton's header, so the branch is not a regression. PHP's immutable empty-array singleton
remains the precedent for the *semantics*; the representation is simply cheaper than the
precedent needed to be.

**Null means no entries and no protos.** A table bearing even a stateless protocol still needs
its header, because the applied set has to be recorded somewhere (§4). So `[]` is null and
`[] apply marker()` is a real block — which is correct, since the two are not the same value.
A mutation on `var t = [];` allocates a fresh private table, exactly as any COW write from
shared storage would have.

### 1.5 Small tables and the dispatch: nil-ness is the mode (R200)

The ≤8-entry optimization is not a fourth mode — it is **the maps' allocation gate
decoupling from the mode flip**. An order-violating insert forces the keys *column* to
materialize (identity addressing is dead, §1.1), but not the *maps*: those exist to make
lookup sub-linear, which at ≤8 entries they do not. The ladder refines to:

```
keyless (list / contiguous)
   → order violation:  keys column materializes; maps STAY NIL; lookup = linear scan
   → len > 8:          maps materialize (the compact-and-populate pass)
```

A small string-keyed record — the dominant table shape in PHP-lineage code — lives its
whole life in the middle state. Why the scan genuinely wins there: **a ≤8-entry table is
one Swiss Table group** — swiss tables resolve *within* a group by scanning; the hash
exists only to pick the group, and with one group there is nothing to pick, so scan-only is
the degenerate swiss table with the pointless half removed. And the scan is word-shaped:
record keys are short, an inline (≤8-byte) string key **is one 64-bit word** (§1.3), so
lookup in an 8-entry record is eight masked word-compares against contiguous memory — SIMD
shape, zero dereferences. This argument is **unaffected by R274 and vindicated by it**: a
≤8-entry table is still one group, and the index above it is still a swiss table of the same
abseil lineage (§2), so the degenerate-case reasoning holds against the real implementation
rather than against a coincidence.

**The fingerprint word: considered and ruled against** (R201). One 64-bit word of per-slot key
fingerprints — the swiss *control word* without the table — would SWAR-filter the scan to
candidate slots. Rejected because its economics do not transfer from the context it comes
from: swiss groups filter comparisons that are *expensive* (dereference + memcmp on
distant lines), while our small-state scan compares single words on lines the prefetcher
already pulled — a three-op filter in front of ~1-cycle compares saves approximately
nothing, and it adds a parallel structure maintained on every insert and delete: real
complexity and a real bug surface purchased for a hypothetical win. A textbook
mis-optimization shape. Revisit **only** if measurement ever shows small tables dominated
by heap (>8-byte) string keys, where each scan compare is a dereference plus memcmp and
the filter's skip is genuine — and if revived, **the header has a spare word inside its cache
line** (§1.4), so the cost would be cycles only, zero marginal memory. That slack is stated
structurally on purpose: it is larger after R274.3 than it was, and quoting §1.4's byte sum
here is what made this rejection's accounting go stale when the layout changed.
Realistically: not expected to be implemented.

The dispatch, with every discriminant on the one header cache line:

```
t[k] where k: int
  if t.payload == null:             // empty: no block at all (§1.4, R274.4)
      return undefined
  if t.keys == null:                // keyless modes: identity addressing
      return k in [0, len) ? values[k] : undefined     // tombstone IS undefined (§1.1)
  if len <= 8:                      // small state: scan, indexes never consulted
      scan keys column for k  →  values[i], or undefined
  if t.intIdx != null:              // mapped: hash lookup
      return values[intIdx[k]]
  return undefined                  // len > 8 and no int index ⇒ no int keys exist
```

**The null payload adds a rung above the nil-ness ladder** (R274.4): the dispatch now tests
the payload before it tests `keys`. That is the one cost of deleting the empty singleton, and
it is a register compare against zero standing in front of everything else rather than a
dependent load inside it.

The `len` gate resolves a real ambiguity: in a large int-only table, an absent `strIdx` means
"no string keys exist — answer `undefined`," while in the small state it means nothing (the
scan answers); the gate keeps the two readings from ever colliding. It is also
hysteresis-proof: a table that shrinks back under 8 with indexes allocated takes the scan
path, which is *always correct* — indexes are maintained but simply not consulted.

**Zero mode bits — the modes are derived, never stored** (R200): every rung is a function
of nil-ness and two counts — **list** = `keys absent ∧ holes == 0`; **contiguous** =
`keys absent ∧ holes > 0`; **small** = `keys present ∧ len ≤ 8`; **mapped** =
`keys present ∧ len > 8`. Ruled *derive, don't cache*: mode bits caching a derivable fact
would be the disagreeing-copies smell (value-representation §2.1) in miniature — a flip
that updates a pointer but not the bits is a bug class that cannot exist when the pointer
*is* the mode. This is what empties the flag word down to §1.4's counts.

The transitions:

- **Order violation** (keyless → small): allocate the keys column, fill `0..len-1` with
  identity keys, apply the violating write. Indexes untouched — that is the decoupling.
- **Insert #9** (small → mapped): allocate and populate only the index(es) for key spaces
  that exist; the other stays absent, meaning "no such keys" from then on.
- **Compaction** (hole threshold, §1.1): compact both columns, rebuild whichever indexes are
  present.
- **Hysteresis**: once allocated, indexes stay. The reason is **thrash avoidance alone**, and
  that is worth saying because it used to have a free rider: R200 noted that Go maps release
  nothing on delete anyway, so no-shrink-back cost nothing to promise. A swiss table of our own
  (§2) *can* shrink, so the free rider is gone and the rule stands on its own — a table
  oscillating across the threshold would pay an allocate-and-rehash each way, which is exactly
  the thrash the rule exists to prevent. Shrinking on a *large* sustained deletion remains
  available as a compaction-time choice, since compaction already rebuilds the indexes.

## 2. Why a borrowed hash table is trusted with the lookup half

Recorded so the choice is not re-litigated, and the lesson — not the vendor — is the point.

The cautionary tale is C++'s `unordered_map`, which is slow **by standard-committee
contract**: its API guarantees (element pointer stability, the bucket interface) *force*
node-based chained hashing — one allocation per element, a pointer chase per probe — in every
conforming implementation. No amount of implementation skill escapes it, because the API
promised something that forbids the fast layout. The opposite bet is the one to copy: **permit
nothing that pins an element**, and the implementation stays free to move entries, which buys
open addressing, control-word group probing (the abseil Swiss Table lineage), and incremental
growth.

**Our index takes that bet further than the languages it is borrowed from** (R274), and this is
where the argument strengthens rather than merely surviving. The index stores **positions into
the columns, never keys or values** (§1), so:

- **Nothing can point into it**, because there is nothing in it worth pointing at — the
  pointer-stability question the C++ API lost on cannot even be asked.
- **Nothing may iterate it**, by invariant (§1), so its internal order is unobservable and its
  hasher may be seeded per process for flooding resistance.
- **A key is never stored twice**: hashing and equality dereference the keys column, so the
  index costs four bytes per live entry and no key bytes at all.

So the restrictive-API lesson is the language's own, applied to our own internals: **a
restrictive API is what buys the fast implementation**, and the most restrictive consumer of a
hash table is one that asks it for nothing but a number.

The vendor is therefore an implementation detail by construction, which is the test this
section passes: when the backend changed, this section's conclusion did not. The chosen library
is a `hashbrown`-class swiss table (`runtime-implementation.md`), of the same abseil lineage the
previous backend's map had reached independently — which is less a coincidence than a sign that
the design space has a winner.

## 3. COW and sharing: one count, two duties (R200, amended by R274)

The header's **count** (§1.4) now answers **two** questions with one number: at each mutation,
*"is this storage shared right now?"* — the copy-on-write discriminator — and at each drop,
*"was that the last holder?"* — the lifetime authority. Tables are value types — `var b = a;`
must behave as a full copy — so assignment copies only the `lval` (both now point at one block)
and the count records the block's reference population:

- **Alias created** (assign, pass, store into another table, bind): count++.
- **Alias dropped** (scope exit, rebind, entry overwritten or removed): count−−, **and at zero
  the block is freed**, releasing whatever its columns and proto state hold in turn.
- **Mutation**: count == 1 → sole owner, **write in place**; count > 1 → **split** (fresh
  block, live entries copied with their counted members incremented, writer's `lval` repointed;
  new count 1, old count decremented), then write. The split is the "copy" in copy-on-write,
  deferred to the first moment it is observable.

This is what makes value semantics affordable — copies are O(1) until somebody writes — and
shared storage is equality's pointer fast path to `true` (equality §4.2).

**It *is* now the memory management** (R274), and the amendment to R200 is this sentence. This
section previously drew a sharp division — lifetime and freeing belonged to a host collector,
and the count "never decides when memory dies, only whether a write must split." That division
is gone, and with it the **license it granted**:

- An **overcount now leaks** where it was previously harmless (a spurious split, correctness
  intact), so **"when in doubt, count high" is no longer legal**. It was the single most useful
  simplification in the old emitter contract and it is withdrawn.
- An **undercount is worse than before**: it was an in-place write visible through another
  alias — value semantics silently broken — and it is now *also* a use-after-free.
- **Saturation no longer degrades to safety.** R200 observed that saturating the count degrades
  to exactly the sticky always-shared flag, which was safe. Under lifetime duty, a saturated
  count can never return to zero, so saturation **leaks by construction**. It must therefore be
  **sticky and must never wrap** — a soundness requirement now, where R200 recorded it as a
  safety extreme (value-representation §6.1, where the count is also **signed** so that an
  over-release traps at −1 instead of wrapping to a plausible-looking positive).

What replaces the withdrawn margin is not more care but a different kind of guarantee: the count
has exactly **one decrementer**, a destructor the compiler emits rather than a call sites must
remember, so increment/decrement pairing becomes structural. The count's precision — which is
what lets a table *regain* sole ownership as aliases genuinely drop, and which the degenerate
sticky-shared-flag alternative gives up — is now load-bearing twice over, since it decides both
whether to split and when to free.

**The arithmetic is atomic for the count and plain for everything else** (value-representation
§6.1). A mutable table is owned by exactly one task at every instant — spawn deep-copies mutable
arguments and captures, results transfer by handoff — so its **holes, length, list-ness, and
indexes** are touched from one thread and need no synchronization. The **count** is atomic,
because an immutable table shared across tasks may be dropped last by either of them. The
contract protecting the first half is §6.1's transitively-deep spawn copy: one nested *mutable*
table aliased across a task boundary would put split-and-rehash under two threads.

**One count-free citizen remains, and one was subsumed.** **Immortal tables** — the
module-level `const`s and comptime-folded values of value-representation §6.1's immortal class —
maintain no count at all: they are never freed, every write path treats them as shared and
splits unconditionally, and no count write ever occurs. **The empty table** is no longer in this
company: R274.4 gives it a null payload, so there is no block to flag and nothing to exempt
(§1.4).

**And the previously-free case now costs.** R200's other count-free citizen was *all* `const`
tables, "deeply immutable, never split — nothing to count, which is why cross-task const sharing
is free." That is now true only of the **immortal** ones. A `const` table built at run time —
every `const snapshot = original`, every deep-`const` capture, every `const` handed across a
spawn boundary — needs no COW discriminator and still needs a **lifetime** count, so cross-task
`const` sharing costs **two atomics** rather than nothing. This is R274's largest performance
regression, and it is inseparable from R274's central justification: sharing `const` by
reference across tasks is *why* the count must be atomic at all.

## 4. Protocol state: structs, never hashmaps

The protocol axis needs no hash lookup at all, structurally (R194): `->` is **compile-time
resolved** (operators §0), member sets are fixed per proto (protos are const-declared brands
in a closed universe, R126), and **no dynamic protocol index exists** — there is no
`t->[expr]`. So each applied protocol's per-table state is a **struct**: a fixed field block,
with fields **unboxed** to their declared member types (a `duration` member is an `int64`
field, not an `lval`).

**Why that is dense, stated as the mechanism rather than a measurement.** A protocol member
costs **its declared width**, where the same fact held as a table entry costs a key `lval`
beside a value `lval`. So a scalar member is one unboxed word against two boxed ones, in one
allocation against the header-plus-two-columns the entry form needs — and the ratio follows
from the mechanism on any future layout rather than having to be recomputed on each one.
(`datetime` is the worked instance: two integer members plus a zone, sized against what three
table entries would have cost — datetime §1, R133.) This is worth stating because it is the
representational form of a design claim the corpus otherwise only implies: **protocols are the
record mechanism and tables are the collection mechanism** (tables §1), and the representation
is what makes that true rather than stylistic advice.

**One question this raises and settles: an unboxed `string` member is a full string `lval`.**
"Unboxed" means "not behind an `any` box," not "narrower than the value needs." A string's
inline-versus-pointer discriminator has to live somewhere (string-representation §2), so
narrowing a `name: string` field to a bare pointer would cost every short `name: "Lucas"` its
inline tier — paying an allocation to save eight bytes of field. Scalars narrow to their machine
width; strings occupy a string `lval`.

The three dynamic surfaces that *look* like they need name-lookup are all served by **one
shared static descriptor per proto** (name → offset → typeid; a handful of members, linear
scan or better), never a per-value structure:

- **dynamic `applyDynamic()` / `unapply()`** (protocols §4.4, §4.6, R123): the initializer table's
  runtime name-strings resolve through the descriptor to struct slots;
- **`@@` serialization** (`includeProtocols`, json §2.1, R125): the name → granted-member
  enumeration walks the descriptor and reads fields by offset;
- **introspection's granted `read`** (introspection §4.4, R129): member descriptors carry the
  offset.

One refinement keeps the claim honest: the per-**member** layout is static, but the
**applied set** is dynamic (`apply`/`unapply` are runtime operations). **The proto state lives
inline in the table block, behind an interned descriptor** (R274):

Because §1.4's header is fixed-size and the columns are separately allocated, the per-table
proto state sits **immediately after the header**, reached at a constant offset, with `apply`
rebuilding the block rather than growing it. What the header's `protos` pointer holds is an
**interned applied-set descriptor**: the ordered protoIds, each one's state offset, the total
state size, and a **drop list** of counted field offsets for teardown. For the static `apply`
operator the descriptor is a compile-time constant in read-only data, since that form's set is
statically known including §7's transitive requirement expansion; interning at run time is
needed only on the `applyDynamic`/`unapply` paths.

This replaces a small vector of `(protoId, pointer)` pairs, which was N+1 allocations for N
protos — routine, given transitive requirements — and N+1 counted objects to tear down. Four
consequences, each a fact about behavior rather than an implementation note:

- **The descriptor interns *ordered* sequences, because order is observable.** `@@tab` yields
  "an application-ordered list" (protocols §8) and json emits `@@` sections in application
  order as the requirement-safe replay order, a requirer never preceding its requirement (json
  §2.1). Protocols §8 also says the order is **not** semantically load-bearing — nothing
  dispatches on it — so it never reaches a hot path, but it cannot be canonicalized by protoId
  either. The descriptor's array order **is** the application order: an observable property
  carried at zero extra storage, with `@@` and JSON both walking it.
- **Reaching the state costs no chase; learning its offset sometimes does.** The offset is a
  compile-time constant wherever the concrete applied set is known. At a polymorphic `@P`
  boundary — where `@person` may be satisfied by a table that applied `employee(…)` at a
  different offset — it takes the descriptor plus the tiny scan above, cacheable per call site
  by comparing descriptor pointers.
- **Applying to a shared table splits it**, and this is the mechanism behind a promise
  protocols §6.3 already makes. `&tab.applyDynamic(p)` is an ordinary mutation requiring a
  `var`, so storage with count > 1 splits first, and the split deep-copies the proto state and
  increments its counted members. §6.3's "no `@P` promise can be broken by someone else's later
  apply" is **true because of** this: another holder's table is a different block the moment
  anyone writes.
- **§1.4's one-cache-line claim is about proto-free tables.** A proto-bearing table's header
  plus inline state spans two or more lines. That is the correct trade against a dependent load
  — the state is where the dispatch is going anyway — but the sentence would be false
  unqualified.

## 5. Const tables: one representation, two paths

Amendment A's "perfect-hash struct layout" (compiler §5), sharpened (R194): "struct plus
perfect hash" versus "perfect-hash map" is a **false dichotomy**, because a perfect-hash map
that stores **offsets** *is* the struct viewed from the dynamic path. The representation is:

- **one data block**, insertion-ordered (iteration order is spec, so the PH *permutation*
  maps into the block and never reorders it), slots **unboxed** where the compile-known shape
  pins their types;
- **one key array** — required regardless: a minimal perfect hash yields a slot for *any*
  input, so `t['absent']` can only answer `undefined` by comparing against the stored key and
  rejecting. Membership needs the keys; the hash alone cannot answer it;
- **one small index**: the PH parameters plus a slot→offset array of small integers.

No data is duplicated anywhere. The two access paths read the same representation:

- **Static path** (compile-known key, compile-known shape): devirtualized to a direct field
  read at a constant offset — no lookup of any kind.
- **Dynamic path** (runtime key, or the const table has flowed into a plain `table`-typed
  position and the shape is statically lost): PH → key-verify → offset → **box on read**
  (per-slot typeid metadata makes constructing the `lval` from an unboxed slot cheap, since
  scalars are inline). The boxing cost is accepted: on a const table the dynamic path is the
  rare path by definition — and it is a cheaper box than it was, the `lval` being 16 bytes of
  stores with no allocation (value-representation §1.1).

A const table that is **not** immortal is counted like any other value (§3): the two access
paths are unchanged, but the block's lifetime is its count's. Immortal const tables — module
level and comptime-folded — carry no count at all.

## 6. Open knobs (measurement-driven, not semantic)

- **The compaction policy**: the dead-entry ratio that triggers column compaction, and which
  operations compact opportunistically.
- **The tiny-table threshold**: the entry count below which the indexes are skipped for
  linear scan.
- **Whether a stored key shrinks below an `lval`** (§1.3). The old form of this knob — a
  side-array-index key representation — is **retired rather than answered** (R274): it existed
  to dodge a tracing collector's objection to a punned key word, that objection is gone, and
  the punned union it was working around is now simply legal. What remains is the narrower
  question of whether a key can be made smaller than 16 bytes at all, which R195 bounds from
  below by keeping full-range `int64` keys legal.

(The fingerprint word is **not** on this shelf: ruled against, §1.5, R201 — a knob implies
an expected experiment; that one has a rejection with a narrow revival condition instead.)
