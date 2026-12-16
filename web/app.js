(function () {
  const $ = (id) => document.getElementById(id);
  document.documentElement.setAttribute("data-bs-theme", matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
  const esc = (s) => String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  const LV = ["University", "Program", "Major", "Class", "Student"];
  const LC = ["#7c3aed", "#2563eb", "#0d9488", "#d97706", "#16a34a"];
  const RULE = { pre: "Preorder: node → left → right", in: "Inorder: left → node → right", post: "Postorder: left → right → node" };

  /* =================== TREE VIEW =================== */
  let T = null, lay = null, step = 0, sel = -1, timer = null, tdeb = null;
  const order = () => (T ? ($("t_alg").value === "rec" ? T.recOrder : T.iterOrder) : []);
  const shortLabel = (n) => (n.level === 4 ? n.label.split(" (")[0] : n.label);

  // Posisi simpul: x = urutan inorder, y = kedalaman (cukup untuk pohon biner apa pun).
  function layout(nodes) {
    const depth = new Array(nodes.length).fill(0), xi = new Array(nodes.length).fill(0);
    let st = [0];
    while (st.length) {
      const i = st.pop(), n = nodes[i];
      if (n.right >= 0) { depth[n.right] = depth[i] + 1; st.push(n.right); }
      if (n.left >= 0) { depth[n.left] = depth[i] + 1; st.push(n.left); }
    }
    let k = 0, cur = 0;
    st = [];
    while (cur !== -1 || st.length) {
      while (cur !== -1) { st.push(cur); cur = nodes[cur].left; }
      cur = st.pop();
      xi[cur] = k++;
      cur = nodes[cur].right;
    }
    return { depth, xi, maxDepth: Math.max.apply(null, depth) };
  }

  async function loadTree() {
    stopPlay();
    $("t_err").classList.add("d-none");
    try {
      const res = await fetch("/api/tree?n=" + encodeURIComponent($("t_n").value) + "&order=" + $("t_order").value);
      const d = await res.json();
      if (!res.ok) throw new Error(d.error || "Request failed");
      T = d; lay = layout(d.nodes); step = 0; sel = -1;
      $("t_rule").textContent = RULE[d.order];
      $("t_verify").innerHTML = d.sameOrder
        ? '<span class="text-success">Iterative = recursive ✓ (verified by Go)</span>'
        : '<span class="text-warning">Iterative and recursive orders differ!</span>';
      drawTree();
      showInfo(-1);
    } catch (e) {
      $("t_err").textContent = e.message;
      $("t_err").classList.remove("d-none");
    }
  }

  function drawTree() {
    const N = T.nodes, gx = 40, gy = 62, pad = 28, r = 16, o = order();
    const rank = new Array(N.length).fill(-1);
    o.forEach((id, k) => (rank[id] = k));
    const X = (i) => pad + lay.xi[i] * gx + gx / 2, Y = (i) => pad + lay.depth[i] * gy + r;
    const W = N.length * gx + pad * 2, H = (lay.maxDepth + 1) * gy + pad * 2;
    let e = "", g = "";
    N.forEach((n, i) => {
      [["left", n.left], ["right", n.right]].forEach(([side, c]) => {
        if (c >= 0) {
          const done = rank[i] < step && rank[c] < step ? " done" : "";
          e += `<line class="edge ${side}${done}" x1="${X(i)}" y1="${Y(i)}" x2="${X(c)}" y2="${Y(c)}"/>`;
        }
      });
    });
    N.forEach((n, i) => {
      const vis = rank[i] < step, cur = rank[i] === step - 1;
      const cls = "tn " + (vis ? "visited" : "pending") + (cur ? " current" : "") + (i === sel ? " sel" : "");
      g += `<g class="${cls}" data-id="${i}"><title>${esc(n.label)}</title><circle cx="${X(i)}" cy="${Y(i)}" r="${r}" fill="${LC[n.level]}"/><text x="${X(i)}" y="${Y(i)}">${vis ? rank[i] + 1 : LV[n.level][0]}</text></g>`;
    });
    $("t_svg").innerHTML = `<svg width="${W}" height="${H}" viewBox="0 0 ${W} ${H}" role="img" aria-label="Binary tree">${e}${g}</svg>`;
    $("t_chips").innerHTML = o.slice(0, step).map((id, k) =>
      `<span class="chip${k === step - 1 ? " last" : ""}" data-id="${id}" style="background:${LC[N[id].level]}">${k + 1}. ${esc(shortLabel(N[id]))}</span>`).join("")
      || '<span class="text-body-secondary small">Press Play or Step.</span>';
    $("t_count").textContent = "(" + step + "/" + o.length + ")";
    $("t_legend").innerHTML = LV.map((n, i) => `<span class="lg"><i style="background:${LC[i]}"></i>${n}</span>`).join("")
      + '<span class="text-body-secondary">Letter = level, number = visit order. Click a node for details.</span>';
  }

  function showInfo(id) {
    const box = $("t_info");
    if (id < 0 || !T) { box.innerHTML = '<span class="text-body-secondary">Click a node in the tree.</span>'; return; }
    const n = T.nodes[id], lab = (i) => (i >= 0 ? esc(shortLabel(T.nodes[i])) : "none");
    const pos = order().indexOf(id) + 1;
    box.innerHTML = `<div class="fw-semibold mb-1">${esc(n.label)}</div>
      <span class="badge mb-2" style="background:${LC[n.level]}">${LV[n.level]}</span>
      <dl class="row small mb-0">
        <dt class="col-6">${n.level === 4 ? "Average score" : "Students below"}</dt><dd class="col-6">${n.level === 4 ? n.avg.toFixed(1) : n.students}</dd>
        ${n.level < 4 && n.students ? `<dt class="col-6">Average score</dt><dd class="col-6">${n.avg.toFixed(1)}</dd>` : ""}
        <dt class="col-6">Left (first child)</dt><dd class="col-6">${lab(n.left)}</dd>
        <dt class="col-6">Right (next sibling)</dt><dd class="col-6">${lab(n.right)}</dd>
        <dt class="col-6">Visit position</dt><dd class="col-6">${pos} of ${T.nodes.length}</dd>
      </dl>`;
  }

  function setStep(s) {
    step = Math.max(0, Math.min(s, order().length));
    drawTree();
    if (step >= order().length) stopPlay();
  }
  function startPlay() {
    if (!T) return;
    if (step >= order().length) setStep(0);
    $("t_play").textContent = "⏸ Pause";
    timer = setInterval(() => setStep(step + 1), 420);
  }
  function stopPlay() {
    clearInterval(timer);
    timer = null;
    $("t_play").textContent = "▶ Play";
  }
  function pick(e) {
    const t = e.target.closest("[data-id]");
    if (!t || !T) return;
    sel = +t.dataset.id;
    drawTree();
    showInfo(sel);
  }

  $("t_play").addEventListener("click", () => (timer ? stopPlay() : startPlay()));
  $("t_step").addEventListener("click", () => { stopPlay(); setStep(step + 1); });
  $("t_reset").addEventListener("click", () => { stopPlay(); setStep(0); });
  $("t_all").addEventListener("click", () => { stopPlay(); setStep(order().length); });
  $("t_order").addEventListener("change", loadTree);
  $("t_alg").addEventListener("change", () => { stopPlay(); if (T) drawTree(); });
  $("t_n").addEventListener("input", () => { clearTimeout(tdeb); tdeb = setTimeout(loadTree, 500); });
  $("t_svg").addEventListener("click", pick);
  $("t_chips").addEventListener("click", pick);
  loadTree();

  /* =================== BENCHMARK =================== */
  const GREEN = "#16a34a", ORANGE = "#f97316";
  let charts = {}, last = null, ctrl = null, timer2 = null, seq = 0;
  const fmt = (v) => (v > 0 ? Number(v.toPrecision(3)).toString() : "-");
  const nsPer = (ms, nodes) => (ms > 0 ? ms * 1e6 / nodes : 0);

  document.querySelectorAll(".preset").forEach((a) =>
    a.addEventListener("click", (e) => { e.preventDefault(); $("sizes").value = a.dataset.s; schedule(100); })
  );
  $("log").addEventListener("change", () => last && drawCharts(last));
  $("tab-bench").addEventListener("shown.bs.tab", () => { if (!last) run(); });

  async function run() {
    if (ctrl) ctrl.abort();
    ctrl = new AbortController();
    const my = ++seq, btn = $("go");
    btn.disabled = true;
    btn.textContent = "Computing…";
    $("err").classList.add("d-none");
    const p = new URLSearchParams({ sizes: $("sizes").value, method: $("method").value, order: $("order").value, shape: $("shape").value, reps: $("reps").value });
    try {
      const res = await fetch("/api/benchmark?" + p.toString(), { signal: ctrl.signal });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Request failed");
      if (my !== seq) return;
      last = data;
      render(data);
    } catch (err) {
      if (err.name === "AbortError") return;
      $("err").textContent = err.message;
      $("err").classList.remove("d-none");
    } finally {
      if (my === seq) { btn.disabled = false; btn.textContent = "Run"; }
    }
  }
  function schedule(ms) { clearTimeout(timer2); timer2 = setTimeout(run, ms); }

  $("f").addEventListener("submit", (e) => { e.preventDefault(); run(); });
  ["sizes", "method", "order", "shape", "reps"].forEach((id) =>
    $(id).addEventListener(id === "sizes" || id === "reps" ? "input" : "change", () => schedule(800))
  );

  function td(text, cls) {
    const c = document.createElement("td");
    c.textContent = text;
    if (cls) c.className = cls;
    return c;
  }

  function render(d) {
    $("out").classList.remove("d-none");
    const parts = [];
    if (d.method !== "rec") parts.push("Iterative " + (d.iterFit.valid ? d.iterFit.class : "(not enough data)"));
    if (d.method !== "iter") parts.push("Recursive " + (d.recFit.valid ? d.recFit.class : "(not enough data)"));
    const sm = $("summary");
    sm.textContent = "Measured complexity class: " + parts.join("  ·  ");
    if (!(d.method !== "rec" ? d.iterFit.valid : d.recFit.valid)) sm.textContent += " (enter at least 3 sizes with n ≥ 100)";

    const v = $("verify");
    v.className = "alert py-2 " + (d.sameOrder ? "alert-success" : "alert-warning");
    v.textContent = d.sameOrder
      ? "Iterative and recursive visit orders match ✓ (verified by Go)"
      : "Iterative and recursive visit orders differ; check the implementation.";

    const fit = $("fit");
    fit.replaceChildren();
    const rows = [];
    if (d.method !== "rec") rows.push(["Iterative", d.iterFit]);
    if (d.method !== "iter") rows.push(["Recursive", d.recFit]);
    rows.forEach(([name, f]) => {
      const tr = document.createElement("tr");
      tr.append(td(name), td("Θ(n)"), td("O(h)"), td(f.valid ? f.slope.toFixed(2) : "-"), td(f.valid ? f.r2.toFixed(3) : "-"), td(f.class, "fw-semibold"));
      fit.append(tr);
    });

    const tb = $("tb");
    tb.replaceChildren();
    d.results.forEach((r) => {
      const tr = document.createElement("tr");
      const ratio = r.iterMs > 0 && r.recMs > 0 ? (r.recMs / r.iterMs).toFixed(2) + "×" : "-";
      tr.append(td(r.n, "text-start"), td(r.nodes), td(fmt(r.iterMs)), td(fmt(r.recMs)), td(ratio), td(fmt(nsPer(r.iterMs, r.nodes))), td(fmt(nsPer(r.recMs, r.nodes))));
      tb.append(tr);
    });

    const pv = $("pv");
    pv.replaceChildren();
    (d.preview || []).forEach((t) => { const li = document.createElement("li"); li.textContent = t; pv.append(li); });
    drawCharts(d);
  }

  function drawCharts(d) {
    const logScale = $("log").checked, text = getComputedStyle(document.body).color, grid = "rgba(128,128,128,.25)";
    const series = (conv) => d.results.filter((r) => conv(r) > 0).map((r) => ({ x: r.n, y: conv(r) }));
    const sets = (c1, c2) => {
      const out = [];
      if (d.method !== "rec") out.push({ label: "Iterative", data: series(c1), borderColor: GREEN, backgroundColor: GREEN, tension: 0.15 });
      if (d.method !== "iter") out.push({ label: "Recursive", data: series(c2), borderColor: ORANGE, backgroundColor: ORANGE, tension: 0.15 });
      return out;
    };
    const opts = (ytitle, log) => ({
      responsive: true, maintainAspectRatio: false, parsing: false, color: text,
      scales: {
        x: { type: log ? "logarithmic" : "linear", title: { display: true, text: "Input size n", color: text }, ticks: { color: text }, grid: { color: grid } },
        y: { type: log ? "logarithmic" : "linear", beginAtZero: !log, title: { display: true, text: ytitle, color: text }, ticks: { color: text }, grid: { color: grid } },
      },
      plugins: { legend: { labels: { color: text } } },
    });
    const make = (id, datasets, o) => {
      if (charts[id]) charts[id].destroy();
      charts[id] = new Chart($(id), { type: "line", data: { datasets }, options: o });
    };
    make("c1", sets((r) => r.iterMs, (r) => r.recMs), opts("Time (ms)", logScale));
    make("c2", sets((r) => nsPer(r.iterMs, r.nodes), (r) => nsPer(r.recMs, r.nodes)), opts("ns per node", false));
  }
})();