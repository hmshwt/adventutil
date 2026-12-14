// Package codegenprobe is a kept experiment measuring what a code generator
// could buy over the generic graph library. Three hand-written searches are
// benchmarked side by side:
//
//	generic: the library call (type params, expand/add as func params)
//	mono:    identical code with concrete [2]int, callbacks still params
//	         (what a pure type-substituting generator emits)
//	baked:   concrete types with expand AND add logic spliced into the loop
//	         body (what a callback-baking generator emits) — the ceiling
//
// Recorded verdict on a 140x140 flood (i5-6200U): library 20.6ms, mono
// 16.5ms, baked 15.3ms, all ~5.98MB allocated. Generic dispatch costs ~25%
// and baking the callbacks into the loop buys another ~7%; the result maps
// dominate every variant, so the remaining gap to hand-written slice-indexed
// searches is puzzle-side state mapping, not codegen — a code generator is
// not worth building.
//
// Re-run with: just experiments-bench.
package codegenprobe
