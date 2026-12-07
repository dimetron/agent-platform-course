# L1.0 — Learner environment and tools

**Status: `check-tools.sh` ran on 2026-12-06 (macOS arm64, Local deploy); the Codespace path is UNTESTED.** The full list with install commands: [PREREQUISITES](../../PREREQUISITES.md). Pins: kagent `v1.0.1` / fork `v1.0.1` / agentgateway `v1.8.1`; kind `v0.33.0` + node `v1.37.0`. Ukrainian: [README.uk.md](README.uk.md).

> **Role changed.** This lab used to be "install tools on a laptop". It is now "get a **Learner environment** that can run the whole Platform": a **Codespace** (prebuilt dev container) or a **Local deploy** (your machine). Both reach the Platform on localhost only (ADR-0003). **Not built yet:** the dev container. The lock file is `course/platform/platform-lock.json`, and `check-tools.sh` was updated on 2026-12-06 for the Production install.

## Goal
One Learner environment where Docker works and every tool is at the pinned version, checked by one read-only script.

## Steps
1. Choose:
   - **Codespace:** open the Platform repo (made from the course template, `[UNVERIFIED]`: does not exist) in a Codespace so the prebuild starts. Tools and pulled images come from the dev container (`[UNVERIFIED]`: does not exist). The machine size is decided only after a recorded dry run (ADR-0003).
   - **Local deploy:** install the tools listed in [PREREQUISITES](../../PREREQUISITES.md).
2. Check:
   ```bash
   ./check-tools.sh
   ```
   The script lists what the Production install needs (docker, kind, kubectl, git, jq, curl), what the labs need (go, kubectl-ate, kagent at `1.0.1`) and what is optional (task, helm). It also says whether port 8080 is free. It installs nothing. The same check: `task tools` from `course/platform`.
3. Confirm Docker is running: `docker info | head -n 5` (in a Codespace, docker-in-docker, ADR-0003).

## Expected output (observed 2026-12-06, versions shortened)
```
--- needed by the Production install ---
docker   ok   Docker version ...
kind     ok   kind v0.33.0 go...
kubectl  ok   Client Version: v1.37.x   # v1.35.x only on the fallback
git      ok   git version ...
jq       ok   jq-1.8.x
curl     ok   curl 8.x
--- needed for the labs ---
go          ok   go version go1.27.x
kubectl-ate ok   /Users/<you>/.local/bin/kubectl-ate
kagent      ok   {..."kagent_version":"1.0.1"}
--- optional ---
task        ok   3.54.0
helm        ok   v3.18.x or newer
port     8080 on 127.0.0.1 is free
```
`kagent` must print `1.0.1`: an older CLI on the path (the test host had `0.7.2`) cannot talk to this Platform, and the script then prints `WRONG VERSION` and exits non-zero. `go` is required: the agents of this course are written in Go with ADK. `helm` is only for the Simple install (L1.2).

## Checkpoint
Paste the output of `./check-tools.sh` with no `MISSING` and no `WRONG VERSION` line (or the dev container's equivalent, `[UNVERIFIED]`).

## Troubleshooting
| Symptom | Cause / fix |
|---|---|
| Codespace is slow to start | The prebuild may not be ready; images then pull at start, which breaks the 20–30 minute install budget (ADR-0001). Instructor decision |
| `kagent: command not found` | Only needed for the Simple install and as a client. `get-kagent` installs to `/usr/local/bin` (`KAGENT_INSTALL_DIR`) and may use sudo |
| `get-kagent` installs a different version | It takes `--version`; always pass `--version v1.0.1` |
| Docker daemon not running | Start Docker Desktop / `systemctl start docker` |
| Cannot reach the Platform from a phone or other device | Expected: localhost only. That is the Tailscale Add-on, not Day 1 |

## Evidence
| Item | Status |
|---|---|
| Two Learner environments, localhost only, Tailscale is an Add-on | documented (ADR-0003) |
| Target kind `v0.33.0` + node `v1.37.0`; fallback `v0.31.0` + `v1.35.0` | documented (ADR-0008 amendment) |
| `get-kagent` accepts `--version` | observed (kagent v1.0.1 `scripts/get-kagent`) |
| helm `v3.18.x`, kubectl `v1.37.x` patch versions | [UNVERIFIED] |
| Dev container, prebuild | do not exist |
| Lock file | `course/platform/platform-lock.json` (chart versions and digests; no image digests yet) |
| `check-tools.sh` | run on 2026-12-06, macOS arm64; it reported the host's kagent CLI `0.7.2` as `WRONG VERSION`, as intended; helm `v4.3.2` was on the host and is not used by the Production install |
