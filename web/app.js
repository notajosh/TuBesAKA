(function () {
  const $ = (id) => document.getElementById(id);
  const dark = window.matchMedia("(prefers-color-scheme: dark)").matches;
  document.documentElement.setAttribute("data-bs-theme", dark ? "dark" : "light");

  const GREEN = "#198754", ORANGE = "#fd7e14";
  let charts = {}, last = null;

  const fmt = (v) => (v > 0 ? Number(v.toPrecision(3)).toString() : "-");
  const nsPer = (ms, nodes) => (ms > 0 ? ms * 1e6 / nodes : 0);

  document.querySelectorAll(".preset").forEach((a) =>
    a.addEventListener("click", (e) => { e.preventDefault(); $("sizes").value = a.dataset.s; })
  );
  $("log").addEventListener("change", () => last && drawCharts(last));

  let ctrl = null, timer = null, seq = 0;

  async function run() {
    if (ctrl) ctrl.abort();
    ctrl = new AbortController();
    const my = ++seq;
    const btn = $("go");
    btn.disabled = true;
    btn.textContent = "Computing…";
    $("err").classList.add("d-none");
    const p = new URLSearchParams({
      sizes: $("sizes").value, method: $("method").value, order: $("order").value,
      shape: $("shape").value, reps: $("reps").value,
    });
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
      if (my === seq) {
        btn.disabled = false;
        btn.textContent = "Run";
      }
    }
  }

  // Tombol manual, plus otomatis: jalan saat halaman dibuka dan setiap input berubah.
  $("f").addEventListener("submit", (e) => { e.preventDefault(); run(); });
  ["sizes", "method", "order", "shape", "reps"].forEach((id) =>
    $(id).addEventListener(id === "sizes" || id === "reps" ? "input" : "change", () => {
      clearTimeout(timer);
      timer = setTimeout(run, 800);
    })
  );
  document.querySelectorAll(".preset").forEach((a) =>
    a.addEventListener("click", () => { clearTimeout(timer); timer = setTimeout(run, 100); })
  );
  run();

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
      tr.append(td(name), td("Θ(n)"), td("O(h)"),
        td(f.valid ? f.slope.toFixed(2) : "-"), td(f.valid ? f.r2.toFixed(3) : "-"), td(f.class, "fw-semibold"));
      fit.append(tr);
    });

    const tb = $("tb");
    tb.replaceChildren();
    d.results.forEach((r) => {
      const tr = document.createElement("tr");
      const ratio = r.iterMs > 0 && r.recMs > 0 ? (r.recMs / r.iterMs).toFixed(2) + "×" : "-";
      tr.append(td(r.n, "text-start"), td(r.nodes), td(fmt(r.iterMs)), td(fmt(r.recMs)), ratio === "-" ? td("-") : td(ratio),
        td(fmt(nsPer(r.iterMs, r.nodes))), td(fmt(nsPer(r.recMs, r.nodes))));
      tb.append(tr);
    });

    const pv = $("pv");
    pv.replaceChildren();
    (d.preview || []).forEach((t) => { const li = document.createElement("li"); li.textContent = t; pv.append(li); });

    drawCharts(d);
  }

  function drawCharts(d) {
    const logScale = $("log").checked;
    const text = getComputedStyle(document.body).color;
    const grid = "rgba(128,128,128,.25)";
    const series = (key, conv) => d.results.filter((r) => conv(r) > 0).map((r) => ({ x: r.n, y: conv(r) }));
    const sets = (conv1, conv2) => {
      const out = [];
      if (d.method !== "rec") out.push({ label: "Iterative", data: series("iterMs", conv1), borderColor: GREEN, backgroundColor: GREEN, tension: 0.15 });
      if (d.method !== "iter") out.push({ label: "Recursive", data: series("recMs", conv2), borderColor: ORANGE, backgroundColor: ORANGE, tension: 0.15 });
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