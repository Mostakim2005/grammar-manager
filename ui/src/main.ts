import "./styles.css";

interface ProviderProfile {
  name: string;
  baseUrl: string;
  apiKey: string;
  model: string;
  timeoutSeconds: number;
}

interface Config {
  enabled: boolean;
  directReplace: boolean;
  hotkey: string;
  activeProvider: string;
  fallbackOrder: string[];
  providers: ProviderProfile[];
  blocklistApps: string[];
  systemPrompt: string;
  settingsPort: number;
  showToasts: boolean;
  startWithWindows: boolean;
}

const DEFAULT_SYSTEM_PROMPT =
  "You are a strict grammar and clarity copy-editor. Return ONLY the corrected text with no explanations, quotes, markdown wrappers, or conversational filler. Preserve the original meaning, tone, and formatting.";

let cfg: Config | null = null;
let dirty = false;
let recordingHotkey = false;
let banner: { kind: "ok" | "err"; text: string } | null = null;
const testStatus: Record<number, { kind: "ok" | "err"; text: string }> = {};
const revealKey: Record<number, boolean> = {};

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

function getTheme(): "light" | "dark" {
  const stored = localStorage.getItem("gm-theme");
  if (stored === "light" || stored === "dark") return stored;
  return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function applyTheme(theme: "light" | "dark"): void {
  document.documentElement.setAttribute("data-theme", theme);
  localStorage.setItem("gm-theme", theme);
}

async function loadConfig(): Promise<void> {
  const res = await fetch("/api/config");
  if (!res.ok) throw new Error(`Failed to load config (${res.status})`);
  cfg = (await res.json()) as Config;
  syncFallbackOrder(cfg);
  dirty = false;
  render();
}

async function saveConfig(): Promise<void> {
  if (!cfg) return;
  syncFallbackOrder(cfg);
  const res = await fetch("/api/config", {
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
  dirty = false;
  banner = { kind: "ok", text: "Settings saved and applied live." };
  render();
}

async function testProvider(index: number): Promise<void> {
  if (!cfg) return;
  const profile = cfg.providers[index];
  testStatus[index] = { kind: "ok", text: "Testing..." };
  render();
  try {
    const res = await fetch("/api/test-provider", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(profile),
    });
    const data = (await res.json()) as { ok: boolean; latencyMs?: number; error?: string };
    if (data.ok) {
      testStatus[index] = { kind: "ok", text: `Connected (${data.latencyMs ?? 0} ms)` };
    } else {
      testStatus[index] = { kind: "err", text: data.error || "Connection failed" };
    }
  } catch (err) {
    testStatus[index] = { kind: "err", text: String(err) };
  }
  render();
}

function render(): void {
  const root = document.getElementById("app");
  if (!root) return;
  if (!cfg) {
    root.innerHTML = `<main class="shell"><p class="muted">Loading Grammar Manager settings...</p></main>`;
    return;
  }
  const current = cfg;
  const theme = getTheme();

  const providersHtml = current.providers
    .map((p, idx) => {
      const isActive = p.name === current.activeProvider;
      const st = testStatus[idx];
      const priorityPos = current.fallbackOrder.indexOf(p.name) + 1;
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
              <label>Profile Name</label>
              <input type="text" data-pfield="name" data-idx="${idx}" value="${escapeHtml(p.name)}" />
            </div>
            <div class="field">
              <label>Model</label>
              <input type="text" data-pfield="model" data-idx="${idx}" value="${escapeHtml(p.model)}" />
            </div>
            <div class="field">
              <label>Base URL (OpenAI-compatible)</label>
              <input type="text" data-pfield="baseUrl" data-idx="${idx}" value="${escapeHtml(p.baseUrl)}" />
            </div>
            <div class="field">
              <label>API Key</label>
              <div class="inline-row">
                <input type="${revealKey[idx] ? "text" : "password"}" data-pfield="apiKey" data-idx="${idx}" value="${escapeHtml(p.apiKey)}" />
                <button type="button" class="btn btn-sm" data-act="toggle-key" data-idx="${idx}">${revealKey[idx] ? "Hide" : "Show"}</button>
              </div>
            </div>
            <div class="field">
              <label>Timeout (seconds)</label>
              <input type="number" min="3" max="120" data-pfield="timeoutSeconds" data-idx="${idx}" value="${p.timeoutSeconds}" />
            </div>
          </div>
          ${st ? `<div style="margin-top:10px"><span class="${st.kind === "ok" ? "status-ok" : "status-err"}">${escapeHtml(st.text)}</span></div>` : ""}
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

      ${banner ? `<div class="card"><span class="${banner.kind === "ok" ? "status-ok" : "status-err"}">${escapeHtml(banner.text)}</span></div>` : ""}

      <section class="card">
        <div class="card-header"><h2>Hotkey &amp; Behavior</h2></div>
        <div class="toggle-row" style="margin-bottom:14px">
          <label class="toggle-item"><input type="checkbox" id="chk-enabled" ${current.enabled ? "checked" : ""} /> Hotkey Active</label>
          <label class="toggle-item"><input type="checkbox" id="chk-direct" ${current.directReplace ? "checked" : ""} /> Direct Replace (auto-paste)</label>
          <label class="toggle-item"><input type="checkbox" id="chk-toasts" ${current.showToasts ? "checked" : ""} /> Show Notifications</label>
          <label class="toggle-item"><input type="checkbox" id="chk-autostart" ${current.startWithWindows ? "checked" : ""} /> Start with Windows</label>
        </div>
        <div class="grid-2">
          <div class="field">
            <label for="inp-hotkey">Global Hotkey</label>
            <div class="inline-row">
              <input id="inp-hotkey" type="text" value="${escapeHtml(current.hotkey)}" placeholder="Ctrl+Alt+G" />
              <button type="button" class="btn" id="record-hotkey">${recordingHotkey ? "Press keys..." : "Record"}</button>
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
          <h2>Provider Profiles &amp; Fallback Order</h2>
          <button type="button" class="btn btn-primary btn-sm" id="add-provider">+ Add Provider</button>
        </div>
        ${providersHtml || `<p class="muted">No provider profiles configured yet.</p>`}
      </section>

      <section class="card">
        <div class="card-header"><h2>App Blocklist (Clipboard-Only Fallback)</h2></div>
        <p class="muted" style="margin-top:0">Foreground apps listed here skip auto-paste and leave the corrected text on the clipboard.</p>
        <div class="chips">${blocklistHtml}</div>
        <div class="inline-row">
          <input type="text" id="inp-blocklist" placeholder="e.g. WindowsTerminal.exe" />
          <button type="button" class="btn" id="add-block">Add App</button>
        </div>
      </section>

      <section class="card">
        <div class="card-header">
          <h2>System Prompt</h2>
          <button type="button" class="btn btn-sm" id="reset-prompt">Reset to Default</button>
        </div>
        <textarea id="inp-prompt">${escapeHtml(current.systemPrompt)}</textarea>
      </section>
    </main>

    <div class="savebar">
      <div class="savebar-inner">
        <span class="muted">${dirty ? "You have unsaved changes." : "All changes saved."}</span>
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
    void loadConfig();
  });
  document.getElementById("save-btn")?.addEventListener("click", () => {
    void saveConfig();
  });

  const bindCheck = (id: string, key: "enabled" | "directReplace" | "showToasts" | "startWithWindows") => {
    document.getElementById(id)?.addEventListener("change", (ev) => {
      current[key] = (ev.target as HTMLInputElement).checked;
      dirty = true;
      render();
    });
  };
  bindCheck("chk-enabled", "enabled");
  bindCheck("chk-direct", "directReplace");
  bindCheck("chk-toasts", "showToasts");
  bindCheck("chk-autostart", "startWithWindows");

  document.getElementById("inp-hotkey")?.addEventListener("input", (ev) => {
    current.hotkey = (ev.target as HTMLInputElement).value;
    dirty = true;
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
    }
  });
  document.getElementById("inp-prompt")?.addEventListener("input", (ev) => {
    current.systemPrompt = (ev.target as HTMLTextAreaElement).value;
    dirty = true;
  });
  document.getElementById("reset-prompt")?.addEventListener("click", () => {
    current.systemPrompt = DEFAULT_SYSTEM_PROMPT;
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

  document.getElementById("add-block")?.addEventListener("click", () => {
    const inp = document.getElementById("inp-blocklist") as HTMLInputElement | null;
    const val = inp?.value.trim() ?? "";
    if (!val) return;
    if (!current.blocklistApps.some((a) => a.toLowerCase() === val.toLowerCase())) {
      current.blocklistApps.push(val);
      dirty = true;
    }
    render();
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
      } else {
        p[field] = el.value;
      }
      dirty = true;
    });
  });

  document.querySelectorAll<HTMLButtonElement>("[data-act]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const act = btn.dataset.act;
      const idx = Number(btn.dataset.idx);
      if (act === "set-active" && current.providers[idx]) {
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
      } else if (act === "toggle-key") {
        revealKey[idx] = !revealKey[idx];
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
  const mods: string[] = [];
  if (ev.ctrlKey) mods.push("Ctrl");
  if (ev.altKey) mods.push("Alt");
  if (ev.shiftKey) mods.push("Shift");
  if (ev.metaKey) mods.push("Win");
  const key = ev.key.toUpperCase();
  if (["CONTROL", "ALT", "SHIFT", "META"].includes(key)) return;
  if (mods.length === 0) return;
  cfg.hotkey = [...mods, key === " " ? "Space" : key].join("+");
  recordingHotkey = false;
  dirty = true;
  render();
});

applyTheme(getTheme());
void loadConfig().catch((err) => {
  banner = { kind: "err", text: String(err) };
  render();
});