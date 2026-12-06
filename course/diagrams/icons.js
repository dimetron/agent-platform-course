// Icons for course diagrams, drawn over the engine's output (the engine itself is unchanged).
// A node with `icon: <name>` gets a generic line icon from course/diagrams/icons/<name>.svg inside a small
// hexagon badge at its left edge, in the node's role colour, fading in with the node. Optional: iconR (hexagon
// radius, default 21), iconSize (default 22), iconPad (default 12), iconAt: inside | corner (default: inside when
// the centred label leaves room, else on the box's top-left corner).
// Generic glyphs only: no product logos (design-system/README.md §6).
(function () {
  const S = window.SPEC, I = window.ICONS || {};
  const nodes = (S.nodes || []).filter((n) => n.icon && I[n.icon]);
  if (!nodes.length) return;
  const NS = "http://www.w3.org/2000/svg";
  (function wait() {
    if (!window.READY) return setTimeout(wait, 30);
    const stage = document.getElementById("stage");
    const items = nodes.map((n) => {
      // The icon sits in a small hexagon (flat top and bottom, points left and right), outlined in the
      // node's role colour with a faint fill: the deck's hexagonal panel motif at badge size.
      let R = n.iconR || 21, size = n.iconSize || 22, pad = n.iconPad ?? 12;
      let cx = n.x + pad + R, cy = n.y + n.h / 2;
      // Fit: the label is centred in the box. If the badge would touch it, the badge moves to the
      // box's top-left corner, straddling the border, where a centred label never reaches.
      const fs = (n.size || 27) * (S.fontScale || 1);
      const widest = [n.label || "", ...(n.small || []), ...(n.lines || [])].reduce((m, t, i) => Math.max(m, String(t).length * (i ? 0.52 * 15 : 0.56 * fs)), 0);
      const labelLeft = n.x + n.w / 2 - widest / 2;
      if (n.iconAt === "corner" || (n.iconAt !== "inside" && n.labelPos !== "top" && labelLeft < cx + R + 8)) {
        R = n.iconR || 17; size = n.iconSize || 18; cx = n.x + 6; cy = n.y + 4;
      }
      const colour = S.tokens[n.labelRole || n.role || "ink"] || S.tokens.ink;
      const g = document.createElementNS(NS, "g");
      g.setAttribute("opacity", "0");
      const h = R * 0.866, hex = `M${cx - R},${cy} L${cx - R / 2},${cy - h} H${cx + R / 2} L${cx + R},${cy} L${cx + R / 2},${cy + h} H${cx - R / 2} Z`;
      // A ring leaves the badge every few seconds on the live clock: the block is switched on.
      g.innerHTML = `<path class="ring" d="${hex}" fill="none" stroke="${colour}" stroke-width="1.6" opacity="0"/><path d="${hex}" fill="${S.tokens.bg && !/rgba\(.*,\s*0\)$/.test(S.tokens.bg) ? S.tokens.bg : "#071624"}" /><path d="${hex}" fill="${colour}" fill-opacity="0.16" stroke="${colour}" stroke-width="1.8" stroke-linejoin="round"/>` +
        `<g transform="translate(${cx - size / 2},${cy - size / 2}) scale(${size / 24})" fill="none" stroke="${colour}" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">${I[n.icon]}</g>`;
      stage.appendChild(g);
      return { g, at: (n.at || 0) + 0.15, ring: g.querySelector(".ring"), cx, cy, phase: (stage.childElementCount * 0.29) % 1 };
    });
    const base = window.renderAt;
    window.renderAt = (t) => {
      base(t);
      const tau = window.LIVE_T ?? t;
      items.forEach((it) => {
        it.g.setAttribute("opacity", Math.max(0, Math.min(1, (t - it.at) / 0.3)));
        const ph = (((tau / 3.6 + it.phase) % 1) + 1) % 1, k = Math.min(1, ph / 0.45), s = 1 + 0.55 * k;
        it.ring.setAttribute("opacity", (0.7 * (1 - k)).toFixed(2));
        it.ring.setAttribute("transform", `translate(${it.cx},${it.cy}) scale(${s.toFixed(3)}) translate(${-it.cx},${-it.cy})`);
      });
    };
    window.renderAt(new URLSearchParams(location.search).has("t") ? +new URLSearchParams(location.search).get("t") : window.DURATION - 0.01);
  })();
})();
