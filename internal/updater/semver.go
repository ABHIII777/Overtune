package updater

import (
	"fmt"
	"strconv"
	"strings"
)

// SemVer represents a stable MAJOR.MINOR.PATCH semantic version.
type SemVer struct {
	Major int
	Minor int
	Patch int
}

// ParseStableSemVer parses a stable version string (e.g. "0.1.0" or "v0.2.1").
// Pre-release versions containing "-" (e.g. "0.2.0-beta.1") are rejected.
func ParseStableSemVer(raw string) (SemVer, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	if s == "" || strings.ContainsAny(s, "-+") {
		return SemVer{}, fmt.Errorf("not a stable semver: %q", raw)
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return SemVer{}, fmt.Errorf("invalid semver %q: expected MAJOR.MINOR.PATCH", raw)
	}
	maj, err := strconv.Atoi(parts[0])
	if err != nil || maj < 0 {
		return SemVer{}, fmt.Errorf("invalid major version in %q", raw)
	}
	min, err := strconv.Atoi(parts[1])
	if err != nil || min < 0 {
		return SemVer{}, fmt.Errorf("invalid minor version in %q", raw)
	}
	pat, err := strconv.Atoi(parts[2])
	if err != nil || pat < 0 {
		return SemVer{}, fmt.Errorf("invalid patch version in %q", raw)
	}
	return SemVer{Major: maj, Minor: min, Patch: pat}, nil
}

// Compare returns 1 if v > other, -1 if v < other, and 0 if equal.
func (v SemVer) Compare(other SemVer) int {
	if v.Major != other.Major {
		if v.Major > other.Major {
			return 1
		}
		return -1
	}
	if v.Minor != other.Minor {
		if v.Minor > other.Minor {
			return 1
		}
		return -1
	}
	if v.Patch != other.Patch {
		if v.Patch > other.Patch {
			return 1
		}
		return -1
	}
	return 0
}

// String formats the SemVer without a leading "v".
func (v SemVer) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}
