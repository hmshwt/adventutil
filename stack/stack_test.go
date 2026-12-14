package stack_test

import (
	"slices"
	"testing"

	"go.krafteer.com/adventutil/internal/testutil"
	"go.krafteer.com/adventutil/stack"
)

func TestNewOrder(t *testing.T) {
	s := stack.New(1, 2, 3)
	if s.Len() != 3 || s.IsEmpty() {
		t.Fatalf("expected Len 3, got %d", s.Len())
	}
	if v, ok := s.Peek(); !ok || v != 3 {
		t.Fatalf("expected Peek to return last New item, got %d, %v", v, ok)
	}
	for want := 3; want >= 1; want-- {
		v, ok := s.Pop()
		if !ok || v != want {
			t.Fatalf("expected pop order 3,2,1, got %d, %v", v, ok)
		}
	}
	if _, ok := s.Pop(); ok {
		t.Fatal("expected Pop on drained stack to fail")
	}
}

func TestZeroValueUsable(t *testing.T) {
	var s stack.Stack[int]
	if !s.IsEmpty() || s.Len() != 0 {
		t.Fatal("expected zero value to behave as empty stack")
	}
	if _, ok := s.Pop(); ok {
		t.Fatal("expected Pop on zero value to fail")
	}
	if _, ok := s.Peek(); ok {
		t.Fatal("expected Peek on zero value to fail")
	}
	s.Push(1, 2)
	if s.Len() != 2 {
		t.Fatalf("expected Push to work on zero value, got Len %d", s.Len())
	}
}

func TestMake(t *testing.T) {
	s := stack.Make[int](100)
	if !s.IsEmpty() {
		t.Fatal("expected Make to return an empty stack")
	}
	s.Push(1)
	if s.Len() != 1 || s.MustPeek() != 1 {
		t.Fatal("expected Make result to be usable")
	}
}

func TestMustPanicsOnEmpty(t *testing.T) {
	s := stack.New[int]()
	testutil.MustPanic(t, "MustPop on empty", func() { _ = s.MustPop() })
	testutil.MustPanic(t, "MustPeek on empty", func() { _ = s.MustPeek() })

	full := stack.New(1)
	if v := full.MustPop(); v != 1 {
		t.Fatalf("unexpected MustPop value %d", v)
	}
}

func TestClone(t *testing.T) {
	s := stack.New(1, 2)
	c := s.Clone()
	c.Push(3)
	s.Pop()
	if got := s.Into(nil); !slices.Equal(got, []int{1}) {
		t.Fatalf("expected clone to share no backing array, original now %v", got)
	}
	if got := c.Into(nil); !slices.Equal(got, []int{3, 2, 1}) {
		t.Fatalf("expected clone to be independent, got %v", got)
	}
}

func TestClear(t *testing.T) {
	s := stack.New(1, 2, 3)
	s.Clear()
	if !s.IsEmpty() {
		t.Fatal("expected Clear to empty the stack")
	}
	s.Push(7)
	if s.MustPop() != 7 {
		t.Fatal("expected stack to be usable after Clear")
	}
}

func TestSeq(t *testing.T) {
	s := stack.New(1, 2, 3)

	var got []int
	for v := range s.Seq() {
		got = append(got, v)
	}
	if !slices.Equal(got, []int{3, 2, 1}) {
		t.Fatalf("expected Seq in pop order, got %v", got)
	}
	if s.Len() != 3 {
		t.Fatalf("expected Seq to not consume the stack, Len %d", s.Len())
	}

	count := 0
	for range s.Seq() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("expected Seq to stop early on break, ran %d times", count)
	}
}

func TestInto(t *testing.T) {
	s := stack.New(1, 2, 3)

	got := s.Into(nil)
	if !slices.Equal(got, []int{3, 2, 1}) {
		t.Fatalf("expected Into in pop order, got %v", got)
	}
	if s.Len() != 3 {
		t.Fatalf("expected Into to not consume the stack, Len %d", s.Len())
	}

	buf := make([]int, 0, 3)
	buf = s.Into(buf)
	if !slices.Equal(buf, []int{3, 2, 1}) {
		t.Fatalf("unexpected Into contents: %v", buf)
	}
	buf = s.Into(buf)
	if !slices.Equal(buf, []int{3, 2, 1}) {
		t.Fatalf("expected Into to reset dst, got %v", buf)
	}
}
