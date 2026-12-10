# String Representation

How Luna stores strings at runtime. This is the sibling of the value-representation
spec: it describes the `string` payload that an `lval` of type `string` points at.
The user-facing string API is specified separately; the view operations in §9 are
included here only because they fall out of the representation.

---

## 1. Goals and invariants

- **Immutable.** A string never changes after creation. This is what lets copies
  share storage with no copy-on-write machinery: there is nothing to protect against.
- **Always valid UTF-8.** Validity is established once, at ingress (§8), and every
  internal operation preserves it, so no operation re-validates. Arbitrary byte data
  is `bytes`' job (bytes spec), never a string's.
- **Common operations are cheap.** Copy, pass, compare-common-cases, and short-string
  creation are all O(1) or near it. **Slicing is not on that list** (R274.2): a slice
  allocates and copies, which is the one cost this representation deliberately pays —
  §7 prices it.
- **No interning.** A string's identity is its contents; there is no canonical form
  and no global string table. This keeps the model a plain immutable value and keeps a
  string's birth cheap. (Content-based fast paths, and interning as an internal
  optimization, can be added later without changing this surface; see §11.)
- **Reference counting owns lifetime** (R274), and for strings it is **complete**: the
  refcount-completeness theorem of §11.1 is no longer a reserved curiosity but the
  operative rule, and R274.2 strengthens it past needing an argument at all. A string
  has **no heap edges**: an inline string references nothing, and a block string *is*
  its bytes (§2). There is no graph to be acyclic, so there is no cycle collector, no
  tracing collector, and no backup GC behind the count — not by analysis, but because
  the only thing a string can point at is nothing.

---

## 2. Representation

A string is one of two things: **inline in the `lval`** (tier 1), or a pointer to a
**string block** that holds the bytes themselves (tier 2). The single most important
consequence is a branch: every operation that reads a string's bytes must first ask
"inline, or pointed-to?" before it touches `dataPtr`. That branch survives from the
original design; what it points at has changed.

### Tier 1: inline in the `lval`

A string of up to **8 UTF-8 bytes** lives entirely in the `lval`, with **zero
allocation**. The bytes occupy `dataPtr`; the string-inline field of the `lval`
(value-representation §2.2) marks the string inline and holds its length (0..8). `""`
is just an inline string of length 0, so it needs no allocation, no block, and
no null-pointer special case. This tier carries the bulk of real string traffic:
short ASCII identifiers and keys (`id`, `name`, `type`), single ASCII characters from
`codepoints()`, small tags, and one or two multi-byte codepoints.

### Tier 2: the string block — one allocation (R274.5)

Anything longer than 8 bytes is a pointer to **one** heap object:

```
stringBlock:
  count   atomic i32   // signed; sign carries immortality (value-representation §6.1)
  length  u32          // byte length
  bytes   …            // the UTF-8 bytes, inline, immediately after the header
```

There is **exactly one kind**, and the `lval`'s payload points at the block directly.
A string therefore *is* its bytes, with a header on the front.

**Why one object and not two.** The original design made a long string **two** heap
objects: a 16-byte descriptor `{length, ptr}` behind `dataPtr`, plus the buffer it
pointed at. Under reference counting that is wrong in two ways at once. The **count has
no home** — the descriptor/buffer split named no field for one — and the descriptor
holds an *edge* to its buffer, so §1's claim that a string has no heap edges would be
false and the string graph would be a two-level tree. Fusing them fixes both: the
theorem becomes literally true, and a **dependent load disappears from every
long-string read**, since reaching the bytes no longer means reading a pointer to find
them.

**No capacity is stored, because strings never grow.** That is the invariant, stated as
an invariant rather than as a field list, because the one exception needs it: the
allocation's extent is recoverable from `length`. The exception is `build()`
(string-builder §5), whose buffer grew geometrically and whose allocation therefore
exceeds the built string's length — see §11 for what that costs and what must be
preserved.

A string block participates in no global table; a string's identity is its contents,
nothing more.

**Descriptor-SSO reopens** (§11). It was rejected for adding "a fourth representation to
branch on," and with the descriptor gone there is no fourth representation to add — the
9..15-byte band's second allocation could disappear for free. The stated ground is gone,
so the question wants re-deciding rather than inheriting.

---

## 3. Memory management

**Reference counting, and nothing behind it** (R274). Because strings are immutable
there is no copy-on-write and nothing to protect against, so a value copy is a copy of
the 16-byte `lval` plus — for a tier-2 string — **one increment**. A drop is one
decrement, and at zero the block is freed: one deallocation, no walk, nothing to
release in turn.

- **Inline (tier 1)** strings own nothing and cost nothing: the bytes are in the `lval`,
  copying the `lval` copies the string, and there is no count to touch. This is the bulk
  of real string traffic, which is why the count's cost lands where strings are large
  enough for it not to dominate.
- **Tier 2** is the block: a copy increments, a drop decrements, zero frees.
- **Immortal strings touch no count at all** — literals and comptime-folded strings
  (value-representation §6.1), which is most of what gets shared across tasks and is
  therefore the mitigation that actually reaches the contention case §11.1 worries about.

Two properties follow, and both are stronger than what the original design had:

- **Freeing is exact and prompt.** A string dies when its last holder lets go, at a
  determinate point, rather than whenever a collector next runs.
- **There is no pinning and no parent retention.** A string references no other string
  (§1), so no string can keep another alive. The original design's one memory pathology
  — a small slice holding its whole parent buffer alive — **cannot occur**, because
  slices no longer share buffers at all (§7, R274.2).

The two hardest problems of the original draft stay deleted, and for the same reason as
before plus one: there is no finalizer-driven free, no shared-pointer free-ordering
question, and now no interior pointer anywhere in the representation.

**The counts are atomic** (value-representation §6.1), because immutable strings are
exactly the values safe to share by reference across tasks and either sharer may be the
one to drop last. §11.1 states the objection to that in its sharpest form and answers it.

---

## 4. No interning

Luna does not intern strings. There is no canonical form, no global string table, and
no `intern()` in the language. A string's identity is its contents and nothing more,
which keeps it a plain immutable value and keeps every string's birth cheap: no hash,
no map lookup, no lock, ever.

This drops the most complex subsystem the original draft carried, a runtime map with
weak references, a cleanup, and concurrent-access sharding, in exchange for an
equality whose cost is easy to predict (§6). The narrow case interning served, long
strings compared very frequently and often equal, is rare in general-purpose code and
is better addressed later by a content-based fast path than by programmer-facing
canonicalization (§11).

---

## 5. No static set

There is no permanently-resident table of static strings, not for ASCII, not for the
empty string. Everything that would have gone in one is handled by tier-1 inline
instead:

- **The empty string `""`** is an inline string of length 0. No allocation, no
  block, and no null pointer to guard against, because an inline string
  dereferences nothing.
- **Single ASCII characters** (from `codepoints()`, `bytes()`, and the like) are
  inline strings. Producing one allocates nothing and compares in O(1) (§6), which is
  exactly what a static ASCII set was for.
- **Small non-English strings** (a few 2..4-byte codepoints) are inline when they fit
  in 8 bytes, and a block otherwise.

A per-codepoint static table would also have been the wrong tool regardless: there are
~150,000 assigned scalar values, mostly cold, and "one character" as a user means a
*grapheme cluster*, which is unbounded (combining marks, ZWJ emoji). Inline strings
cover the hot small cases without pinning a large table or pretending codepoints are
characters.

---

## 6. Equality

```text
fn equal(a: string, b: string): bool {
  if a.byteLength != b.byteLength      return false   // O(1)
  if a.isInline && b.isInline          return a.word == b.word   // O(1), one masked compare
  return memcmp(a.bytes, b.bytes, a.byteLength) == 0   // content compare
}
```

- The length check rejects most inequal pairs in O(1).
- If both are inline, equality is a single masked word compare of the inline bytes.
  This is the tiny-string fast path that the static ASCII set used to provide.
- The content compare is cheap whenever an inline string is involved, because equal
  lengths then force the other operand to be at most 8 bytes as well. Only two long
  strings hit a full O(n) `memcmp`, and even then unequal strings usually differ in
  the first few bytes, so the walk rarely runs to completion in practice.

An optional cached hash, stored in the block header's padding (§2), can add an O(1)
reject before the `memcmp` for long strings. Still deferred (§11) — with one new fact
worth knowing before deciding: that padding has **two candidate tenants and room for
one**. A 32-bit hash fits and a 64-bit one does not, and the competitor is the
allocation-extent byte that keeps `build()` O(1) (§11). Picking either decides the
other, which §11 records.

---

## 7. Slicing copies (R274.2)

**There is no borrowed tier.** Every string is inline or a block (§2), and a slice is a
new string holding its own bytes:

- **Slice at or under 8 bytes** is **inline**: zero allocation, a few bytes moved. This
  covers most delimiters, fields, and short tokens outright, and it is why the cost
  below is narrower than it first sounds.
- **Slice over 8 bytes** allocates a fresh block and copies the span into it.

So `slice` is **O(n) in the slice length**, not O(1), and so is everything built on it.

### Why, and why now

Under a tracing collector the borrowed tier was invisible machinery: an interior pointer
into the parent's buffer, no count, and the collector kept the parent alive for free. A
slice cost one descriptor, and the retention it caused was a documented footgun with
`copy` as the escape hatch.

Reference counting removes every part of that. A borrowed tier would need an **explicit
reference to the parent**, a **count on it**, and a **drop path** — so it stops being
free at exactly the moment its hazard stops being theoretical. And the hazard was always
the real motive: a slice keeps its *whole parent* alive for as long as the slice lives,
which under deterministic destruction becomes a retention bug a user can observe and
reason about, and cannot fix without knowing to reach for `copy`. Specifying the borrowed
tier under reference counting costs more than deleting it does.

The construction use case it was partly serving has a better answer already in the
language: `stringBuilder`.

### What deleting it buys

1. **§1's no-heap-edges claim becomes true**, and with it the refcount-completeness
   theorem (§11.1) stops needing an acyclicity argument at all. This requires R274.5's
   fused block *as well* — a separate descriptor would still hold one edge to its buffer
   — which is why the two decisions are one.
2. **`copy` loses its string role entirely** and becomes a universal no-op on strings.
   That deletes a required idiom from the user's vocabulary, and it dissolves R169's
   worry about "promoting `copy` from optimization to memory-correctness obligation":
   there is no obligation left to promote.
3. **A flag bit is freed** — `isBorrowed` is gone.
4. **Unbounded parent retention, the one memory pathology strings had, is gone by
   construction** rather than by discipline.

### What it costs, priced honestly

This is a real regression and the ruling does not undersell it. `slice` goes **O(1) →
O(n)**, and with it `before` / `after` / `between`, the `trim` family, `split`, and
`lines` over an in-memory string: each piece is now an allocation and a copy. The worst
realistic case is line- or field-oriented processing of a large in-memory string, which
goes from one buffer plus N descriptors to **N buffers**.

Two things bound the damage, and both are load-bearing:

- **Pieces at or under 8 bytes allocate nothing** (above) — the inline tier absorbs the
  common shapes.
- **Streaming sources were never borrowing.** `lines(fd)` reads from a descriptor and
  already materializes each line, so the idiomatic large-input path (io §6, and the
  `tree-grep` example) is **unaffected**. The regression is confined to code that loads a
  large string into memory and then takes many pieces of it.

`trim` is the entry worth a second look when reading the API: trimming a large string was
O(1) and is now a full copy of what remains.

---

## 8. UTF-8 validity

Validity is a boundary property. It is checked once, with an O(n) validation pass, at
every point where untrusted bytes enter: file and network reads, FFI, and the
`bytes`-to-`string` decodes (fallible, living in the string API; bytes §5).
Construction from already-valid strings (slice,
concatenation, view element) needs no re-validation, because slicing respects codepoint
boundaries and concatenation joins two valid sequences.

The Unicode data needed for validation and for grapheme segmentation (§9) is bundled
into the compiler, not imported. This pins the runtime to a specific Unicode version,
which is the accepted cost of making correct Unicode handling available by default.

---

## 9. Views and indexing

Strings are **not** integer-indexable. UTF-8 has no O(1) random access by codepoint or
grapheme, and a single "character index" is the most common source of Unicode bugs
across languages, so Luna does not offer one. Nor is there a bare `length`: it is
`byteLength`, because "length" silently means three different things.

- **`byteLength`** returns the byte count. O(1): the inline-field length for a tier-1
  string, the block header's `length` for a tier-2 one.
- **`bytes()`** yields the raw UTF-8 bytes. Its elements are **`byte` scalars**, not
  strings and not views of any kind — the earlier "borrowed views" wording was wrong even
  before R274.2, since a `byte` is an inline scalar with nothing to borrow. The stream
  holds its immutable source the way every string-derived stream does (stream §4, R105),
  which is not a slice. For I/O, hashing, and low-level work; the copying bridge to the
  `bytes` type is `toBytes()` (string-api §9).
- **`codepoints()`** returns Unicode scalar values, one per element. The safe technical
  unit: fixed meaning, no Unicode-version dependence. **Every element is inline, so the
  whole view is allocation-free for all input** — a codepoint is at most **4** UTF-8
  bytes and the inline tier holds **8**. The old wording promised zero allocation for
  ASCII and borrowed slices for everything else, which was needlessly pessimistic: the
  arithmetic never required a slice for any codepoint. R274.2 **improves** this view.
- **`graphemes()`**, also spelled **`characters()`**, returns grapheme clusters, what a
  person points at as "a character," and is the correct unit for user-facing counting,
  truncation, and cursor movement. This is the **one view that genuinely regresses** under
  R274.2, because a cluster has no length bound: ASCII, Latin-with-combining, and single
  CJK clusters all fit inline, while a long ZWJ emoji sequence allocates per element. That
  is an acceptable place to pay — grapheme iteration already does break-table lookups per
  element (§8) and was never the cheap view. `characters()` never means codepoints; if it
  meant codepoints, `"café"` with a combining accent would give a surprising count.

Each view returns a **stream** — producers produce streams (R102, string-api §1) — and every
string-derived stream is restartable for free, because its source is immutable (stream §4,
R105).

---

## 10. Performance summary

- **Copy / pass:** O(1). Copy the `lval` (value-representation §1); inline bytes come
  along free, and a tier-2 string costs **one atomic increment** — zero for an immortal
  string. No COW, because there is nothing to protect against.
- **Creation (tiny, <= 8 bytes):** inline, **zero allocation**.
- **Creation (generic, > 8 bytes):** allocate + copy + validate-at-ingress. No map,
  no lookup, no lock. **One** allocation, not two (§2, R274.5).
- **`==`:** O(1) on differing lengths, O(1) when both inline (masked word compare),
  O(n) `memcmp` only for two long strings, and typically far less than O(n) in
  practice since unequal strings differ early.
- **Read the bytes:** one dereference for a tier-2 string, none for inline. The fused
  block removed a **dependent load** that the descriptor-plus-buffer split imposed on
  every long-string read (§2).
- **Slice:** **O(n) in the slice length** — inline and allocation-free at or under 8
  bytes, an allocate-and-copy above it (§7, R274.2). This is the one entry that got
  worse, and the API spec carries the per-function consequences (string-api §6).
- **`copy`:** a **no-op** on every string. There is no parent to detach from.
- **Joining:** O(n + m) per pairwise join; a result <= 8 bytes is inline. There is no
  concatenation operator (string §3, R27) — joining is interpolation, `join`, and the
  builder — and immutability makes a repeated pairwise-join loop O(n^2), so the builder
  (stringBuilder spec) is the accumulation tool.
- **`byteLength`:** O(1). **`codepoints()`:** allocation-free for all input.
  **`graphemes()`:** allocation-free except for clusters over 8 bytes (§9).
  Counting either is O(n).
- **Memory:** inline removes allocation for the common tiny case entirely; a tier-2
  string costs its bytes plus one header, with **no capacity slack** and **no parent
  retention of any kind** (§3, §7).

---

## 11. Resolved and deferred

- **Concatenation builder type: resolved** — the builder exists in full (stringBuilder
  spec): a table wearing the `stringBuilder` protocol, single-owner, `build()` handing
  its buffer to a string with the COW copy elided.
- **Interning, later and invisibly** (§4): if a comparison-heavy workload ever warrants
  it, the answer is a content-based fast path (the cached hash below) or invisible
  interning of a specific internal population (e.g. an interpreter's own identifiers),
  never a programmer-facing `intern()`. Deferred entirely for now.
- **How `build()` stays O(1)** against §2's derive-the-extent-from-length rule. **The
  guarantee is not open; only the mechanism is.** stringBuilder §5 specifies `build()`
  as O(1), sharing the buffer under copy-on-write so the builder stays usable and the
  copy happens only on a later append — and **R99 retired `take()` on exactly that
  ground** ("redundant under copy-on-write"), so weakening it would silently reopen a
  closed ruling. The tension is precise: a builder's buffer **grows geometrically**, so
  its allocation exceeds the built string's length, and that string cannot derive its
  extent from `length` the way every other string can. Every string born of
  interpolation, `join`, or slicing satisfies the rule; the one born of `build()` does
  not. Several routes preserve the guarantee — record the extent or its size class in
  the header's padding, which costs nothing and keeps `build()` flat; right-size by
  realloc within a size class; or copy at exact size, which is the one route that costs
  R99 its stated rationale and should be taken only deliberately. **Implementation
  chooses; the guarantee is fixed.**
- **Descriptor-SSO** (§2): whether to inline the 9..15-byte band to skip its
  allocation. **Its stated ground for rejection is gone** — it was "a fourth
  representation to branch on," and with the descriptor deleted there is no fourth
  representation — so this wants re-deciding rather than inheriting its old answer.
  Measurement-driven; not needed for correctness.
- **Cached hash** (§6): whether to store a hash in the block header for a faster
  long-string `==` reject. **It competes with the `build()` extent byte for the header's
  padding** — a 32-bit hash fits, a 64-bit one does not — so these last three entries
  are one decision, not three. That coupling is easy to miss and is the reason they are
  listed together.

### 11.1 The allocator review (R169): one theorem adopted, two rejections re-grounded

Immutability invites owning the allocator, and the package was reviewed deliberately
(R169): a dedicated string heap, deliberate close packing, and naive reference counting.
The third is now **the design** (R274) and the first two are **still rejected, on
grounds that had to be rebuilt** — the originals rested on facts about a host collector
that are no longer ours.

- **The refcount-completeness theorem — adopted.** The string reference graph is
  **acyclic by construction**: immutability means no edge is ever added after birth, so
  no cycle can ever form, and naive reference counting is therefore **complete** for
  strings — no cycle collector, no tracing, no backup GC, ever. R169 recorded this as a
  true theorem and reserved it for "a hypothetical self-hosted backend"; R273 and R274
  are that backend, so the reservation is drawn. **R274.2 and R274.5 then strengthen it
  past needing the argument at all**: with no borrowed tier and a fused block, a string
  has *no heap edges*, so acyclicity is not proved but observed. R169's own phrasing —
  "an owned buffer references nothing" — turns out to have assumed this shape already.

  **The objection R169 raised against counting was correct, is conceded in full, and is
  answered rather than denied.** It had two halves, and both still bite: a refcount is
  an inc/dec on **every `lval` copy and drop**, the most frequent operation in the
  runtime; and because immutable strings are exactly the values safe to share by
  reference across tasks, the counts must be **atomic** — cross-core contention on every
  shared hot string. Neither cost is disputed. What changed is the other side of the
  ledger: the collector those costs were being compared against is gone, so "purchased
  for a collector we do not need" no longer applies, and counting is not an addition but
  the mechanism itself. The residual contention is **purchasable later and per-object**,
  by techniques needing no language rules — immortal literals (which is most of what
  gets shared, §3), count elision for non-escaping scope-local pairs, biased reference
  counting, a copy-instead-of-share threshold for small strings — whereas the semantic
  complexity of a non-atomic scheme would have had to be in the language from the start.
  Simplicity now, measurement later, in that order and on the record
  (value-representation §6.1).

- **A separate string heap — rejected, re-grounded.** The original premise was that the
  problem was already solved for us: a pointer-free buffer lived in a collector's
  unscanned span, so string bytes were never scanned and the marginal cost was near the
  floor. **That argument is gone entirely** — there is no such collector — and so are
  its two backup grounds, which were equally host-specific: arenas being experimental
  and stalled, and manual memory meaning "the first unsafe memory anywhere in the
  system," neither of which is true of the current host language, where an arena is safe
  ordinary library code. So the rejection needed a new reason and it has a good one:
  **R274.2 and R274.5 already bought most of what a private heap was going to buy.**
  Every string buffer is independently owned, freed at a deterministic point, and fused
  with its header, so a string *is* one allocation with no sharing, no pinning, and no
  parent retention. A dedicated heap would be optimizing an allocation pattern that is
  already single-object and already exactly-lived. (The JVM analogy still points the
  same way: no modern JVM has a separate string heap — the interned pool moved into the
  ordinary heap in Java 7 — and the live feature, G1 string *deduplication*, is
  invisible interning: this file's §4 stance, not a heap.)
- **Deliberate close packing — rejected, and now moot from both directions.** Its
  argument was never about the collector, which is why it survives untouched: packing
  strings into an arena means a small live string pins the whole arena, "promoting
  `copy` from optimization to memory-correctness obligation." That reasoning is
  backend-independent and still correct. R274.2 makes it moot from the other side as
  well — there is no pinning left to worsen and `copy` is now a no-op on strings (§7),
  so the obligation the objection feared cannot be created at all.

Not on the rejected list, because it was never a proposal: tier-1 inline (§2) — the
review's fourth candidate was already this spec's ruled representation, flag bits and
all (value-representation §2.2).
