//go:build unix

package scan

import (
	"testing"
)

func TestListMarksDotNamesHidden(t *testing.T) {
	t.Parallel()
	root := makeFixture(t, []string{".git", "src"}, []string{".env", "main.go"})
	items, err := list(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		if want := it.name[0] == '.'; it.hidden != want {
			t.Errorf("%s: hidden = %v; want %v", it.name, it.hidden, want)
		}
	}
	if len(items) != 4 {
		t.Errorf("listed %d items; want 4", len(items))
	}
}
