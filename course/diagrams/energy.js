// Energy lines for course diagrams, drawn in place of the engine's own edge strokes (the engine is unchanged).
// build.py sets every edge's engine width to 0 and keeps the real one in `lineWidth`; this file draws the edge
// on the engine's own guide path, so the route is exactly the one route_edges() chose:
//   - a clean light line with a soft halo, drawn on over the edge's `at` / `dur` like the engine's line
//   - a notched arrowhead (and a tail for `bidir`)
//   - pulses of light that travel from source to target once the line is drawn. They run on the live clock
//     (window.LIVE_T, see player.js), so the path stays alive while the slide is on screen.
// Per edge: `pulse: false` switches the pulses off; `pulseSpeed` is px per second (default 80).
(function () {
  const S = window.SPEC, edges = S.edges || [];
  if (!edges.length) return;
  const NS = "http://www.w3.org/2000/svg";
  const clamp = (v) => Math.max(0, Math.min(1, v)), ease = (p) => (p < 0.5 ? 4 * p * p * p : 1 - Math.pow(-2 * p + 2, 3) / 2);
  (function wait() {
    if (!window.READY) return setTimeout(wait, 30);
    const guides = [...document.querySelectorAll('#stage path[stroke="none"][fill="none"]')];
    if (guides.length !== edges.length) { console.warn("energy.js: guide paths do not match edges; lines not drawn"); return; }
    const items = edges.map((e, i) => {
      const guide = guides[i], d = guide.getAttribute("d"), len = guide.getTotalLength();
      const colour = S.tokens[e.role] || e.role || S.tokens.ink, ink = S.tokens.ink, lw = (e.lineWidth ?? 3) * 0.85;
      const head = (at, back) => {
        const p = guide.getPointAtLength(at), q = guide.getPointAtLength(Math.max(0, Math.min(len, at + (back ? 6 : -6))));
        const a = (Math.atan2(p.y - q.y, p.x - q.x) * 180) / Math.PI;
        return `<path class="head" d="M2,0 L-12,-6.5 L-8,0 L-12,6.5 Z" transform="translate(${p.x},${p.y}) rotate(${a})" fill="${colour}" opacity="0"/>`;
      };
      const n = Math.max(1, Math.round(len / 150)), gap = len / n, dash = Math.min(12, gap * 0.3);
      const g = document.createElementNS(NS, "g");
      g.innerHTML = `<path class="halo" d="${d}" fill="none" stroke="${colour}" stroke-opacity="0.16" stroke-width="${lw + 6}" stroke-linecap="round" stroke-linejoin="round"/>` +
        `<path class="line" d="${d}" fill="none" stroke="${colour}" stroke-width="${lw}" stroke-linecap="round" stroke-linejoin="round"/>` +
        (e.pulse === false ? "" : `<path class="pulse" d="${d}" fill="none" stroke="${ink}" stroke-width="${lw}" stroke-linecap="round" stroke-dasharray="${dash.toFixed(1)} ${(gap - dash).toFixed(1)}" opacity="0"/>`) +
        (e.head !== false ? head(len, false) : "") + (e.bidir ? head(0, true) : "");
      guide.parentNode.insertBefore(g, guide);
      const heads = [...g.querySelectorAll(".head")];
      return { halo: g.querySelector(".halo"), line: g.querySelector(".line"), pulse: g.querySelector(".pulse"), head: e.head !== false ? heads[0] : null,
        tail: e.bidir ? heads[heads.length - 1] : null, len, gap, at: e.at ?? 0, dur: e.dur ?? 0.5, speed: e.pulseSpeed || 80, phase: (i * 0.37) % 1 };
    });
    const base = window.renderAt;
    window.renderAt = (t) => {
      base(t);
      const tau = window.LIVE_T ?? t;
      items.forEach((it) => {
        const p = ease(it.dur <= 0 ? (t >= it.at ? 1 : 0) : clamp((t - it.at) / it.dur)), drawn = `${(it.len * p).toFixed(1)} ${(it.len + 4).toFixed(1)}`;
        it.line.setAttribute("stroke-dasharray", drawn); it.halo.setAttribute("stroke-dasharray", drawn);
        it.line.setAttribute("opacity", p > 0 ? 1 : 0); it.halo.setAttribute("opacity", p > 0 ? 1 : 0);
        if (it.head) it.head.setAttribute("opacity", clamp((t - it.at - it.dur * 0.85) / (it.dur * 0.15 || 0.01)));
        if (it.tail) it.tail.setAttribute("opacity", clamp((t - it.at) / (it.dur * 0.15 || 0.01)));
        if (it.pulse) {
          it.pulse.setAttribute("opacity", 0.9 * clamp((t - it.at - it.dur) / 0.3));
          it.pulse.setAttribute("stroke-dashoffset", (-(((tau * it.speed) / it.gap + it.phase) % 1) * it.gap).toFixed(1));
        }
      });
    };
    const q = new URLSearchParams(location.search);
    window.renderAt(q.has("t") ? +q.get("t") : window.DURATION - 0.01);
  })();
})();
