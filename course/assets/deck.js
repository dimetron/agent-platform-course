// Deck runtime for course/DayN/slides.html. Rules: ../design-system/README.md.
// Keys: →/Space/PageDown reveal the next .step, then go to the next slide;
// ←/PageUp go back (arriving on a slide fully built); Home/End; N = speaker
// notes; R = replay the diagram; F = fullscreen; P = print. URL hash #N keeps the slide.
(function () {
  const slides = Array.from(document.querySelectorAll(".slide"));
  if (!slides.length) return;
  // Everything that hides or moves is scoped to this class: no JS (or print)
  // shows every step and diagram fully built.
  document.body.classList.add("js-motion");
  // ?built in the URL opens every slide finished: all steps shown, diagrams on their last frame (review, screenshots).
  const built = new URLSearchParams(location.search).has("built");

  const panel = document.createElement("div");
  panel.id = "notes-panel";
  const bar = document.createElement("div");
  bar.id = "progress";
  const help = document.createElement("div");
  help.id = "help";
  help.textContent = "←/→ navigate · N notes · R replay · F fullscreen · P print";
  document.body.append(panel, bar, help);

  // Syntax highlighting for <pre><code>: a small tokenizer for the languages the decks show (YAML, Go, shell,
  // JSON), with no library. The language comes from class="language-x" on the <code>, else it is guessed.
  // Only text nodes are touched, so authored spans (.hl lines, .c comments) stay as they are.
  (function highlight() {
    const GO_KW = "break|case|chan|const|continue|default|defer|else|fallthrough|for|func|go|goto|if|import|interface|map|package|range|return|select|struct|switch|type|var|nil|true|false|iota|any|error|string|int|bool|byte";
    const LANGS = {
      go: new RegExp([
        "(?<com>//.*$)", "(?<str>\"(?:[^\"\\\\]|\\\\.)*\"|`[^`]*`|'(?:[^'\\\\]|\\\\.)*')",
        "(?<kw>\\b(?:" + GO_KW + ")\\b)", "(?<num>\\b\\d[\\w.]*\\b)",
        "(?<key>\\b[A-Za-z_]\\w*(?=\\s*:(?!=)))", "(?<fn>\\b[A-Za-z_][\\w.]*(?=\\())",
        "(?<punct>:=|[{}()\\[\\],;&*]|=)"].join("|"), "gm"),
      shell: new RegExp([
        "(?<com>(?:^|(?<=\\s))#.*$)", "(?<str>\"(?:[^\"\\\\]|\\\\.)*\"|'[^']*')",
        "(?<var>\\$\\{[^}]*\\}|\\$[A-Za-z_]\\w*|<[A-Za-z_][\\w-]*>)", "(?<key>(?<=\\s)--?[A-Za-z][\\w-]*)",
        "(?<fn>(?:^|(?<=[|;&]\\s?))\\s*[A-Za-z_./][\\w./-]*)", "(?<kw>\\b[A-Z][A-Z0-9_]*(?==))",
        "(?<num>\\b\\d[\\w.]*\\b)", "(?<punct>[|\\\\;&=]|>{1,2})"].join("|"), "gm"),
      yaml: new RegExp([
        "(?<com>(?:^|(?<=\\s))#.*$)", "(?<str>\"(?:[^\"\\\\]|\\\\.)*\"|'[^']*')",
        "(?<key>[A-Za-z_][\\w.\\-/]*(?=\\s*:(?:\\s|$)))", "(?<kw>\\b(?:true|false|null|yes|no)\\b)",
        "(?<var>\\$\\{?[A-Za-z_]\\w*\\}?|<[A-Za-z_][\\w-]*>)", "(?<num>(?<![\\w./-])\\d[\\d.]*\\b(?![\\w/-])|sha256:[\\w…]+|\\bv\\d+\\.\\d+[\\w.-]*)",
        "(?<punct>^\\s*-(?=\\s)|---|[{}\\[\\],:|>])"].join("|"), "gm"),
    };
    LANGS.json = LANGS.yaml; LANGS.bash = LANGS.sh = LANGS.shell;
    const guess = (t) => {
      const lines = t.split("\n").filter((l) => l.trim() && !/^\s*(#|\/\/)/.test(l));
      const share = (re) => lines.filter((l) => re.test(l)).length / (lines.length || 1);
      if (/\b(func|package)\b|:=|\bworkflow\.|^\s*\{From:|\}\)\s*$/m.test(t)) return "go";
      if (share(/^\s*(- )?[\w."'\/-]+:(\s|$)/) >= 0.5 || /^\s*(apiVersion|kind):\s/m.test(t)) return "yaml";
      if (share(/^\s*(\$ )?(kubectl|kagent|helm|kind|git|cd|curl|docker|make|go|crane|uv|export|\.\/[\w.-]+|[A-Z_]+=\S*)(\s|$)/) > 0) return "shell";
      return "yaml";
    };
    document.querySelectorAll(".slide pre code").forEach((code) => {
      const lang = (code.className.match(/language-(\w+)/) || [])[1] || guess(code.textContent);
      const re = LANGS[lang];
      if (!re) return;
      const walker = document.createTreeWalker(code, NodeFilter.SHOW_TEXT);
      const texts = [];
      while (walker.nextNode()) texts.push(walker.currentNode);
      texts.forEach((node) => {
        if (node.parentElement.closest(".c")) return;
        const text = node.nodeValue, frag = document.createDocumentFragment();
        let last = 0, m;
        re.lastIndex = 0;
        while ((m = re.exec(text))) {
          if (m[0] === "") { re.lastIndex++; continue; }
          const kind = Object.keys(m.groups).find((k) => m.groups[k] !== undefined);
          if (m.index > last) frag.append(text.slice(last, m.index));
          const span = document.createElement("span");
          span.className = "tk-" + kind; span.textContent = m[0];
          frag.append(span);
          last = m.index + m[0].length;
        }
        if (!last) return;
        if (last < text.length) frag.append(text.slice(last));
        node.replaceWith(frag);
      });
    });
  })();

  // Dictionary emphasis: glossary terms and component names (assets/terms.js) get a light emphasis in body
  // text. Code, headings, captions, tags, notes and footers are left alone; so is anything already bold.
  (function emphasise() {
    const T = window.COURSE_TERMS;
    if (!T) return;
    const esc = (w) => w.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    const all = [...Object.keys(T.glossary).map((w) => [w, "g"]), ...T.names.map((w) => [w, "n"])].sort((a, b) => b[0].length - a[0].length);
    const kindOf = Object.fromEntries(all);
    const re = new RegExp("(?<![\\w/.-])(" + all.map(([w]) => esc(w)).join("|") + ")(s?)(?![\\w/-])", "g");
    const skip = "code, pre, h1, h2, aside, footer, th, a, strong, .kicker, .caption, .tag, .pill, .term, .riders, iframe";
    document.querySelectorAll(".slide").forEach((slide) => {
      const walker = document.createTreeWalker(slide, NodeFilter.SHOW_TEXT, {
        acceptNode: (n) => (n.parentElement.closest(skip) || !n.nodeValue.trim() ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT),
      });
      const texts = [];
      while (walker.nextNode()) texts.push(walker.currentNode);
      texts.forEach((node) => {
        const text = node.nodeValue, frag = document.createDocumentFragment();
        let last = 0, m;
        re.lastIndex = 0;
        while ((m = re.exec(text))) {
          if (m.index > last) frag.append(text.slice(last, m.index));
          const span = document.createElement("span");
          span.className = kindOf[m[1]] === "g" ? "term" : "term name";
          if (kindOf[m[1]] === "g") span.title = T.glossary[m[1]];
          span.textContent = m[0];
          frag.append(span);
          last = m.index + m[0].length;
        }
        if (!last) return;
        if (last < text.length) frag.append(text.slice(last));
        node.replaceWith(frag);
      });
    });
  })();

  const title = document.title;
  slides.forEach((s, i) => {
    if (s.querySelector("footer")) return;
    const f = document.createElement("footer");
    f.innerHTML = `<span>${title}</span><span>${i + 1} / ${slides.length}</span>`;
    s.appendChild(f);
  });

  // Steps: author class="step" on any element; an optional <span class="dots">
  // gets one dot per step.
  const stepsOf = (s) => Array.from(s.querySelectorAll(".step"));
  slides.forEach((s) => {
    const d = s.querySelector(".dots");
    if (d && !d.children.length) d.innerHTML = "<i></i>".repeat(stepsOf(s).length);
  });
  function setSteps(s, n) {
    stepsOf(s).forEach((e, k) => e.classList.toggle("shown", k < n));
    const d = s.querySelector(".dots");
    if (d) Array.from(d.children).forEach((c, k) => c.classList.toggle("on", k < n));
  }
  const shownOf = (s) => stepsOf(s).filter((e) => e.classList.contains("shown")).length;

  // Diagrams: <section class="slide diagram"><iframe src="diagrams/x.html">.
  // The page is built by course/diagrams/build.sh and answers postMessage
  // {sketch:"play"} (run once from t=0, then hold), {sketch:"end"} (final frame; live blocks keep moving)
  // and {sketch:"stop"} (final frame, nothing moves: a slide that is not on screen).
  const frameOf = (s) => s.querySelector("iframe");
  function tell(s, cmd) {
    const f = frameOf(s);
    if (f && f.contentWindow) f.contentWindow.postMessage({ sketch: cmd }, "*");
  }
  slides.forEach((s) => {
    const f = frameOf(s);
    if (f) f.addEventListener("load", () => tell(s, slides[current] !== s ? "stop" : built ? "end" : "play"));
  });

  // Lite mode, for phones and tablets (or ?lite in the URL): mobile Safari ends a page that asks for too much
  // memory, and a deck holds every slide and every diagram page at once. In lite mode only the open slide's
  // diagram page is loaded, and depth.css leaves out the tilted floor and the blurred glass (body.lite).
  const lite = new URLSearchParams(location.search).has("lite") || window.matchMedia("(hover: none) and (pointer: coarse)").matches;
  if (lite) {
    document.body.classList.add("lite");
    slides.forEach((s) => {
      const f = frameOf(s);
      if (f) { f.dataset.src = f.getAttribute("src"); f.removeAttribute("src"); }
    });
  }
  function loadFrames() {
    if (!lite) return;
    slides.forEach((s, j) => {
      const f = frameOf(s);
      if (!f) return;
      if (j === current) { if (f.getAttribute("src") !== f.dataset.src) f.setAttribute("src", f.dataset.src); }
      else if (f.getAttribute("src") === f.dataset.src) f.setAttribute("src", "about:blank");
    });
  }

  let current = 0;
  function fit() {
    const k = Math.min(window.innerWidth / 1280, window.innerHeight / 720);
    slides.forEach((s) => {
      s.style.setProperty("--fit", `scale(${k})`);
      s.style.transform = `scale(${k})`;
    });
  }
  // back === true: we arrived with ←, so show the slide with every step revealed.
  // Recordings: <section class="slide recording"><img data-recording="labs/x/recording.gif">.
  // A GIF plays from the moment its src is set, so the src is set when the slide opens (and again on R):
  // the recording then starts at its first frame, not wherever the browser has got to.
  function playRecording(s) {
    s.querySelectorAll("img[data-recording]").forEach((img) => {
      img.removeAttribute("src");
      img.src = img.dataset.recording + "?" + Date.now();
    });
  }

  function show(i, back) {
    const prev = current;
    current = Math.max(0, Math.min(slides.length - 1, i));
    slides.forEach((s, j) => s.classList.toggle("active", j === current));
    loadFrames();
    setSteps(slides[current], back || built ? stepsOf(slides[current]).length : 0);
    if (prev !== current) tell(slides[prev], "stop");
    tell(slides[current], back || built ? "end" : "play");
    playRecording(slides[current]);
    const notes = slides[current].querySelector("aside.notes");
    panel.innerHTML = notes ? notes.innerHTML : "<em>No notes for this slide.</em>";
    bar.style.width = `${((current + 1) / slides.length) * 100}%`;
    if (location.hash !== `#${current + 1}`) history.replaceState(null, "", `#${current + 1}`);
  }
  function next() {
    const s = slides[current], n = shownOf(s);
    if (n < stepsOf(s).length) setSteps(s, n + 1);
    else show(current + 1);
  }
  function prev() {
    const s = slides[current], n = shownOf(s);
    if (n > 0) setSteps(s, n - 1);
    else show(current - 1, true);
  }
  function fromHash() {
    const n = parseInt(location.hash.slice(1), 10);
    return Number.isFinite(n) ? n - 1 : 0;
  }

  document.addEventListener("keydown", (e) => {
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    switch (e.key) {
      case "ArrowRight": case "PageDown": case " ": next(); e.preventDefault(); break;
      case "ArrowLeft": case "PageUp": prev(); e.preventDefault(); break;
      case "Home": show(0); break;
      case "End": show(slides.length - 1, true); break;
      case "n": case "N": panel.classList.toggle("open"); break;
      case "r": case "R": tell(slides[current], "play"); playRecording(slides[current]); break;
      case "f": case "F":
        if (document.fullscreenElement) document.exitFullscreen();
        else document.documentElement.requestFullscreen().catch(() => {});
        break;
      case "p": case "P": window.print(); break;
    }
  });
  // Keys pressed while an iframe has focus arrive here from the diagram page.
  window.addEventListener("message", (e) => {
    if (e.data && e.data.sketchKey) document.dispatchEvent(new KeyboardEvent("keydown", { key: e.data.sketchKey }));
  });
  let touchX = null;
  document.addEventListener("touchstart", (e) => (touchX = e.touches[0].clientX), { passive: true });
  document.addEventListener("touchend", (e) => {
    if (touchX === null) return;
    const dx = e.changedTouches[0].clientX - touchX;
    if (Math.abs(dx) > 40) (dx < 0 ? next : prev)();
    touchX = null;
  });
  // Depth theme (assets/depth.css): cards tilt a few degrees towards the pointer.
  if (document.querySelector(".deck.depth") && !matchMedia("(prefers-reduced-motion: reduce)").matches) {
    document.querySelectorAll(".deck.depth .card").forEach((c) => {
      c.addEventListener("mousemove", (e) => {
        const r = c.getBoundingClientRect();
        const x = (e.clientX - r.left) / r.width - 0.5, y = (e.clientY - r.top) / r.height - 0.5;
        c.style.transform = `perspective(900px) rotateY(${x * 9}deg) rotateX(${-y * 9}deg) translateZ(12px)`;
      });
      c.addEventListener("mouseleave", () => (c.style.transform = ""));
    });
  }
  // Depth theme: two small riders cross the floor on title and divider slides (decoration, aria-hidden).
  // An original line drawing: a rider on a bike with glowing lines and a light trail. Styled in depth.css.
  if (document.querySelector(".deck.depth")) {
    const bike = (c) => `<svg viewBox="0 0 72 30" width="72" height="30" fill="none" stroke="${c}" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
      <circle cx="13" cy="21" r="7"/><circle cx="57" cy="21" r="7"/>
      <path d="M13 21 L26 11 H44 L57 21"/><path d="M22 21 H48"/>
      <path d="M30 11 C33 4 40 3 45 7 L51 12"/><circle cx="47" cy="5" r="3.2"/>
      <path d="M36 11 L41 17" stroke-width="1.6"/></svg>`;
    document.querySelectorAll(".deck.depth .slide.lead, .deck.depth .slide.divider").forEach((s) => {
      const d = document.createElement("div");
      d.className = "riders"; d.setAttribute("aria-hidden", "true");
      d.innerHTML = `<span class="rider warm">${bike("currentColor")}</span><span class="rider cool">${bike("currentColor")}</span>`;
      s.appendChild(d);
    });
  }
  // The navigation hint fades out after a few seconds without pointer movement (styled in depth.css).
  let idle = 0;
  const wake = () => { document.body.classList.remove("nav-idle"); clearTimeout(idle); idle = setTimeout(() => document.body.classList.add("nav-idle"), 3500); };
  document.addEventListener("mousemove", wake);
  wake();
  window.addEventListener("resize", fit);
  window.addEventListener("hashchange", () => { if (fromHash() !== current) show(fromHash()); });
  window.addEventListener("beforeprint", () => slides.forEach((s) => { setSteps(s, stepsOf(s).length); tell(s, "stop"); }));
  fit();
  show(fromHash());
})();
