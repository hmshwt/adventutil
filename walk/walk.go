// Package walk provides ordered, memoized traversals of trees and DAGs for
// puzzle work: expression evaluation, dependency and constraint resolution,
// topological ordering.
//
// The caller answers three questions and the package owns the recursion,
// the process-once bookkeeping, and cycle detection:
//
//   - What is a node? Any comparable value: a wire name, a monkey id, an
//     expression node, a bag color.
//   - What does it need first? The children callback lists the nodes that
//     must be walked before the node itself (operands, prerequisites).
//   - Which nodes do I care about? The roots: the expression root, the
//     target wire, the top-level tasks.
//
// Every node is processed exactly once no matter how many nodes reference
// it, so shared sub-expressions are never recomputed. A cycle in the input
// returns an error wrapping ErrCycle whose message shows the chain:
//
//	walk: cycle detected: a -> b -> c -> a
//
// Post is the dependency order (children first, so nothing is computed
// before its inputs exist); Pre is mark-as-you-enter; In is the binary-tree
// inorder convention. Evaluate is postorder with values: compute receives a
// node plus the already-computed values of its children.
package walk

import (
	"errors"
	"fmt"
	"strings"
)

// ErrCycle reports that the children relation contains a cycle. Match with
// errors.Is; the error message lists the chain that formed the cycle.
var ErrCycle = errors.New("walk: cycle detected")

type order int

const (
	orderPre order = iota
	orderPost
	orderIn
)

// walker is the single mechanism behind every public function. V is
// struct{} for pure walks and the value type for Evaluate.
type walker[N comparable, V any] struct {
	children func(N) []N
	order    order
	visit    func(N)
	compute  func(N, []V) V
	evaluate bool
	vals     map[N]V
	valsBuf  []V // evaluate mode: shared child-value buffer, frames own [start:len)
	done     map[N]struct{}
	active   map[N]struct{}
	chain    []N
}

func newWalker[N comparable, V any](children func(N) []N, ord order, visit func(N), compute func(N, []V) V) *walker[N, V] {
	w := &walker[N, V]{
		children: children,
		order:    ord,
		visit:    visit,
		compute:  compute,
		done:     make(map[N]struct{}),
		active:   make(map[N]struct{}),
	}
	if compute != nil {
		w.evaluate = true
		w.vals = make(map[N]V)
	}
	return w
}

// cycleError reports a cycle through the node n that was re-entered while
// still on the current chain.
func (w *walker[N, V]) cycleError(n N) error {
	start := 0
	for i, c := range w.chain {
		if c == n {
			start = i
			break
		}
	}
	parts := make([]string, 0, len(w.chain)-start+1)
	for _, c := range w.chain[start:] {
		parts = append(parts, fmt.Sprint(c))
	}
	parts = append(parts, fmt.Sprint(n))
	return fmt.Errorf("%w: %s", ErrCycle, strings.Join(parts, " -> "))
}

// step walks n in w.order and returns its value when evaluating.
func (w *walker[N, V]) step(n N) (V, error) {
	var zero V
	if w.evaluate {
		if v, ok := w.vals[n]; ok {
			return v, nil
		}
	} else if _, ok := w.done[n]; ok {
		return zero, nil
	}
	if _, ok := w.active[n]; ok {
		return zero, w.cycleError(n)
	}
	w.active[n] = struct{}{}
	w.chain = append(w.chain, n)

	kids := w.children(n)
	valsStart := len(w.valsBuf)
	var val V // the computed value in evaluate mode

	var err error
	switch {
	case w.order == orderPre:
		if w.visit != nil {
			w.visit(n)
		}
		err = w.walk(kids, false)
	case w.order == orderIn && len(kids) == 0:
		if w.visit != nil {
			w.visit(n)
		}
	case w.order == orderIn:
		if err = w.walk(kids[:1], false); err == nil {
			if w.visit != nil {
				w.visit(n)
			}
			err = w.walk(kids[1:], false)
		}
	default: // orderPost: pure walks and Evaluate share this path
		if err = w.walk(kids, w.evaluate); err == nil {
			if w.evaluate {
				val = w.compute(n, w.valsBuf[valsStart:])
				w.vals[n] = val
			} else if w.visit != nil {
				w.visit(n)
			}
		}
	}
	if err != nil {
		return zero, err
	}
	w.chain = w.chain[:len(w.chain)-1]
	delete(w.active, n)
	if w.evaluate {
		w.valsBuf = w.valsBuf[:valsStart]
		return val, nil
	}
	w.done[n] = struct{}{}
	return zero, nil
}

// walk steps into each child, appending values to the shared buffer when
// collect is set.
func (w *walker[N, V]) walk(kids []N, collect bool) error {
	for _, c := range kids {
		v, err := w.step(c)
		if err != nil {
			return err
		}
		if collect {
			w.valsBuf = append(w.valsBuf, v)
		}
	}
	return nil
}

func (w *walker[N, V]) walkAll(roots []N) error {
	for _, r := range roots {
		if _, err := w.step(r); err != nil {
			return err
		}
	}
	return nil
}

// Pre walks every node exactly once, processing each node before its
// children. visit may be nil to only validate the structure (cycle check).
// It returns an error wrapping ErrCycle if the children relation contains a
// cycle.
func Pre[N comparable](roots []N, children func(N) []N, visit func(N)) error {
	w := newWalker[N, struct{}](children, orderPre, visit, nil)
	return w.walkAll(roots)
}

// Post walks every node exactly once, processing each node after all its
// children: the dependency order. visit may be nil to only validate the
// structure. It returns an error wrapping ErrCycle if the children relation
// contains a cycle.
func Post[N comparable](roots []N, children func(N) []N, visit func(N)) error {
	w := newWalker[N, struct{}](children, orderPost, visit, nil)
	return w.walkAll(roots)
}

// In walks a binary tree left-node-right using the convention children[0],
// node, children[1:]. A single child is walked before the node. It returns
// an error wrapping ErrCycle if the children relation contains a cycle.
func In[N comparable](root N, children func(N) []N, visit func(N)) error {
	w := newWalker[N, struct{}](children, orderIn, visit, nil)
	return w.walkAll([]N{root})
}

// Evaluate computes the value of root bottom-up: compute receives each node
// plus the values of its children (leaves receive no values, len 0), and is
// called exactly once per node even when several nodes reference it. The
// values slice aliases an internal buffer and is only valid during the
// compute call; copy out anything that must outlive it. It returns an error
// wrapping ErrCycle if the children relation contains a cycle.
func Evaluate[N comparable, V any](root N, children func(N) []N, compute func(N, []V) V) (V, error) {
	w := newWalker[N, V](children, orderPost, nil, compute)
	return w.step(root)
}

// Topo returns every node exactly once, children before the nodes that
// reference them: a topological order of the input. It returns an error
// wrapping ErrCycle if the children relation contains a cycle.
func Topo[N comparable](roots []N, children func(N) []N) ([]N, error) {
	var out []N
	w := newWalker[N, struct{}](children, orderPost, func(n N) { out = append(out, n) }, nil)
	err := w.walkAll(roots)
	return out, err
}
