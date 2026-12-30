package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	apiv1 "github.com/kagent-dev/kagent/go/api/gen/kagent/api/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// fake is an in-memory ScheduledRunService. The switches make it misbehave the way a wrong
// address or a broken server might.
type fake struct {
	apiv1.UnimplementedScheduledRunServiceServer
	mu        sync.Mutex
	runs      []*apiv1.ScheduledRun
	n         int
	users     []string
	createErr error
	emptyResp bool // create answers with no scheduled run at all
	forget    bool // create answers with an id but never stores it
	keepOnDel bool // delete answers deleted but the run stays in the list
	pageSize  int
}

func (f *fake) CreateScheduledRun(ctx context.Context, r *apiv1.CreateScheduledRunRequest) (*apiv1.CreateScheduledRunResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		f.users = append(f.users, md.Get("x-user-id")...)
	}
	if f.createErr != nil {
		return nil, f.createErr
	}
	if f.emptyResp {
		return &apiv1.CreateScheduledRunResponse{}, nil
	}
	f.n++
	run := &apiv1.ScheduledRun{
		Id: fmt.Sprintf("00000000-0000-0000-0000-%012d", f.n), Agent: r.Agent, Config: r.Config,
		NextExecutionTime: timestamppb.New(time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)),
	}
	if !f.forget {
		f.runs = append(f.runs, run)
	}
	return &apiv1.CreateScheduledRunResponse{ScheduledRun: run}, nil
}

func (f *fake) ListScheduledRuns(_ context.Context, r *apiv1.ListScheduledRunsRequest) (*apiv1.ListScheduledRunsResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	start := 0
	if r.GetPage().GetPageToken() != "" {
		fmt.Sscanf(r.GetPage().GetPageToken(), "%d", &start)
	}
	end, next := len(f.runs), ""
	if f.pageSize > 0 && start+f.pageSize < end {
		end, next = start+f.pageSize, fmt.Sprint(start+f.pageSize)
	}
	return &apiv1.ListScheduledRunsResponse{ScheduledRuns: f.runs[start:end], Page: &apiv1.PageResponse{NextPageToken: next}}, nil
}

func (f *fake) DeleteScheduledRun(_ context.Context, r *apiv1.DeleteScheduledRunRequest) (*apiv1.DeleteScheduledRunResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, x := range f.runs {
		if x.Id == r.ScheduledRunId {
			if !f.keepOnDel {
				f.runs = append(f.runs[:i], f.runs[i+1:]...)
			}
			d := proto.Clone(x).(*apiv1.ScheduledRun)
			d.DeletedAt = timestamppb.Now()
			return &apiv1.DeleteScheduledRunResponse{ScheduledRun: d}, nil
		}
	}
	return nil, status.Error(codes.NotFound, "Scheduled run not found")
}

// start serves svc (nil means a server with no ScheduledRunService) and returns a dialer to it.
func start(t *testing.T, svc apiv1.ScheduledRunServiceServer) dialFunc {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	if svc != nil {
		apiv1.RegisterScheduledRunServiceServer(srv, svc)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return func(string) (grpc.ClientConnInterface, func(), error) {
		conn, err := grpc.NewClient("passthrough:///bufnet",
			grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }),
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		return conn, func() { _ = conn.Close() }, err
	}
}

func do(t *testing.T, dial dialFunc, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := run(args, &out, dial)
	return out.String(), err
}

var createArgv = []string{"create", "--agent", "kagent/helm-agent", "--schedule", "0 9 * * 1-5", "--prompt", "Report the status", "--tz", "Europe/Prague", "--name", "morning"}

func TestCreateThenListShowsIt(t *testing.T) {
	f := &fake{}
	dial := start(t, f)
	out, err := do(t, dial, append([]string{"--user", "alice"}, createArgv...)...)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !strings.Contains(out, "created 00000000-0000-0000-0000-000000000001") {
		t.Fatalf("create did not say created: %q", out)
	}
	out, err = do(t, dial, "list")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	for _, want := range []string{"kagent/helm-agent", "0 9 * * 1-5", "Europe/Prague", "2027-01-04T09:00:00Z", "morning"} {
		if !strings.Contains(out, want) {
			t.Errorf("list lacks %q:\n%s", want, out)
		}
	}
	if len(f.users) != 1 || f.users[0] != "alice" {
		t.Errorf("x-user-id was %v, want [alice]", f.users)
	}
}

func TestAgentWithoutNamespaceUsesKagent(t *testing.T) {
	f := &fake{}
	dial := start(t, f)
	if _, err := do(t, dial, "create", "--agent", "k8s-agent", "--schedule", "* * * * *", "--prompt", "x"); err != nil {
		t.Fatal(err)
	}
	if got := f.runs[0].Agent; got.Namespace != "kagent" || got.Name != "k8s-agent" {
		t.Errorf("agent = %v", got)
	}
}

func TestListFollowsPages(t *testing.T) {
	f := &fake{pageSize: 2}
	dial := start(t, f)
	for i := 0; i < 5; i++ {
		if _, err := do(t, dial, append([]string{"--timeout", "5s"}, createArgv...)...); err != nil {
			t.Fatal(err)
		}
	}
	out, err := do(t, dial, "list")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out, "00000000-0000-0000-0000-"); got != 5 {
		t.Errorf("list shows %d runs, want 5:\n%s", got, out)
	}
}

func TestDeleteRemovesIt(t *testing.T) {
	dial := start(t, &fake{})
	if _, err := do(t, dial, createArgv...); err != nil {
		t.Fatal(err)
	}
	out, err := do(t, dial, "delete", "00000000-0000-0000-0000-000000000001")
	if err != nil || !strings.Contains(out, "deleted 00000000-0000-0000-0000-000000000001") {
		t.Fatalf("delete: %q, %v", out, err)
	}
	if out, _ = do(t, dial, "list"); !strings.Contains(out, "no scheduled runs") {
		t.Errorf("list after delete: %q", out)
	}
}

func TestServerErrorIsAnError(t *testing.T) {
	dial := start(t, &fake{createErr: status.Error(codes.InvalidArgument, "Invalid schedule")})
	_, err := do(t, dial, createArgv...)
	if err == nil || !strings.Contains(err.Error(), "Invalid schedule") {
		t.Fatalf("want the server's message as an error, got %v", err)
	}
	// delete of an unknown id
	if _, err = do(t, dial, "delete", "11111111-1111-1111-1111-111111111111"); err == nil || !strings.Contains(err.Error(), "NotFound") {
		t.Fatalf("delete of unknown id: %v", err)
	}
}

func TestEmptyAnswerIsAnError(t *testing.T) {
	out, err := do(t, start(t, &fake{emptyResp: true}), createArgv...)
	if err == nil || strings.Contains(out, "created") {
		t.Fatalf("an empty create answer must fail, got out=%q err=%v", out, err)
	}
}

func TestIdNotInTheListIsAnError(t *testing.T) {
	out, err := do(t, start(t, &fake{forget: true}), createArgv...)
	if err == nil || !strings.Contains(err.Error(), "not confirmed") || strings.Contains(out, "created") {
		t.Fatalf("a create the list does not show must fail, got out=%q err=%v", out, err)
	}
}

func TestDeleteStillListedIsAnError(t *testing.T) {
	dial := start(t, &fake{keepOnDel: true})
	if _, err := do(t, dial, createArgv...); err != nil {
		t.Fatal(err)
	}
	out, err := do(t, dial, "delete", "00000000-0000-0000-0000-000000000001")
	if err == nil || strings.Contains(out, "deleted") {
		t.Fatalf("delete still listed must fail, got out=%q err=%v", out, err)
	}
}

// A server that has no ScheduledRunService answers Unimplemented, which is what an old kagent or the
// wrong port does; the command must say so and fail.
func TestWrongServiceIsAnError(t *testing.T) {
	_, err := do(t, start(t, nil), "list")
	if err == nil || !strings.Contains(err.Error(), "does not serve ScheduledRunService") {
		t.Fatalf("got %v", err)
	}
}

func TestBadInputFailsBeforeDialing(t *testing.T) {
	dial := func(string) (grpc.ClientConnInterface, func(), error) {
		t.Fatal("dialed")
		return nil, nil, nil
	}
	for _, args := range [][]string{
		{"create", "--agent", "a", "--schedule", "* * * * *"},
		{"create", "--agent", "a", "--schedule", "* * * * *", "--prompt", "x", "extra"},
		{"delete", "not-an-id"},
		{"delete"},
		{"list", "x"},
		{"bogus"},
		{"--nope", "list"},
	} {
		if _, err := do(t, dial, args...); err == nil {
			t.Errorf("%v: want an error", args)
		}
	}
}

func TestHelp(t *testing.T) {
	out, err := do(t, nil)
	if err != nil || !strings.Contains(out, "Usage:") {
		t.Fatalf("%q %v", out, err)
	}
}
