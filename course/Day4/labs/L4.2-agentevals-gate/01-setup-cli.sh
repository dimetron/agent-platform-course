#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L4.2 step 1: install the agentevals CLI in a throwaway venv. PyPI agentevals-cli 0.13.0 exists (checked 2026-11-15);
# requires Python >= 3.11 (pyproject at tag v0.13.0). The CLI works offline; no server needed for `run`.
set -euo pipefail
python3 -m venv .venv-evals
.venv-evals/bin/pip install --quiet "agentevals-cli==0.13.0"
.venv-evals/bin/agentevals --version
.venv-evals/bin/agentevals run --help | head -20
