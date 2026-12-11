(function () {
  "use strict";
  const csrf = document.querySelector('meta[name="csrf"]')?.content || "";
  const $ = (s, r) => (r || document).querySelector(s);

  function post(url, body) {
    return fetch(url, { method: "POST", credentials: "same-origin", headers: { "X-CSRF": csrf, "Content-Type": "application/x-www-form-urlencoded" }, body: body });
  }
  function postJSON(url, obj) {
    return fetch(url, { method: "POST", credentials: "same-origin", headers: { "X-CSRF": csrf, "Content-Type": "application/json" }, body: JSON.stringify(obj) });
  }
  const esc = (s) => String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

  // ---- the page of a job: follows its state until it ends ----
  const st = $("#state");
  if (st && st.dataset.final !== "true") {
    const url = "/n/" + st.dataset.node + "/job/" + st.dataset.job + "/state";
    const tick = async () => {
      try {
        const r = await fetch(url, { credentials: "same-origin" });
        const j = await r.json();
        st.textContent = j.state;
        st.className = "badge " + j.state;
        if (j.result !== undefined) $("#result").textContent = j.result;
        if (j.final) return;
      } catch (e) { /* try again */ }
      setTimeout(tick, 1500);
    };
    tick();
  }

  // ---- the list of websites of a machine ----
  const load = $("#load-sites");
  if (load) {
    load.addEventListener("click", async () => {
      const box = $("#sites");
      box.textContent = "Asking the server…";
      try {
        const r = await fetch("/n/" + load.dataset.node + "/read?op=site.list", { credentials: "same-origin" });
        const j = await r.json();
        if (!r.ok || !j.ok) { box.textContent = j.error || "The server did not answer."; return; }
        const rows = JSON.parse(j.output || "[]");
        if (!rows.length) { box.innerHTML = '<p class="muted">No website yet.</p>'; return; }
        box.innerHTML = '<table class="grid"><thead><tr><th>Name</th><th>Kind</th><th>Names</th><th>SSL</th></tr></thead><tbody>' +
          rows.map((x) => "<tr><td>" + esc(x.name) + "</td><td>" + esc(x.kind) + "</td><td>" + esc((x.hostnames || []).join(", ")) + "</td><td>" + (x.tls ? "yes" : "no") + "</td></tr>").join("") + "</tbody></table>";
      } catch (e) { box.textContent = "The request failed."; }
    });
  }

  // ---- operations, and the approval that signs them ----
  const ops = $("#ops");
  if (!ops) return;
  const status = $("#op-status");
  const node = ops.dataset.node;
  const dlg = $("#sign");

  function go(job) { location.href = "/n/" + node + "/job/" + job; }

  // The id of a public key: the first 16 hex digits of its SHA-256, as the machines name it.
  async function keyIdOf(pubB64) {
    const d = new Uint8Array(await crypto.subtle.digest("SHA-256", mpnSigning.b64d(pubB64)));
    return Array.from(d.slice(0, 8), (b) => b.toString(16).padStart(2, "0")).join("");
  }

  // Shows exactly what will be signed and asks for the passphrase. Resolves with the approval, or null when the person cancels.
  function approve(prep) {
    $("#sign-node").textContent = prep.label;
    const reqBytes = mpnSigning.b64d(prep.request);
    $("#sign-body").textContent = JSON.stringify(JSON.parse(new TextDecoder().decode(reqBytes)), null, 2);
    $("#sign-pass").value = "";
    $("#sign-error").hidden = true;
    const goBtn = $("#sign-go");
    goBtn.disabled = false;
    goBtn.textContent = "Sign and run";
    return new Promise((resolve) => {
      const form = $("#sign-form");
      let result = null;
      const onClose = () => { form.removeEventListener("submit", onSubmit); dlg.removeEventListener("close", onClose); resolve(result); };
      const onSubmit = async (ev) => {
        if (!ev.submitter || ev.submitter.value !== "go") return; // cancel: the dialog closes by itself
        ev.preventDefault();
        const err = $("#sign-error");
        goBtn.disabled = true;
        goBtn.textContent = "Opening the key…";
        try {
          const sig = await mpnSigning.sign(prep.sealed, $("#sign-pass").value, prep.node, prep.nonce, prep.job, reqBytes, hashwasm.argon2id);
          result = { job: prep.job, key: prep.keyId, nonce: prep.nonce, sig: sig };
          dlg.close("go");
        } catch (e) {
          err.hidden = false;
          err.textContent = e.wrongPassphrase ? "The passphrase is wrong." : String(e.message || e);
          goBtn.disabled = false;
          goBtn.textContent = "Sign and run";
        }
      };
      form.addEventListener("submit", onSubmit);
      dlg.addEventListener("close", onClose);
      dlg.returnValue = "";
      dlg.showModal();
      $("#sign-pass").focus();
    });
  }

  document.querySelectorAll("form.op").forEach((f) => {
    f.addEventListener("submit", async (ev) => {
      ev.preventDefault();
      const btn = f.querySelector("button.primary");
      btn.disabled = true;
      status.textContent = "Sending…";
      try {
        const body = new URLSearchParams(new FormData(f)).toString();
        const r = await post("/n/" + node + "/ops", body);
        const j = await r.json();
        if (!r.ok) { status.textContent = j.error || "Refused."; return; }
        if (r.status === 202) { go(j.job); return; }
        // The machine wants an approval: show what will be signed, and sign it here.
        j.keyId = await keyIdOf(j.sealed.pub);
        status.textContent = "";
        const signed = await approve(j);
        if (!signed) { status.textContent = "Cancelled. Nothing was sent."; return; }
        const r2 = await postJSON("/n/" + node + "/approve", signed);
        const j2 = await r2.json();
        if (!r2.ok) { status.textContent = j2.error || "Refused."; return; }
        go(j2.job);
      } catch (e) {
        status.textContent = "The request failed: " + (e.message || e);
      } finally { btn.disabled = false; }
    });
  });
})();
