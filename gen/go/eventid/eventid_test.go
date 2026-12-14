package eventid

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"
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

func TestTimestampIsCanonical(t *testing.T) {
	paris := time.FixedZone("CET", 3600)
	for _, c := range []struct {
		in   time.Time
		want string
	}{
		{time.Date(2026, 12, 14, 18, 0, 15, 0, time.UTC), "2026-12-14T18:00:15Z"},
		{time.Date(2026, 12, 14, 19, 0, 15, 0, paris), "2026-12-14T18:00:15Z"},
		{time.Date(2026, 12, 14, 18, 0, 15, 120_000_000, time.UTC), "2026-12-14T18:00:15.120Z"},
		{time.Date(2026, 12, 14, 18, 0, 15, 120_500_000, time.UTC), "2026-12-14T18:00:15.120500Z"},
		{time.Date(2026, 12, 14, 18, 0, 15, 1, time.UTC), "2026-12-14T18:00:15.000000001Z"},
	} {
		if got := Timestamp(c.in); got != c.want {
			t.Errorf("Timestamp(%v) = %s, want %s", c.in, got, c.want)
		}
	}
}

// Timestamp is exactly what protojson writes for a google.protobuf.Timestamp.
func TestTimestampMatchesProtojson(t *testing.T) {
	base := time.Date(2026, 12, 14, 18, 0, 15, 0, time.UTC)
	for _, ns := range []int{0, 1, 10, 999, 1000, 120_000, 1_000_000, 120_000_000, 123_456_789, 500_000_000, 999_999_999} {
		in := base.Add(time.Duration(ns))
		b, err := protojson.Marshal(timestamppb.New(in))
		if err != nil {
			t.Fatal(err)
		}
		want := strings.Trim(string(b), `"`)
		if got := Timestamp(in); got != want {
			t.Errorf("Timestamp(+%dns) = %s, protojson gives %s", ns, got, want)
		}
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
