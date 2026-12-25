package output

import (
	"bufio"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/mattn/go-runewidth"
)

type TableFormatter struct {
	Writer io.Writer
}

func (f *TableFormatter) Format(data any) error {
	return (&JSONFormatter{Writer: f.Writer}).Format(data)
}

func (f *TableFormatter) FormatTable(data any, def *TableDef) error {
	if def == nil {
		return f.Format(data)
	}

	cols := len(def.Headers)
	if cols == 0 {
		return nil
	}

	headers := make([]string, cols)
	widths := make([]int, cols)
	for i, h := range def.Headers {
		up := strings.ToUpper(h)
		headers[i] = up
		if w := displayWidth(up); w > widths[i] {
			widths[i] = w
		}
	}

	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}

	var rows [][]string
	if v.Kind() == reflect.Slice {
		rows = make([][]string, v.Len())
		for i := range v.Len() {
			rows[i] = def.RowFunc(v.Index(i).Interface())
		}
	} else {
		rows = [][]string{def.RowFunc(data)}
	}

	// Track whether any cell contains a newline so the common single-line path
	// avoids splitting strings or allocating line slices.
	hasNewline := false
	for _, h := range headers {
		if strings.IndexByte(h, '\n') >= 0 {
			hasNewline = true
			break
		}
	}
	for _, row := range rows {
		for i := 0; i < cols && i < len(row); i++ {
			cell := row[i]
			if strings.IndexByte(cell, '\n') >= 0 {
				hasNewline = true
				for line := range strings.SplitSeq(cell, "\n") {
					if w := displayWidth(line); w > widths[i] {
						widths[i] = w
					}
				}
			} else if w := displayWidth(cell); w > widths[i] {
				widths[i] = w
			}
		}
	}

	bw := bufio.NewWriterSize(f.Writer, 32*1024)
	if err := writeTableRow(bw, headers, widths, hasNewline); err != nil {
		return err
	}
	for _, row := range rows {
		if err := writeTableRow(bw, row, widths, hasNewline); err != nil {
			return err
		}
	}
	return bw.Flush()
}

const spaces = "                                                                "

func writeSpaces(w *bufio.Writer, n int) error {
	for n > 0 {
		chunk := min(n, len(spaces))
		if _, err := w.WriteString(spaces[:chunk]); err != nil {
			return err
		}
		n -= chunk
	}
	return nil
}

func writeTableRow(w *bufio.Writer, row []string, widths []int, hasNewline bool) error {
	cols := len(widths)
	if !hasNewline {
		for i := range cols {
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			if _, err := w.WriteString(cell); err != nil {
				return err
			}
			pad := widths[i] - displayWidth(cell) + 2
			if err := writeSpaces(w, pad); err != nil {
				return err
			}
		}
		return w.WriteByte('\n')
	}

	lines := make([][]string, cols)
	maxLines := 1
	for i := range cols {
		if i < len(row) && row[i] != "" {
			lines[i] = strings.Split(row[i], "\n")
			if len(lines[i]) > maxLines {
				maxLines = len(lines[i])
			}
		}
	}
	for li := range maxLines {
		for i := range cols {
			cell := ""
			if li < len(lines[i]) {
				cell = lines[i][li]
			}
			if _, err := w.WriteString(cell); err != nil {
				return err
			}
			pad := widths[i] - displayWidth(cell) + 2
			if err := writeSpaces(w, pad); err != nil {
				return err
			}
		}
		if err := w.WriteByte('\n'); err != nil {
			return err
		}
	}
	return nil
}

func displayWidth(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return runewidth.StringWidth(s)
		}
	}
	return len(s)
}

func PrintMessage(w io.Writer, msg string) {
	fmt.Fprintln(w, msg)
}
