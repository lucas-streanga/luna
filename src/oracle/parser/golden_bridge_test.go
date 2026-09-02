// The two corpora through the machinery, rather than through the renderer alone: these are the
// assertions no golden can display (§2.3), run over every case rather than a chosen sample.
// In-package because the event stream is (§4.1).
package parser

import (
	"fmt"
	"testing"

	"luna/internal/spec"
)

// corpusFloor guards the reader, not the corpus: a walk that found nothing would make everything
// below vacuous.
const corpusFloor = 20

// Named here because golden_test.go's constant belongs to the other package.
const goldenDir = "testdata"

func TestGoldenCorpusInvariants(t *testing.T) {
	g := loadGrammar(t)
	cases, err := ReadGoldenDir(goldenDir)
	if err != nil {
		t.Fatalf("reading %s: %v", goldenDir, err)
	}
	if len(cases) < corpusFloor {
		t.Fatalf("found %d goldens, expected at least %d; the reader is not reaching them",
			len(cases), corpusFloor)
	}

	for _, c := range cases {
		if c.ExpectsDiagnostics() {
			continue // no derivation to build from; the parser half is TestGoldens'
		}
		t.Run(c.Name(), func(t *testing.T) {
			run, err := runGolden(g, c)
			if err != nil {
				t.Fatalf("deriving and building: %v", err)
			}
			assertSpliceInvariants(t, run.lexed.Tokens, run.unspliced, run.events)
			assertTreeInvariants(t, run.tree, run.lexed.Tokens, c.Source)
		})
	}
}

// specCorpusFloor is internal/ebnf's, for the same reason: a walk that found nothing would leave
// everything below vacuous.
const specCorpusFloor = 400

// TestSpecCorpusInvariants runs every Luna block in the spec through the machinery. It is the free
// coverage golden.md §0 promised: files nobody wrote for the parser, checked against properties
// rather than shapes, which is what lets them be used without expectations.
//
// What it adds over the fuzz drivers, which already lex these same sources, is **grammatical**
// nesting: the elision golden.md §2 describes, applied to 431 files rather than the 30 hazard
// cases, and span arithmetic over the deep right-recursion the precedence tiers produce.
//
// A block that stops deriving is skipped rather than failed. The grammar's health is
// TestCorpusParses's assertion next door, and reporting it twice from two packages is noise; the
// count below is what keeps the skip from eating the test.
//
// Parse has landed and the Earley half stays deliberately: these are the oracle's own trees,
// the parser's being TestSpecCorpusThroughParse's, and TestSpecCorpusDifferential comparing
// the two (parser-implementation.md §4.10).
func TestSpecCorpusInvariants(t *testing.T) {
	g := loadGrammar(t)
	blocks, err := spec.LunaBlocks()
	if err != nil {
		t.Fatalf("reading the spec corpus: %v", err)
	}
	if len(blocks) < specCorpusFloor {
		t.Fatalf("found %d blocks, expected at least %d; the corpus walk is broken",
			len(blocks), specCorpusFloor)
	}

	derived, nodes := 0, 0
	for _, b := range blocks {
		run, err := runSource(g, "spec.luna", b.Source)
		if err != nil {
			continue // reported by internal/ebnf's TestCorpusParses
		}
		derived++
		if run.tree != nil {
			nodes += run.tree.Len()
		}
		t.Run(fmt.Sprintf("%s:%d", b.Path, b.Line), func(t *testing.T) {
			assertSpliceInvariants(t, run.lexed.Tokens, run.unspliced, run.events)
			assertTreeInvariants(t, run.tree, run.lexed.Tokens, b.Source)
		})
	}

	t.Logf("%d of %d blocks derived, %d nodes built", derived, len(blocks), nodes)
	if derived < specCorpusFloor {
		t.Errorf("only %d blocks derived: the machinery is being checked against almost nothing",
			derived)
	}
}

// TestSpecCorpusDifferential is the strongest check the two-tool design admits: for every
// derivable spec block, the oracle's tree and the parser's must render identically. The goldens
// pin chosen shapes with committed expectations; this pins every block with none, so a future
// spec example is full-tree coverage for free, and a parser divergence that happens to satisfy
// every invariant, the class the battery cannot see, fails here by name. Diagnostics are
// TestSpecCorpusThroughParse's assertion, not repeated.
func TestSpecCorpusDifferential(t *testing.T) {
	g := loadGrammar(t)
	blocks, err := spec.LunaBlocks()
	if err != nil {
		t.Fatalf("reading the spec corpus: %v", err)
	}
	if len(blocks) < specCorpusFloor {
		t.Fatalf("found %d blocks, expected at least %d; the corpus walk is broken",
			len(blocks), specCorpusFloor)
	}

	compared := 0
	for _, b := range blocks {
		run, err := runSource(g, "spec.luna", b.Source)
		if err != nil {
			continue // reported by internal/ebnf's TestCorpusParses
		}
		compared++
		t.Run(fmt.Sprintf("%s:%d", b.Path, b.Line), func(t *testing.T) {
			tree, _ := Parse(run.lexed.File, run.lexed.Tokens)
			want, got := RenderGolden(run.tree), RenderGolden(tree)
			if want != got {
				t.Errorf("the parser disagrees with the derivation:\n--- want (grammar.md)\n%s\n--- got (the parser)\n%s",
					want, got)
			}
		})
	}
	if compared < specCorpusFloor {
		t.Errorf("only %d blocks compared: the differential ran against almost nothing", compared)
	}
}
