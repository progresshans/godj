//go:build darwin || linux

package projectcheck

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/progresshans/godj/internal/messagecatalog"
)

// RunMessages runs an offline project authoring command without starting the
// project's database, application registry or server.
func RunMessages(ctx context.Context, cwd string, args []string, stdout, stderr io.Writer, interrupt <-chan struct{}) int {
	if ctx == nil || stdout == nil || stderr == nil || len(args) == 0 || (args[0] != "makemessages" && args[0] != "compilemessages") {
		return 2
	}
	command := args[0]
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	var o messagecatalog.Options
	flags.StringVar(&o.Project, "project", ".", "project directory or godj.toml")
	flags.StringVar(&o.Locale, "locale", "", "target locale")
	flags.StringVar(&o.Domain, "domain", "messages", "gettext domain")
	flags.BoolVar(&o.Check, "check", false, "verify the published file")
	o.Compile = command == "compilemessages"
	if err := flags.Parse(args[1:]); err != nil {
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "unexpected positional argument")
		return 2
	}
	if !filepath.IsAbs(o.Project) {
		o.Project = filepath.Join(cwd, o.Project)
	}
	if filepath.Base(o.Project) == "godj.toml" {
		info, err := os.Stat(o.Project)
		if err != nil || !info.Mode().IsRegular() {
			fmt.Fprintln(stderr, "expected a project descriptor file")
			return 2
		}
		o.Project = filepath.Dir(o.Project)
	}
	if o.Project == "" {
		o.Project = "."
	}
	ctx, stop := commandInterruptContext(ctx, interrupt)
	defer stop()
	dest, err := messagecatalog.Run(ctx, o)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", command, err)
		return 1
	}
	if _, err := fmt.Fprintln(stdout, dest); err != nil {
		return 1
	}
	return 0
}
