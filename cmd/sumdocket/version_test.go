package main

import (
	"runtime/debug"
	"strings"
	"testing"
)

func info(version string, settings ...string) *debug.BuildInfo {
	bi := &debug.BuildInfo{GoVersion: "go1.27.4", Main: debug.Module{Path: "github.com/sumdocket/sumdocket", Version: version}}
	for i := 0; i+1 < len(settings); i += 2 {
		bi.Settings = append(bi.Settings, debug.BuildSetting{Key: settings[i], Value: settings[i+1]})
	}
	bi.Settings = append(bi.Settings, debug.BuildSetting{Key: "GOOS", Value: "linux"}, debug.BuildSetting{Key: "GOARCH", Value: "arm64"})
	return bi
}

const packs = "rule packs:  2020 (Schedule 3 lines not yet verified), 2021 (Schedule 3 lines not yet verified), 2022 (Schedule 3 lines not yet verified), 2023 (Schedule 3 lines not yet verified), 2024 (Schedule 3 lines not yet verified), 2025 (Schedule 3 lines verified), 2026 (Schedule 3 lines not yet verified), 2027 (preview, Schedule 3 lines not yet verified)\n"

func TestVersionText(t *testing.T) {
	cases := map[string]struct {
		bi   *debug.BuildInfo
		ok   bool
		want string
	}{
		"release build": {
			info("v0.1.0", "vcs.revision", "6e3f9ade4c2a1e9795bee719ffe4c47ecd2b3130", "vcs.time", "2026-11-29T13:43:04Z", "vcs.modified", "false"), true,
			"sumdocket v0.1.0\ncommit:      6e3f9ade4c2a1e9795bee719ffe4c47ecd2b3130 (2026-11-29T13:43:04Z)\nbuilt with:  go1.27.4 linux/arm64\n" + packs,
		},
		"go install: no vcs settings": {
			info("v0.1.0"), true,
			"sumdocket v0.1.0\ncommit:      unknown\nbuilt with:  go1.27.4 linux/arm64\n" + packs,
		},
		"uncommitted changes": {
			info("v0.1.1-0.20261130000000-6e3f9ade4c2a+dirty", "vcs.revision", "6e3f9ade4c2a1e9795bee719ffe4c47ecd2b3130", "vcs.time", "2026-11-29T13:43:04Z", "vcs.modified", "true"), true,
			"sumdocket v0.1.1-0.20261130000000-6e3f9ade4c2a+dirty\ncommit:      6e3f9ade4c2a1e9795bee719ffe4c47ecd2b3130 (2026-11-29T13:43:04Z), with uncommitted changes\nbuilt with:  go1.27.4 linux/arm64\n" + packs,
		},
		"devel falls back to the revision": {
			info("(devel)", "vcs.revision", "6e3f9ade4c2a1e9795bee719ffe4c47ecd2b3130", "vcs.time", "2026-11-29T13:43:04Z", "vcs.modified", "false"), true,
			"sumdocket development build of commit 6e3f9ade4c2a1e9795bee719ffe4c47ecd2b3130\ncommit:      6e3f9ade4c2a1e9795bee719ffe4c47ecd2b3130 (2026-11-29T13:43:04Z)\nbuilt with:  go1.27.4 linux/arm64\n" + packs,
		},
		"devel with nothing known": {
			info("(devel)"), true,
			"sumdocket development build, version and commit unknown\ncommit:      unknown\nbuilt with:  go1.27.4 linux/arm64\n" + packs,
		},
		"no build info": {
			nil, false,
			"sumdocket version unknown (no build information in the binary)\n" + packs,
		},
	}
	for name, c := range cases {
		if got := versionText(c.bi, c.ok); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", name, got, c.want)
		}
	}
}

func TestVersionCommand(t *testing.T) {
	code, stdout, stderr := runCLI("version")
	if code != 0 || stderr != "" || !strings.HasPrefix(stdout, "sumdocket ") || !strings.HasSuffix(stdout, packs) {
		t.Errorf("exit %d, stderr %q, stdout %q", code, stderr, stdout)
	}
	if code, _, stderr := runCLI("version", "extra"); code != 2 || !strings.Contains(stderr, "usage:") {
		t.Errorf("version with an argument: exit %d, stderr %q", code, stderr)
	}
}
