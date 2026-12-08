import "./styles.css";

interface ProviderProfile {
  name: string;
  baseUrl: string;
  apiKey: string;
  model: string;
  timeoutSeconds: number;
}

interface Preset {
  name: string;
  instruction: string;
  hotkey?: string;
}

interface Config {
  enabled: boolean;
  directReplace: boolean;
  showPresetPopup: boolean;
  hotkey: string;
  activeProvider: string;
  fallbackOrder: string[];
  providers: ProviderProfile[];
  blocklistApps: string[];
  systemPrompt: string;
  presets: Preset[];
  activePreset: string;
  settingsPort: number;
  showToasts: boolean;
  startWithWindows: boolean;
}

const REDACTED_KEY_SENTINEL = "__GM_REDACTED__";

const DEFAULT_SYSTEM_PROMPT =
  "You are a strict grammar and clarity copy-editor. Return ONLY the corrected text with no explanations, quotes, markdown wrappers, or conversational filler. Preserve the original meaning, tone, and formatting.";

const DEFAULT_PRESETS: Preset[] = [
  {
    name: "Proofread",
    instruction:
      "Correct spelling, grammar, and punctuation errors in the passage. Leave wording, tone, and structure untouched wherever they are already acceptable. Do not add, remove, or reorder content.",
    hotkey: "Ctrl+Alt+G",
  },
  {
    name: "Rewrite",
    instruction:
      "Rephrase the passage so it reads more naturally while keeping its meaning intact. Prefer clearer sentence order and plainer wording over literal substitution.",
  },
  {
    name: "Friendly",
    instruction:
      "Re-express the passage in a warm, approachable voice. Lighten stiff phrasing and soften directives, but keep every fact and request the original made.",
  },
  {
    name: "Professional",
    instruction:
      "Re-express the passage in a professional register: precise, neutral, and free of casual filler and slang. Preserve the author's meaning and approximate length.",
  },
  {
    name: "Concise",
    instruction:
      "Tighten the passage so it says the same thing in fewer words. Remove redundancy, hedging, and throat-clearing. Never drop a distinct fact or requirement.",
  },
  {
    name: "Summarize",
    instruction:
      "Summarize the passage in a few sentences that cover every key point. Use short paragraphs or bullets where that genuinely aids reading, and avoid repeating yourself.",
  },
  {
    name: "Key Points",
    instruction:
      "Extract the passage's key points as a short bulleted list. Each bullet should carry one distinct idea, stated plainly rather than restating the source verbatim.",
  },
  {
    name: "Table",
    instruction:
      "Convert the passage into a Markdown table. Infer sensible column headings from the content, and leave cells empty rather than inventing values.",
  },
  {
    name: "Custom",
    instruction:
      "Apply the rewrite described by the user to the passage. Change only what that description asks for and leave everything else as it stands.",
  },
];

let cfg: Config | null = null;
let dirty = false;
let recordingHotkey = false;
let banner: { kind: "ok" | "err"; text: string } | null = null;

const providerIds = new WeakMap<ProviderProfile, number>();
let nextCardId = 1;
const testStatus: Record<number, { kind: "ok" | "err"; text: string }> = {};
const revealKey: Record<number, boolean> = {};

function getCardId(profile: ProviderProfile): number {
  let id = providerIds.get(profile);
  if (id === undefined) {
    id = nextCardId++;
    providerIds.set(profile, id);
  }
  return id;
}

function bootstrapSessionToken(): void {
  const params = new URLSearchParams(window.location.hash.slice(1));
  const token = params.get("token");
  if (token) {
    sessionStorage.setItem("gm-token", token);
    window.history.replaceState(null, "", window.location.pathname + window.location.search);
  }
}

async function apiFetch(input: string, init: RequestInit = {}): Promise<Response> {
  const headers = new Headers(init.headers);
  const token = sessionStorage.getItem("gm-token") ?? "";
  if (token) {
    headers.set("X-GM-Token", token);
  }
  const res = await fetch(input, { ...init, headers });
  if (res.status === 401) {
    throw new Error("Session token missing — reopen Settings from the system tray.");
  }
  return res;
}

function escapeHtml(raw: string): string {
  return raw
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function syncFallbackOrder(c: Config): void {
  const names = c.providers.map((p) => p.name).filter((n) => n.trim() !== "");
  const kept = c.fallbackOrder.filter((n) => names.includes(n));
  for (const n of names) {
    if (!kept.includes(n)) kept.push(n);
  }
  c.fallbackOrder = kept;
  if (!names.includes(c.activeProvider) && names.length > 0) {
    c.activeProvider = names[0];
  }
}

function syncActivePreset(c: Config): void {
  if (!Array.isArray(c.presets) || c.presets.length === 0) {
    c.presets = DEFAULT_PRESETS.map((p) => ({ ...p }));
  }
  const match = c.presets.find((p) => p.name.trim().toLowerCase() === c.activePreset.trim().toLowerCase());
  if (match) {
    c.activePreset = match.name;
  } else {
    c.activePreset = c.presets[0].name;
  }
}

function getTheme(): "light" | "dark" {
  const stored = localStorage.getItem("gm-theme");
  if (stored === "light" || stored === "dark") return stored;
  return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function applyTheme(theme: "light" | "dark"): void {
  document.documentElement.setAttribute("data-theme", theme);
  localStorage.setItem("gm-theme", theme);
}

function updateSaveBar(): void {
  const el = document.getElementById("savebar-status");
  if (el) {
    el.textContent = dirty ? "You have unsaved changes." : "All changes saved.";
  }
}

async function loadConfig(): Promise<void> {
  const res = await apiFetch("/api/config");
  if (!res.ok) throw new Error(`Failed to load config (${res.status})`);
  cfg = (await res.json()) as Config;
  syncFallbackOrder(cfg);
  syncActivePreset(cfg);
  dirty = false;
  render();
}

async function saveConfig(): Promise<void> {
  if (!cfg) return;
  syncFallbackOrder(cfg);
  syncActivePreset(cfg);
  try {
    const res = await apiFetch("/api/config", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(cfg),
    });
    if (!res.ok) {
      const msg = await res.text();
      banner = { kind: "err", text: msg.trim() || `Save failed (${res.status})` };
      render();
      return;
    }
    cfg = (await res.json()) as Config;
    syncFallbackOrder(cfg);
    syncActivePreset(cfg);
    dirty = false;
    banner = { kind: "ok", text: "Settings saved and applied live." };
  } catch (err) {
    banner = { kind: "err", text: err instanceof Error ? err.message : String(err) };
  }
  render();
}

async function testProvider(index: number): Promise<void> {
  if (!cfg) return;
  const profile = cfg.providers[index];
  if (!profile) return;
  const cardId = getCardId(profile);
  testStatus[cardId] = { kind: "ok", text: "Testing..." };
  render();
  try {
    const res = await apiFetch("/api/test-provider", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(profile),
    });
    const data = (await res.json()) as { ok: boolean; latencyMs?: number; error?: string };
    if (data.ok) {
      testStatus[cardId] = { kind: "ok", text: `Connected (${data.latencyMs ?? 0} ms)` };
    } else {
      testStatus[cardId] = { kind: "err", text: data.error || "Connection failed" };
    }
  } catch (err) {
    testStatus[cardId] = { kind: "err", text: err instanceof Error ? err.message : String(err) };
  }
  render();
}

function recordKeyFromEvent(ev: KeyboardEvent): string | null {
  const code = ev.code;
  if (/^Key([A-Z])$/.test(code)) {
    return code.slice(3);
  }
  if (/^Digit([0-9])$/.test(code)) {
    return code.slice(5);
  }
  if (/^F([1-9]|1[0-9]|2[0-4])$/.test(code)) {
    return code;
  }
  const namedByCode: Record<string, string> = {
    Space: "Space",
    Enter: "Enter",
    NumpadEnter: "Enter",
    Tab: "Tab",
    Insert: "Insert",
    Delete: "Delete",
    Home: "Home",
    End: "End",
    PageUp: "PageUp",
    PageDown: "PageDown",
  };
  if (namedByCode[code]) {
    return namedByCode[code];
  }
  if (["ControlLeft", "ControlRight", "AltLeft", "AltRight", "ShiftLeft", "ShiftRight", "MetaLeft", "MetaRight"].includes(code)) {
    return null;
  }
  const upper = ev.key.toUpperCase();
  if (["CONTROL", "ALT", "SHIFT", "META"].includes(upper)) {
    return null;
  }
  return upper === " " ? "Space" : upper;
}

function render(): void {
  const root = document.getElementById("app");
  if (!root) return;
  if (!cfg) {
    root.innerHTML = `<main class="shell">
      ${banner ? `<div class="card" role="alert"><span class="status-err">${escapeHtml(banner.text)}</span></div>` : `<p class="muted" role="status">Loading Grammar Manager settings...</p>`}
    </main>`;
    return;
  }
  const current = cfg;
  const theme = getTheme();
  const promptOverrideActive =
    current.systemPrompt.trim() !== "" && current.systemPrompt.trim() !== DEFAULT_SYSTEM_PROMPT;

  const presetsHtml = current.presets
    .map((preset, idx) => {
      const isActive = preset.name.trim().toLowerCase() === current.activePreset.trim().toLowerCase();
      return `
        <div class="preset-card ${isActive ? "active" : ""}">
          <div class="provider-head">
            <div class="inline-row">
              <strong>${escapeHtml(preset.name || `Preset #${idx + 1}`)}</strong>
              ${isActive ? `<span class="badge badge-active">Active</span>` : ""}
            </div>
            <div class="inline-row">
              ${!isActive ? `<button type="button" class="btn btn-sm" data-act="set-active-preset" data-idx="${idx}">Set Active</button>` : ""}
              <button type="button" class="btn btn-sm btn-danger" data-act="del-preset" data-idx="${idx}" ${current.presets.length <= 1 ? "disabled" : ""}>Delete</button>
            </div>
          </div>
          <div class="grid-2">
            <div class="field">
              <label for="preset-name-${idx}">Preset Name</label>
              <input id="preset-name-${idx}" type="text" data-preset-field="name" data-idx="${idx}" value="${escapeHtml(preset.name)}" />
            </div>
            <div class="field">
              <label for="preset-inst-${idx}">Instruction</label>
              <textarea id="preset-inst-${idx}" class="preset-textarea" data-preset-field="instruction" data-idx="${idx}">${escapeHtml(preset.instruction)}</textarea>
            </div>
          </div>
        </div>
      `;
    })
    .join("");

  const providersHtml = current.providers
    .map((p, idx) => {
      const cardId = getCardId(p);
      const isActive = p.name === current.activeProvider;
      const st = testStatus[cardId];
      const priorityPos = current.fallbackOrder.indexOf(p.name) + 1;
      const isRedacted = p.apiKey === REDACTED_KEY_SENTINEL;
      const revealed = !isRedacted && Boolean(revealKey[cardId]);
      return `
        <div class="provider-card ${isActive ? "active" : ""}">
          <div class="provider-head">
            <div class="inline-row">
              <strong>${escapeHtml(p.name || `Provider #${idx + 1}`)}</strong>
              ${isActive ? `<span class="badge badge-active">Active</span>` : ""}
              <span class="badge">Fallback #${priorityPos || idx + 1}</span>
            </div>
            <div class="inline-row">
              ${!isActive ? `<button type="button" class="btn btn-sm" data-act="set-active" data-idx="${idx}">Set Active</button>` : ""}
              <button type="button" class="btn btn-sm" data-act="move-up" data-idx="${idx}" ${idx === 0 ? "disabled" : ""}>Up</button>
              <button type="button" class="btn btn-sm" data-act="move-down" data-idx="${idx}" ${idx === current.providers.length - 1 ? "disabled" : ""}>Down</button>
              <button type="button" class="btn btn-sm" data-act="test-provider" data-idx="${idx}">Test Connection</button>
              <button type="button" class="btn btn-sm btn-danger" data-act="del-provider" data-idx="${idx}">Delete</button>
            </div>
          </div>
          <div class="grid-2">
            <div class="field">
              <label for="prov-name-${idx}">Profile Name</label>
              <input id="prov-name-${idx}" type="text" data-pfield="name" data-idx="${idx}" value="${escapeHtml(p.name)}" />
            </div>
            <div class="field">
              <label for="prov-model-${idx}">Model</label>
              <input id="prov-model-${idx}" type="text" data-pfield="model" data-idx="${idx}" value="${escapeHtml(p.model)}" />
            </div>
            <div class="field">
              <label for="prov-url-${idx}">Base URL (OpenAI-compatible)</label>
              <input id="prov-url-${idx}" type="text" data-pfield="baseUrl" data-idx="${idx}" value="${escapeHtml(p.baseUrl)}" />
            </div>
            <div class="field">
              <label for="prov-key-${idx}">API Key</label>
              <div class="inline-row">
                <input
                  id="prov-key-${idx}"
                  type="${revealed ? "text" : "password"}"
                  data-pfield="apiKey"
                  data-idx="${idx}"
                  value="${isRedacted ? "" : escapeHtml(p.apiKey)}"
                  placeholder="${isRedacted ? "Saved key — enter new key to replace" : "sk-..."}"
                />
                <button type="button" class="btn btn-sm" data-act="toggle-key" data-idx="${idx}" ${isRedacted ? "disabled" : ""}>${revealed ? "Hide" : "Show"}</button>
                ${isRedacted || p.apiKey !== "" ? `<button type="button" class="btn btn-sm" data-act="clear-key" data-idx="${idx}">Clear</button>` : ""}
              </div>
            </div>
            <div class="field">
              <label for="prov-timeout-${idx}">Timeout (seconds)</label>
              <input id="prov-timeout-${idx}" type="number" min="3" max="120" data-pfield="timeoutSeconds" data-idx="${idx}" value="${p.timeoutSeconds}" />
            </div>
          </div>
          ${st ? `<div class="mt-sm" role="status"><span class="${st.kind === "ok" ? "status-ok" : "status-err"}">${escapeHtml(st.text)}</span></div>` : ""}
        </div>
      `;
    })
    .join("");

  const blocklistHtml = current.blocklistApps
    .map(
      (app, idx) =>
        `<span class="chip">${escapeHtml(app)}<button type="button" aria-label="Remove ${escapeHtml(app)}" data-act="del-block" data-idx="${idx}">&times;</button></span>`
    )
    .join("");

  root.innerHTML = `
    <main class="shell">
      <header class="topbar">
        <div class="brand">
          <h1>Grammar Manager</h1>
          <p>Pure-Go Windows grammar daemon &mdash; localhost settings</p>
        </div>
        <div class="topbar-actions">
          <button type="button" class="btn" id="theme-toggle">${theme === "dark" ? "Light Theme" : "Dark Theme"}</button>
          <button type="button" class="btn" id="reload-btn">Reload</button>
        </div>
      </header>

      ${banner ? `<div class="card" role="${banner.kind === "err" ? "alert" : "status"}"><span class="${banner.kind === "ok" ? "status-ok" : "status-err"}">${escapeHtml(banner.text)}</span></div>` : ""}

      <section class="card">
        <div class="card-header"><h2>Hotkey &amp; Behavior</h2></div>
        <div class="toggle-row mb-md">
          <label class="toggle-item"><input type="checkbox" id="chk-enabled" ${current.enabled ? "checked" : ""} /> Hotkey Active</label>
          <label class="toggle-item"><input type="checkbox" id="chk-direct" ${current.directReplace ? "checked" : ""} /> Direct Replace (auto-paste)</label>
          <label class="toggle-item"><input type="checkbox" id="chk-popup" ${current.showPresetPopup ? "checked" : ""} /> Show Preset Popup on Hotkey</label>
          <label class="toggle-item"><input type="checkbox" id="chk-toasts" ${current.showToasts ? "checked" : ""} /> Show Notifications</label>
          <label class="toggle-item"><input type="checkbox" id="chk-autostart" ${current.startWithWindows ? "checked" : ""} /> Start with Windows</label>
        </div>
        <div class="grid-2">
          <div class="field">
            <label for="inp-hotkey">Global Hotkey</label>
            <div class="inline-row">
              <input id="inp-hotkey" type="text" value="${escapeHtml(current.hotkey)}" placeholder="Ctrl+Alt+G" />
              <button type="button" class="btn" id="record-hotkey">${recordingHotkey ? "Press keys (Esc cancels)..." : "Record"}</button>
            </div>
          </div>
          <div class="field">
            <label for="inp-port">Localhost Settings Port</label>
            <input id="inp-port" type="number" min="1024" max="65535" value="${current.settingsPort}" />
          </div>
        </div>
      </section>

      <section class="card">
        <div class="card-header">
          <h2>Rewrite Presets</h2>
          <div class="inline-row">
            <button type="button" class="btn btn-sm" id="reset-presets">Reset Defaults</button>
            <button type="button" class="btn btn-primary btn-sm" id="add-preset">+ Add Preset</button>
          </div>
        </div>
        ${presetsHtml}
      </section>

      <section class="card">
        <div class="card-header">
          <h2>Provider Profiles &amp; Fallback Order</h2>
          <button type="button" class="btn btn-primary btn-sm" id="add-provider">+ Add Provider</button>
        </div>
        ${providersHtml || `<p class="muted">No provider profiles configured yet.</p>`}
      </section>

      <section class="card">
        <div class="card-header"><h2>App Blocklist (Clipboard-Only Fallback)</h2></div>
        <p class="muted mt-0">Foreground apps listed here skip auto-paste and leave the corrected text on the clipboard.</p>
        <div class="chips">${blocklistHtml}</div>
        <div class="inline-row">
          <input type="text" id="inp-blocklist" aria-label="Blocklisted executable name" placeholder="e.g. WindowsTerminal.exe" />
          <button type="button" class="btn" id="add-block">Add App</button>
        </div>
      </section>

      <section class="card">
        <div class="card-header">
          <div class="inline-row">
            <h2>Global System Prompt Override (Optional)</h2>
            ${promptOverrideActive ? `<span class="badge badge-warn">Override active</span>` : ""}
          </div>
          <button type="button" class="btn btn-sm" id="reset-prompt">Reset to Default</button>
        </div>
        <p class="muted mt-0">Keep the default prompt to let each preset&apos;s instruction drive the rewrite. Customizing this overrides the active preset unless you pick a non-Custom preset from the hotkey popup.</p>
        <textarea id="inp-prompt" aria-label="Global System Prompt Override">${escapeHtml(current.systemPrompt)}</textarea>
      </section>
    </main>

    <div class="savebar">
      <div class="savebar-inner">
        <span class="muted" id="savebar-status" role="status">${dirty ? "You have unsaved changes." : "All changes saved."}</span>
        <button type="button" class="btn btn-primary" id="save-btn">Save Changes</button>
      </div>
    </div>
  `;

  bindEvents();
}

function bindEvents(): void {
  if (!cfg) return;
  const current = cfg;

  document.getElementById("theme-toggle")?.addEventListener("click", () => {
    applyTheme(getTheme() === "dark" ? "light" : "dark");
    render();
  });
  document.getElementById("reload-btn")?.addEventListener("click", () => {
    void loadConfig().catch((err) => {
      banner = { kind: "err", text: err instanceof Error ? err.message : String(err) };
      render();
    });
  });
  document.getElementById("save-btn")?.addEventListener("click", () => {
    void saveConfig();
  });

  const bindCheck = (id: string, key: "enabled" | "directReplace" | "showPresetPopup" | "showToasts" | "startWithWindows") => {
    document.getElementById(id)?.addEventListener("change", (ev) => {
      current[key] = (ev.target as HTMLInputElement).checked;
      dirty = true;
      render();
    });
  };
  bindCheck("chk-enabled", "enabled");
  bindCheck("chk-direct", "directReplace");
  bindCheck("chk-popup", "showPresetPopup");
  bindCheck("chk-toasts", "showToasts");
  bindCheck("chk-autostart", "startWithWindows");

  document.getElementById("inp-hotkey")?.addEventListener("input", (ev) => {
    current.hotkey = (ev.target as HTMLInputElement).value;
    dirty = true;
    updateSaveBar();
  });
  document.getElementById("record-hotkey")?.addEventListener("click", () => {
    recordingHotkey = !recordingHotkey;
    render();
  });
  document.getElementById("inp-port")?.addEventListener("input", (ev) => {
    const val = Number((ev.target as HTMLInputElement).value);
    if (Number.isFinite(val)) {
      current.settingsPort = val;
      dirty = true;
      updateSaveBar();
    }
  });
  document.getElementById("inp-prompt")?.addEventListener("input", (ev) => {
    current.systemPrompt = (ev.target as HTMLTextAreaElement).value;
    dirty = true;
    updateSaveBar();
  });
  document.getElementById("reset-prompt")?.addEventListener("click", () => {
    current.systemPrompt = DEFAULT_SYSTEM_PROMPT;
    dirty = true;
    render();
  });

  document.getElementById("add-preset")?.addEventListener("click", () => {
    const n = current.presets.length + 1;
    current.presets.push({
      name: `Preset ${n}`,
      instruction: "Rewrite the passage clearly while preserving its core meaning.",
    });
    dirty = true;
    render();
  });
  document.getElementById("reset-presets")?.addEventListener("click", () => {
    current.presets = DEFAULT_PRESETS.map((p) => ({ ...p }));
    syncActivePreset(current);
    dirty = true;
    render();
  });

  document.getElementById("add-provider")?.addEventListener("click", () => {
    const n = current.providers.length + 1;
    const name = `provider-${n}`;
    current.providers.push({
      name,
      baseUrl: "https://api.openai.com/v1",
      apiKey: "",
      model: "gpt-4o-mini",
      timeoutSeconds: 15,
    });
    syncFallbackOrder(current);
    dirty = true;
    render();
  });

  const addBlockApp = () => {
    const inp = document.getElementById("inp-blocklist") as HTMLInputElement | null;
    const val = inp?.value.trim() ?? "";
    if (!val) return;
    if (!current.blocklistApps.some((a) => a.toLowerCase() === val.toLowerCase())) {
      current.blocklistApps.push(val);
      dirty = true;
    }
    render();
  };
  document.getElementById("add-block")?.addEventListener("click", addBlockApp);
  document.getElementById("inp-blocklist")?.addEventListener("keydown", (ev) => {
    if (ev.key === "Enter") {
      ev.preventDefault();
      addBlockApp();
    }
  });

  document.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>("[data-preset-field]").forEach((el) => {
    el.addEventListener("input", () => {
      const idx = Number(el.dataset.idx);
      const field = el.dataset.presetField as "name" | "instruction";
      const preset = current.presets[idx];
      if (!preset) return;
      if (field === "name") {
        const prev = preset.name;
        preset.name = el.value;
        if (current.activePreset.trim().toLowerCase() === prev.trim().toLowerCase()) {
          current.activePreset = el.value;
        }
      } else {
        preset.instruction = el.value;
      }
      dirty = true;
      updateSaveBar();
    });
  });

  document.querySelectorAll<HTMLInputElement>("[data-pfield]").forEach((el) => {
    el.addEventListener("input", () => {
      const idx = Number(el.dataset.idx);
      const field = el.dataset.pfield as keyof ProviderProfile;
      const p = current.providers[idx];
      if (!p) return;
      if (field === "timeoutSeconds") {
        p.timeoutSeconds = Math.max(1, Number(el.value) || 15);
      } else if (field === "name") {
        const prevName = p.name;
        p.name = el.value;
        if (current.activeProvider === prevName) current.activeProvider = el.value;
        current.fallbackOrder = current.fallbackOrder.map((n) => (n === prevName ? el.value : n));
      } else if (field === "apiKey") {
        if (el.value !== "") {
          p.apiKey = el.value;
        }
      } else {
        p[field] = el.value;
      }
      dirty = true;
      updateSaveBar();
    });
  });

  document.querySelectorAll<HTMLButtonElement>("[data-act]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const act = btn.dataset.act;
      const idx = Number(btn.dataset.idx);
      if (act === "set-active-preset" && current.presets[idx]) {
        current.activePreset = current.presets[idx].name;
        dirty = true;
        render();
      } else if (act === "del-preset" && current.presets.length > 1) {
        current.presets.splice(idx, 1);
        syncActivePreset(current);
        dirty = true;
        render();
      } else if (act === "set-active" && current.providers[idx]) {
        current.activeProvider = current.providers[idx].name;
        dirty = true;
        render();
      } else if (act === "move-up" && idx > 0) {
        const tmp = current.providers[idx - 1];
        current.providers[idx - 1] = current.providers[idx];
        current.providers[idx] = tmp;
        current.fallbackOrder = current.providers.map((p) => p.name);
        dirty = true;
        render();
      } else if (act === "move-down" && idx < current.providers.length - 1) {
        const tmp = current.providers[idx + 1];
        current.providers[idx + 1] = current.providers[idx];
        current.providers[idx] = tmp;
        current.fallbackOrder = current.providers.map((p) => p.name);
        dirty = true;
        render();
      } else if (act === "del-provider") {
        current.providers.splice(idx, 1);
        syncFallbackOrder(current);
        dirty = true;
        render();
      } else if (act === "toggle-key" && current.providers[idx]) {
        const cid = getCardId(current.providers[idx]);
        revealKey[cid] = !revealKey[cid];
        render();
      } else if (act === "clear-key" && current.providers[idx]) {
        const cid = getCardId(current.providers[idx]);
        current.providers[idx].apiKey = "";
        revealKey[cid] = false;
        dirty = true;
        render();
      } else if (act === "test-provider") {
        void testProvider(idx);
      } else if (act === "del-block") {
        current.blocklistApps.splice(idx, 1);
        dirty = true;
        render();
      }
    });
  });
}

window.addEventListener("keydown", (ev) => {
  if (!recordingHotkey || !cfg) return;
  ev.preventDefault();
  if (ev.key === "Escape") {
    recordingHotkey = false;
    render();
    return;
  }
  const key = recordKeyFromEvent(ev);
  if (!key) return;
  const mods: string[] = [];
  if (ev.ctrlKey) mods.push("Ctrl");
  if (ev.altKey) mods.push("Alt");
  if (ev.shiftKey) mods.push("Shift");
  if (ev.metaKey) mods.push("Win");
  if (mods.length === 0) return;
  cfg.hotkey = [...mods, key].join("+");
  recordingHotkey = false;
  dirty = true;
  render();
});

bootstrapSessionToken();
applyTheme(getTheme());
void loadConfig().catch((err) => {
  banner = { kind: "err", text: err instanceof Error ? err.message : String(err) };
  render();
});
