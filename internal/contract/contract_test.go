// Package contract tests the v2 protobuf contract: every payload type
// declares its bus subject, and every golden fixture round-trips through the
// generated Go types.
package contract

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	v2 "github.com/squash-box/floatilla-core/gen/go/floatilla/v2"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

const fixtures = "../../fixtures/v2"

// busSubject returns the bus_subject option of a message, or "".
func busSubject(md protoreflect.MessageDescriptor) string {
	opts, ok := md.Options().(*descriptorpb.MessageOptions)
	if !ok || opts == nil {
		return ""
	}
	return proto.GetExtension(opts, v2.E_BusSubject).(string)
}

// oneofMessages lists the message fields of a oneof.
func oneofMessages(t *testing.T, md protoreflect.MessageDescriptor, oneof string) []protoreflect.FieldDescriptor {
	t.Helper()
	od := md.Oneofs().ByName(protoreflect.Name(oneof))
	if od == nil {
		t.Fatalf("%s has no oneof %q", md.FullName(), oneof)
	}
	var fs []protoreflect.FieldDescriptor
	for i := 0; i < od.Fields().Len(); i++ {
		f := od.Fields().Get(i)
		if f.Message() == nil {
			t.Fatalf("%s.%s is not a message", md.FullName(), f.Name())
		}
		fs = append(fs, f)
	}
	return fs
}

var subjectGrammar = []*regexp.Regexp{
	regexp.MustCompile(`^src\.(github|plane|cli|schedule|floatilla|\{source\})\.[a-z_]+\.[a-z_]+$`),
	regexp.MustCompile(`^agent\.\{agent_kind\}\.[a-z_]+$`),
	regexp.MustCompile(`^actions\.(github|plane)\.[a-z_]+$`),
	regexp.MustCompile(`^runs\.\{agent_kind\}$`),
}

func TestEveryPayloadDeclaresItsBusSubject(t *testing.T) {
	var types []protoreflect.MessageDescriptor
	for _, f := range oneofMessages(t, (&v2.Event{}).ProtoReflect().Descriptor(), "payload") {
		types = append(types, f.Message())
	}
	for _, f := range oneofMessages(t, (&v2.ActionRequest{}).ProtoReflect().Descriptor(), "args") {
		types = append(types, f.Message())
	}
	types = append(types, (&v2.RunRequest{}).ProtoReflect().Descriptor())

	seen := map[string]protoreflect.FullName{}
	for _, md := range types {
		s := busSubject(md)
		if s == "" {
			t.Errorf("%s: missing option (floatilla.v2.bus_subject)", md.FullName())
			continue
		}
		ok := false
		for _, re := range subjectGrammar {
			ok = ok || re.MatchString(s)
		}
		if !ok {
			t.Errorf("%s: bus subject %q doesn't match the subject grammar", md.FullName(), s)
		}
		if other, dup := seen[s]; dup {
			t.Errorf("%s and %s share bus subject %q", other, md.FullName(), s)
		}
		seen[s] = md.FullName()
	}
}

// roundTrip unmarshals a fixture into m, marshals it back, and checks that
// the JSON is unchanged (so the fixture is in canonical protojson form and
// loses nothing).
func roundTrip(t *testing.T, path string, m proto.Message) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := protojson.Unmarshal(raw, m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	out, err := protojson.Marshal(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var want, got any
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(want, got) {
		var b bytes.Buffer
		_ = json.Indent(&b, out, "", "  ")
		t.Fatalf("fixture doesn't round-trip; protojson gives:\n%s", b.String())
	}
}

func TestEventFixturesRoundTrip(t *testing.T) {
	for _, f := range oneofMessages(t, (&v2.Event{}).ProtoReflect().Descriptor(), "payload") {
		t.Run(string(f.Name()), func(t *testing.T) {
			ev := &v2.Event{}
			roundTrip(t, filepath.Join(fixtures, "events", string(f.Name())+".json"), ev)
			if got := ev.ProtoReflect().WhichOneof(f.ContainingOneof()); got == nil || got.Name() != f.Name() {
				t.Fatalf("fixture payload is %v, want %s", got, f.Name())
			}
		})
	}
}

func TestAgentResultFixturesRoundTrip(t *testing.T) {
	for _, f := range oneofMessages(t, (&v2.AgentResult{}).ProtoReflect().Descriptor(), "result") {
		t.Run(string(f.Name()), func(t *testing.T) {
			ev := &v2.Event{}
			roundTrip(t, filepath.Join(fixtures, "events", "agent_completed."+string(f.Name())+".json"), ev)
			r := ev.GetAgentCompleted().GetResult()
			if got := r.ProtoReflect().WhichOneof(f.ContainingOneof()); got == nil || got.Name() != f.Name() {
				t.Fatalf("fixture result is %v, want %s", got, f.Name())
			}
		})
	}
}

func TestActionFixturesRoundTrip(t *testing.T) {
	for _, f := range oneofMessages(t, (&v2.ActionRequest{}).ProtoReflect().Descriptor(), "args") {
		t.Run(string(f.Name()), func(t *testing.T) {
			a := &v2.ActionRequest{}
			roundTrip(t, filepath.Join(fixtures, "actions", string(f.Name())+".json"), a)
			if got := a.ProtoReflect().WhichOneof(f.ContainingOneof()); got == nil || got.Name() != f.Name() {
				t.Fatalf("fixture args are %v, want %s", got, f.Name())
			}
		})
	}
}

func TestRunAndControlFixturesRoundTrip(t *testing.T) {
	cases := map[string]func() proto.Message{
		"run/run_request.json":                  func() proto.Message { return &v2.RunRequest{} },
		"run/run_init.json":                     func() proto.Message { return &v2.RunInit{} },
		"run/run_manifest.json":                 func() proto.Message { return &v2.RunManifest{} },
		"run/transcript_entry.note.json":        func() proto.Message { return &v2.TranscriptEntry{} },
		"run/transcript_entry.message.json":     func() proto.Message { return &v2.TranscriptEntry{} },
		"run/transcript_entry.tool_call.json":   func() proto.Message { return &v2.TranscriptEntry{} },
		"run/transcript_entry.tool_result.json": func() proto.Message { return &v2.TranscriptEntry{} },
		"control/control_setting.json":          func() proto.Message { return &v2.ControlSetting{} },
	}
	for name, mk := range cases {
		t.Run(name, func(t *testing.T) { roundTrip(t, filepath.Join(fixtures, name), mk()) })
	}
}

// Every fixture file is covered by one of the tests above, so a stray or
// misnamed fixture fails instead of going unchecked.
func TestNoUncheckedFixtures(t *testing.T) {
	want := map[string]bool{}
	for _, f := range oneofMessages(t, (&v2.Event{}).ProtoReflect().Descriptor(), "payload") {
		want["events/"+string(f.Name())+".json"] = true
	}
	for _, f := range oneofMessages(t, (&v2.AgentResult{}).ProtoReflect().Descriptor(), "result") {
		want["events/agent_completed."+string(f.Name())+".json"] = true
	}
	for _, f := range oneofMessages(t, (&v2.ActionRequest{}).ProtoReflect().Descriptor(), "args") {
		want["actions/"+string(f.Name())+".json"] = true
	}
	for _, n := range []string{"run/run_request.json", "run/run_init.json", "run/run_manifest.json",
		"run/transcript_entry.note.json", "run/transcript_entry.message.json",
		"run/transcript_entry.tool_call.json", "run/transcript_entry.tool_result.json",
		"control/control_setting.json"} {
		want[n] = true
	}
	var stray []string
	err := filepath.WalkDir(fixtures, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(fixtures, p)
		if !want[filepath.ToSlash(rel)] {
			stray = append(stray, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(stray)
	if len(stray) > 0 {
		t.Fatalf("fixtures not checked by any test: %s", strings.Join(stray, ", "))
	}
}
