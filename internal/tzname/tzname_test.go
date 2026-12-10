package tzname

import (
	"sort"
	"testing"
)

func TestNamesSortedAndUnique(t *testing.T) {
	if !sort.StringsAreSorted(Names) {
		t.Fatal("Names is not sorted")
	}
	for i := 1; i < len(Names); i++ {
		if Names[i] == Names[i-1] {
			t.Fatalf("duplicate %q", Names[i])
		}
	}
}

func TestAbbreviationTargetsAreListed(t *testing.T) {
	for a, target := range Abbreviations {
		if _, _, ok := Normalize(target); !ok {
			t.Errorf("%s -> %s is not in Names", a, target)
		}
	}
}

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{
		"IST": "Asia/Kolkata", "ist": "Asia/Kolkata", "PDT": "America/Los_Angeles", "utc": "UTC",
		"asia/kolkata": "Asia/Kolkata", "Asia/Calcutta": "Asia/Calcutta", "Etc/GMT+12": "Etc/GMT+12",
	} {
		if got, _, ok := Normalize(in); !ok || got != want {
			t.Errorf("%q -> %q, %v; want %q", in, got, ok, want)
		}
	}
	for _, bad := range []string{"", "Asia/Kolkatta", "Mars/Base", "Local"} {
		if _, _, ok := Normalize(bad); ok {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestSuggest(t *testing.T) {
	got := Suggest("Asia/Kolkatta", 5)
	found := false
	for _, n := range got {
		found = found || n == "Asia/Kolkata"
	}
	if !found {
		t.Errorf("no Asia/Kolkata in %v", got)
	}
	if s := Suggest("kolkata", 5); len(s) == 0 {
		t.Error("substring gave nothing")
	}
}
