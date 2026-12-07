#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L4.4 steps 1-2: export two installation recipes with `kagent install --dry-run --output-dir` and diff them.
# Facts (docs/installation.md at v1.0.1): dry-run needs helm and chart access, NOT kubectl, a kubeconfig or an API key
# value; the output dir must not exist; the export contains install.sh, README.md and values/<release>.yaml per release;
# it is an installation RECIPE, not a diff against the live cluster; chart defaults are not included.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"; cd "$here"
rm -rf export-before export-after                          # the CLI refuses an existing directory

kagent --config cli-config.yaml       install --dry-run --output-dir export-before
kagent --config cli-config-after.yaml install --dry-run --output-dir export-after

echo "== files in the export";  ls -R export-before | head -20
echo "== diff of the recipes (expect only the telemetry keys in values/kagent.yaml)"
diff -ru export-before export-after || true
echo "== secrets check: the model key must appear only as an env reference"
grep -rn -i "sk-\|api[_-]key" export-before | head || true
