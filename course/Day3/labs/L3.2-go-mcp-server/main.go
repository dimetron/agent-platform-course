// UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
//
// Minimal MCP server for Day 3 lab L3.2.
//   - Official MCP Go SDK github.com/modelcontextprotocol/go-sdk v1.8.0 (the version kagent v1.0.1 links in go/go.mod).
//   - Streamable HTTP at /mcp (stateless), plus /healthz.
//   - Bearer-token authentication on /mcp: the token comes from MCP_AUTH_TOKEN (env, from a Secret). Never hard-code it.
//   - Three tools: echo, get-sum, purge-cache. Per-tool authorization is NOT done here: it is the gateway's job
//     (lab L3.3, CEL rules on mcp.tool.name and JWT claims). The server only checks "is this the trusted caller".
package main

import (
	"context"
	"crypto/subtle"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type echoIn struct {
	Text string `json:"text" jsonschema:"text to echo back"`
}
type echoOut struct {
	Text string `json:"text"`
}

type sumIn struct {
	A float64 `json:"a" jsonschema:"first number"`
	B float64 `json:"b" jsonschema:"second number"`
}
type sumOut struct {
	Sum float64 `json:"sum"`
}

type purgeIn struct {
	Scope string `json:"scope" jsonschema:"cache scope to purge, for example 'reports'"`
}
type purgeOut struct {
	Purged string `json:"purged"`
}

func newServer() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "course-tools", Version: "0.1.0"}, nil)

	mcp.AddTool(s, &mcp.Tool{Name: "echo", Description: "Return the given text unchanged."},
		func(ctx context.Context, req *mcp.CallToolRequest, in echoIn) (*mcp.CallToolResult, echoOut, error) {
			return nil, echoOut{Text: in.Text}, nil
		})

	mcp.AddTool(s, &mcp.Tool{Name: "get-sum", Description: "Add two numbers."},
		func(ctx context.Context, req *mcp.CallToolRequest, in sumIn) (*mcp.CallToolResult, sumOut, error) {
			return nil, sumOut{Sum: in.A + in.B}, nil
		})

	// A "dangerous" tool, simulated: it changes nothing. The point of the lab is who may CALL it.
	mcp.AddTool(s, &mcp.Tool{Name: "purge-cache", Description: "Purge a cache scope (simulated, no side effects)."},
		func(ctx context.Context, req *mcp.CallToolRequest, in purgeIn) (*mcp.CallToolResult, purgeOut, error) {
			return nil, purgeOut{Purged: in.Scope}, nil
		})
	return s
}

// bearer rejects requests whose Authorization header is not "Bearer <token>" (constant-time compare).
func bearer(token string, next http.Handler) http.Handler {
	want := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := []byte(strings.TrimSpace(r.Header.Get("Authorization")))
		if subtle.ConstantTimeCompare(got, want) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="course-tools"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	token := os.Getenv("MCP_AUTH_TOKEN")
	if len(token) < 16 {
		log.Fatal("MCP_AUTH_TOKEN must be set (at least 16 characters); load it from a Kubernetes Secret")
	}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	server := newServer()
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true})

	mux := http.NewServeMux()
	mux.Handle("/mcp", bearer(token, mcpHandler))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("course-tools MCP server on %s (POST /mcp, Streamable HTTP, stateless)", addr)
	log.Fatal(srv.ListenAndServe())
}
