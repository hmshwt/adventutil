package grid

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

func errDim(rows, cols int) error {
	return fmt.Errorf("%w: got %dx%d", ErrInvalidDimensions, rows, cols)
}

func errEmptyRow() error {
	return fmt.Errorf("%w: row 0 is empty", ErrInvalidDimensions)
}

func errRagged(row, got, want int) error {
	return fmt.Errorf("%w: row %d has length %d, expected %d", ErrRaggedRows, row, got, want)
}

// ============================================================================
// Direct Constructors
// ============================================================================

// FromSlice builds a Grid[T] directly from an existing 2D slice after validating rectangular dimensions.
func FromSlice[T comparable](rows [][]T) (*Grid[T], error) {
	if len(rows) == 0 {
		return nil, ErrEmptyGrid
	}
	cols := len(rows[0])
	if cols == 0 {
		return nil, errEmptyRow()
	}
	if len(rows) > math.MaxInt/cols {
		return nil, errDim(len(rows), cols)
	}
	data := make([]T, 0, len(rows)*cols)
	for r, row := range rows {
		if len(row) != cols {
			return nil, errRagged(r, len(row), cols)
		}
		data = append(data, row...)
	}

	return &Grid[T]{
		data: data,
		rows: len(rows),
		cols: cols,
	}, nil
}

// From converts a 2D slice into a Grid[Out] using a lookup map, failing on unmapped values or ragged rows.
func From[In, Out comparable](rows [][]In, mapping map[In]Out) (*Grid[Out], error) {
	if len(rows) == 0 {
		return nil, ErrEmptyGrid
	}
	cols := len(rows[0])
	if cols == 0 {
		return nil, errEmptyRow()
	}
	if len(rows) > math.MaxInt/cols {
		return nil, errDim(len(rows), cols)
	}

	data := make([]Out, 0, len(rows)*cols)
	for r, row := range rows {
		if len(row) != cols {
			return nil, errRagged(r, len(row), cols)
		}
		for c, raw := range row {
			mapped, ok := mapping[raw]
			if !ok {
				return nil, fmt.Errorf("%w: %v at (%d,%d)", ErrUnmappedValue, raw, r, c)
			}
			data = append(data, mapped)
		}
	}

	return &Grid[Out]{
		data: data,
		rows: len(rows),
		cols: cols,
	}, nil
}

// FromStrings parses a slice of strings rune-by-rune into a Grid[Out] using a
// lookup map without allocating intermediate rune slices. A single trailing
// carriage return per line is tolerated (CRLF input).
func FromStrings[Out comparable](lines []string, mapping map[rune]Out) (*Grid[Out], error) {
	if len(lines) == 0 {
		return nil, ErrEmptyGrid
	}
	cols := utf8.RuneCountInString(strings.TrimSuffix(lines[0], "\r"))
	if cols == 0 {
		return nil, errEmptyRow()
	}
	if len(lines) > math.MaxInt/cols {
		return nil, errDim(len(lines), cols)
	}

	data := make([]Out, 0, len(lines)*cols)
	for r, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		c := 0
		for _, ch := range line {
			mapped, ok := mapping[ch]
			if !ok {
				return nil, fmt.Errorf("%w: %q at (%d,%d)", ErrUnmappedValue, ch, r, c)
			}
			data = append(data, mapped)
			c++
		}
		if c != cols {
			return nil, errRagged(r, c, cols)
		}
	}

	return &Grid[Out]{
		data: data,
		rows: len(lines),
		cols: cols,
	}, nil
}

// FromRunes parses a slice of UTF-8 strings rune-by-rune into a Grid[rune]
// without a mapping table, preserving each rune as its own cell value. A
// single trailing carriage return per line is tolerated (CRLF input).
func FromRunes(lines []string) (*Grid[rune], error) {
	if len(lines) == 0 {
		return nil, ErrEmptyGrid
	}
	cols := utf8.RuneCountInString(strings.TrimSuffix(lines[0], "\r"))
	if cols == 0 {
		return nil, errEmptyRow()
	}
	if len(lines) > math.MaxInt/cols {
		return nil, errDim(len(lines), cols)
	}

	data := make([]rune, 0, len(lines)*cols)
	for r, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		c := 0
		for _, ch := range line {
			data = append(data, ch)
			c++
		}
		if c != cols {
			return nil, errRagged(r, c, cols)
		}
	}

	return &Grid[rune]{
		data: data,
		rows: len(lines),
		cols: cols,
	}, nil
}

// FromBytes parses raw newline-delimited puzzle input directly into a Grid[byte]
// without allocating intermediate line slices.
func FromBytes(raw []byte) (*Grid[byte], error) {
	trimmed := bytes.TrimRight(raw, "\r\n")
	if len(trimmed) == 0 {
		return nil, ErrEmptyGrid
	}

	firstNL := bytes.IndexByte(trimmed, '\n')
	var firstLine []byte
	if firstNL == -1 {
		firstLine = bytes.TrimSuffix(trimmed, []byte{'\r'})
	} else {
		firstLine = bytes.TrimSuffix(trimmed[:firstNL], []byte{'\r'})
	}

	cols := len(firstLine)
	if cols == 0 {
		return nil, errEmptyRow()
	}

	rowCount := bytes.Count(trimmed, []byte{'\n'}) + 1
	if rowCount > math.MaxInt/cols {
		return nil, errDim(rowCount, cols)
	}

	data := make([]byte, 0, rowCount*cols)
	rest := trimmed
	for r := range rowCount {
		var line []byte
		if idx := bytes.IndexByte(rest, '\n'); idx != -1 {
			line = rest[:idx]
			rest = rest[idx+1:]
		} else {
			line = rest
		}
		line = bytes.TrimSuffix(line, []byte{'\r'})
		if len(line) != cols {
			return nil, errRagged(r, len(line), cols)
		}
		data = append(data, line...)
	}

	return &Grid[byte]{
		data: data,
		rows: rowCount,
		cols: cols,
	}, nil
}

// FromRawStrings parses a slice of ASCII lines directly into a Grid[byte]
// without requiring a mapping table. Each line's trailing carriage return is
// tolerated (CRLF input).
func FromRawStrings(lines []string) (*Grid[byte], error) {
	if len(lines) == 0 {
		return nil, ErrEmptyGrid
	}
	first := strings.TrimSuffix(lines[0], "\r")
	cols := len(first)
	if cols == 0 {
		return nil, errEmptyRow()
	}
	if len(lines) > math.MaxInt/cols {
		return nil, errDim(len(lines), cols)
	}

	data := make([]byte, 0, len(lines)*cols)
	for r, line := range lines {
		clean := strings.TrimSuffix(line, "\r")
		if len(clean) != cols {
			return nil, errRagged(r, len(clean), cols)
		}
		data = append(data, clean...)
	}

	return &Grid[byte]{
		data: data,
		rows: len(lines),
		cols: cols,
	}, nil
}

// ============================================================================
// Fluent Builder[T]
// ============================================================================

type Builder[T comparable] struct {
	rows [][]T
	err  error
}

// NewBuilder initializes an empty grid builder.
func NewBuilder[T comparable]() *Builder[T] {
	return &Builder[T]{}
}

// AddRow appends a defensive copy of a row to the builder.
func (b *Builder[T]) AddRow(row ...T) *Builder[T] {
	if b.err != nil {
		return b
	}
	if len(row) == 0 {
		b.err = fmt.Errorf("%w: row %d is empty", ErrInvalidDimensions, len(b.rows))
		return b
	}
	if len(b.rows) > 0 && len(row) != len(b.rows[0]) {
		b.err = fmt.Errorf("%w: row %d has length %d, expected %d", ErrRaggedRows, len(b.rows), len(row), len(b.rows[0]))
		return b
	}
	b.rows = append(b.rows, slices.Clone(row))
	return b
}

// Build validates row uniformity and compiles the accumulated rows into a *Grid[T].
func (b *Builder[T]) Build() (*Grid[T], error) {
	if b.err != nil {
		return nil, b.err
	}
	return FromSlice(b.rows)
}
