// Package semver handles stable versions with an optional v prefix.
package semver

import (
	"errors"
	"math/big"
	"regexp"
)

var pattern = regexp.MustCompile(`^(v?)(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

type Version struct {
	prefix string
	parts [3]string
}

func Parse(tag string) (Version, error) {
	m := pattern.FindStringSubmatch(tag)
	if m == nil {
		return Version{}, errors.New("invalid stable semantic version")
	}
	return Version{prefix: m[1], parts: [3]string{m[2], m[3], m[4]}}, nil
}

func (v Version) String() string {
	return v.prefix + v.parts[0] + "." + v.parts[1] + "." + v.parts[2]
}

// Compare orders numeric components, preferring a v prefix on ties.
func (v Version) Compare(other Version) int {
	for i, p := range v.parts {
		q := other.parts[i]
		if len(p) < len(q) || (len(p) == len(q) && p < q) {
			return -1
		}
		if len(p) > len(q) || (len(p) == len(q) && p > q) {
			return 1
		}
	}
	if v.prefix < other.prefix {
		return -1
	}
	if v.prefix > other.prefix {
		return 1
	}
	return 0
}

func (v Version) Bump(level string) (Version, error) {
	var i int
	switch level {
	case "major":
		i = 0
	case "minor":
		i = 1
	case "patch":
		i = 2
	default:
		return Version{}, errors.New("invalid bump level")
	}
	n, _ := new(big.Int).SetString(v.parts[i], 10)
	if n == nil {
		return Version{}, errors.New("uninitialized version")
	}
	v.parts[i] = n.Add(n, big.NewInt(1)).String()
	for j := i + 1; j < len(v.parts); j++ {
		v.parts[j] = "0"
	}
	return v, nil
}
