// Package cli implements the command-line interface.
package cli

import "fmt"

type Options struct {
	Format string
	Create bool
	Yes bool
	NoColor bool
	Override string
	Help bool
	Version bool
}

const HelpText = `Usage: git suggest-version [OPTIONS]

Options:
  --tag-only    Output only the suggested tag string
  --json        Output result as a JSON object
  -c, --create  Prompt to create the Git tag locally if an upgrade is recommended
  -y, --yes     Create the annotated local tag without prompting
  -M, --major   Override automatic detection with a major bump
  -m, --minor   Override automatic detection with a minor bump
  -p, --patch   Override automatic detection with a patch bump
  --no-color    Disable terminal colors
  -V, --version Show the installed tool version
  -h, --help    Show this help message
`

// Parse preserves the existing option ordering, including early help/version
// exits and the last selected output format.
func Parse(args []string) (Options, error) {
	o := Options{Format: "text"}
	for _, arg := range args {
		switch arg {
		case "--tag-only":
			o.Format = "tag-only"
		case "--json":
			o.Format = "json"
		case "-c", "--create":
			o.Create = true
		case "-y", "--yes":
			o.Create, o.Yes = true, true
		case "--no-color":
			o.NoColor = true
		case "-V", "--version":
			o.Version = true
			return o, nil
		case "-h", "--help":
			o.Help = true
			return o, nil
		case "-M", "--major", "-m", "--minor", "-p", "--patch":
			var level string
			switch arg {
			case "-M", "--major":
				level = "major"
			case "-m", "--minor":
				level = "minor"
			default:
				level = "patch"
			}
			if o.Override != "" && o.Override != level {
				return o, fmt.Errorf("--major, --minor and --patch are mutually exclusive")
			}
			o.Override = level
		default:
			return o, fmt.Errorf("Unknown argument '%s'", arg)
		}
	}
	return o, nil
}
