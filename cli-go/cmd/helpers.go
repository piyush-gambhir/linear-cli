package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/client"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/output"
)

func stderr() io.Writer { return os.Stderr }

func render(data any, def *output.TableDef) error {
	return output.Print(os.Stdout, outFormat, data, def)
}

func machineOutput() bool { return outFormat != output.FormatTable }

func info(format string, args ...any) {
	if !quietFlag {
		fmt.Fprintf(os.Stderr, format+"\n", args...)
	}
}

var (
	stdinReader     *bufio.Reader
	stdinReaderFile *os.File
)

func stdinLines() *bufio.Reader {
	if stdinReader == nil || stdinReaderFile != os.Stdin {
		stdinReader, stdinReaderFile = bufio.NewReader(os.Stdin), os.Stdin
	}
	return stdinReader
}

func canPrompt() bool { return !noInputFlag && stdinIsTerminal() }

func prompt(label string) (string, error) {
	if noInputFlag {
		return "", fmt.Errorf("interactive input required but --no-input is set")
	}
	fmt.Fprint(os.Stderr, label)
	line, err := stdinLines().ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func promptSecret(label string) (string, error) {
	if noInputFlag {
		return "", fmt.Errorf("interactive input required but --no-input is set")
	}
	fmt.Fprint(os.Stderr, label)
	if term.IsTerminal(int(os.Stdin.Fd())) {
		secret, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		return strings.TrimSpace(string(secret)), err
	}
	line, err := stdinLines().ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// confirm asks a yes/no question; yes skips it. Without a terminal (or under
// --no-input) it refuses, telling the caller to pass --yes.
func confirm(question string, yes bool) error {
	if yes {
		return nil
	}
	if !canPrompt() {
		return fmt.Errorf("%s needs confirmation; pass --yes", strings.TrimSuffix(question, "?"))
	}
	answer, err := prompt(question + " [y/N] ")
	if err != nil {
		return err
	}
	if a := strings.ToLower(answer); a != "y" && a != "yes" {
		return fmt.Errorf("cancelled")
	}
	return nil
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func truncate(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func shortDate(ts string) string {
	if ts == "" {
		return "-"
	}
	if t, err := time.Parse(time.RFC3339, ts); err == nil {
		return t.Local().Format("2006-01-02")
	}
	if len(ts) >= 10 {
		return ts[:10]
	}
	return ts
}

func userName(u *client.UserRef) string {
	if u == nil {
		return "-"
	}
	if u.DisplayName != "" {
		return u.DisplayName
	}
	return dash(u.Name)
}

// readText returns inline text, or the contents of a file ("-" for stdin).
func readText(inline, file string) (string, bool, error) {
	if file != "" {
		var data []byte
		var err error
		if file == "-" {
			data, err = io.ReadAll(os.Stdin)
		} else {
			data, err = os.ReadFile(file)
		}
		if err != nil {
			return "", false, fmt.Errorf("reading %s: %w", file, err)
		}
		return string(data), true, nil
	}
	if inline == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", false, err
		}
		return string(data), true, nil
	}
	return inline, inline != "", nil
}

// changed reports whether any of the named flags were set on cmd.
func changed(cmd *cobra.Command, names ...string) bool {
	for _, n := range names {
		if cmd.Flags().Changed(n) {
			return true
		}
	}
	return false
}

func mutating(c *cobra.Command) *cobra.Command {
	if c.Annotations == nil {
		c.Annotations = map[string]string{}
	}
	c.Annotations["mutates"] = "true"
	return c
}

func addListFlags(c *cobra.Command, limit *int, all *bool, def int) {
	c.Flags().IntVarP(limit, "limit", "n", def, "Maximum number of results")
	c.Flags().BoolVar(all, "all", false, "Fetch every page (ignores --limit)")
}

func effectiveLimit(limit int, all bool) int {
	if all {
		return 0
	}
	if limit <= 0 {
		return 50
	}
	return limit
}

func kv(w io.Writer, key, value string) {
	if value == "" {
		return
	}
	fmt.Fprintf(w, "%-12s %s\n", key+":", value)
}

// renderOne prints a single resource: as an object for -o json/yaml, as a
// one-row table otherwise.
func renderOne[T any](item *T, def *output.TableDef) error {
	if machineOutput() || def == nil {
		return render(item, nil)
	}
	return render([]T{*item}, def)
}

// printResult reports a write that has no resource to show: nothing in table
// mode (the stderr message says it), {"success": true, ...} for -o json/yaml.
func printResult(action string, fields map[string]any) error {
	if !machineOutput() {
		return nil
	}
	out := map[string]any{"success": true, "action": action}
	for k, v := range fields {
		out[k] = v
	}
	return render(out, nil)
}
