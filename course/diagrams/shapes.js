// Node shapes for course diagrams, drawn under the engine's labels (the engine itself is unchanged).
// A node with `shape: hex | pill | diamond | circle` has its engine box hidden by build.py (stroke 0, clear
// fill); this file draws the shape in its place. Every shape touches the middle of each side of its box, so
// edges still meet it. hex = a block that runs code; diamond = a gateway (`glyph: x | plus`); circle = an
// event (`thick: true` for an end). Options: dash, double, marker (mi | loop | sub | pause), terminal.
// panel = a cut-corner plate, for a state something rests in.
// Used by the agent-graph style (course/diagrams/build.py KINDS); any spec may use it.
//
// Live blocks: a node with `live: {motion, period, level}` (build.py sets it from `kind: state`) is drawn as an
// energy block: a gradient fill with scan lines, a halo, a light that runs round the outline and five energy
// cells. `motion` says what the state is doing and `period` (seconds) how fast; see the table in
// .claude/skills/course-slide-diagrams/references/live-states.md. The motion runs on its own clock
// (window.LIVE_T, set by player.js) so it keeps going after the build has finished. Without that clock it
// uses the timeline's t, so a still frame is still a pure function of t.
(function () {
  const S = window.SPEC;
  const nodes = (S.nodes || []).filter((n) => n.shape);
  if (!nodes.length) return;
  const NS = "http://www.w3.org/2000/svg";
  const TAU = Math.PI * 2, rnd = (i) => { const v = Math.sin(i * 127.1 + 311.7) * 43758.5453; return v - Math.floor(v); };
  const panel = (x, y, w, h, c) => `M${x},${y + h / 2} V${y + c} L${x + c},${y} H${x + w} V${y + h - c} L${x + w - c},${y + h} H${x} Z`;
  const pillPath = (x, y, w, h) => `M${x + h / 2},${y} H${x + w - h / 2} A${h / 2},${h / 2} 0 0 1 ${x + w - h / 2},${y + h} H${x + h / 2} A${h / 2},${h / 2} 0 0 1 ${x + h / 2},${y} Z`;
  // An energy block. Returns its markup and the function that draws it at live time tau.
  function liveBlock(n, d, colour, fill) {
    const L = n.live, id = "lv-" + n.id, { x, y, w, h } = n, ink = S.tokens.ink, N = 5, cw = 15, cg = 5;
    const c0 = x + w / 2 - (N * cw + (N - 1) * cg) / 2, cy = y + h - 16;
    let cells = "";
    for (let i = 0; i < N; i++) cells += `<rect class="cell" x="${c0 + i * (cw + cg)}" y="${cy}" width="${cw}" height="4.5" rx="1.5" fill="${colour}"/>`;
    const html = `<defs><clipPath id="${id}-c"><path d="${d}"/></clipPath>` +
      `<linearGradient id="${id}-g" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${colour}" stop-opacity="0.04"/><stop offset="1" stop-color="${colour}" stop-opacity="0.5"/></linearGradient>` +
      `<linearGradient id="${id}-s" x1="0" y1="0" x2="1" y2="0"><stop offset="0" stop-color="${colour}" stop-opacity="0"/><stop offset="0.5" stop-color="${ink}" stop-opacity="0.16"/><stop offset="1" stop-color="${colour}" stop-opacity="0"/></linearGradient>` +
      `<pattern id="${id}-p" width="6" height="6" patternUnits="userSpaceOnUse"><rect width="6" height="1.1" fill="${colour}" fill-opacity="0.2"/></pattern></defs>` +
      `<g class="jit"><path d="${d}" fill="${fill}"/>` +
      `<g clip-path="url(#${id}-c)"><rect class="lvl" x="${x}" y="${y}" width="${w}" height="${h}" fill="url(#${id}-g)"/><rect class="scan" x="${x}" y="${y - 6}" width="${w}" height="${h + 12}" fill="url(#${id}-p)"/><rect class="swp" x="${x}" y="${y}" width="46" height="${h}" fill="url(#${id}-s)" opacity="0"/></g>` +
      `<path class="halo" d="${d}" fill="none" stroke="${colour}" stroke-width="9" stroke-linejoin="round"/>` +
      `<path class="line" d="${d}" fill="none" stroke="${colour}" stroke-width="2.8" stroke-linejoin="round"/>` +
      `<path class="spark" d="${d}" pathLength="100" fill="none" stroke="${ink}" stroke-width="3.2" stroke-linecap="round" opacity="0"/>${cells}</g>`;
    const draw = (g, tau) => {
      const el = g._live || (g._live = { jit: g.querySelector(".jit"), lvl: g.querySelector(".lvl"), scan: g.querySelector(".scan"), swp: g.querySelector(".swp"),
        halo: g.querySelector(".halo"), line: g.querySelector(".line"), spark: g.querySelector(".spark"), cells: [...g.querySelectorAll(".cell")] });
      const p = L.period || 2, ph = (((tau / p) % 1) + 1) % 1, lap = (((tau / (p * 2)) % 1) + 1) % 1, wave = 0.5 - 0.5 * Math.cos(ph * TAU);
      const e = Math.min(1, ph / 0.82), level = L.level ?? 3;  // e: a sweep that holds its end for a moment
      let lvl = 1, lvlX = 0, fillO = 0.6, halo = 0.12, lineO = 1, dash = "", spark = null, sweep = null, scan = 0, jx = 0;
      let lit = (i) => (i < level ? 0.9 : 0.12);
      switch (L.motion) {
        case "breathe":   // at rest: no light runs, the fill rises and falls slowly
          fillO = 0.22 + 0.33 * wave; halo = 0.04 + 0.16 * wave; lit = (i) => (i < level ? 0.4 + 0.5 * wave : 0.12); break;
        case "charge":    // coming up: energy fills from the left, the cells count up
          lvl = 1 - Math.pow(1 - e, 2); fillO = 0.95; halo = 0.08 + 0.26 * e; spark = { n: 1, len: 14, dir: 1 }; sweep = lvl; lit = (i) => (i < Math.ceil(e * N) ? 0.95 : 0.12); break;
        case "run":       // working: full, bright, two lights lap the outline, the scan lines scroll
          fillO = 0.78 + 0.22 * wave; halo = 0.16 + 0.2 * wave; spark = { n: 2, len: 10, dir: 1 }; sweep = ph; scan = (tau * 14) % 6; lit = (i) => (i === Math.floor(ph * N) ? 1 : 0.6); break;
        case "drain":     // going down: energy leaves to the left, the cells count down
          lvl = 1 - e * e; fillO = 0.9; halo = 0.05 + 0.22 * (1 - e); spark = { n: 1, len: 9, dir: -1 }; lit = (i) => (i < Math.ceil((1 - e) * N) ? 0.95 : 0.12); break;
        case "rewind":    // going back: three short lights run the other way round
          fillO = 0.55; halo = 0.12 + 0.1 * wave; spark = { n: 3, len: 5, dir: -1 }; sweep = 1 - ph; lit = (i) => (i === N - 1 - Math.floor(ph * N) ? 1 : 0.2); break;
        case "glitch": {  // broken: a split outline that jumps now and then (under one flash a second)
          const k = Math.floor(tau / p), hit = rnd(k) < 0.35;
          dash = "14 5 3 5"; fillO = 0.5; lvl = hit ? 0.2 + 0.6 * rnd(k + 3) : 0.3; lvlX = hit ? 0.4 * rnd(k + 5) : 0; lineO = hit ? 0.55 : 1; halo = hit ? 0.3 : 0.08; jx = hit ? (rnd(k + 9) - 0.5) * 10 : 0;
          lit = (i) => (i === 0 ? (Math.floor(tau) % 2 ? 0.95 : 0.3) : 0.1); break;
        }
        case "dissolve":  // going away: the outline breaks into dashes that drift apart and fade
          dash = `7 ${(3 + ph * 14).toFixed(1)}`; lineO = 1 - 0.6 * ph; fillO = 0.5 * (1 - ph); halo = 0.1 * (1 - ph); lit = (i) => (i < 1 ? 1 - ph : 0.1); break;
      }
      el.lvl.setAttribute("x", x + lvlX * w); el.lvl.setAttribute("width", Math.max(0, lvl * w)); el.lvl.setAttribute("opacity", fillO);
      el.scan.setAttribute("transform", `translate(0,${scan.toFixed(2)})`);
      el.swp.setAttribute("opacity", sweep === null ? 0 : 1); if (sweep !== null) el.swp.setAttribute("x", x - 46 + sweep * (w + 46));
      el.halo.setAttribute("stroke-opacity", halo.toFixed(3)); el.line.setAttribute("stroke-opacity", lineO); el.line.setAttribute("stroke-dasharray", dash);
      el.spark.setAttribute("opacity", spark ? 0.95 : 0);
      if (spark) { el.spark.setAttribute("stroke-dasharray", `${spark.len} ${100 / spark.n - spark.len}`); el.spark.setAttribute("stroke-dashoffset", (-spark.dir * lap * 100).toFixed(2)); }
      el.jit.setAttribute("transform", jx ? `translate(${jx.toFixed(1)},0)` : "");
      el.cells.forEach((c, i) => c.setAttribute("opacity", lit(i).toFixed(2)));
    };
    return { html, draw };
  }
  const hex = (x, y, w, h, k) => `M${x},${y + h / 2} L${x + k},${y} H${x + w - k} L${x + w},${y + h / 2} L${x + w - k},${y + h} H${x + k} Z`;
  (function wait() {
    if (!window.READY) return setTimeout(wait, 30);
    const stage = document.getElementById("stage");
    const layer = document.createElementNS(NS, "g");
    stage.insertBefore(layer, stage.querySelector("g"));
    const items = nodes.map((n) => {
      const colour = S.tokens[n.role || "ink"] || S.tokens.ink;
      const cx = n.x + n.w / 2, cy = n.y + n.h / 2, sw = n.shapeStroke || 3;
      const k = Math.min(n.h * 0.36, n.w * 0.2);
      const fill = n.shapeFill || "none", tint = n.tint === undefined || n.tint === true ? 0.1 : n.tint;
      const dash = n.dash ? ' stroke-dasharray="10 7" stroke-linecap="round"' : "";
      const g = document.createElementNS(NS, "g");
      g.setAttribute("opacity", "0");
      let html = "", draw = null;
      const outline = (d, w = sw, extra = "") => `<path d="${d}" fill="${fill}"/><path d="${d}" fill="${colour}" fill-opacity="${tint}" stroke="${colour}" stroke-width="${w}" stroke-linejoin="round"${dash}${extra}/>`;
      if (n.shape === "circle") {
        // an event (BPMN): a thin ring starts a run, a thick ring ends one
        const r = Math.min(n.w, n.h) / 2;
        html += `<circle cx="${cx}" cy="${cy}" r="${r}" fill="${fill}"/><circle cx="${cx}" cy="${cy}" r="${r}" fill="${colour}" fill-opacity="${tint}" stroke="${colour}" stroke-width="${n.thick ? sw * 2.2 : sw}"/>`;
      } else if (n.shape === "diamond") {
        // a gateway (BPMN): control flow that the edges decide, not a block that runs code
        const d = `M${n.x},${cy} L${cx},${n.y} L${n.x + n.w},${cy} L${cx},${n.y + n.h} Z`;
        html += outline(d);
        if (n.double) { const i = 7; html += `<path d="M${n.x + i},${cy} L${cx},${n.y + i} L${n.x + n.w - i},${cy} L${cx},${n.y + n.h - i} Z" fill="none" stroke="${colour}" stroke-opacity="0.6" stroke-width="1.6" stroke-linejoin="round"/>`; }
        const q = Math.min(n.w, n.h) * (n.double ? 0.15 : 0.19);
        const mark = n.glyph === "x" ? `M${cx - q},${cy - q} L${cx + q},${cy + q} M${cx + q},${cy - q} L${cx - q},${cy + q}`
          : n.glyph === "plus" ? `M${cx - q * 1.25},${cy} H${cx + q * 1.25} M${cx},${cy - q * 1.25} V${cy + q * 1.25}` : "";
        if (mark) html += `<path d="${mark}" fill="none" stroke="${colour}" stroke-width="${Math.max(2.4, sw)}" stroke-linecap="round"/>`;
      } else {
        const outer = n.shape === "pill" ? pillPath(n.x, n.y, n.w, n.h)
          : n.shape === "panel" ? panel(n.x, n.y, n.w, n.h, Math.min(18, n.h * 0.22))
          : hex(n.x, n.y, n.w, n.h, k);
        if (n.live) { const b = liveBlock(n, outer, colour, fill); html += b.html; draw = b.draw; }
        else html += outline(outer);
        if (n.double && n.shape !== "pill") {
          const i = 7;
          html += `<path d="${hex(n.x + i * 1.3, n.y + i, n.w - i * 2.6, n.h - i * 2, Math.max(4, k - i * 0.6))}" fill="none" stroke="${colour}" stroke-opacity="0.55" stroke-width="1.6" stroke-linejoin="round"/>`;
        }
        // Activity markers (BPMN), bottom centre: mi = runs once per item, loop = retries, sub = a nested
        // workflow, pause = waits for a person.
        const my = n.y + n.h - 11, m = (d) => `<path d="${d}" fill="none" stroke="${colour}" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>`;
        if (n.marker === "mi") html += m(`M${cx - 6},${my - 5} V${my + 5} M${cx},${my - 5} V${my + 5} M${cx + 6},${my - 5} V${my + 5}`);
        if (n.marker === "pause") html += m(`M${cx - 3.5},${my - 5} V${my + 5} M${cx + 3.5},${my - 5} V${my + 5}`);
        if (n.marker === "sub") html += m(`M${cx - 6},${my - 6} H${cx + 6} V${my + 6} H${cx - 6} Z M${cx - 3},${my} H${cx + 3} M${cx},${my - 3} V${my + 3}`);
        if (n.marker === "loop") html += m(`M${cx + 5},${my - 2} A5.5,5.5 0 1 0 ${cx + 4},${my + 4} M${cx + 5},${my - 6} V${my - 2} H${cx + 1}`);
        // A terminal block (nothing follows it) carries the end event's thick ring on its far point.
        if (n.terminal) html += `<circle cx="${n.x + n.w}" cy="${cy}" r="8" fill="${S.tokens.bg && !/,\s*0\)$/.test(S.tokens.bg) ? S.tokens.bg : "#071624"}" stroke="${colour}" stroke-width="5"/>`;
      }
      g.innerHTML = html;
      layer.appendChild(g);
      return { g, at: n.at || 0, cx, cy, draw };
    });
    const base = window.renderAt;
    window.renderAt = (t) => {
      base(t);
      items.forEach((it) => {
        const f = Math.max(0, Math.min(1, (t - it.at) / 0.35)), e = 1 - Math.pow(1 - f, 3), s = 0.86 + 0.14 * e;
        it.g.setAttribute("opacity", e);
        it.g.setAttribute("transform", `translate(${it.cx},${it.cy}) scale(${s}) translate(${-it.cx},${-it.cy})`);
        if (it.draw && f > 0) it.draw(it.g, (window.LIVE_T ?? t) - it.at);
      });
    };
    const q = new URLSearchParams(location.search);
    window.renderAt(q.has("t") ? +q.get("t") : window.DURATION - 0.01);
  })();
})();
