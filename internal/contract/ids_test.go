package contract

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/squash-box/floatilla-core/gen/go/eventid"
	v2 "github.com/squash-box/floatilla-core/gen/go/floatilla/v2"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// This file is the executable form of the "Event IDs" section of
// docs/contract.md: it derives each ID's inputs from the message alone and
// recomputes the ID. Keep the two in step.

// Entity forms. GitHub owner and repo are lowercased.
func repoEntity(repo string) string { return "github:" + strings.ToLower(repo) }

func prEntity(pr *v2.PullRequestRef) string {
	return fmt.Sprintf("%s#%d", repoEntity(pr.GetRepo()), pr.GetNumber())
}

func ticketEntity(t *v2.TicketRef) string { return "plane:" + t.GetKey() }

// GitHub names are case-insensitive, so mixed case gives the same entity
// (and so the same ID) as lowercase. The smoke fixture uses mixed case too.
func TestGithubEntitiesAreLowercase(t *testing.T) {
	if got := repoEntity("Squash-Box/Floatilla-Core"); got != "github:squash-box/floatilla-core" {
		t.Errorf("repoEntity = %q", got)
	}
	pr := &v2.PullRequestRef{Repo: "Squash-Box/Floatilla-Core", Number: 42}
	if got := prEntity(pr); got != "github:squash-box/floatilla-core#42" {
		t.Errorf("prEntity = %q", got)
	}
}

func ts(t *timestamppb.Timestamp) string { return eventid.Timestamp(t.AsTime()) }

// enumName is an enum value's full name, as protojson writes it:
// "MERGE_QUEUE_STATE_ENQUEUED".
func enumName(v protoreflect.Enum) string {
	return string(v.Descriptor().Values().ByNumber(v.Number()).Name())
}

// eventEntityRevision returns the entity and revision inputs of an event's
// ID. Its source input is Event.source and its change input is Event.type.
func eventEntityRevision(ev *v2.Event) (entity, revision string, err error) {
	switch p := ev.GetPayload().(type) {
	case *v2.Event_GithubPullRequestOpened:
		pr := p.GithubPullRequestOpened.GetPullRequest()
		return prEntity(pr.GetRef()), pr.GetHeadSha(), nil
	case *v2.Event_GithubPullRequestSynchronized:
		pr := p.GithubPullRequestSynchronized.GetPullRequest()
		return prEntity(pr.GetRef()), pr.GetHeadSha(), nil
	case *v2.Event_GithubPullRequestReadyForReview:
		pr := p.GithubPullRequestReadyForReview.GetPullRequest()
		return prEntity(pr.GetRef()), pr.GetHeadSha(), nil
	case *v2.Event_GithubPullRequestClosed:
		// occurred_at is the PR's closed_at, which reconcile also sees.
		return prEntity(p.GithubPullRequestClosed.GetPullRequest().GetRef()), "closed:" + ts(ev.GetOccurredAt()), nil
	case *v2.Event_GithubReviewSubmitted:
		r := p.GithubReviewSubmitted
		return prEntity(r.GetPullRequest()), fmt.Sprintf("review:%d", r.GetReviewId()), nil
	case *v2.Event_GithubCheckSuiteCompleted:
		c := p.GithubCheckSuiteCompleted
		return repoEntity(c.GetRepo()), fmt.Sprintf("check_suite:%d:%d", c.GetCheckSuiteId(), c.GetAttempt()), nil
	case *v2.Event_GithubMergeQueueEntry:
		m := p.GithubMergeQueueEntry
		return prEntity(m.GetPullRequest()), enumName(m.GetState()) + ":" + ts(m.GetEnqueuedAt()), nil
	case *v2.Event_GithubSmokeRequested:
		s := p.GithubSmokeRequested
		return repoEntity(s.GetRepo()), fmt.Sprintf("workflow_run:%d:%d", s.GetWorkflowRunId(), s.GetAttempt()), nil
	case *v2.Event_PlaneCommentCreated:
		c := p.PlaneCommentCreated
		return ticketEntity(c.GetTicket()), "comment:" + c.GetCommentId(), nil
	case *v2.Event_PlaneIssueUpdated:
		u := p.PlaneIssueUpdated
		return ticketEntity(u.GetTicket()), u.GetRevision(), nil
	case *v2.Event_CliDispatch:
		d := p.CliDispatch
		return ticketEntity(d.GetTicket()), "request:" + d.GetRequestId(), nil
	case *v2.Event_CliHandoff:
		h := p.CliHandoff
		return ticketEntity(h.GetTicket()), "request:" + h.GetRequestId(), nil
	case *v2.Event_CliPrAction:
		a := p.CliPrAction
		return prEntity(a.GetPullRequest()), "request:" + a.GetRequestId(), nil
	case *v2.Event_ScheduleTick:
		s := p.ScheduleTick
		return "schedule:" + s.GetSchedule(), ts(s.GetSlot()), nil
	case *v2.Event_WorkItemStalled:
		s := p.WorkItemStalled
		return ev.GetCorrelationId(), enumName(s.GetStage()) + ":" + ts(s.GetSince()), nil
	case *v2.Event_DivergenceDetected:
		d := p.DivergenceDetected
		day := ev.GetOccurredAt().AsTime().UTC().Format("2006-01-02")
		return "agent_kind:" + d.GetAgentKind(), d.GetAgentVersion() + ":" + d.GetMetric() + ":" + day, nil
	case *v2.Event_AgentStarted:
		return "run:" + p.AgentStarted.GetRunId(), "", nil
	case *v2.Event_AgentProgress:
		g := p.AgentProgress
		if id := g.GetCheckpoint().GetId(); id != "" {
			return "run:" + g.GetRunId(), "checkpoint:" + id, nil
		}
		return "run:" + g.GetRunId(), fmt.Sprintf("progress:%d", g.GetSeq()), nil
	case *v2.Event_AgentCompleted:
		return "run:" + p.AgentCompleted.GetRunId(), "", nil
	case *v2.Event_AgentFailed:
		return "run:" + p.AgentFailed.GetRunId(), "", nil
	case *v2.Event_ActionCompleted:
		return "action:" + p.ActionCompleted.GetResult().GetActionId(), "", nil
	case *v2.Event_ActionFailed:
		return "action:" + p.ActionFailed.GetResult().GetActionId(), "", nil
	}
	return "", "", fmt.Errorf("no event ID inputs defined for payload %T", ev.GetPayload())
}

// actionTarget is the entity input of an action's ID.
func actionTarget(a *v2.ActionRequest) (string, error) {
	switch x := a.GetArgs().(type) {
	case *v2.ActionRequest_GithubComment:
		return prEntity(x.GithubComment.GetPullRequest()), nil
	case *v2.ActionRequest_GithubReview:
		return prEntity(x.GithubReview.GetPullRequest()), nil
	case *v2.ActionRequest_GithubUpdatePullRequest:
		return prEntity(x.GithubUpdatePullRequest.GetPullRequest()), nil
	case *v2.ActionRequest_GithubEnqueueMerge:
		return prEntity(x.GithubEnqueueMerge.GetPullRequest()), nil
	case *v2.ActionRequest_GithubOpenPullRequest:
		return repoEntity(x.GithubOpenPullRequest.GetRepo()), nil
	case *v2.ActionRequest_GithubRerunFailedJobs:
		return repoEntity(x.GithubRerunFailedJobs.GetRepo()), nil
	case *v2.ActionRequest_GithubCreateCheckRun:
		return repoEntity(x.GithubCreateCheckRun.GetRepo()), nil
	case *v2.ActionRequest_PlaneComment:
		return ticketEntity(x.PlaneComment.GetTicket()), nil
	case *v2.ActionRequest_PlaneTransition:
		return ticketEntity(x.PlaneTransition.GetTicket()), nil
	case *v2.ActionRequest_PlaneCreateSubissue:
		return ticketEntity(x.PlaneCreateSubissue.GetParent()), nil
	case *v2.ActionRequest_PlaneLink:
		return ticketEntity(x.PlaneLink.GetTicket()), nil
	case *v2.ActionRequest_PlaneRelate:
		return ticketEntity(x.PlaneRelate.GetTicket()), nil
	}
	return "", fmt.Errorf("no target entity defined for action %T", a.GetArgs())
}

// argsMessage returns the set args variant of an action.
func argsMessage(a *v2.ActionRequest) protoreflect.Message {
	m := a.ProtoReflect()
	f := m.WhichOneof(m.Descriptor().Oneofs().ByName("args"))
	if f == nil {
		return nil
	}
	return m.Get(f).Message()
}

func checkEventID(t *testing.T, name string, ev *v2.Event) {
	t.Helper()
	entity, revision, err := eventEntityRevision(ev)
	if err != nil {
		t.Errorf("%s: %v", name, err)
		return
	}
	if ev.GetSubject() != entity {
		t.Errorf("%s: subject %q, want the entity %q", name, ev.GetSubject(), entity)
	}
	want, err := eventid.New(ev.GetSource(), entity, revision, ev.GetType())
	if err != nil {
		t.Errorf("%s: %v", name, err)
		return
	}
	if ev.GetId() != want {
		t.Errorf("%s: id %s, want %s from (%q, %q, %q, %q)", name, ev.GetId(), want, ev.GetSource(), entity, revision, ev.GetType())
	}
}

func checkRunID(t *testing.T, name string, r *v2.RunRequest) {
	t.Helper()
	want, err := eventid.New("floatilla", r.GetCorrelationId(), r.GetIdempotencyKey(), "run")
	if err != nil {
		t.Errorf("%s: %v", name, err)
		return
	}
	if r.GetRunId() != want {
		t.Errorf("%s: run_id %s, want %s", name, r.GetRunId(), want)
	}
	checkEventID(t, name+" trigger", r.GetTrigger())
}

func load(t *testing.T, rel string, m proto.Message) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixtures, rel))
	if err != nil {
		t.Fatal(err)
	}
	if err := protojson.Unmarshal(raw, m); err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
}

// Every fixture's ID is reproducible from its documented inputs.
func TestFixtureIDsFollowTheDocumentedInputs(t *testing.T) {
	for _, rel := range eventFixtures(t) {
		ev := &v2.Event{}
		load(t, rel, ev)
		checkEventID(t, rel, ev)
	}
	for _, f := range oneofMessages(t, (&v2.ActionRequest{}).ProtoReflect().Descriptor(), "args") {
		rel := "actions/" + string(f.Name()) + ".json"
		a := &v2.ActionRequest{}
		load(t, rel, a)
		target, err := actionTarget(a)
		if err != nil {
			t.Errorf("%s: %v", rel, err)
			continue
		}
		verb := strings.TrimPrefix(busSubject(argsMessage(a).Descriptor()), "actions.")
		want, err := eventid.New("actions", target, a.GetIdempotencyKey(), verb)
		if err != nil {
			t.Errorf("%s: %v", rel, err)
			continue
		}
		if a.GetActionId() != want {
			t.Errorf("%s: action_id %s, want %s from (actions, %q, %q, %q)", rel, a.GetActionId(), want, target, a.GetIdempotencyKey(), verb)
		}
		if a.GetIdempotencyKey() == "" {
			t.Errorf("%s: idempotency_key is empty", rel)
		}
	}
	rr := &v2.RunRequest{}
	load(t, "run/run_request.json", rr)
	checkRunID(t, "run/run_request.json", rr)
	ri := &v2.RunInit{}
	load(t, "run/run_init.json", ri)
	checkRunID(t, "run/run_init.json request", ri.GetRequest())
}

// Event.type is the payload's bus subject with placeholders filled and the
// stream prefix dropped, and Event.source agrees with the subject.
func TestEventTypeMatchesBusSubject(t *testing.T) {
	for _, rel := range eventFixtures(t) {
		ev := &v2.Event{}
		load(t, rel, ev)
		m := ev.ProtoReflect()
		f := m.WhichOneof(m.Descriptor().Oneofs().ByName("payload"))
		payload := m.Get(f).Message()
		subject := busSubject(payload.Descriptor())
		if kf := payload.Descriptor().Fields().ByName("agent_kind"); kf != nil {
			subject = strings.ReplaceAll(subject, "{agent_kind}", payload.Get(kf).String())
		}
		subject = strings.ReplaceAll(subject, "{source}", ev.GetSource())
		var want string
		switch {
		case strings.HasPrefix(subject, "src."):
			rest := strings.TrimPrefix(subject, "src.")
			src, typ, _ := strings.Cut(rest, ".")
			if src != ev.GetSource() {
				t.Errorf("%s: source %q, but the subject %q says %q", rel, ev.GetSource(), subject, src)
			}
			want = typ
		case strings.HasPrefix(subject, "agent."):
			if ev.GetSource() != "agent" {
				t.Errorf("%s: source %q, want agent", rel, ev.GetSource())
			}
			want = strings.TrimPrefix(subject, "agent.")
		default:
			t.Errorf("%s: subject %q is on neither SRC nor AGENT", rel, subject)
			continue
		}
		if ev.GetType() != want {
			t.Errorf("%s: type %q, want %q (from %q)", rel, ev.GetType(), want, subject)
		}
	}
}

// validateAttempt rejects a workflow run attempt below 1: GitHub's
// run_attempt starts at 1, and the attempt is part of the event ID, so 0
// means the source didn't fill it in.
func validateAttempt(ev *v2.Event) error {
	var attempt int32
	switch p := ev.GetPayload().(type) {
	case *v2.Event_GithubCheckSuiteCompleted:
		attempt = p.GithubCheckSuiteCompleted.GetAttempt()
	case *v2.Event_GithubSmokeRequested:
		attempt = p.GithubSmokeRequested.GetAttempt()
	default:
		return nil
	}
	if attempt < 1 {
		return fmt.Errorf("attempt is %d; it starts at 1", attempt)
	}
	return nil
}

func TestWorkflowAttemptsStartAtOne(t *testing.T) {
	for _, bad := range []*v2.Event{
		{Payload: &v2.Event_GithubCheckSuiteCompleted{GithubCheckSuiteCompleted: &v2.GithubCheckSuiteCompleted{}}},
		{Payload: &v2.Event_GithubSmokeRequested{GithubSmokeRequested: &v2.GithubSmokeRequested{Attempt: -1}}},
	} {
		if validateAttempt(bad) == nil {
			t.Errorf("accepted %v", bad.GetPayload())
		}
	}
	for _, rel := range eventFixtures(t) {
		ev := &v2.Event{}
		load(t, rel, ev)
		if err := validateAttempt(ev); err != nil {
			t.Errorf("%s: %v", rel, err)
		}
	}
}

// Every allowed action in an agent definition names a declared action verb.
func TestAllowedActionsAreDeclaredVerbs(t *testing.T) {
	verbs := map[string]bool{}
	for _, f := range oneofMessages(t, (&v2.ActionRequest{}).ProtoReflect().Descriptor(), "args") {
		verbs[strings.TrimPrefix(busSubject(f.Message()), "actions.")] = true
	}
	ri := &v2.RunInit{}
	load(t, "run/run_init.json", ri)
	got := ri.GetDefinition().GetAllowedActions()
	if len(got) == 0 {
		t.Fatal("run_init.json: the definition allows no actions; nothing checked")
	}
	for _, a := range got {
		if !verbs[a] {
			t.Errorf("run_init.json: allowed action %q isn't a declared actions.* verb", a)
		}
	}
}
