// kagent v1.0.1 / agentgateway v1.8.1. First written 2026-11-15; run through the Platform's gateway on 2026-12-14.
//
// Short A2A client for Day 3 lab L3.5. It talks to ONE endpoint (the gateway) with the CLIENT'S OWN bearer token.
// It never talks to the Actor/pod and never uses a control-plane credential.
//
// SDK: github.com/a2aproject/a2a-go/v2 v2.7.0 (the version kagent v1.0.1 links; the e2e tests there use the same
// NewFromEndpoints / SendMessage calls). The SDK sets the A2A-Version: 1.0 header itself (kagent docs, a2a-transports.md).
//
// Env:
//
//	A2A_URL    JSON-RPC endpoint, for example https://<gateway-host>/agents/kagent/assistant
//	A2A_TOKEN  access token issued to this client (Keycloak, lab L3.3). Never log it.
//	A2A_TEXT   optional message text (default: "What is 2+2?")
//	A2A_CONTEXT_ID optional: continue an existing Session (contextId)
//	A2A_VKEY   optional: a virtual key of the Platform's gateway, sent as x-api-key. Never log it.
//	A2A_STREAM optional: any value sends the message with SendStreamingMessage and prints each event's type
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2aclient"
)

// bearerTransport adds the client's token to every request, including retries made by the SDK.
type bearerTransport struct {
	token string
	vkey  string
	next  http.RoundTripper
}

func (b bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	if b.vkey != "" {
		r.Header.Set("x-api-key", b.vkey)
	}
	return b.next.RoundTrip(r)
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("set %s", k)
	}
	return v
}

func main() {
	url := mustEnv("A2A_URL")
	token := mustEnv("A2A_TOKEN")
	text := os.Getenv("A2A_TEXT")
	if text == "" {
		text = "What is 2+2?"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	httpClient := &http.Client{Transport: bearerTransport{token: token, vkey: os.Getenv("A2A_VKEY"), next: http.DefaultTransport}}
	client, err := a2aclient.NewFromEndpoints(ctx,
		[]*a2a.AgentInterface{a2a.NewAgentInterface(url, a2a.TransportProtocolJSONRPC)},
		a2aclient.WithJSONRPCTransport(httpClient))
	if err != nil {
		log.Fatalf("client: %v", err)
	}
	defer client.Destroy()

	msg := a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart(text))
	msg.ContextID = os.Getenv("A2A_CONTEXT_ID") // empty: the gateway creates a new Session

	if os.Getenv("A2A_STREAM") != "" {
		n := 0
		for ev, err := range client.SendStreamingMessage(ctx, &a2a.SendMessageRequest{Message: msg}) {
			if err != nil {
				log.Fatalf("stream: %v", err)
			}
			n++
			fmt.Printf("event %d: %T\n", n, ev)
		}
		fmt.Printf("stream ended after %d events\n", n)
		return
	}

	res, err := client.SendMessage(ctx, &a2a.SendMessageRequest{Message: msg})
	if err != nil {
		// A 401/403 here means the gateway or kagent rejected OUR token: that is the point of the lab.
		log.Fatalf("send: %v", err)
	}

	switch r := res.(type) {
	case *a2a.Task:
		fmt.Printf("task=%s context=%s state=%s\n", r.ID, r.ContextID, r.Status.State)
		var out []string
		if r.Status.Message != nil {
			for _, p := range r.Status.Message.Parts {
				out = append(out, p.Text())
			}
		}
		for _, art := range r.Artifacts {
			for _, p := range art.Parts {
				out = append(out, p.Text())
			}
		}
		fmt.Println(strings.Join(out, "\n"))
	case *a2a.Message:
		for _, p := range r.Parts {
			fmt.Println(p.Text())
		}
	default:
		fmt.Printf("unexpected result type %T\n", res)
	}
}
