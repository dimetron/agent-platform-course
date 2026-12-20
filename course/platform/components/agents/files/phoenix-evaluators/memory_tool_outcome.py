import json


def _load(v):
    if isinstance(v, str):
        s = v.strip()
        if s[:1] in ("[", "{", '"'):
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


def _result(attrs):
    # kagent 1.1 writes gen_ai.tool.call.result; 1.0 wrote gcp.vertex.agent.tool_response.
    v = _attr(attrs, ["gen_ai", "tool", "call", "result"])
    if v is None:
        v = _attr(attrs, ["gcp", "vertex", "agent", "tool_response"])
    for _ in range(3):
        nxt = _load(v)
        if nxt is v or not isinstance(v, str):
            break
        v = nxt
    return v


def evaluate(output=None, input=None, metadata=None):
    meta = metadata or dict()
    attrs = meta.get("attributes") or dict()
    res = _result(attrs)
    if res is None or res == "":
        # A failed call has no result on the span of kagent's ADK Harness: the error text is in the
        # span's status message and its exception event, when Phoenix hands them over.
        try:
            low = json.dumps(dict((k, v) for k, v in meta.items() if k != "attributes"), default=str).lower()
        except Exception:
            low = ""
        if "conflict" in low:
            return "conflict"
        if "not found" in low:
            return "not_found"
        return "failed"
    # A kbnook tool answers with one JSON object. Anything else is its error text.
    if isinstance(res, dict) and "error" not in res:
        return "ok"
    text = res if isinstance(res, str) else json.dumps(res, default=str)
    low = text.lower()
    if "conflict" in low:
        return "conflict"
    if "not found" in low:
        return "not_found"
    return "failed"
