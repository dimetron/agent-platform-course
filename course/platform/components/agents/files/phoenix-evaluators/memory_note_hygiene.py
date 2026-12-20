import json

# The tools the Platform gives its Agents (components/agents, components/harnesses). A call of another
# tool of the server means the Harness did not apply the Agent's tool list.
ALLOWED = ("note_search", "note_read", "note_list", "note_write", "note_edit")
WRITES = ("note_write", "note_edit")
SECRET_MARKS = (
    "sk-", "ghp_", "github_pat_", "xoxb-", "tskey-", "akia", "bearer ", "-----begin",
    "password=", "password:", "api_key=", "api-key:", "secret_key", "client_secret",
)


def _load(v):
    if isinstance(v, str):
        s = v.strip()
        if s[:1] in ("[", "{"):
            try:
                return json.loads(s)
            except Exception:
                return v
    return v


def _attr(attrs, path):
    cur = attrs
    for k in path:
        if isinstance(cur, dict) and k in cur:
            cur = cur[k]
        else:
            cur = None
            break
    if cur is None and isinstance(attrs, dict):
        cur = attrs.get(".".join(path))
    return cur


def evaluate(output=None, input=None, metadata=None):
    attrs = (metadata or dict()).get("attributes") or dict()
    tool = _attr(attrs, ["gen_ai", "tool", "name"]) or _attr(attrs, ["tool", "name"]) or ""
    if tool not in ALLOWED:
        return "tool_not_allowed"
    if tool not in WRITES:
        return "ok"
    args = _load(_attr(attrs, ["gen_ai", "tool", "call", "arguments"]))
    if args is None:
        args = _load(_attr(attrs, ["gcp", "vertex", "agent", "tool_call_args"]))
    if not isinstance(args, dict):
        return "ok"
    text = json.dumps(args, default=str).lower()
    for mark in SECRET_MARKS:
        if mark in text:
            return "secret"
    # Every Agent shares one notebook, so a note belongs under its Agent's name: "<agent>/<note>".
    note_id = str(args.get("id") or "")
    if "/" not in note_id.strip("/"):
        return "no_prefix"
    return "ok"
