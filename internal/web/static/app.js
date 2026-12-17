(() => {
  const state = {
    os: "linux",
    uinputOk: false,
    uinputMessage: "",
    devices: [],
    selectedDevices: new Set(),
    g502Controls: [],
    xboxControls: [],
    profiles: [],
    profile: null,
    activeLayer: "base", // "base" | "shift"
    selectedInput: null,
    dirty: false,
    running: false,
    simulated: false,
    grabbed: false,
    shiftActive: false,
    learning: false,
    learnRowIndex: null,
    eventSource: null,
  };

  const $ = (id) => document.getElementById(id);

  // ---------- API Helpers ----------
  async function api(method, path, body) {
    const opts = { method, headers: {} };
    if (body !== undefined) {
      opts.headers["Content-Type"] = "application/json";
      opts.body = JSON.stringify(body);
    }
    const res = await fetch(path, opts);
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      throw new Error(data.error || `HTTP ${res.status}`);
    }
    return data;
  }

  let bannerTimer = null;
  function showBanner(msg, kind = "info", durationMs = 4500) {
    const el = $("banner");
    if (!msg) {
      el.classList.add("hidden");
      return;
    }
    el.textContent = msg;
    el.className = `banner ${kind}`;
    el.classList.remove("hidden");
    clearTimeout(bannerTimer);
    if (durationMs > 0) {
      bannerTimer = setTimeout(() => el.classList.add("hidden"), durationMs);
    }
  }

  // ---------- Bootstrap ----------
  async function bootstrap() {
    try {
      const data = await api("GET", "/api/bootstrap");
      state.os = data.os;
      state.uinputOk = data.uinputOk;
      state.uinputMessage = data.uinputMessage;
      state.devices = data.devices || [];
      state.g502Controls = data.g502Controls || [];
      state.xboxControls = data.xboxControls || [];
      state.profiles = data.profiles || [];
      state.profile = structuredClone(data.activeProfile);

      autoSelectDevices();
      if (!state.uinputOk) {
        $("chk-sim-mode").checked = true;
      }

      renderUInputStatus();
      renderDevices();
      renderProfileSelector();
      renderActiveProfile();
      applyTelemetry(data.status);

      if (data.recentLogs && data.recentLogs.length > 0) {
        $("event-log").innerHTML = "";
        data.recentLogs.forEach(appendEventLog);
      }

      connectSSE();
    } catch (err) {
      showBanner(`Failed to initialize UI: ${err.message}`, "error", 0);
    }
  }

  function autoSelectDevices() {
    state.selectedDevices.clear();
    const g502s = state.devices.filter((d) => d.isG502 && d.readable);
    if (g502s.length > 0) {
      g502s.forEach((d) => state.selectedDevices.add(d.path));
      return;
    }
    const mice = state.devices.filter((d) => d.hasMouseBtns && d.readable);
    if (mice.length > 0) {
      state.selectedDevices.add(mice[0].path);
    }
  }

  // ---------- SSE Live Stream ----------
  function connectSSE() {
    if (state.eventSource) {
      state.eventSource.close();
    }
    const es = new EventSource("/api/events");
    state.eventSource = es;

    es.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data);
        applyTelemetry(msg);
      } catch (_) {}
    };

    es.onerror = () => {
      // Browser EventSource reconnects automatically.
    };
  }

  function applyTelemetry(t) {
    if (!t) return;
    state.running = !!t.running;
    state.simulated = !!t.simulated;
    state.grabbed = !!t.grabbed;
    state.shiftActive = !!t.shiftActive;
    state.learning = !!t.learning;

    // Status pill & main buttons
    const pill = $("status-pill");
    const statusText = $("status-text");
    const runBtn = $("btn-toggle-run");
    const grabBtn = $("btn-grab");

    if (state.running) {
      pill.className = `status-pill ${state.simulated ? "sim" : "running"}`;
      statusText.textContent = state.simulated
        ? "Running (Simulation)"
        : `Running (${t.deviceName || "Xbox One"})`;
      runBtn.textContent = "Stop Virtual Xbox";
      runBtn.classList.add("stop");
      grabBtn.disabled = state.simulated;
    } else {
      pill.className = "status-pill stopped";
      statusText.textContent = "Stopped";
      runBtn.textContent = "Start Virtual Xbox";
      runBtn.classList.remove("stop");
      grabBtn.disabled = true;
    }

    grabBtn.textContent = `Grab Mouse: ${state.grabbed ? "ON" : "OFF"}`;
    grabBtn.classList.toggle("active-grab", state.grabbed);

    $("shift-pill").classList.toggle("hidden", !state.shiftActive);
    document.querySelector('.tab[data-layer="shift"]').classList.toggle("shift-live", state.shiftActive);
    $("learn-banner").classList.toggle("hidden", !state.learning);

    if (t.message) {
      showBanner(t.message, t.message.toLowerCase().includes("emergency") ? "error" : "info", 4000);
    }

    if (t.event) {
      appendEventLog(t.event);
    }

    updateG502Live(t.activeInputs || []);
    updateXboxLive(t.xboxState || {});
  }

  // ---------- Hardware SVG Live Visualization ----------
  function updateG502Live(activeInputs) {
    const activeSet = new Set(activeInputs);
    document.querySelectorAll("#g502-svg .hw-btn").forEach((el) => {
      const inp = el.dataset.input;
      el.classList.toggle("active", activeSet.has(inp));
    });
    document.querySelectorAll("#bindings-tbody tr").forEach((tr) => {
      tr.classList.toggle("live-active", activeSet.has(tr.dataset.input));
    });
  }

  function updateXboxLive(st) {
    const setBtn = (id, on) => {
      const el = $(id);
      if (el) el.classList.toggle("active", !!on);
    };

    setBtn("xb-a", st.A);
    setBtn("xb-b", st.B);
    setBtn("xb-x", st.X);
    setBtn("xb-y", st.Y);
    setBtn("xb-lb", st.LB);
    setBtn("xb-rb", st.RB);
    setBtn("xb-ls", st.LS);
    setBtn("xb-rs", st.RS);
    setBtn("xb-view", st.VIEW);
    setBtn("xb-menu", st.MENU);
    setBtn("xb-guide", st.GUIDE);

    setBtn("xb-dpad-left", (st.DPAD_X || 0) < 0);
    setBtn("xb-dpad-right", (st.DPAD_X || 0) > 0);
    setBtn("xb-dpad-up", (st.DPAD_Y || 0) < 0);
    setBtn("xb-dpad-down", (st.DPAD_Y || 0) > 0);

    // Triggers (0..1023 Xbox One 10-bit -> 0..58 px width)
    const lt = st.LT || 0;
    const rt = st.RT || 0;
    $("xb-lt-fill").setAttribute("width", ((lt / 1023) * 58).toFixed(1));
    $("xb-rt-fill").setAttribute("width", ((rt / 1023) * 58).toFixed(1));

    // Analog Sticks (-32768..32767 -> +/-14px travel inside 28px well)
    const lx = st.LX || 0;
    const ly = st.LY || 0;
    const rx = st.RX || 0;
    const ry = st.RY || 0;

    const lsKnob = $("xb-ls");
    lsKnob.setAttribute("cx", (96 + (lx / 32768) * 14).toFixed(1));
    lsKnob.setAttribute("cy", (116 + (ly / 32768) * 14).toFixed(1));

    const rsKnob = $("xb-rs");
    rsKnob.setAttribute("cx", (242 + (rx / 32768) * 14).toFixed(1));
    rsKnob.setAttribute("cy", (160 + (ry / 32768) * 14).toFixed(1));

    $("readout-ls").textContent = `${lx}, ${ly}`;
    $("readout-rs").textContent = `${rx}, ${ry}`;
    $("readout-tr").textContent = `${lt} / ${rt}`;
  }

  function appendEventLog(ev) {
    const container = $("event-log");
    const empty = container.querySelector(".log-empty");
    if (empty) empty.remove();

    const row = document.createElement("div");
    row.className = "log-row";
    row.innerHTML = `
      <span class="log-time">${esc(ev.time)}</span>
      <span class="log-input">${esc(ev.input)}</span>
      <span class="log-arrow">→</span>
      <span class="log-action">${esc(ev.action)}</span>
      <span class="log-layer">[${esc(ev.layer)}]</span>
      <span class="log-val">${esc(ev.value)}</span>
    `;
    container.appendChild(row);
    while (container.children.length > 60) {
      container.removeChild(container.firstChild);
    }
    container.scrollTop = container.scrollHeight;
  }

  // ---------- Rendering ----------
  function renderUInputStatus() {
    const el = $("uinput-status");
    if (state.uinputOk) {
      el.className = "uinput-box ok";
      el.textContent = `✓ Virtual Xbox driver ready (${state.uinputMessage})`;
    } else {
      el.className = "uinput-box warn";
      el.textContent = `⚠ ${state.uinputMessage}`;
    }
  }

  function renderDevices() {
    const list = $("device-list");
    list.innerHTML = "";
    if (!state.devices.length) {
      list.innerHTML = `<div class="card-sub">No /dev/input/event* devices found. Use Simulation Mode or check permissions.</div>`;
      return;
    }

    // Put G502 and mouse devices first.
    const sorted = [...state.devices].sort((a, b) => {
      if (a.isG502 !== b.isG502) return a.isG502 ? -1 : 1;
      if (a.hasMouseBtns !== b.hasMouseBtns) return a.hasMouseBtns ? -1 : 1;
      return a.path.localeCompare(b.path);
    });

    sorted.forEach((d) => {
      const label = document.createElement("label");
      label.className = `device-item ${d.isG502 ? "g502" : ""} ${d.readable ? "" : "unreadable"}`;

      const cb = document.createElement("input");
      cb.type = "checkbox";
      cb.checked = state.selectedDevices.has(d.path);
      cb.disabled = !d.readable;
      cb.addEventListener("change", () => {
        if (cb.checked) state.selectedDevices.add(d.path);
        else state.selectedDevices.delete(d.path);
      });

      const caps = [];
      if (d.hasRelAxes) caps.push("Motion/Wheel");
      if (d.hasMouseBtns) caps.push("Mouse Btns");
      if (d.hasKeys) caps.push("Keys");
      if (!d.readable) caps.push(`No permission: ${d.error || "denied"}`);

      const meta = document.createElement("div");
      meta.className = "device-meta";
      meta.innerHTML = `
        <span class="device-name">${esc(d.name || d.path)}${d.isG502 ? '<span class="g502-pill">G502</span>' : ""}</span>
        <span class="device-sub">${esc(d.path)} · ${esc(caps.join(", ") || "input")}</span>
      `;

      label.appendChild(cb);
      label.appendChild(meta);
      list.appendChild(label);
    });
  }

  function renderProfileSelector() {
    const sel = $("profile-select");
    sel.innerHTML = "";
    state.profiles.forEach((p) => {
      const opt = document.createElement("option");
      opt.value = p.id;
      opt.textContent = p.builtIn ? `${p.name} (Preset)` : p.name;
      if (state.profile && p.id === state.profile.id) opt.selected = true;
      sel.appendChild(opt);
    });
  }

  function currentLayer() {
    return state.activeLayer === "shift" ? state.profile.shift : state.profile.base;
  }

  function setDirty(v) {
    state.dirty = v;
    $("dirty-indicator").classList.toggle("hidden", !v);
  }

  function renderActiveProfile() {
    if (!state.profile) return;

    $("profile-name").value = state.profile.name || "";
    $("profile-desc").textContent = state.profile.description || "";
    $("input-scroll-pulse").value = state.profile.scrollPulseMs || 90;

    const layerLabel = state.activeLayer === "shift" ? "Shift Layer (Layer 2)" : "Base Layer (Layer 1)";
    $("bindings-title").textContent = `${layerLabel} Bindings`;
    $("stick-title").textContent = `Optical Sensor → Stick (${state.activeLayer === "shift" ? "Shift" : "Base"})`;

    renderStickPanel();
    renderBindingsTable();
    renderG502Labels();
    setDirty(state.dirty);
  }

  function renderG502Labels() {
    const layer = currentLayer();
    const map = {};
    (layer.bindings || []).forEach((b) => {
      if (b.input && b.target) map[b.input] = b.target;
    });

    const lmbLbl = $("lbl-BTN_LEFT");
    const rmbLbl = $("lbl-BTN_RIGHT");
    if (lmbLbl) lmbLbl.textContent = map["BTN_LEFT"] || "—";
    if (rmbLbl) rmbLbl.textContent = map["BTN_RIGHT"] || "—";

    document.querySelectorAll("#g502-svg .hw-btn").forEach((el) => {
      const inp = el.dataset.input;
      el.classList.toggle("selected", inp === state.selectedInput);
      const tgt = map[inp] || "Unmapped";
      el.setAttribute("title", `${inp} → ${tgt}`);
    });
  }

  function renderStickPanel() {
    const stick = currentLayer().mouseStick;
    $("stick-target").value = stick.target || "NONE";
    $("stick-mode").value = stick.mode || "velocity";
    $("stick-sens").value = stick.sensitivity ?? 1.4;
    $("val-sens").textContent = Number($("stick-sens").value).toFixed(2);
    $("stick-decay").value = stick.decay ?? 0.22;
    $("val-decay").textContent = Number($("stick-decay").value).toFixed(2);
    $("stick-deadzone").value = stick.deadzone ?? 0.04;
    $("val-deadzone").textContent = Number($("stick-deadzone").value).toFixed(2);
    $("stick-inv-x").checked = !!stick.invertX;
    $("stick-inv-y").checked = !!stick.invertY;

    $("stick-decay").disabled = stick.mode === "deflection";
  }

  function buildInputOptions(selectedVal) {
    const frag = document.createDocumentFragment();
    const known = new Set();

    const groups = {};
    state.g502Controls.forEach((c) => {
      known.add(c.id);
      if (!groups[c.category]) groups[c.category] = [];
      groups[c.category].push(c);
    });

    Object.entries(groups).forEach(([cat, items]) => {
      const og = document.createElement("optgroup");
      og.label = `G502 ${cat}`;
      items.forEach((c) => {
        const opt = document.createElement("option");
        opt.value = c.id;
        opt.textContent = `${c.g502Name} (${c.id})`;
        if (c.id === selectedVal) opt.selected = true;
        og.appendChild(opt);
      });
      frag.appendChild(og);
    });

    // Extra F13-F24 & keyboard keys often assigned in Piper
    const extraKeys = ["KEY_F14", "KEY_F15", "KEY_F16", "KEY_F17", "KEY_F18", "KEY_F19", "KEY_F20"];
    const ogExtra = document.createElement("optgroup");
    ogExtra.label = "Onboard Keyboard Keys (Piper)";
    extraKeys.forEach((k) => {
      known.add(k);
      const opt = document.createElement("option");
      opt.value = k;
      opt.textContent = k;
      if (k === selectedVal) opt.selected = true;
      ogExtra.appendChild(opt);
    });
    frag.appendChild(ogExtra);

    // If user captured a custom key/button not in preset list, keep it selectable!
    if (selectedVal && !known.has(selectedVal)) {
      const opt = document.createElement("option");
      opt.value = selectedVal;
      opt.textContent = `${selectedVal} (Captured)`;
      opt.selected = true;
      frag.insertBefore(opt, frag.firstChild);
    }

    return frag;
  }

  function buildTargetOptions(selectedVal) {
    const frag = document.createDocumentFragment();
    const noneOpt = document.createElement("option");
    noneOpt.value = "";
    noneOpt.textContent = "— Disabled / Unmapped —";
    if (!selectedVal) noneOpt.selected = true;
    frag.appendChild(noneOpt);

    const groups = {};
    state.xboxControls.forEach((c) => {
      if (!groups[c.category]) groups[c.category] = [];
      groups[c.category].push(c);
    });

    Object.entries(groups).forEach(([cat, items]) => {
      const og = document.createElement("optgroup");
      og.label = cat;
      items.forEach((c) => {
        const opt = document.createElement("option");
        opt.value = c.id;
        opt.textContent = c.label;
        if (c.id === selectedVal) opt.selected = true;
        og.appendChild(opt);
      });
      frag.appendChild(og);
    });
    return frag;
  }

  function renderBindingsTable() {
    const tbody = $("bindings-tbody");
    tbody.innerHTML = "";
    const bindings = currentLayer().bindings || [];

    if (bindings.length === 0) {
      const tr = document.createElement("tr");
      tr.innerHTML = `<td colspan="4" class="card-sub" style="padding:14px;text-align:center;">No bindings in this layer yet. Click <strong>Capture G502 Button</strong> or <strong>+ Add Row</strong>.</td>`;
      tbody.appendChild(tr);
      return;
    }

    bindings.forEach((b, idx) => {
      const tr = document.createElement("tr");
      tr.dataset.input = b.input;
      if (b.input === state.selectedInput) tr.classList.add("highlighted");

      // Input column
      const tdInput = document.createElement("td");
      const inputWrap = document.createElement("div");
      inputWrap.className = "input-cell";
      const selIn = document.createElement("select");
      selIn.appendChild(buildInputOptions(b.input));
      selIn.addEventListener("change", () => {
        b.input = selIn.value;
        tr.dataset.input = b.input;
        setDirty(true);
        renderG502Labels();
      });

      const btnCap = document.createElement("button");
      btnCap.className = "btn btn-sm btn-secondary";
      btnCap.textContent = "Learn";
      btnCap.title = "Press any G502 button to assign to this row";
      btnCap.addEventListener("click", () => startLearnForRow(idx));

      inputWrap.appendChild(selIn);
      inputWrap.appendChild(btnCap);
      tdInput.appendChild(inputWrap);

      // Target column
      const tdTarget = document.createElement("td");
      const selTgt = document.createElement("select");
      selTgt.appendChild(buildTargetOptions(b.target));
      selTgt.addEventListener("change", () => {
        b.target = selTgt.value;
        setDirty(true);
        renderG502Labels();
      });
      tdTarget.appendChild(selTgt);

      // Mode column
      const tdMode = document.createElement("td");
      const selMode = document.createElement("select");
      selMode.innerHTML = `
        <option value="hold">Hold</option>
        <option value="toggle">Toggle</option>
      `;
      selMode.value = b.mode || "hold";
      selMode.addEventListener("change", () => {
        b.mode = selMode.value;
        setDirty(true);
      });
      tdMode.appendChild(selMode);

      // Actions column
      const tdAct = document.createElement("td");
      const actWrap = document.createElement("div");
      actWrap.className = "row-actions";

      const btnTest = document.createElement("button");
      btnTest.className = "btn btn-sm btn-secondary";
      btnTest.textContent = "Test";
      btnTest.title = "Simulate pressing this input";
      btnTest.addEventListener("pointerdown", () => testInput(b.input, true));
      btnTest.addEventListener("pointerup", () => testInput(b.input, false));
      btnTest.addEventListener("pointerleave", () => testInput(b.input, false));

      const btnDel = document.createElement("button");
      btnDel.className = "btn btn-sm btn-danger";
      btnDel.textContent = "✕";
      btnDel.title = "Remove binding";
      btnDel.addEventListener("click", () => {
        currentLayer().bindings.splice(idx, 1);
        setDirty(true);
        renderBindingsTable();
        renderG502Labels();
      });

      actWrap.appendChild(btnTest);
      actWrap.appendChild(btnDel);
      tdAct.appendChild(actWrap);

      tr.appendChild(tdInput);
      tr.appendChild(tdTarget);
      tr.appendChild(tdMode);
      tr.appendChild(tdAct);
      tbody.appendChild(tr);
    });
  }

  // ---------- Actions ----------
  async function toggleRun() {
    try {
      if (state.running) {
        await api("POST", "/api/stop");
        return;
      }
      const simulate = $("chk-sim-mode").checked;
      const devices = Array.from(state.selectedDevices);
      if (!simulate && devices.length === 0) {
        showBanner("Select at least one readable input device, or check Simulation Mode.", "error");
        return;
      }
      await api("POST", "/api/start", { devices, simulate, grab: false });
    } catch (err) {
      showBanner(err.message, "error", 7000);
    }
  }

  async function toggleGrab() {
    try {
      await api("POST", "/api/grab", { grab: !state.grabbed });
    } catch (err) {
      showBanner(err.message, "error");
    }
  }

  async function saveProfile(asNew = false) {
    try {
      const p = structuredClone(state.profile);
      p.name = $("profile-name").value.trim() || "Custom G502 Profile";
      p.scrollPulseMs = parseInt($("input-scroll-pulse").value, 10) || 90;
      if (asNew) {
        const customName = prompt("Enter name for new profile:", `${p.name} Copy`);
        if (!customName || !customName.trim()) return;
        p.id = "";
        p.name = customName.trim();
        p.builtIn = false;
      }

      const res = await api("POST", "/api/profiles", { profile: p, activate: true });
      state.profiles = res.profiles;
      state.profile = structuredClone(res.activeProfile);
      setDirty(false);
      renderProfileSelector();
      renderActiveProfile();
      showBanner(`Saved and activated "${state.profile.name}"`, "success", 3000);
    } catch (err) {
      showBanner(`Save failed: ${err.message}`, "error");
    }
  }

  async function switchProfile(id) {
    try {
      const res = await api("POST", "/api/profiles/activate", { id });
      state.profile = structuredClone(res.activeProfile);
      setDirty(false);
      renderProfileSelector();
      renderActiveProfile();
    } catch (err) {
      showBanner(err.message, "error");
    }
  }

  async function deleteOrResetProfile() {
    if (!state.profile) return;
    const msg = state.profile.builtIn
      ? `Reset "${state.profile.name}" back to factory defaults?`
      : `Delete custom profile "${state.profile.name}"?`;
    if (!confirm(msg)) return;

    try {
      const res = await api("DELETE", `/api/profiles/${encodeURIComponent(state.profile.id)}`);
      state.profiles = res.profiles;
      state.profile = structuredClone(res.activeProfile);
      setDirty(false);
      renderProfileSelector();
      renderActiveProfile();
      showBanner(res.reset ? "Preset reset to defaults" : "Profile deleted", "info");
    } catch (err) {
      showBanner(err.message, "error");
    }
  }

  async function startLearnForRow(rowIndex) {
    if (!state.running) {
      showBanner("Start Virtual Xbox (or Simulation Mode) first so the app can listen to your G502.", "error");
      return;
    }
    state.learnRowIndex = rowIndex;
    $("learn-banner").classList.remove("hidden");
    try {
      const res = await api("POST", "/api/learn");
      const captured = res.input;
      const bindings = currentLayer().bindings;

      if (rowIndex === null || rowIndex === undefined) {
        const existingIdx = bindings.findIndex((b) => b.input === captured);
        if (existingIdx >= 0) {
          state.selectedInput = captured;
          showBanner(`Captured ${captured} (already bound in this layer — highlighted)`, "info");
        } else {
          bindings.push({ input: captured, target: "A", mode: "hold" });
          state.selectedInput = captured;
          setDirty(true);
          showBanner(`Captured ${captured} — choose its Xbox control and click Apply & Save`, "success");
        }
      } else if (bindings[rowIndex]) {
        bindings[rowIndex].input = captured;
        state.selectedInput = captured;
        setDirty(true);
        showBanner(`Row updated to ${captured}`, "success");
      }

      renderBindingsTable();
      renderG502Labels();
    } catch (err) {
      showBanner(err.message, "error");
    } finally {
      $("learn-banner").classList.add("hidden");
      state.learnRowIndex = null;
    }
  }

  async function testInput(inputID, pressed) {
    if (!state.running) return;
    try {
      await api("POST", "/api/simulate/input", { input: inputID, pressed });
    } catch (_) {}
  }

  function exportProfile() {
    if (!state.profile) return;
    const blob = new Blob([JSON.stringify(state.profile, null, 2)], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `${state.profile.id || "g502-profile"}.json`;
    a.click();
    URL.revokeObjectURL(url);
  }

  async function importProfile(file) {
    try {
      const text = await file.text();
      const parsed = JSON.parse(text);
      parsed.builtIn = false;
      const res = await api("POST", "/api/profiles", { profile: parsed, activate: true });
      state.profiles = res.profiles;
      state.profile = structuredClone(res.activeProfile);
      setDirty(false);
      renderProfileSelector();
      renderActiveProfile();
      showBanner(`Imported "${state.profile.name}"`, "success");
    } catch (err) {
      showBanner(`Import failed: ${err.message}`, "error");
    }
  }

  function esc(s) {
    return String(s ?? "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  // ---------- Event Wiring ----------
  function bindEvents() {
    $("btn-toggle-run").addEventListener("click", toggleRun);
    $("btn-grab").addEventListener("click", toggleGrab);
    $("btn-apply-save").addEventListener("click", () => saveProfile(false));
    $("btn-new-profile").addEventListener("click", () => saveProfile(true));
    $("btn-delete-profile").addEventListener("click", deleteOrResetProfile);
    $("btn-export-profile").addEventListener("click", exportProfile);

    $("input-import-profile").addEventListener("change", (e) => {
      if (e.target.files && e.target.files[0]) {
        importProfile(e.target.files[0]);
        e.target.value = "";
      }
    });

    $("profile-select").addEventListener("change", (e) => switchProfile(e.target.value));
    $("profile-name").addEventListener("input", () => setDirty(true));
    $("input-scroll-pulse").addEventListener("input", () => setDirty(true));

    $("btn-refresh-devices").addEventListener("click", async () => {
      try {
        const res = await api("GET", "/api/devices");
        state.devices = res.devices || [];
        state.uinputOk = res.uinputOk;
        state.uinputMessage = res.uinputMessage;
        autoSelectDevices();
        renderUInputStatus();
        renderDevices();
      } catch (err) {
        showBanner(err.message, "error");
      }
    });

    $("btn-learn-add").addEventListener("click", () => startLearnForRow(null));
    $("btn-learn-cancel").addEventListener("click", () => api("POST", "/api/learn/cancel").catch(() => {}));

    $("btn-add-row").addEventListener("click", () => {
      currentLayer().bindings.push({ input: "BTN_LEFT", target: "A", mode: "hold" });
      setDirty(true);
      renderBindingsTable();
      renderG502Labels();
    });

    $("btn-clear-log").addEventListener("click", () => {
      $("event-log").innerHTML = `<div class="log-empty">Log cleared.</div>`;
    });

    // Layer tabs
    document.querySelectorAll(".tab[data-layer]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.activeLayer = btn.dataset.layer;
        document.querySelectorAll(".tab[data-layer]").forEach((t) =>
          t.classList.toggle("active", t.dataset.layer === state.activeLayer)
        );
        renderActiveProfile();
      });
    });

    // Stick tuning inputs
    const updateStick = () => {
      const stick = currentLayer().mouseStick;
      stick.target = $("stick-target").value;
      stick.mode = $("stick-mode").value;
      stick.sensitivity = parseFloat($("stick-sens").value);
      stick.decay = parseFloat($("stick-decay").value);
      stick.deadzone = parseFloat($("stick-deadzone").value);
      stick.invertX = $("stick-inv-x").checked;
      stick.invertY = $("stick-inv-y").checked;

      $("val-sens").textContent = stick.sensitivity.toFixed(2);
      $("val-decay").textContent = stick.decay.toFixed(2);
      $("val-deadzone").textContent = stick.deadzone.toFixed(2);
      $("stick-decay").disabled = stick.mode === "deflection";
      setDirty(true);
    };

    ["stick-target", "stick-mode", "stick-sens", "stick-decay", "stick-deadzone", "stick-inv-x", "stick-inv-y"]
      .forEach((id) => $(id).addEventListener("input", updateStick));

    // Interactive G502 SVG buttons
    document.querySelectorAll("#g502-svg .hw-btn").forEach((el) => {
      const inp = el.dataset.input;
      el.addEventListener("pointerdown", () => {
        if ($("chk-click-test").checked && state.running) {
          testInput(inp, true);
          return;
        }
        state.selectedInput = inp;
        const bindings = currentLayer().bindings;
        if (!bindings.some((b) => b.input === inp)) {
          bindings.push({ input: inp, target: "", mode: "hold" });
          setDirty(true);
        }
        renderBindingsTable();
        renderG502Labels();
      });
      el.addEventListener("pointerup", () => {
        if ($("chk-click-test").checked && state.running) {
          testInput(inp, false);
        }
      });
      el.addEventListener("pointerleave", () => {
        if ($("chk-click-test").checked && state.running) {
          testInput(inp, false);
        }
      });
    });

    // Interactive motion test trackpad
    const pad = $("sim-pad");
    let dragging = false;
    let lastX = 0;
    let lastY = 0;
    let pendingDX = 0;
    let pendingDY = 0;
    let flushScheduled = false;

    const flushMotion = () => {
      flushScheduled = false;
      if (!state.running || (pendingDX === 0 && pendingDY === 0)) return;
      const dx = Math.round(pendingDX);
      const dy = Math.round(pendingDY);
      pendingDX = 0;
      pendingDY = 0;
      api("POST", "/api/simulate/motion", { dx, dy }).catch(() => {});
    };

    pad.addEventListener("pointerdown", (e) => {
      if (!state.running) {
        showBanner("Start Virtual Xbox (or Simulation Mode) to test mouse → stick.", "info", 3000);
        return;
      }
      dragging = true;
      lastX = e.clientX;
      lastY = e.clientY;
      pad.setPointerCapture(e.pointerId);
      pad.classList.add("dragging");
    });

    pad.addEventListener("pointermove", (e) => {
      if (!dragging) return;
      pendingDX += (e.clientX - lastX) * 2.0;
      pendingDY += (e.clientY - lastY) * 2.0;
      lastX = e.clientX;
      lastY = e.clientY;
      if (!flushScheduled) {
        flushScheduled = true;
        requestAnimationFrame(flushMotion);
      }
    });

    const stopDrag = () => {
      dragging = false;
      pad.classList.remove("dragging");
    };
    pad.addEventListener("pointerup", stopDrag);
    pad.addEventListener("pointercancel", stopDrag);
  }

  bindEvents();
  bootstrap();
})();
