// UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
// Created for the Day 1 lab; the original demo (demos/day1/adk-go/hello-via-gateway) has no go.mod.
// Run "go mod tidy" once to fill in go.sum and the indirect requirements (needs network).
// Build check: go build + go vet passed in a scratch module on 2026-11-15 with Go 1.27.4 (compile only; never run).
module example.com/day1/hello-via-gateway

go 1.26.6

require google.golang.org/adk/v2 v2.5.0
