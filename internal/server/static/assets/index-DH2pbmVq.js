(function(){const t=document.createElement("link").relList;if(t&&t.supports&&t.supports("modulepreload"))return;for(const o of document.querySelectorAll('link[rel="modulepreload"]'))r(o);new MutationObserver(o=>{for(const s of o)if(s.type==="childList")for(const a of s.addedNodes)a.tagName==="LINK"&&a.rel==="modulepreload"&&r(a)}).observe(document,{childList:!0,subtree:!0});function c(o){const s={};return o.integrity&&(s.integrity=o.integrity),o.referrerPolicy&&(s.referrerPolicy=o.referrerPolicy),o.crossOrigin==="use-credentials"?s.credentials="include":o.crossOrigin==="anonymous"?s.credentials="omit":s.credentials="same-origin",s}function r(o){if(o.ep)return;o.ep=!0;const s=c(o);fetch(o.href,s)}})();const T="You are a strict grammar and clarity copy-editor. Return ONLY the corrected text with no explanations, quotes, markdown wrappers, or conversational filler. Preserve the original meaning, tone, and formatting.";let u=null,p=!1,k=!1,g=null;const y={},w={};function v(e){return e.replaceAll("&","&amp;").replaceAll("<","&lt;").replaceAll(">","&gt;").replaceAll('"',"&quot;")}function E(e){const t=e.providers.map(r=>r.name).filter(r=>r.trim()!==""),c=e.fallbackOrder.filter(r=>t.includes(r));for(const r of t)c.includes(r)||c.push(r);e.fallbackOrder=c,!t.includes(e.activeProvider)&&t.length>0&&(e.activeProvider=t[0])}function P(){const e=localStorage.getItem("gm-theme");return e==="light"||e==="dark"?e:window.matchMedia("(prefers-color-scheme: dark)").matches?"dark":"light"}function x(e){document.documentElement.setAttribute("data-theme",e),localStorage.setItem("gm-theme",e)}async function O(){const e=await fetch("/api/config");if(!e.ok)throw new Error(`Failed to load config (${e.status})`);u=await e.json(),E(u),p=!1,l()}async function I(){if(!u)return;E(u);const e=await fetch("/api/config",{method:"PUT",headers:{"Content-Type":"application/json"},body:JSON.stringify(u)});if(!e.ok){g={kind:"err",text:(await e.text()).trim()||`Save failed (${e.status})`},l();return}u=await e.json(),p=!1,g={kind:"ok",text:"Settings saved and applied live."},l()}async function B(e){if(!u)return;const t=u.providers[e];y[e]={kind:"ok",text:"Testing..."},l();try{const r=await(await fetch("/api/test-provider",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(t)})).json();r.ok?y[e]={kind:"ok",text:`Connected (${r.latencyMs??0} ms)`}:y[e]={kind:"err",text:r.error||"Connection failed"}}catch(c){y[e]={kind:"err",text:String(c)}}l()}function l(){const e=document.getElementById("app");if(!e)return;if(!u){e.innerHTML='<main class="shell"><p class="muted">Loading Grammar Manager settings...</p></main>';return}const t=u,c=P(),r=t.providers.map((s,a)=>{const b=s.name===t.activeProvider,f=y[a],$=t.fallbackOrder.indexOf(s.name)+1;return`
        <div class="provider-card ${b?"active":""}">
          <div class="provider-head">
            <div class="inline-row">
              <strong>${v(s.name||`Provider #${a+1}`)}</strong>
              ${b?'<span class="badge badge-active">Active</span>':""}
              <span class="badge">Fallback #${$||a+1}</span>
            </div>
            <div class="inline-row">
              ${b?"":`<button type="button" class="btn btn-sm" data-act="set-active" data-idx="${a}">Set Active</button>`}
              <button type="button" class="btn btn-sm" data-act="move-up" data-idx="${a}" ${a===0?"disabled":""}>Up</button>
              <button type="button" class="btn btn-sm" data-act="move-down" data-idx="${a}" ${a===t.providers.length-1?"disabled":""}>Down</button>
              <button type="button" class="btn btn-sm" data-act="test-provider" data-idx="${a}">Test Connection</button>
              <button type="button" class="btn btn-sm btn-danger" data-act="del-provider" data-idx="${a}">Delete</button>
            </div>
          </div>
          <div class="grid-2">
            <div class="field">
              <label>Profile Name</label>
              <input type="text" data-pfield="name" data-idx="${a}" value="${v(s.name)}" />
            </div>
            <div class="field">
              <label>Model</label>
              <input type="text" data-pfield="model" data-idx="${a}" value="${v(s.model)}" />
            </div>
            <div class="field">
              <label>Base URL (OpenAI-compatible)</label>
              <input type="text" data-pfield="baseUrl" data-idx="${a}" value="${v(s.baseUrl)}" />
            </div>
            <div class="field">
              <label>API Key</label>
              <div class="inline-row">
                <input type="${w[a]?"text":"password"}" data-pfield="apiKey" data-idx="${a}" value="${v(s.apiKey)}" />
                <button type="button" class="btn btn-sm" data-act="toggle-key" data-idx="${a}">${w[a]?"Hide":"Show"}</button>
              </div>
            </div>
            <div class="field">
              <label>Timeout (seconds)</label>
              <input type="number" min="3" max="120" data-pfield="timeoutSeconds" data-idx="${a}" value="${s.timeoutSeconds}" />
            </div>
          </div>
          ${f?`<div style="margin-top:10px"><span class="${f.kind==="ok"?"status-ok":"status-err"}">${v(f.text)}</span></div>`:""}
        </div>
      `}).join(""),o=t.blocklistApps.map((s,a)=>`<span class="chip">${v(s)}<button type="button" aria-label="Remove ${v(s)}" data-act="del-block" data-idx="${a}">&times;</button></span>`).join("");e.innerHTML=`
    <main class="shell">
      <header class="topbar">
        <div class="brand">
          <h1>Grammar Manager</h1>
          <p>Pure-Go Windows grammar daemon &mdash; localhost settings</p>
        </div>
        <div class="topbar-actions">
          <button type="button" class="btn" id="theme-toggle">${c==="dark"?"Light Theme":"Dark Theme"}</button>
          <button type="button" class="btn" id="reload-btn">Reload</button>
        </div>
      </header>

      ${g?`<div class="card"><span class="${g.kind==="ok"?"status-ok":"status-err"}">${v(g.text)}</span></div>`:""}

      <section class="card">
        <div class="card-header"><h2>Hotkey &amp; Behavior</h2></div>
        <div class="toggle-row" style="margin-bottom:14px">
          <label class="toggle-item"><input type="checkbox" id="chk-enabled" ${t.enabled?"checked":""} /> Hotkey Active</label>
          <label class="toggle-item"><input type="checkbox" id="chk-direct" ${t.directReplace?"checked":""} /> Direct Replace (auto-paste)</label>
          <label class="toggle-item"><input type="checkbox" id="chk-toasts" ${t.showToasts?"checked":""} /> Show Notifications</label>
          <label class="toggle-item"><input type="checkbox" id="chk-autostart" ${t.startWithWindows?"checked":""} /> Start with Windows</label>
        </div>
        <div class="grid-2">
          <div class="field">
            <label for="inp-hotkey">Global Hotkey</label>
            <div class="inline-row">
              <input id="inp-hotkey" type="text" value="${v(t.hotkey)}" placeholder="Ctrl+Alt+G" />
              <button type="button" class="btn" id="record-hotkey">${k?"Press keys...":"Record"}</button>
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
          <h2>Provider Profiles &amp; Fallback Order</h2>
          <button type="button" class="btn btn-primary btn-sm" id="add-provider">+ Add Provider</button>
        </div>
        ${r||'<p class="muted">No provider profiles configured yet.</p>'}
      </section>

      <section class="card">
        <div class="card-header"><h2>App Blocklist (Clipboard-Only Fallback)</h2></div>
        <p class="muted" style="margin-top:0">Foreground apps listed here skip auto-paste and leave the corrected text on the clipboard.</p>
        <div class="chips">${o}</div>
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
        <textarea id="inp-prompt">${v(t.systemPrompt)}</textarea>
      </section>
    </main>

    <div class="savebar">
      <div class="savebar-inner">
        <span class="muted">${p?"You have unsaved changes.":"All changes saved."}</span>
        <button type="button" class="btn btn-primary" id="save-btn">Save Changes</button>
      </div>
    </div>
  `,C()}function C(){var c,r,o,s,a,b,f,$,L,S;if(!u)return;const e=u;(c=document.getElementById("theme-toggle"))==null||c.addEventListener("click",()=>{x(P()==="dark"?"light":"dark"),l()}),(r=document.getElementById("reload-btn"))==null||r.addEventListener("click",()=>{O()}),(o=document.getElementById("save-btn"))==null||o.addEventListener("click",()=>{I()});const t=(n,d)=>{var i;(i=document.getElementById(n))==null||i.addEventListener("change",m=>{e[d]=m.target.checked,p=!0,l()})};t("chk-enabled","enabled"),t("chk-direct","directReplace"),t("chk-toasts","showToasts"),t("chk-autostart","startWithWindows"),(s=document.getElementById("inp-hotkey"))==null||s.addEventListener("input",n=>{e.hotkey=n.target.value,p=!0}),(a=document.getElementById("record-hotkey"))==null||a.addEventListener("click",()=>{k=!k,l()}),(b=document.getElementById("inp-port"))==null||b.addEventListener("input",n=>{const d=Number(n.target.value);Number.isFinite(d)&&(e.settingsPort=d,p=!0)}),(f=document.getElementById("inp-prompt"))==null||f.addEventListener("input",n=>{e.systemPrompt=n.target.value,p=!0}),($=document.getElementById("reset-prompt"))==null||$.addEventListener("click",()=>{e.systemPrompt=T,p=!0,l()}),(L=document.getElementById("add-provider"))==null||L.addEventListener("click",()=>{const d=`provider-${e.providers.length+1}`;e.providers.push({name:d,baseUrl:"https://api.openai.com/v1",apiKey:"",model:"gpt-4o-mini",timeoutSeconds:15}),E(e),p=!0,l()}),(S=document.getElementById("add-block"))==null||S.addEventListener("click",()=>{const n=document.getElementById("inp-blocklist"),d=(n==null?void 0:n.value.trim())??"";d&&(e.blocklistApps.some(i=>i.toLowerCase()===d.toLowerCase())||(e.blocklistApps.push(d),p=!0),l())}),document.querySelectorAll("[data-pfield]").forEach(n=>{n.addEventListener("input",()=>{const d=Number(n.dataset.idx),i=n.dataset.pfield,m=e.providers[d];if(m){if(i==="timeoutSeconds")m.timeoutSeconds=Math.max(1,Number(n.value)||15);else if(i==="name"){const h=m.name;m.name=n.value,e.activeProvider===h&&(e.activeProvider=n.value),e.fallbackOrder=e.fallbackOrder.map(A=>A===h?n.value:A)}else m[i]=n.value;p=!0}})}),document.querySelectorAll("[data-act]").forEach(n=>{n.addEventListener("click",()=>{const d=n.dataset.act,i=Number(n.dataset.idx);if(d==="set-active"&&e.providers[i])e.activeProvider=e.providers[i].name,p=!0,l();else if(d==="move-up"&&i>0){const m=e.providers[i-1];e.providers[i-1]=e.providers[i],e.providers[i]=m,e.fallbackOrder=e.providers.map(h=>h.name),p=!0,l()}else if(d==="move-down"&&i<e.providers.length-1){const m=e.providers[i+1];e.providers[i+1]=e.providers[i],e.providers[i]=m,e.fallbackOrder=e.providers.map(h=>h.name),p=!0,l()}else d==="del-provider"?(e.providers.splice(i,1),E(e),p=!0,l()):d==="toggle-key"?(w[i]=!w[i],l()):d==="test-provider"?B(i):d==="del-block"&&(e.blocklistApps.splice(i,1),p=!0,l())})})}window.addEventListener("keydown",e=>{if(!k||!u)return;e.preventDefault();const t=[];e.ctrlKey&&t.push("Ctrl"),e.altKey&&t.push("Alt"),e.shiftKey&&t.push("Shift"),e.metaKey&&t.push("Win");const c=e.key.toUpperCase();["CONTROL","ALT","SHIFT","META"].includes(c)||t.length!==0&&(u.hotkey=[...t,c===" "?"Space":c].join("+"),k=!1,p=!0,l())});x(P());O().catch(e=>{g={kind:"err",text:String(e)},l()});
