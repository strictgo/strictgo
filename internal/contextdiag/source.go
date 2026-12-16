package contextdiag

import (
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/width"
)

const maxColumns = 120
const tabWidth = 4
const markerColor = "\x1b[1;31m"

type highlight struct {
	start, end int
	color      string
}

type sourceFile struct {
	data  string
	spans []highlight
}

func readSource(path string, color bool) *sourceFile {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	source := &sourceFile{data: string(data)}
	if color {
		source.spans = syntaxSpans(data)
	}
	return source
}

func syntaxSpans(data []byte) []highlight {
	file := token.NewFileSet().AddFile("", -1, len(data))
	var lexer scanner.Scanner
	lexer.Init(file, data, nil, scanner.ScanComments)
	var spans []highlight
	for {
		position, kind, literal := lexer.Scan()
		if kind == token.EOF {
			return spans
		}
		color := tokenColor(kind)
		if color == "" {
			continue
		}
		start := file.Offset(position)
		end := start + len(literal)
		// The scanner strips carriage returns from raw strings and comments.
		if kind == token.COMMENT || kind == token.STRING && strings.HasPrefix(literal, "`") {
			index := start
			for index < min(end, len(data)) {
				if data[index] == '\r' {
					end++
				}
				index++
			}
		}
		spans = append(spans, highlight{start, min(end, len(data)), color})
	}
}

func tokenColor(kind token.Token) string {
	if kind.IsKeyword() {
		return "\x1b[1;34m"
	}
	switch kind {
	case token.COMMENT:
		return "\x1b[2m"
	case token.STRING, token.CHAR:
		return "\x1b[32m"
	case token.INT, token.FLOAT, token.IMAG:
		return "\x1b[35m"
	}
	return ""
}

func writeSourceLine(out *strings.Builder, source *sourceFile, file *token.File, line, gutter int, marked bool, start, end int, color bool) {
	offset := file.Offset(file.LineStart(line))
	lineEnd := len(source.data)
	if line < file.LineCount() {
		lineEnd = file.Offset(file.LineStart(line + 1))
	}
	text := strings.TrimRight(source.data[offset:lineEnd], "\r\n")
	var markStart int
	var markEnd int
	var partial bool
	if marked {
		spanStart := clampOffset(start-offset, len(text))
		spanEnd := clampOffset(end-offset, len(text))
		markStart = displayWidth(text[:spanStart])
		markEnd = displayWidth(text[:spanEnd])
		// The line marker is enough when the range covers all of its code.
		partial = start == end || strings.TrimSpace(text[:spanStart]) != "" || strings.TrimSpace(text[spanEnd:]) != ""
	}
	var left int
	if markStart >= maxColumns {
		left = markStart - maxColumns/3
	}
	right := left + maxColumns
	marker := " "
	if marked {
		marker = ">"
		if color {
			marker = markerColor + ">" + resetColor
		}
	}
	fmt.Fprintf(out, "  %*d %s ", gutter, line, marker)
	if left > 0 {
		out.WriteRune('…')
	}
	if paintSource(out, source.spans, text, offset, left, right) {
		out.WriteRune('…')
	}
	out.WriteByte('\n')
	if partial {
		indent := gutter + 5 + markStart - left
		if left > 0 {
			indent++
		}
		out.WriteString(strings.Repeat(" ", indent))
		if color {
			out.WriteString(markerColor)
		}
		out.WriteString(strings.Repeat("^", max(1, min(markEnd, right)-markStart)))
		if color {
			out.WriteString(resetColor)
		}
		out.WriteByte('\n')
	}
}

func clampOffset(offset, length int) int { return min(max(0, offset), length) }

// paintSource writes a window measured in terminal columns. Offsets for
// syntax highlighting remain byte offsets into the unmodified source.
func paintSource(out *strings.Builder, spans []highlight, text string, offset, left, right int) bool {
	span := sort.Search(len(spans), func(index int) bool { return spans[index].end > offset })
	var style string
	var column int
	var clipped bool
	for index, character := range text {
		cells := characterWidth(character, column)
		start := column
		column += cells
		if start >= right {
			clipped = true
			break
		}
		if start < left && column <= left {
			continue
		}
		for span < len(spans) && spans[span].end <= offset+index {
			span++
		}
		var current string
		if span < len(spans) && spans[span].start <= offset+index {
			current = spans[span].color
		}
		if current != style {
			if style != "" {
				out.WriteString(resetColor)
			}
			out.WriteString(current)
			style = current
		}
		clipped = column > right
		if character == '\t' || start < left || clipped {
			out.WriteString(strings.Repeat(" ", min(column, right)-max(start, left)))
			continue
		}
		if unicode.IsControl(character) || unicode.Is(unicode.Cf, character) {
			out.WriteRune('�')
			continue
		}
		out.WriteRune(character)
	}
	if style != "" {
		out.WriteString(resetColor)
	}
	return clipped
}

func displayWidth(text string) int {
	var columns int
	for _, character := range text {
		columns += characterWidth(character, columns)
	}
	return columns
}

func characterWidth(character rune, column int) int {
	if character == '\t' {
		return tabWidth - column%tabWidth
	}
	if character < unicode.MaxASCII {
		return 1
	}
	if unicode.Is(unicode.Mn, character) || unicode.Is(unicode.Me, character) {
		return 0
	}
	switch width.LookupRune(character).Kind() {
	case width.EastAsianFullwidth, width.EastAsianWide:
		return 2
	}
	return 1
}
