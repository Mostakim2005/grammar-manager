(function(){const t=document.createElement("link").relList;if(t&&t.supports&&t.supports("modulepreload"))return;for(const o of document.querySelectorAll('link[rel="modulepreload"]'))i(o);new MutationObserver(o=>{for(const v of o)if(v.type==="childList")for(const g of v.addedNodes)g.tagName==="LINK"&&g.rel==="modulepreload"&&i(g)}).observe(document,{childList:!0,subtree:!0});function n(o){const v={};return o.integrity&&(v.integrity=o.integrity),o.referrerPolicy&&(v.referrerPolicy=o.referrerPolicy),o.crossOrigin==="use-credentials"?v.credentials="include":o.crossOrigin==="anonymous"?v.credentials="omit":v.credentials="same-origin",v}function i(o){if(o.ep)return;o.ep=!0;const v=n(o);fetch(o.href,v)}})();const U="__GM_REDACTED__",K="You are a strict grammar and clarity copy-editor. Return ONLY the corrected text with no explanations, quotes, markdown wrappers, or conversational filler. Preserve the original meaning, tone, and formatting.",M=[{name:"Proofread",instruction:"Correct spelling, grammar, and punctuation errors in the passage. Leave wording, tone, and structure untouched wherever they are already acceptable. Do not add, remove, or reorder content.",hotkey:"Ctrl+Alt+G"},{name:"Rewrite",instruction:"Rephrase the passage so it reads more naturally while keeping its meaning intact. Prefer clearer sentence order and plainer wording over literal substitution."},{name:"Friendly",instruction:"Re-express the passage in a warm, approachable voice. Lighten stiff phrasing and soften directives, but keep every fact and request the original made."},{name:"Professional",instruction:"Re-express the passage in a professional register: precise, neutral, and free of casual filler and slang. Preserve the author's meaning and approximate length."},{name:"Concise",instruction:"Tighten the passage so it says the same thing in fewer words. Remove redundancy, hedging, and throat-clearing. Never drop a distinct fact or requirement."},{name:"Summarize",instruction:"Summarize the passage in a few sentences that cover every key point. Use short paragraphs or bullets where that genuinely aids reading, and avoid repeating yourself."},{name:"Key Points",instruction:"Extract the passage's key points as a short bulleted list. Each bullet should carry one distinct idea, stated plainly rather than restating the source verbatim."},{name:"Table",instruction:"Convert the passage into a Markdown table. Infer sensible column headings from the content, and leave cells empty rather than inventing values."},{name:"Custom",instruction:"Apply the rewrite described by the user to the passage. Change only what that description asks for and leave everything else as it stands."}];let m=null,c=!1,E=!1,h=null;const D=new WeakMap;let G=1;const L={},I={};function T(e){let t=D.get(e);return t===void 0&&(t=G++,D.set(e,t)),t}function _(){const t=new URLSearchParams(window.location.hash.slice(1)).get("token");t&&(sessionStorage.setItem("gm-token",t),window.history.replaceState(null,"",window.location.pathname+window.location.search))}async function O(e,t={}){const n=new Headers(t.headers),i=sessionStorage.getItem("gm-token")??"";i&&n.set("X-GM-Token",i);const o=await fetch(e,{...t,headers:n});if(o.status===401)throw new Error("Session token missing — reopen Settings from the system tray.");return o}function b(e){return e.replaceAll("&","&amp;").replaceAll("<","&lt;").replaceAll(">","&gt;").replaceAll('"',"&quot;")}function A(e){const t=e.providers.map(i=>i.name).filter(i=>i.trim()!==""),n=e.fallbackOrder.filter(i=>t.includes(i));for(const i of t)n.includes(i)||n.push(i);e.fallbackOrder=n,!t.includes(e.activeProvider)&&t.length>0&&(e.activeProvider=t[0])}function C(e){(!Array.isArray(e.presets)||e.presets.length===0)&&(e.presets=M.map(n=>({...n})));const t=e.presets.find(n=>n.name.trim().toLowerCase()===e.activePreset.trim().toLowerCase());t?e.activePreset=t.name:e.activePreset=e.presets[0].name}function R(){const e=localStorage.getItem("gm-theme");return e==="light"||e==="dark"?e:window.matchMedia("(prefers-color-scheme: dark)").matches?"dark":"light"}function F(e){document.documentElement.setAttribute("data-theme",e),localStorage.setItem("gm-theme",e)}function S(){const e=document.getElementById("savebar-status");e&&(e.textContent=c?"You have unsaved changes.":"All changes saved.")}async function H(){const e=await O("/api/config");if(!e.ok)throw new Error(`Failed to load config (${e.status})`);m=await e.json(),A(m),C(m),c=!1,d()}async function j(){if(m){A(m),C(m);try{const e=await O("/api/config",{method:"PUT",headers:{"Content-Type":"application/json"},body:JSON.stringify(m)});if(!e.ok){h={kind:"err",text:(await e.text()).trim()||`Save failed (${e.status})`},d();return}m=await e.json(),A(m),C(m),c=!1,h={kind:"ok",text:"Settings saved and applied live."}}catch(e){h={kind:"err",text:e instanceof Error?e.message:String(e)}}d()}}async function W(e){if(!m)return;const t=m.providers[e];if(!t)return;const n=T(t);L[n]={kind:"ok",text:"Testing..."},d();try{const o=await(await O("/api/test-provider",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(t)})).json();o.ok?L[n]={kind:"ok",text:`Connected (${o.latencyMs??0} ms)`}:L[n]={kind:"err",text:o.error||"Connection failed"}}catch(i){L[n]={kind:"err",text:i instanceof Error?i.message:String(i)}}d()}function q(e){const t=e.code;if(/^Key([A-Z])$/.test(t))return t.slice(3);if(/^Digit([0-9])$/.test(t))return t.slice(5);if(/^F([1-9]|1[0-9]|2[0-4])$/.test(t))return t;const n={Space:"Space",Enter:"Enter",NumpadEnter:"Enter",Tab:"Tab",Insert:"Insert",Delete:"Delete",Home:"Home",End:"End",PageUp:"PageUp",PageDown:"PageDown"};if(n[t])return n[t];if(["ControlLeft","ControlRight","AltLeft","AltRight","ShiftLeft","ShiftRight","MetaLeft","MetaRight"].includes(t))return null;const i=e.key.toUpperCase();return["CONTROL","ALT","SHIFT","META"].includes(i)?null:i===" "?"Space":i}function d(){const e=document.getElementById("app");if(!e)return;if(!m){e.innerHTML=`<main class="shell">
      ${h?`<div class="card" role="alert"><span class="status-err">${b(h.text)}</span></div>`:'<p class="muted" role="status">Loading Grammar Manager settings...</p>'}
    </main>`;return}const t=m,n=R(),i=t.systemPrompt.trim()!==""&&t.systemPrompt.trim()!==K,o=t.presets.map((p,s)=>{const f=p.name.trim().toLowerCase()===t.activePreset.trim().toLowerCase();return`
        <div class="preset-card ${f?"active":""}">
          <div class="provider-head">
            <div class="inline-row">
              <strong>${b(p.name||`Preset #${s+1}`)}</strong>
              ${f?'<span class="badge badge-active">Active</span>':""}
            </div>
            <div class="inline-row">
              ${f?"":`<button type="button" class="btn btn-sm" data-act="set-active-preset" data-idx="${s}">Set Active</button>`}
              <button type="button" class="btn btn-sm btn-danger" data-act="del-preset" data-idx="${s}" ${t.presets.length<=1?"disabled":""}>Delete</button>
            </div>
          </div>
          <div class="grid-2">
            <div class="field">
              <label for="preset-name-${s}">Preset Name</label>
              <input id="preset-name-${s}" type="text" data-preset-field="name" data-idx="${s}" value="${b(p.name)}" />
            </div>
            <div class="field">
              <label for="preset-inst-${s}">Instruction</label>
              <textarea id="preset-inst-${s}" class="preset-textarea" data-preset-field="instruction" data-idx="${s}">${b(p.instruction)}</textarea>
            </div>
          </div>
        </div>
      `}).join(""),v=t.providers.map((p,s)=>{const f=T(p),$=p.name===t.activeProvider,w=L[f],x=t.fallbackOrder.indexOf(p.name)+1,y=p.apiKey===U,P=!y&&!!I[f];return`
        <div class="provider-card ${$?"active":""}">
          <div class="provider-head">
            <div class="inline-row">
              <strong>${b(p.name||`Provider #${s+1}`)}</strong>
              ${$?'<span class="badge badge-active">Active</span>':""}
              <span class="badge">Fallback #${x||s+1}</span>
            </div>
            <div class="inline-row">
              ${$?"":`<button type="button" class="btn btn-sm" data-act="set-active" data-idx="${s}">Set Active</button>`}
              <button type="button" class="btn btn-sm" data-act="move-up" data-idx="${s}" ${s===0?"disabled":""}>Up</button>
              <button type="button" class="btn btn-sm" data-act="move-down" data-idx="${s}" ${s===t.providers.length-1?"disabled":""}>Down</button>
              <button type="button" class="btn btn-sm" data-act="test-provider" data-idx="${s}">Test Connection</button>
              <button type="button" class="btn btn-sm btn-danger" data-act="del-provider" data-idx="${s}">Delete</button>
            </div>
          </div>
          <div class="grid-2">
            <div class="field">
              <label for="prov-name-${s}">Profile Name</label>
              <input id="prov-name-${s}" type="text" data-pfield="name" data-idx="${s}" value="${b(p.name)}" />
            </div>
            <div class="field">
              <label for="prov-model-${s}">Model</label>
              <input id="prov-model-${s}" type="text" data-pfield="model" data-idx="${s}" value="${b(p.model)}" />
            </div>
            <div class="field">
              <label for="prov-url-${s}">Base URL (OpenAI-compatible)</label>
              <input id="prov-url-${s}" type="text" data-pfield="baseUrl" data-idx="${s}" value="${b(p.baseUrl)}" />
            </div>
            <div class="field">
              <label for="prov-key-${s}">API Key</label>
              <div class="inline-row">
                <input
                  id="prov-key-${s}"
                  type="${P?"text":"password"}"
                  data-pfield="apiKey"
                  data-idx="${s}"
                  value="${y?"":b(p.apiKey)}"
                  placeholder="${y?"Saved key — enter new key to replace":"sk-..."}"
                />
                <button type="button" class="btn btn-sm" data-act="toggle-key" data-idx="${s}" ${y?"disabled":""}>${P?"Hide":"Show"}</button>
                ${y||p.apiKey!==""?`<button type="button" class="btn btn-sm" data-act="clear-key" data-idx="${s}">Clear</button>`:""}
              </div>
            </div>
            <div class="field">
              <label for="prov-timeout-${s}">Timeout (seconds)</label>
              <input id="prov-timeout-${s}" type="number" min="3" max="120" data-pfield="timeoutSeconds" data-idx="${s}" value="${p.timeoutSeconds}" />
            </div>
          </div>
          ${w?`<div class="mt-sm" role="status"><span class="${w.kind==="ok"?"status-ok":"status-err"}">${b(w.text)}</span></div>`:""}
        </div>
      `}).join(""),g=t.blocklistApps.map((p,s)=>`<span class="chip">${b(p)}<button type="button" aria-label="Remove ${b(p)}" data-act="del-block" data-idx="${s}">&times;</button></span>`).join("");e.innerHTML=`
    <main class="shell">
      <header class="topbar">
        <div class="brand">
          <h1>Grammar Manager</h1>
          <p>Pure-Go Windows grammar daemon &mdash; localhost settings</p>
        </div>
        <div class="topbar-actions">
          <button type="button" class="btn" id="theme-toggle">${n==="dark"?"Light Theme":"Dark Theme"}</button>
          <button type="button" class="btn" id="reload-btn">Reload</button>
        </div>
      </header>

      ${h?`<div class="card" role="${h.kind==="err"?"alert":"status"}"><span class="${h.kind==="ok"?"status-ok":"status-err"}">${b(h.text)}</span></div>`:""}

      <section class="card">
        <div class="card-header"><h2>Hotkey &amp; Behavior</h2></div>
        <div class="toggle-row mb-md">
          <label class="toggle-item"><input type="checkbox" id="chk-enabled" ${t.enabled?"checked":""} /> Hotkey Active</label>
          <label class="toggle-item"><input type="checkbox" id="chk-direct" ${t.directReplace?"checked":""} /> Direct Replace (auto-paste)</label>
          <label class="toggle-item"><input type="checkbox" id="chk-popup" ${t.showPresetPopup?"checked":""} /> Show Preset Popup on Hotkey</label>
          <label class="toggle-item"><input type="checkbox" id="chk-toasts" ${t.showToasts?"checked":""} /> Show Notifications</label>
          <label class="toggle-item"><input type="checkbox" id="chk-autostart" ${t.startWithWindows?"checked":""} /> Start with Windows</label>
        </div>
        <div class="grid-2">
          <div class="field">
            <label for="inp-hotkey">Global Hotkey</label>
            <div class="inline-row">
              <input id="inp-hotkey" type="text" value="${b(t.hotkey)}" placeholder="Ctrl+Alt+G" />
              <button type="button" class="btn" id="record-hotkey">${E?"Press keys (Esc cancels)...":"Record"}</button>
            </div>
          </div>
          <div class="field">
            <label for="inp-port">Localhost Settings Port</label>
            <input id="inp-port" type="number" min="1024" max="65535" value="${t.settingsPort}" />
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
        ${o}
      </section>

      <section class="card">
        <div class="card-header">
          <h2>Provider Profiles &amp; Fallback Order</h2>
          <button type="button" class="btn btn-primary btn-sm" id="add-provider">+ Add Provider</button>
        </div>
        ${v||'<p class="muted">No provider profiles configured yet.</p>'}
      </section>

      <section class="card">
        <div class="card-header"><h2>App Blocklist (Clipboard-Only Fallback)</h2></div>
        <p class="muted mt-0">Foreground apps listed here skip auto-paste and leave the corrected text on the clipboard.</p>
        <div class="chips">${g}</div>
        <div class="inline-row">
          <input type="text" id="inp-blocklist" aria-label="Blocklisted executable name" placeholder="e.g. WindowsTerminal.exe" />
          <button type="button" class="btn" id="add-block">Add App</button>
        </div>
      </section>

      <section class="card">
        <div class="card-header">
          <div class="inline-row">
            <h2>Global System Prompt Override (Optional)</h2>
            ${i?'<span class="badge badge-warn">Override active</span>':""}
          </div>
          <button type="button" class="btn btn-sm" id="reset-prompt">Reset to Default</button>
        </div>
        <p class="muted mt-0">Keep the default prompt to let each preset&apos;s instruction drive the rewrite. Customizing this overrides the active preset unless you pick a non-Custom preset from the hotkey popup.</p>
        <textarea id="inp-prompt" aria-label="Global System Prompt Override">${b(t.systemPrompt)}</textarea>
      </section>
    </main>

    <div class="savebar">
      <div class="savebar-inner">
        <span class="muted" id="savebar-status" role="status">${c?"You have unsaved changes.":"All changes saved."}</span>
        <button type="button" class="btn btn-primary" id="save-btn">Save Changes</button>
      </div>
    </div>
  `,Y()}function Y(){var i,o,v,g,p,s,f,$,w,x,y,P,B;if(!m)return;const e=m;(i=document.getElementById("theme-toggle"))==null||i.addEventListener("click",()=>{F(R()==="dark"?"light":"dark"),d()}),(o=document.getElementById("reload-btn"))==null||o.addEventListener("click",()=>{H().catch(a=>{h={kind:"err",text:a instanceof Error?a.message:String(a)},d()})}),(v=document.getElementById("save-btn"))==null||v.addEventListener("click",()=>{j()});const t=(a,l)=>{var r;(r=document.getElementById(a))==null||r.addEventListener("change",u=>{e[l]=u.target.checked,c=!0,d()})};t("chk-enabled","enabled"),t("chk-direct","directReplace"),t("chk-popup","showPresetPopup"),t("chk-toasts","showToasts"),t("chk-autostart","startWithWindows"),(g=document.getElementById("inp-hotkey"))==null||g.addEventListener("input",a=>{e.hotkey=a.target.value,c=!0,S()}),(p=document.getElementById("record-hotkey"))==null||p.addEventListener("click",()=>{E=!E,d()}),(s=document.getElementById("inp-port"))==null||s.addEventListener("input",a=>{const l=Number(a.target.value);Number.isFinite(l)&&(e.settingsPort=l,c=!0,S())}),(f=document.getElementById("inp-prompt"))==null||f.addEventListener("input",a=>{e.systemPrompt=a.target.value,c=!0,S()}),($=document.getElementById("reset-prompt"))==null||$.addEventListener("click",()=>{e.systemPrompt=K,c=!0,d()}),(w=document.getElementById("add-preset"))==null||w.addEventListener("click",()=>{const a=e.presets.length+1;e.presets.push({name:`Preset ${a}`,instruction:"Rewrite the passage clearly while preserving its core meaning."}),c=!0,d()}),(x=document.getElementById("reset-presets"))==null||x.addEventListener("click",()=>{e.presets=M.map(a=>({...a})),C(e),c=!0,d()}),(y=document.getElementById("add-provider"))==null||y.addEventListener("click",()=>{const l=`provider-${e.providers.length+1}`;e.providers.push({name:l,baseUrl:"https://api.openai.com/v1",apiKey:"",model:"gpt-4o-mini",timeoutSeconds:15}),A(e),c=!0,d()});const n=()=>{const a=document.getElementById("inp-blocklist"),l=(a==null?void 0:a.value.trim())??"";l&&(e.blocklistApps.some(r=>r.toLowerCase()===l.toLowerCase())||(e.blocklistApps.push(l),c=!0),d())};(P=document.getElementById("add-block"))==null||P.addEventListener("click",n),(B=document.getElementById("inp-blocklist"))==null||B.addEventListener("keydown",a=>{a.key==="Enter"&&(a.preventDefault(),n())}),document.querySelectorAll("[data-preset-field]").forEach(a=>{a.addEventListener("input",()=>{const l=Number(a.dataset.idx),r=a.dataset.presetField,u=e.presets[l];if(u){if(r==="name"){const k=u.name;u.name=a.value,e.activePreset.trim().toLowerCase()===k.trim().toLowerCase()&&(e.activePreset=a.value)}else u.instruction=a.value;c=!0,S()}})}),document.querySelectorAll("[data-pfield]").forEach(a=>{a.addEventListener("input",()=>{const l=Number(a.dataset.idx),r=a.dataset.pfield,u=e.providers[l];if(u){if(r==="timeoutSeconds")u.timeoutSeconds=Math.max(1,Number(a.value)||15);else if(r==="name"){const k=u.name;u.name=a.value,e.activeProvider===k&&(e.activeProvider=a.value),e.fallbackOrder=e.fallbackOrder.map(N=>N===k?a.value:N)}else r==="apiKey"?a.value!==""&&(u.apiKey=a.value):u[r]=a.value;c=!0,S()}})}),document.querySelectorAll("[data-act]").forEach(a=>{a.addEventListener("click",()=>{const l=a.dataset.act,r=Number(a.dataset.idx);if(l==="set-active-preset"&&e.presets[r])e.activePreset=e.presets[r].name,c=!0,d();else if(l==="del-preset"&&e.presets.length>1)e.presets.splice(r,1),C(e),c=!0,d();else if(l==="set-active"&&e.providers[r])e.activeProvider=e.providers[r].name,c=!0,d();else if(l==="move-up"&&r>0){const u=e.providers[r-1];e.providers[r-1]=e.providers[r],e.providers[r]=u,e.fallbackOrder=e.providers.map(k=>k.name),c=!0,d()}else if(l==="move-down"&&r<e.providers.length-1){const u=e.providers[r+1];e.providers[r+1]=e.providers[r],e.providers[r]=u,e.fallbackOrder=e.providers.map(k=>k.name),c=!0,d()}else if(l==="del-provider")e.providers.splice(r,1),A(e),c=!0,d();else if(l==="toggle-key"&&e.providers[r]){const u=T(e.providers[r]);I[u]=!I[u],d()}else if(l==="clear-key"&&e.providers[r]){const u=T(e.providers[r]);e.providers[r].apiKey="",I[u]=!1,c=!0,d()}else l==="test-provider"?W(r):l==="del-block"&&(e.blocklistApps.splice(r,1),c=!0,d())})})}window.addEventListener("keydown",e=>{if(!E||!m)return;if(e.preventDefault(),e.key==="Escape"){E=!1,d();return}const t=q(e);if(!t)return;const n=[];e.ctrlKey&&n.push("Ctrl"),e.altKey&&n.push("Alt"),e.shiftKey&&n.push("Shift"),e.metaKey&&n.push("Win"),n.length!==0&&(m.hotkey=[...n,t].join("+"),E=!1,c=!0,d())});_();F(R());H().catch(e=>{h={kind:"err",text:e instanceof Error?e.message:String(e)},d()});
