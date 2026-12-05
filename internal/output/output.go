// Package output renders version recommendations without mixing machine output and diagnostics.
package output

import (
	"encoding/json"
	"fmt"
	"io"
)

type Result struct {
	Status string `json:"status"`
	Current string `json:"current"`
	Suggested string `json:"suggested"`
	Bump string `json:"bump"`
	Reason string `json:"reason"`
}

type Palette struct {
	Bold, Reset, Green, Yellow, Red, Cyan string
}

// Colors implements the legacy nonempty NO_COLOR and TERM=dumb behavior.
func Colors(format string, disabled, terminal bool, noColor, term string) Palette {
	if format != "text" || disabled || !terminal || noColor != "" || term == "" || term == "dumb" {
		return Palette{}
	}
	return Palette{"\x1b[1m", "\x1b[0m", "\x1b[32m", "\x1b[33m", "\x1b[31m", "\x1b[36m"}
}

func Render(w io.Writer, format string, r Result, p Palette) error {
	switch format {
	case "tag-only":
		_, err := fmt.Fprintln(w, r.Suggested)
		return err
	case "json":
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		return enc.Encode(r)
	case "text":
		switch r.Status {
		case "already_tagged":
			_, err := fmt.Fprintf(w, "%sCurrent commit is already tagged as '%s'. No upgrade recommended.%s\n", p.Yellow, r.Current, p.Reset)
			return err
		case "no_commits":
			_, err := fmt.Fprintf(w, "%sNo new commits found since tag '%s'.%s\n", p.Yellow, r.Current, p.Reset)
			return err
		default:
			color := p.Green
			switch r.Bump {
			case "major":
				color = p.Red
			case "minor":
				color = p.Yellow
			}
			_, err := fmt.Fprintf(w, "%sCurrent tag:%s  %s%s%s\n%sSuggested:%s    %s%s%s (%s%s bump%s)\n%sReason:%s       %s\n",
				p.Bold, p.Reset, p.Cyan, r.Current, p.Reset,
				p.Bold, p.Reset, p.Green, r.Suggested, p.Reset, color, r.Bump, p.Reset,
				p.Bold, p.Reset, r.Reason)
			return err
		}
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}
