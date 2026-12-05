package semver

import "testing"

func mustParse(t *testing.T, tag string) Version {
	t.Helper()
	v, err := Parse(tag)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestParse(t *testing.T) {
	for _, tag := range []string{"v0.0.0", "1.2.3", "v999999999999999999999.2.3"} {
		if got := mustParse(t, tag).String(); got != tag {
			t.Fatalf("got %q want %q", got, tag)
		}
	}
	for _, tag := range []string{"", "snapshot", "v01.2.3", "1.2.3-rc.1", "1.2.3+build", "v1.2", "V1.2.3"} {
		if _, err := Parse(tag); err == nil {
			t.Fatalf("accepted %q", tag)
		}
	}
}

func TestCompare(t *testing.T) {
	for _, tc := range []struct{ a, b string; want int }{
		{"v1.2.3", "v1.2.3", 0},
		{"1.2.3", "v1.2.3", -1},
		{"v1.2.3", "1.2.3", 1},
		{"v9.0.0", "10.0.0", -1},
		{"10.0.0", "v9.0.0", 1},
		{"v1.2.4", "v1.2.3", 1},
		{"v1.2.3", "v1.2.4", -1},
	} {
		if got := mustParse(t, tc.a).Compare(mustParse(t, tc.b)); got != tc.want {
			t.Fatalf("%s vs %s: %d want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestBump(t *testing.T) {
	for _, tc := range []struct{ tag, level, want string }{
		{"v1.2.3", "major", "v2.0.0"},
		{"v1.2.3", "minor", "v1.3.0"},
		{"1.2.3", "patch", "1.2.4"},
		{"v999999999999999999999.2.3", "major", "v1000000000000000000000.0.0"},
	} {
		got, err := mustParse(t, tc.tag).Bump(tc.level)
		if err != nil || got.String() != tc.want {
			t.Fatalf("%v %v want %s", got, err, tc.want)
		}
	}
	if _, err := mustParse(t, "v1.2.3").Bump("unknown"); err == nil {
		t.Fatal("accepted invalid bump")
	}
	if _, err := (Version{}).Bump("patch"); err == nil {
		t.Fatal("accepted uninitialized version")
	}
}
