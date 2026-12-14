package eventid

import (
	"encoding/json"
	"os"
	"testing"
)

type vector struct {
	Name     string `json:"name"`
	Source   string `json:"source"`
	Entity   string `json:"entity"`
	Revision string `json:"revision"`
	Change   string `json:"change"`
	ID       string `json:"id"`
}

// The vectors were computed by an independent implementation (Python); the
// TypeScript runner tests against the same file.
func TestVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vs []vector
	if err := json.Unmarshal(raw, &vs); err != nil {
		t.Fatal(err)
	}
	if len(vs) == 0 {
		t.Fatal("no vectors")
	}
	for _, v := range vs {
		t.Run(v.Name, func(t *testing.T) {
			got, err := New(v.Source, v.Entity, v.Revision, v.Change)
			if err != nil {
				t.Fatal(err)
			}
			if got != v.ID {
				t.Fatalf("New() = %s, want %s", got, v.ID)
			}
		})
	}
}

func TestFieldBoundariesMatter(t *testing.T) {
	a, _ := New("github", "ab", "c", "x")
	b, _ := New("github", "a", "bc", "x")
	if a == b {
		t.Fatal("moving a byte between fields must change the ID")
	}
}

func TestRequiresSourceAndChange(t *testing.T) {
	if _, err := New("", "e", "r", "c"); err == nil {
		t.Error("empty source: want error")
	}
	if _, err := New("s", "e", "r", ""); err == nil {
		t.Error("empty change: want error")
	}
}

func TestRejectsInvalidUTF8(t *testing.T) {
	if _, err := New("github", "\xff", "", "x"); err == nil {
		t.Fatal("invalid UTF-8: want error")
	}
}
