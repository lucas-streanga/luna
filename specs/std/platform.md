# `std.platform`

```luna
import std.platform;      // dumps exactly one name: the table
```

The smallest module in the standard library, deliberately: **one export**, a `const`
table of compile-time-known facts about the **target**.

```luna
export const platform = [
  'os'            => 'linux',      // documented vocabulary: 'linux', 'darwin', 'windows', ...
  'arch'          => 'amd64',      // 'amd64', 'arm64', ...
  'lineEnding'    => "\n",         // "\r\n" on windows
  'pathSeparator' => '/',
];
```

## 1. Target facts, not host facts — why comptime access is the point

Every value above describes the **compile target** (in script mode, the host *is* the
target), set as an input to the build — never the build machine's ambient environment.
That distinction is what dissolves the portability worry (R138): a comptime function
branching on `platform.lineEnding` is not baking in where it was built, it is
**conditional compilation done right** — the same source compiled *for* linux folds
`"\n"`, *for* windows folds `"\r\n"`, each binary correct for its target, and builds
stay reproducible under the only definition that survives cross-compilation: same
source + same target = same binary. The flip side is decisive: *without*
comptime-visible platform facts, portable libraries are unwritable — nothing could
select a path separator at compile time. Being `const` and comptime-known is also what
makes members legal in default-parameter expressions (functions §3.3.1) — which
`std.io` exercises today: `println`'s default reads `platform.lineEnding`.

**No capability, and that is the R43 theorem run in reverse** (R121, confirmed):
capabilities exist to mark what must not fold; platform facts are deterministic
per-build inputs, so they are eligible, and there is nothing to gate.

## 2. `os` and `arch` are strings, not enums

**Strings, by ruling (R138), over the `GOOS`/`GOARCH` vocabulary, now frozen as our own
documented spelling (R273).** The load-bearing half is that these are **strings with a
wildcard arm, never an enum**: an exhaustive `match` over an `os` enum would break on every
release that adds a target — the enum-growth hazard the timezone enum was rejected for
(R133), arriving here through slow growth rather than volatility. Strings grow silently,
comparisons stay simple (`platform.os == 'linux'`), and the canonical vocabulary is
documented rather than enforced. Match with a wildcard arm, as one should against an open set.

R138 chose the `GOOS`/`GOARCH` names because they were canonical and free. The first reason
survives the change of toolchain and the second does not, so the vocabulary is now **ours,
documented here, and deliberately unchanged**: churning a user-visible string value would
cost every existing comparison for no gain. It is also precisely because of the
strings-not-enums half that the target set can grow or change without any `match` in
existence noticing. The ruled targets are `amd64` and `arm64` (compiler §0, §1.8); the
vocabulary admits the names of targets we do not have.

## 3. Why a module and not an ambient global

The table could have been predeclared — it was considered (R138). One import line
preserves what ambience would destroy: **the audit trail**. Platform-dependence is
exactly the cross-cutting concern a portability review wants greppable — "is this
library platform-aware?" is one grep of the imports — the same argument that put
introspection behind an import (R127). And the cost is nothing: under the import grid
(R136), `import std.platform;` dumps exactly one name, and the table is its own
namespace — pollution-free by construction.

## 4. The debtors, settled

- **`isValidPath`** — the deferral chain (io → filesystem → platform) terminates
  (R138): it is **`std.filesystem`'s export** (it is a path thing), its body
  comptime-branches on `platform.os`, and for `linux` — both ruled targets, since the
  rule is an OS question and not an architecture one (compiler §0) — it is minimal and
  real: **nonempty, no NUL byte, at most 4096 bytes**. Other operating systems add
  branches when they land.
- **errno portability** (io-errors §4) — stays where it is; it is io-errors' own
  question and nothing here forces it.

## 5. Deferred

Endianness, word size, CPU feature flags — FFI-era facts, added when FFI needs them.
Everything runtime-shaped (hostname, environment, filesystem) was never this module's:
it is `std.process` and `std.filesystem`'s, by construction. The fact set grows only
when a *target* fact earns its row.
