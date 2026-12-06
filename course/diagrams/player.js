// Slide player for a built sketch diagram. The engine draws a pure function of
// time, window.renderAt(t); this file only decides which t to draw.
//   postMessage {sketch:"play"} -> run once from t=0, then hold the last frame
//   postMessage {sketch:"end"}  -> draw the last frame (going back to a slide)
//   postMessage {sketch:"stop"} -> draw the last frame and stop every clock (leaving a slide, print)
// A spec with live blocks (window.SPEC.live, see shapes.js) keeps a second clock, window.LIVE_T, running
// after "play" and "end", so the blocks stay alive while the slide is on screen. "stop" ends it.
//   ?loop in the URL            -> standalone preview that loops
// Without a message the page shows the last frame, so print and the capture
// lint see the finished diagram.
(function () {
  let raf = 0;
  const ready = () => new Promise((r) => { (function w() { window.READY ? r() : setTimeout(w, 30); })(); });
  const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const live = !!(window.SPEC && window.SPEC.live);
  async function play(loop, atEnd) {
    await ready();
    cancelAnimationFrame(raf);
    delete window.LIVE_T;
    if (still) { window.renderAt(window.DURATION - 0.01); return; }
    const t0 = performance.now() - (atEnd ? window.DURATION * 1000 : 0);
    let last = 0;
    (function tick(now) {
      let t = (now - t0) / 1000;
      const done = !loop && t >= window.DURATION;
      if (done && now - last < 32) { raf = requestAnimationFrame(tick); return; }  // the live clock alone: 30 frames a second
      last = now;
      if (live) window.LIVE_T = t;
      if (loop) t %= window.DURATION;
      window.renderAt(Math.min(t, window.DURATION - 0.01));
      if (loop || !done || live) raf = requestAnimationFrame(tick);
    })(performance.now());
  }
  async function stop() { await ready(); cancelAnimationFrame(raf); delete window.LIVE_T; window.renderAt(window.DURATION - 0.01); }
  async function end() { if (live && !still) return play(false, true); return stop(); }
  addEventListener("message", (e) => {
    if (!e.data) return;
    if (e.data.sketch === "play") play(false);
    if (e.data.sketch === "end") end();
    if (e.data.sketch === "stop") stop();
  });
  // Keep deck navigation working when a click put focus inside the iframe.
  addEventListener("keydown", (e) => { if (parent !== window) parent.postMessage({ sketchKey: e.key }, "*"); });
  if (new URLSearchParams(location.search).has("loop")) play(true);
})();
