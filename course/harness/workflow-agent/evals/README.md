# Evals for a workflow Agent: `wfeval`

> Українською: [README.uk.md](README.uk.md). The run and its limits: [RESULTS.md](RESULTS.md).

A small Go program (standard library only) that evaluates a declarative workflow Agent on the Platform and a record of one hour of hill climbing with it on `writer-critics`.

| File | What it is |
|---|---|
| `cases.jsonl` | the eval set: 20 cases, each an input and what a correct answer must have |
| `grade.go` | the deterministic graders and the split into tuning and held-out cases |
| `main.go` | `apply` (a throwaway Agent from a document), `run`, `regrade`, `show` (one line for each stored evaluation), `delete` |
| `results/` | every evaluation of the run, as JSON |
| `RESULTS.md` | the rules written before the climb, each round and its decision, the result, what it does not show |

```sh
go vet ./... && go test ./...
go build -o wfeval .
./wfeval apply -name zz-opt-try -doc ../../../platform/components/agents/workflows/writer-critics.yaml
./wfeval run -agent zz-opt-try -set tune -repeat 3 -parallel 4 -label try -out results/try-tune.json
./wfeval run -agent zz-opt-try -set heldout -repeat 3 -parallel 4 -label try -out results/try-heldout.json
./wfeval delete -name zz-opt-try
```

It needs `kubectl` with the context `kind-platform`, the `kagent` CLI and Phoenix at `http://phoenix.localhost:8080` (the trajectory and the tokens are read from the trace). `apply` refuses a name that does not start with `zz-`, so it cannot overwrite an Agent of the Platform. For the held-out set the program prints and stores the score only.
