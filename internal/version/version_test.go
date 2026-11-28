package version

import (
	"regexp"
	"testing"
)

// semverish accepts MAJOR.MINOR.PATCH with an optional pre-release suffix.
var semverish = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)

func TestVersionIsSet(t *testing.T) {
	if Version == "" {
		t.Fatal("Version must not be empty")
	}
	if !semverish.MatchString(Version) {
		t.Fatalf("Version %q is not MAJOR.MINOR.PATCH[-pre]", Version)
	}
}
