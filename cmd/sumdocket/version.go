package main

import (
	"fmt"
	"io"
	"runtime/debug"
	"strings"

	"github.com/sumdocket/sumdocket/rulepack"
)

// versionCmd prints what this binary is: its version, the commit it was
// built from, the Go toolchain, and the rule packs it carries
// (docs/plan/release.md §2).
func versionCmd(args []string, stdout io.Writer) error {
	if len(args) != 0 {
		return errUsage
	}
	bi, ok := debug.ReadBuildInfo()
	_, err := io.WriteString(stdout, versionText(bi, ok))
	return err
}

// versionText renders build information. Since Go 1.24 both go install
// and go build in a checkout record the main module's version; a build
// that records none reports "(devel)", and then the commit is shown
// instead.
func versionText(bi *debug.BuildInfo, ok bool) string {
	var b strings.Builder
	if !ok {
		b.WriteString("sumdocket version unknown (no build information in the binary)\n")
		b.WriteString(packsLine())
		return b.String()
	}
	s := map[string]string{}
	for _, kv := range bi.Settings {
		s[kv.Key] = kv.Value
	}
	revision := s["vcs.revision"]
	switch v := bi.Main.Version; {
	case v != "" && v != "(devel)":
		fmt.Fprintf(&b, "sumdocket %s\n", v)
	case revision != "":
		fmt.Fprintf(&b, "sumdocket development build of commit %s\n", revision)
	default:
		b.WriteString("sumdocket development build, version and commit unknown\n")
	}
	commit := "unknown"
	if revision != "" {
		commit = revision
		if t := s["vcs.time"]; t != "" {
			commit += " (" + t + ")"
		}
		if s["vcs.modified"] == "true" {
			commit += ", with uncommitted changes"
		}
	}
	fmt.Fprintf(&b, "commit:      %s\n", commit)
	fmt.Fprintf(&b, "built with:  %s %s/%s\n", bi.GoVersion, s["GOOS"], s["GOARCH"])
	b.WriteString(packsLine())
	return b.String()
}

// packsLine lists the tax years with a rule pack and whether each year's
// Schedule 3 line mapping is verified (decision 0023).
func packsLine() string {
	var years []string
	for _, p := range rulepack.Packs() {
		status := "Schedule 3 lines not yet verified"
		if p.Preview {
			status = "preview, " + status
		}
		if p.Schedule3 != nil {
			status = "Schedule 3 lines verified"
		}
		years = append(years, fmt.Sprintf("%d (%s)", p.Key.TaxYear, status))
	}
	return "rule packs:  " + strings.Join(years, ", ") + "\n"
}
