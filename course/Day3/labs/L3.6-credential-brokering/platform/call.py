# L3.6: what the workbench sends, and what comes back. It always sends "Authorization: Bearer placeholder".
#   kagent sandbox exec <id> -- python -c "$(cat call.py)" publish      the token-checking service
#   kagent sandbox exec <id> -- python -c "$(cat call.py)" echo         the service that shows the header it got
import base64, json, sys, urllib.request, urllib.error
what = sys.argv[1]
if what == "publish":
    req = urllib.request.Request("http://publish.l36.svc.cluster.local:8080/mcp", method="POST",
        data=json.dumps({"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"actor","version":"0"}}}).encode(),
        headers={"Authorization": "Bearer placeholder", "content-type": "application/json", "accept": "application/json, text/event-stream"})
else:
    req = urllib.request.Request("http://echo.l36.svc.cluster.local:8080/", headers={"Authorization": "Bearer placeholder"})
try:
    r = urllib.request.urlopen(req, timeout=15)
    body = r.read().decode()
    if what == "publish":
        print("publish: HTTP", r.status)
    else:
        auth = json.loads(body).get("authorization", "")
        tok = auth.split(" ", 1)[-1]
        if tok.count(".") == 2:
            p = tok.split(".")[1]; p += "=" * (-len(p) % 4)
            c = json.loads(base64.urlsafe_b64decode(p))
            print("echo saw a JWT:", json.dumps({k: c.get(k) for k in ("iss", "sub", "aud")}), "lifetime", c.get("exp", 0) - c.get("iat", 0), "s")
        else:
            print("echo saw:", auth)
except urllib.error.HTTPError as e:
    print(what + ": HTTP", e.code, e.read()[:80].decode(errors="replace").strip())
except Exception as e:
    print(what + ": no answer:", type(e).__name__, str(e)[:100])
