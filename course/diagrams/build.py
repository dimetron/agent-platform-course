#!/usr/bin/env python3
"""Build course sketch diagrams: DayN/diagrams/<name>.yaml -> DayN/diagrams/<name>.html.

Engine: .claude/skills/sketch-diagram-animation/tool/lib/engine.js (unchanged).
Theme: course/design-system/diagram-theme.json (kagent.dev look), merged under each spec.
Run via course/diagrams/build.sh (supplies PyYAML through uv).
"""
import json, pathlib, sys, yaml

here = pathlib.Path(__file__).resolve().parent
course = here.parent
tool = course.parent / ".claude/skills/sketch-diagram-animation/tool/lib"
theme = json.loads((course / "design-system/diagram-theme.json").read_text())
tpl = (here / "template.html").read_text()
engine = (tool / "mascot.js").read_text() + "\n" + (tool / "engine.js").read_text()
player = (here / "shapes.js").read_text() + "\n" + (here / "icons.js").read_text() + "\n" + (here / "energy.js").read_text() + "\n" + (here / "player.js").read_text()

def icon_body(name: str) -> str:
    """Inner markup of course/diagrams/icons/<name>.svg (generic line icons, 24x24, stroke only)."""
    svg = (here / "icons" / f"{name}.svg").read_text()
    return svg[svg.index(">") + 1 : svg.rindex("</svg>")]

# Agent-graph style: a node `kind` sets the shape, colour and icon of a workflow node, so every graph
# in the course draws a router, a join or a human step the same way. A spec key wins over the default.
# See .claude/skills/course-agent-graph-diagrams/SKILL.md.
KINDS = {
    # events (BPMN): a ring
    "start":    {"shape": "circle", "role": "ink", "size": 13},
    "end":      {"shape": "circle", "role": "ink", "thick": True, "size": 13},
    # blocks that run code (one ADK node each): a hexagon, told apart by icon, line and marker
    "function": {"shape": "hex", "role": "ink", "icon": "fn"},                               # NewFunctionNode / NewEmittingFunctionNode
    "agent":    {"shape": "hex", "role": "product", "icon": "agent", "double": True},        # NewAgentNode
    "tool":     {"shape": "hex", "role": "egress", "icon": "tools"},                         # NewToolNode
    "worker":   {"shape": "hex", "role": "success", "icon": "fn", "marker": "mi"},           # NewParallelWorker: once per item
    "dynamic":  {"shape": "hex", "role": "ingress", "icon": "dynamic"},                      # NewDynamicNode: decides at run time
    "workflow": {"shape": "hex", "role": "product", "icon": "fn", "marker": "sub"},          # NewWorkflowNode: a nested graph
    "human":    {"shape": "hex", "role": "amber", "icon": "user", "dash": True, "marker": "pause"},  # RequestInput + ErrNodeInterrupted
    # gateways (BPMN): a diamond. Control flow, drawn where the edges split or meet.
    "route":    {"shape": "diamond", "role": "ingress", "glyph": "x"},                       # routed edges: exactly one is taken
    "fanout":   {"shape": "diamond", "role": "success", "glyph": "plus"},                    # unconditional edges: all are taken
    "join":     {"shape": "diamond", "role": "success", "glyph": "plus", "double": True},    # NewJoinNode: waits for all
}
GATEWAYS = ("route", "fanout", "join")

# Live states: `kind: state` draws a node as an energy block (shapes.js). Its shape and motion come from the
# state's name (the node's `state:` key, else its label), matched against `states` in diagram-theme.json: a
# state something rests in is a cut-corner panel, a state it passes through is a hexagon, and the motion and
# its speed say what the state is doing. See .claude/skills/course-slide-diagrams/references/live-states.md.
def live_state(n: dict):
    name = str(n.get("state") or n.get("label", "")).lower()
    for row in theme["states"]:
        if re.search(row["match"], name):
            n.setdefault("shape", row["shape"])
            n["live"] = {**{k: row[k] for k in ("motion", "period", "level")}, **(n.get("live") or {})}
            return
    raise SystemExit(f'state "{name}" matches no row of "states" in design-system/diagram-theme.json: add one')

# Standard blocks: a component gets the same icon on every diagram, chosen by its label. First match wins.
# A spec opts out with `icon: none`; an explicit `icon:` wins. Containers, bars and numbered rows get none.
import re
STANDARD_ICONS = [
    (r"router", "split"), (r"headroom", "compress"), (r"harness", "harness"), (r"template", "template"), (r"\bmcp\b", "mcp"),
    (r"golden tag|\btag\b", "tag"), (r"session", "session"), (r"actor", "box"), (r"^agent\b|agent runtime", "agent"),
    (r"keycloak|idp\b|credential|secret", "key"), (r"gateway|egress gw|\bpep\b", "gateway"),
    (r"langfuse|collector|trace", "trace"), (r"model|llm", "model"), (r"postgres|s3 store|snapshot store", "db"),
    (r"worker", "server"), (r"runner", "server"), (r"platform repo|lock file|github|revision", "git"), (r"argocd", "sync"),
    (r"^user\b|^you\b|client", "user"), (r"policy|pdp\b", "shield"), (r"tools?\b", "tools"),
]

def standard_icon(n: dict):
    if "icon" in n or n.get("kind") or n.get("labelPos") == "top" or n.get("style") == "bar" or n.get("h", 0) < 50:
        return
    label = str(n.get("label", "")).lower()
    if not label or re.match(r"^\d+ ·", label):
        return
    for pat, icon in STANDARD_ICONS:
        if re.search(pat, label):
            n["icon"] = icon
            return

# Light-line routing: every edge runs horizontally or vertically and turns through a rounded corner, like a
# light cycle, and its turns sit on the page's dot grid. Edges never share a run: a fan of edges gets one lane each. Where two edges must cross, the horizontal one hops over the vertical one. An edge whose ends are not in line gets an elbow; an edge with its own `via` keeps its route
# and has its corners rounded. Opt out per edge with `route: straight`, or per spec with `routing: free`.
# The side and anchor rules below mirror the engine's (engine.js buildEdge), which stays unchanged.
def _anchor(n, side, off=0):
    if side == "l": return [n["x"], n["y"] + n["h"] / 2 + off]
    if side == "r": return [n["x"] + n["w"], n["y"] + n["h"] / 2 + off]
    if side == "t": return [n["x"] + n["w"] / 2 + off, n["y"]]
    return [n["x"] + n["w"] / 2 + off, n["y"] + n["h"]]

def _snap(v):
    """Nearest dot of the page's dot grid (dots every 24 px, starting at 12)."""
    return round((v - 12) / 24) * 24 + 12

def _round(pts, radius=18):
    out = [pts[0]]
    for i in range(1, len(pts) - 1):
        (px, py), (cx, cy), (nx, ny) = pts[i - 1], pts[i], pts[i + 1]
        l1, l2 = ((px - cx) ** 2 + (py - cy) ** 2) ** 0.5, ((nx - cx) ** 2 + (ny - cy) ** 2) ** 0.5
        r = min(radius, l1 / 2, l2 / 2)
        if r < 3:
            out.append([cx, cy]); continue
        a = [cx + (px - cx) / l1 * r, cy + (py - cy) / l1 * r]
        b = [cx + (nx - cx) / l2 * r, cy + (ny - cy) / l2 * r]
        for t in (0, 0.25, 0.5, 0.75, 1):  # a quadratic curve from a to b, bending at the corner
            out.append([round((1 - t) ** 2 * a[0] + 2 * t * (1 - t) * cx + t * t * b[0], 1),
                        round((1 - t) ** 2 * a[1] + 2 * t * (1 - t) * cy + t * t * b[1], 1)])
    return out + [pts[-1]]

def route_edges(spec: dict):
    if spec.get("routing") == "free":
        return []
    nodes = {n["id"]: n for n in spec.get("nodes", []) if "id" in n}
    skel = {}     # id(edge) -> its right-angled path before corners are rounded: [p0, turn..., p1]
    pending = []  # elbows with a free turn line: (edge, p0, p1, axis); placed together so no two share a run
    for e in spec.get("edges", []):
        A, B = nodes.get(e.get("from")), nodes.get(e.get("to"))
        if not A or not B or e.get("route") == "straight":
            continue
        fs, ts = e.get("fromSide"), e.get("toSide")
        if not fs or not ts:
            dx = (B["x"] + B["w"] / 2) - (A["x"] + A["w"] / 2)
            dy = (B["y"] + B["h"] / 2) - (A["y"] + A["h"] / 2)
            if abs(dx) > abs(dy):
                fs, ts = fs or ("r" if dx > 0 else "l"), ts or ("l" if dx > 0 else "r")
            else:
                fs, ts = fs or ("b" if dy > 0 else "t"), ts or ("t" if dy > 0 else "b")
        p0, p1 = _anchor(A, fs, e.get("fromOffset", 0)), _anchor(B, ts, e.get("toOffset", 0))
        via = e.get("via")
        if via is None:
            h0, h1 = fs in "lr", ts in "lr"
            if fs == ts:
                continue
            # A direct path wins over a turn: when the two boxes face each other (their sides overlap),
            # the edge is one straight line. It keeps the author's anchor if that lands on the other box,
            # else it runs through the middle of the overlap.
            m = 12
            if h0 and h1:
                lo, hi = max(A["y"], B["y"]) + m, min(A["y"] + A["h"], B["y"] + B["h"]) - m
                if lo <= hi and abs(p0[1] - p1[1]) >= 1:
                    y = p0[1] if lo <= p0[1] <= hi else p1[1] if lo <= p1[1] <= hi else (lo + hi) / 2
                    e["fromOffset"], e["toOffset"] = y - (A["y"] + A["h"] / 2), y - (B["y"] + B["h"] / 2)
                    e["fromSide"], e["toSide"] = fs, ts
                    skel[id(e)] = (e, [[p0[0], y], [p1[0], y]])
                    continue
                if abs(p0[1] - p1[1]) < 6:
                    e["fromSide"], e["toSide"] = fs, ts
                    skel[id(e)] = (e, [p0, p1]); continue
                e["fromSide"], e["toSide"] = fs, ts
                pending.append((e, p0, p1, "x"))  # turns along a column of grid dots
                continue
            elif not h0 and not h1:
                lo, hi = max(A["x"], B["x"]) + m, min(A["x"] + A["w"], B["x"] + B["w"]) - m
                if lo <= hi and abs(p0[0] - p1[0]) >= 1:
                    x = p0[0] if lo <= p0[0] <= hi else p1[0] if lo <= p1[0] <= hi else (lo + hi) / 2
                    e["fromOffset"], e["toOffset"] = x - (A["x"] + A["w"] / 2), x - (B["x"] + B["w"] / 2)
                    e["fromSide"], e["toSide"] = fs, ts
                    skel[id(e)] = (e, [[x, p0[1]], [x, p1[1]]])
                    continue
                if abs(p0[0] - p1[0]) < 6:
                    e["fromSide"], e["toSide"] = fs, ts
                    skel[id(e)] = (e, [p0, p1]); continue
                e["fromSide"], e["toSide"] = fs, ts
                pending.append((e, p0, p1, "y"))  # ... or along a row of them
                continue
            elif h0:
                via = [[p1[0], p0[1]]]
            else:
                via = [[p0[0], p1[1]]]
            e["fromSide"], e["toSide"] = fs, ts
        else:
            # a hand-written route keeps its shape; each free coordinate moves to the nearest grid dot
            keep_x, keep_y = {p0[0], p1[0]}, {p0[1], p1[1]}
            via = [[x if x in keep_x else _snap(x), y if y in keep_y else _snap(y)] for x, y in via]
        skel[id(e)] = (e, [p0] + [list(v) for v in via] + [p1])

    # No shared runs: edges whose turn lines would lie on top of each other each get their own lane, one
    # grid step apart. The edge that travels farthest turns nearest the end the group shares (its common
    # source for a fan-out, its common target for a fan-in), so the lanes nest and never cross.
    def lanes(axis):
        i, j = (0, 1) if axis == "x" else (1, 0)      # i: the coordinate the lane fixes; j: the one it runs along
        items = [(e, p0, p1, _snap((p0[i] + p1[i]) / 2)) for e, p0, p1, ax in pending if ax == axis]
        groups = []
        for it in sorted(items, key=lambda t: (t[3], min(t[1][j], t[2][j]))):
            lo, hi = sorted((it[1][j], it[2][j]))
            for g in groups:
                if g["mid"] == it[3] and lo <= g["hi"] + 4 and hi >= g["lo"] - 4:
                    g["items"].append(it); g["lo"], g["hi"] = min(g["lo"], lo), max(g["hi"], hi)
                    break
            else:
                groups.append({"mid": it[3], "lo": lo, "hi": hi, "items": [it]})
        for g in groups:
            its, n = g["items"], len(g["items"])
            gap = min(abs(p1[i] - p0[i]) for _, p0, p1, _ in its)
            step = 24 if (n + 1) * 24 <= gap else max(8, gap / (n + 1))
            fan_in = len({e.get("to") for e, *_ in its}) == 1 and len({e.get("from") for e, *_ in its}) > 1
            its.sort(key=lambda t: -abs(t[2][j] - t[1][j]))      # farthest traveller first
            direction = 1 if its[0][2][i] > its[0][1][i] else -1  # which way the edges run along i
            for k, (e, p0, p1, mid) in enumerate(its):
                slot = (k - (n // 2 if step == 24 else (n - 1) / 2)) * step  # farthest gets the first lane ...
                pos = mid + (slot if not fan_in else -slot) * direction  # ... nearest the shared end
                pos = _snap(pos) if step == 24 else pos
                via = [[pos, p0[1]], [pos, p1[1]]] if axis == "x" else [[p0[0], pos], [p1[0], pos]]
                skel[id(e)] = (e, [p0] + via + [p1])
    lanes("x"); lanes("y")

    # Crossings, drawn as on an engineering drawing: where a horizontal run crosses another edge's vertical
    # run, the horizontal one hops over it in a small arc. Lines that only meet at a box do not count.
    HOP = 8
    def runs(pts, horizontal):
        for a, b in zip(pts, pts[1:]):
            if horizontal and abs(a[1] - b[1]) < 0.5 and abs(a[0] - b[0]) > 1: yield a, b
            if not horizontal and abs(a[0] - b[0]) < 0.5 and abs(a[1] - b[1]) > 1: yield a, b
    for key, (e, pts) in skel.items():
        hops = {}  # index of the run's first point -> x positions to hop at
        for idx, (a, b) in enumerate(zip(pts, pts[1:])):
            if abs(a[1] - b[1]) >= 0.5 or abs(a[0] - b[0]) <= 1:
                continue
            y, x_lo, x_hi = a[1], min(a[0], b[0]), max(a[0], b[0])
            for other, (_, opts) in skel.items():
                if other == key:
                    continue
                for c, d in runs(opts, False):
                    x, y_lo, y_hi = c[0], min(c[1], d[1]), max(c[1], d[1])
                    if x_lo + HOP * 1.6 < x < x_hi - HOP * 1.6 and y_lo + 3 < y < y_hi - 3:
                        hops.setdefault(idx, []).append(x)
        rounded = _round(pts)
        if hops:
            out = []
            for a, b in zip(rounded, rounded[1:]):
                out.append(a)
                if abs(a[1] - b[1]) < 0.5:  # a horizontal piece of the rounded path: add the hops that fall on it
                    xs = sorted({x for v in hops.values() for x in v if min(a[0], b[0]) + HOP < x < max(a[0], b[0]) - HOP and
                                 any(abs(a[1] - pts[i][1]) < 0.5 for i in hops)}, reverse=a[0] > b[0])
                    sgn = 1 if b[0] > a[0] else -1
                    for x in xs:
                        out += [[x - sgn * HOP, a[1]], [x - sgn * HOP * 0.7, a[1] - HOP * 0.7], [x, a[1] - HOP],
                                [x + sgn * HOP * 0.7, a[1] - HOP * 0.7], [x + sgn * HOP, a[1]]]
            rounded = out + [rounded[-1]]
        if len(rounded) > 2:
            e["via"] = rounded[1:-1]

    # A line must not run through a box that is not one of its ends. The build cannot move boxes, so it
    # reports each case; fix it in the spec (move a box, change a side or an offset, or write `via:`).
    problems = []
    for e, pts in skel.values():
        ends = {e.get("from"), e.get("to")}
        for n in nodes.values():
            if n["id"] in ends or n.get("labelPos") == "top" or n.get("style") == "soft":
                continue  # containers hold other boxes: lines may cross their frame
            x0, y0, x1, y1 = n["x"] + 3, n["y"] + 3, n["x"] + n["w"] - 3, n["y"] + n["h"] - 3
            for a, b in zip(pts, pts[1:]):
                if max(a[0], b[0]) > x0 and min(a[0], b[0]) < x1 and max(a[1], b[1]) > y0 and min(a[1], b[1]) < y1:
                    problems.append(f'edge {e.get("id") or e.get("from") + "->" + e.get("to")} runs through box {n["id"]}')
                    break
    return problems

# Alignment: boxes that stand side by side share a top and a bottom line; boxes stacked in a column share a
# left and a right line. Two edges that nearly line up (1 to 24 px apart) read as a mistake, so the build
# reports each near miss. Only siblings are compared: boxes in the same container, or both in none. Opt out per node
# with `align: free`.
def check_alignment(spec: dict):
    ns = [n for n in spec.get("nodes", []) if all(k in n for k in ("x", "y", "w", "h")) and n.get("align") != "free" and min(n["w"], n["h"]) >= 40]  # smaller is a legend mark
    inside = lambda a, b: a["x"] >= b["x"] and a["y"] >= b["y"] and a["x"] + a["w"] <= b["x"] + b["w"] and a["y"] + a["h"] <= b["y"] + b["h"]
    def parent(n):  # the smallest box that holds n, if any
        holders = [m for m in ns if m is not n and inside(n, m) and (m["w"], m["h"]) != (n["w"], n["h"])]
        return min(holders, key=lambda m: m["w"] * m["h"], default=None)
    parents = {id(n): parent(n) for n in ns}
    out = []
    for i, a in enumerate(ns):
        for b in ns[i + 1:]:
            if parents[id(a)] is not parents[id(b)]:
                continue  # compare siblings only: a row inside a container answers to that container
            row = min(a["y"] + a["h"], b["y"] + b["h"]) - max(a["y"], b["y"]) > 0   # they overlap in height: side by side
            col = min(a["x"] + a["w"], b["x"] + b["w"]) - max(a["x"], b["x"]) > 0   # they overlap in width: stacked
            if row == col:
                continue
            pairs = [("tops", a["y"], b["y"]), ("bottoms", a["y"] + a["h"], b["y"] + b["h"])] if row else \
                    [("left sides", a["x"], b["x"]), ("right sides", a["x"] + a["w"], b["x"] + b["w"])]
            miss = [f"{name} {abs(u - v):g} px apart" for name, u, v in pairs if 0 < abs(u - v) <= 24]
            centred = abs((a["y"] + a["h"] / 2) - (b["y"] + b["h"] / 2)) < 1 if row else abs((a["x"] + a["w"] / 2) - (b["x"] + b["w"] / 2)) < 1
            if miss and not (centred and len(miss) == 2):  # two sizes on one centre line is a choice, not a miss
                out.append(f'boxes {a.get("id")} and {b.get("id")} nearly line up: {", ".join(miss)}')
    return out

# The compass: on a Layer map north is outside and each band south is more internal, so Layers 4, 3, 2, 1 run
# top to bottom, an "outside" band is above them all, and Layer 5 (observe) is the plane on the east side.
def check_compass(spec: dict):
    zs = [(re.match(r"\s*(\d) ·", str(z.get("label", ""))), z) for z in spec.get("zones", [])]
    stack = sorted([(z["y"], int(m.group(1))) for m, z in zs if m and m.group(1) != "5"])
    out = []
    if any(a[1] < b[1] for a, b in zip(stack, stack[1:])):
        out.append("Layer bands are not north to south (4 · govern above 3 · run above 2 · state above 1 · foundation)")
    others = [z for m, z in zs if m and m.group(1) != "5"]
    for m, z in zs:
        if m and m.group(1) == "5" and others and z["x"] < max(o["x"] + o["w"] for o in others):
            out.append("5 · observe is not the plane on the east side of the other Layers")
        if not m and str(z.get("label", "")).lower().startswith("outside") and others and z["y"] > min(o["y"] for o in others):
            out.append('the "outside" band is not the northernmost band')
    return out

def build(src: pathlib.Path) -> pathlib.Path:
    spec = yaml.safe_load(src.read_text())
    spec["tokens"] = {**theme["tokens"], **spec.get("tokens", {})}
    spec["fonts"] = {**theme["fonts"], **spec.get("fonts", {})}
    spec.setdefault("fontScale", theme["fontScale"])
    for problem in route_edges(spec):
        print(f"WARN {src.relative_to(course)}: {problem}", file=sys.stderr)
    for problem in check_compass(spec) + check_alignment(spec):
        print(f"WARN {src.relative_to(course)}: {problem}", file=sys.stderr)
    for n in list(spec.get("nodes", [])):
        # A gateway is too small to hold its name: the label moves to a mono caption beside it.
        if n.get("kind") in GATEWAYS and n.get("label"):
            spec.setdefault("notes", []).append({"text": n.pop("label"), "x": n["x"] + n["w"] / 2 + n.get("captionDx", 16),
                "y": n["y"] + n["h"] + n.get("captionDy", 14), "anchor": n.get("captionAnchor", "start"), "mono": True, "italic": False,
                "size": 15, "role": KINDS[n["kind"]]["role"], "at": n.get("at", 0) + 0.2})
    for n in spec.get("nodes", []):
        if n.get("kind") == "state":
            n.setdefault("icon", "none")
            live_state(n)
        standard_icon(n)
        if n.get("icon") == "none":
            del n["icon"]
        for k, v in KINDS.get(n.get("kind"), {}).items():
            n.setdefault(k, v)
        if n.get("shape"):  # shapes.js draws it; hide the engine's own box
            n["shapeFill"] = theme["nodeFill"]
            n["fill"] = "rgba(0,0,0,0)"
            n["strokeWidth"] = 0
        elif n.get("style") != "soft":
            n.setdefault("fill", theme["nodeFill"])
    for e in spec.get("edges", []):  # energy.js draws the line; the engine keeps the route and the label
        e["lineWidth"] = e.get("width", 3)
        e["width"] = 0
    spec["live"] = True  # player.js keeps the live clock running: edge pulses, icon badges, state blocks
    out = src.with_suffix(".html")
    icons = {n["icon"]: icon_body(n["icon"]) for n in spec.get("nodes", []) if n.get("icon")}
    depth = {"tokens": theme["depth"]["tokens"], "nodeFill": theme["depth"]["nodeFill"], "from": theme["nodeFill"], "glow": theme["depth"].get("glow", 0)}
    html = (tpl.replace("/*__SPEC__*/", "window.SPEC=" + json.dumps(spec) + ";window.DEPTH=" + json.dumps(depth) + ";window.ICONS=" + json.dumps(icons) + ";")
               .replace("/*__ENGINE__*/", engine)
               .replace("/*__PLAYER__*/", player))
    out.write_text(html)
    return out

if __name__ == "__main__":
    srcs = [pathlib.Path(a) for a in sys.argv[1:]] or sorted(course.glob("Day*/diagrams/*.yaml"))
    for s in srcs:
        print(build(s.resolve()).relative_to(course))
