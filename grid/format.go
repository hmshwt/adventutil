package grid

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// String renders the grid, one row per line. Byte and rune grids render as
// compact character rows, int grids as space-separated numbers, and every
// other cell type via fmt with space separation. Empty and nil grids render
// as "".
func (g *Grid[T]) String() string {
	if g == nil || g.rows == 0 || g.cols == 0 {
		return ""
	}
	var zero T
	switch any(zero).(type) {
	case byte:
		return formatByteGrid(any(g.data).([]byte), g.rows, g.cols)
	case rune:
		return formatRuneGrid(any(g.data).([]rune), g.rows, g.cols)
	case int:
		return formatIntGrid(any(g.data).([]int), g.rows, g.cols)
	default:
		return formatGenericGrid(g.data, g.rows, g.cols)
	}
}

func formatByteGrid(data []byte, rows, cols int) string {
	var sb strings.Builder
	sb.Grow(rows*(cols+1) - 1)
	for r := range rows {
		if r > 0 {
			sb.WriteByte('\n')
		}
		sb.Write(data[r*cols : (r+1)*cols])
	}
	return sb.String()
}

func formatRuneGrid(data []rune, rows, cols int) string {
	var sb strings.Builder
	size := rows - 1
	for _, ch := range data {
		size += utf8.RuneLen(ch)
	}
	sb.Grow(size)
	for r := range rows {
		if r > 0 {
			sb.WriteByte('\n')
		}
		for _, ch := range data[r*cols : (r+1)*cols] {
			sb.WriteRune(ch)
		}
	}
	return sb.String()
}

func formatIntGrid(data []int, rows, cols int) string {
	var sb strings.Builder
	sb.Grow(rows * cols * 4)
	var buf [20]byte
	for r := range rows {
		if r > 0 {
			sb.WriteByte('\n')
		}
		row := data[r*cols : (r+1)*cols]
		for c, v := range row {
			if c > 0 {
				sb.WriteByte(' ')
			}
			sb.Write(strconv.AppendInt(buf[:0], int64(v), 10))
		}
	}
	return sb.String()
}

func formatGenericGrid[T comparable](data []T, rows, cols int) string {
	var sb strings.Builder
	sb.Grow(rows * cols * 4)
	for r := range rows {
		if r > 0 {
			sb.WriteByte('\n')
		}
		row := data[r*cols : (r+1)*cols]
		for c, v := range row {
			if c > 0 {
				sb.WriteByte(' ')
			}
			fmt.Fprint(&sb, v)
		}
	}
	return sb.String()
}
