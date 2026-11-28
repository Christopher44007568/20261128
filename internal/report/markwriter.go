package report

import (
	"fmt"
	"io"
)

type markWriter struct {
	w   io.Writer
	err error
}

func newMarkWriter(w io.Writer) *markWriter {
	return &markWriter{w: w}
}

func (m *markWriter) line(format string, args ...any) {
	if m.err != nil {
		return
	}
	_, m.err = fmt.Fprintf(m.w, format+"\n", args...)
}
