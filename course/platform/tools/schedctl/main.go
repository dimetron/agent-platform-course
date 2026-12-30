// schedctl lists, creates and deletes the ScheduledRuns of kagent: a cron schedule that starts a new
// Session of an Agent with a fixed prompt. kagent v1.1.1 has no CRD and no `kagent` subcommand for it;
// the only API is the gRPC service kagent.api.v1.ScheduledRunService on the controller port (8083,
// plain gRPC), so this command calls that service with the client code that kagent itself generates.
//
//	schedctl [--addr host:port] [--user id] list
//	schedctl [--addr host:port] [--user id] create --agent kagent/my-agent --schedule "0 9 * * *" --prompt "..."
//	schedctl [--addr host:port] [--user id] delete <id>
//
// Every answer is checked: create and delete are repeated as a list, and a command exits with status 1
// unless the server really shows the result. It never touches Kubernetes: port-forward the controller
// first (kubectl -n kagent port-forward svc/kagent-controller 8083:8083).
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"text/tabwriter"
	"time"

	apiv1 "github.com/kagent-dev/kagent/go/api/gen/kagent/api/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
)

const usage = `schedctl: scheduled runs of kagent Agents (v1.1.1 has no CRD and no kagent subcommand for them)

Usage:
  schedctl [global flags] list
  schedctl [global flags] create --agent [namespace/]name --schedule "<cron>" --prompt "<text>" [flags]
  schedctl [global flags] delete <id>

Global flags:
  --addr host:port   the kagent controller, plain gRPC (default localhost:8083)
                     kubectl -n kagent port-forward svc/kagent-controller 8083:8083
  --user id          the user the calls are made for (header x-user-id). Without it the controller
                     uses its own default. The list shows only the runs of that user.
  --timeout 30s      time allowed for the whole command

create flags:
  --agent            the Agent to run, namespace/name; the namespace defaults to kagent
  --schedule         five cron fields, for example "0 9 * * 1-5" (no seconds, no @daily)
  --prompt           the text sent to the Agent at every run
  --name             a label for the run (optional)
  --tz               a time zone name such as Europe/Prague (default UTC)
  --run-timeout      how long one run may take, queueing included (server default 15m)
  --paused           create it paused
  --request-id       repeat the same id to retry a create without a duplicate (default: random)

After create and delete the command lists the runs again and fails if the server does not show the result.
`

const (
	defaultAddr      = "localhost:8083"
	defaultNamespace = "kagent"
	defaultTimeout   = 30 * time.Second
)

// dialFunc opens the connection; tests replace it with an in-memory one.
type dialFunc func(addr string) (grpc.ClientConnInterface, func(), error)

func main() {
	if err := run(os.Args[1:], os.Stdout, dialTCP); err != nil {
		fmt.Fprintln(os.Stderr, "schedctl:", err)
		os.Exit(1)
	}
}

func dialTCP(addr string) (grpc.ClientConnInterface, func(), error) {
	conn, err := grpc.NewClient("passthrough:///"+addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return conn, func() { _ = conn.Close() }, nil
}

func run(args []string, out io.Writer, dial dialFunc) error {
	g := flag.NewFlagSet("schedctl", flag.ContinueOnError)
	g.SetOutput(io.Discard)
	addr := g.String("addr", defaultAddr, "")
	user := g.String("user", "", "")
	timeout := g.Duration("timeout", defaultTimeout, "")
	if err := g.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(out, usage)
			return nil
		}
		return err
	}
	rest := g.Args()
	if len(rest) == 0 || rest[0] == "help" {
		fmt.Fprint(out, usage)
		return nil
	}
	cmd, rest := rest[0], rest[1:]
	if cmd != "list" && cmd != "create" && cmd != "delete" {
		return fmt.Errorf("unknown command %q (list, create, delete)", cmd)
	}
	// Flags of the command are read before anything is dialed, so a typo costs no connection.
	var c *createArgs
	var id string
	switch cmd {
	case "list":
		if len(rest) != 0 {
			return fmt.Errorf("list takes no arguments")
		}
	case "create":
		var err error
		if c, err = parseCreate(rest); err != nil {
			return err
		}
	case "delete":
		if len(rest) != 1 {
			return fmt.Errorf("delete needs one id: schedctl delete <id>")
		}
		id = rest[0]
		if !uuidRe.MatchString(id) {
			return fmt.Errorf("%q is not an id (a UUID such as 3f2b8c1e-...); see schedctl list", id)
		}
	}

	conn, closeFn, err := dial(strings.TrimPrefix(strings.TrimPrefix(*addr, "http://"), "grpc://"))
	if err != nil {
		return fmt.Errorf("%s: %w", *addr, err)
	}
	defer closeFn()
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	if *user != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "x-user-id", *user)
	}
	cl := apiv1.NewScheduledRunServiceClient(conn)

	switch cmd {
	case "list":
		runs, err := listAll(ctx, cl)
		if err != nil {
			return explain(*addr, err)
		}
		printRuns(out, runs)
		return nil
	case "create":
		return explain(*addr, create(ctx, cl, out, c))
	default:
		return explain(*addr, remove(ctx, cl, out, id))
	}
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type createArgs struct {
	agent      *apiv1.ResourceReference
	name       string
	schedule   string
	tz         string
	prompt     string
	runTimeout time.Duration
	paused     bool
	requestID  string
	hasTimeout bool
}

func parseCreate(args []string) (*createArgs, error) {
	f := flag.NewFlagSet("create", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	agent := f.String("agent", "", "")
	name := f.String("name", "", "")
	schedule := f.String("schedule", "", "")
	tz := f.String("tz", "", "")
	prompt := f.String("prompt", "", "")
	runTimeout := f.Duration("run-timeout", 0, "")
	paused := f.Bool("paused", false, "")
	reqID := f.String("request-id", "", "")
	if err := f.Parse(args); err != nil {
		return nil, fmt.Errorf("create: %w", err)
	}
	if f.NArg() != 0 {
		return nil, fmt.Errorf("create: unexpected argument %q (quote the schedule and the prompt)", f.Arg(0))
	}
	if *agent == "" || *schedule == "" || strings.TrimSpace(*prompt) == "" {
		return nil, fmt.Errorf("create needs --agent, --schedule and --prompt")
	}
	ns, n := defaultNamespace, *agent
	if i := strings.Index(*agent, "/"); i >= 0 {
		ns, n = (*agent)[:i], (*agent)[i+1:]
	}
	if ns == "" || n == "" {
		return nil, fmt.Errorf("--agent %q must be name or namespace/name", *agent)
	}
	if *runTimeout < 0 {
		return nil, fmt.Errorf("--run-timeout must not be negative")
	}
	a := &createArgs{
		agent: &apiv1.ResourceReference{Namespace: ns, Name: n}, name: *name, schedule: *schedule, tz: *tz,
		prompt: *prompt, runTimeout: *runTimeout, paused: *paused, requestID: *reqID,
		hasTimeout: *runTimeout > 0,
	}
	if a.requestID == "" {
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
		a.requestID = "schedctl-" + hex.EncodeToString(b)
	}
	return a, nil
}

func create(ctx context.Context, cl apiv1.ScheduledRunServiceClient, out io.Writer, a *createArgs) error {
	cfg := &apiv1.ScheduledRunConfig{Name: a.name, Schedule: a.schedule, TimeZone: a.tz, Prompt: a.prompt, Paused: a.paused}
	if a.hasTimeout {
		cfg.ExecutionTimeout = durationpb.New(a.runTimeout)
	}
	resp, err := cl.CreateScheduledRun(ctx, &apiv1.CreateScheduledRunRequest{Agent: a.agent, RequestId: a.requestID, Config: cfg})
	if err != nil {
		return err
	}
	got := resp.GetScheduledRun()
	if got.GetId() == "" {
		return fmt.Errorf("the server answered without a scheduled run: nothing is confirmed, nothing was printed as done")
	}
	runs, err := listAll(ctx, cl)
	if err != nil {
		return fmt.Errorf("created %s but could not list to confirm: %w", got.GetId(), err)
	}
	seen := find(runs, got.GetId())
	if seen == nil {
		return fmt.Errorf("the server answered with id %s but the list does not show it: not confirmed", got.GetId())
	}
	if seen.GetAgent().GetNamespace() != a.agent.Namespace || seen.GetAgent().GetName() != a.agent.Name {
		return fmt.Errorf("the list shows %s for another Agent (%s/%s): not confirmed", got.GetId(), seen.GetAgent().GetNamespace(), seen.GetAgent().GetName())
	}
	fmt.Fprintf(out, "created %s\n", seen.GetId())
	printRuns(out, []*apiv1.ScheduledRun{seen})
	return nil
}

func remove(ctx context.Context, cl apiv1.ScheduledRunServiceClient, out io.Writer, id string) error {
	resp, err := cl.DeleteScheduledRun(ctx, &apiv1.DeleteScheduledRunRequest{ScheduledRunId: id})
	if err != nil {
		return err
	}
	got := resp.GetScheduledRun()
	if got.GetId() != id {
		return fmt.Errorf("the server answered for %q, not for %s: not confirmed", got.GetId(), id)
	}
	if got.GetDeletedAt() == nil {
		return fmt.Errorf("the server did not mark %s as deleted: not confirmed", id)
	}
	runs, err := listAll(ctx, cl)
	if err != nil {
		return fmt.Errorf("deleted %s but could not list to confirm: %w", id, err)
	}
	if find(runs, id) != nil {
		return fmt.Errorf("%s is still in the list after delete: not confirmed", id)
	}
	fmt.Fprintf(out, "deleted %s\n", id)
	return nil
}

// listAll follows the page tokens until the server has no more.
func listAll(ctx context.Context, cl apiv1.ScheduledRunServiceClient) ([]*apiv1.ScheduledRun, error) {
	var all []*apiv1.ScheduledRun
	token := ""
	for page := 0; page < 1000; page++ {
		resp, err := cl.ListScheduledRuns(ctx, &apiv1.ListScheduledRunsRequest{Page: &apiv1.PageRequest{Limit: 100, PageToken: token}})
		if err != nil {
			return nil, err
		}
		if resp == nil {
			return nil, fmt.Errorf("the server answered with nothing")
		}
		all = append(all, resp.GetScheduledRuns()...)
		token = resp.GetPage().GetNextPageToken()
		if token == "" {
			return all, nil
		}
	}
	return nil, fmt.Errorf("the list does not end after 1000 pages")
}

func find(runs []*apiv1.ScheduledRun, id string) *apiv1.ScheduledRun {
	for _, r := range runs {
		if r.GetId() == id {
			return r
		}
	}
	return nil
}

func printRuns(out io.Writer, runs []*apiv1.ScheduledRun) {
	if len(runs) == 0 {
		fmt.Fprintln(out, "no scheduled runs")
		return
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tAGENT\tSCHEDULE\tTIME ZONE\tPAUSED\tNEXT RUN\tNAME")
	for _, r := range runs {
		next := "-"
		if t := r.GetNextExecutionTime(); t != nil {
			next = t.AsTime().Format(time.RFC3339)
		}
		fmt.Fprintf(w, "%s\t%s/%s\t%s\t%s\t%t\t%s\t%s\n", r.GetId(), r.GetAgent().GetNamespace(), r.GetAgent().GetName(),
			r.GetConfig().GetSchedule(), r.GetConfig().GetTimeZone(), r.GetConfig().GetPaused(), next, r.GetConfig().GetName())
	}
	_ = w.Flush()
}

// explain turns a gRPC status into a plain sentence and says what to check when the address is wrong.
func explain(addr string, err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return err
	}
	switch st.Code() {
	case codes.Unavailable:
		return fmt.Errorf("cannot reach %s (%s): is the port-forward running? kubectl -n kagent port-forward svc/kagent-controller 8083:8083", addr, st.Message())
	case codes.Unimplemented:
		return fmt.Errorf("%s does not serve ScheduledRunService (%s): it must be the kagent controller port, kagent v1.1.1 or newer", addr, st.Message())
	case codes.Unauthenticated, codes.PermissionDenied:
		return fmt.Errorf("the controller refused the call (%s): %s; try --user", st.Code(), st.Message())
	}
	return fmt.Errorf("%s: %s", st.Code(), st.Message())
}
