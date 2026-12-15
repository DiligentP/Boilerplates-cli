package lint

import (
	"fmt"
	"io"
)

func say(out io.Writer, a ...any) {
	_, _ = fmt.Fprintln(out, a...)
}

func sayf(out io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(out, format, a...)
}
