// The terminal of a website: xterm.js in the browser, a WebSocket to the panel, and from there an SSH login as the
// website's own account. Nothing typed or shown is kept by the panel.
(function () {
  var box = document.getElementById('terminal');
  if (!box || typeof Terminal === 'undefined') return;
  // xterm.js makes <style> elements; the page's policy allows exactly the ones that carry this nonce.
  window.MPN_STYLE_NONCE = box.getAttribute('data-nonce');
  var say = function (key) { return box.getAttribute('data-t-' + key) || ''; };
  var state = document.getElementById('terminal-state');
  var show = function (text, cls) { if (state) { state.textContent = text; state.className = cls; } };

  var term = new Terminal({
    cursorBlink: true, scrollback: 5000, fontSize: 14,
    fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Consolas, "Liberation Mono", monospace',
    theme: { background: '#0b1220', foreground: '#e2e8f0', cursor: '#5eead4', selectionBackground: '#334155' }
  });
  var fit = new FitAddon.FitAddon();
  term.loadAddon(fit);
  term.open(box);
  fit.fit();

  var scheme = location.protocol === 'https:' ? 'wss://' : 'ws://';
  var url = scheme + location.host + box.getAttribute('data-ws') + '?csrf=' + encodeURIComponent(box.getAttribute('data-csrf')) +
    '&cols=' + term.cols + '&rows=' + term.rows;
  var ws = new WebSocket(url);
  ws.binaryType = 'arraybuffer';
  var encoder = new TextEncoder();
  show(say('connecting'), 'badge-gray');

  ws.onopen = function () { show(say('connected'), 'badge-teal'); term.focus(); };
  ws.onmessage = function (e) {
    if (typeof e.data === 'string') { // a message from the panel itself, such as why the login failed
      try { var m = JSON.parse(e.data); if (m.error) term.write('\r\n\x1b[31m' + m.error + '\x1b[0m\r\n'); } catch (_) {}
      return;
    }
    term.write(new Uint8Array(e.data));
  };
  ws.onclose = function () { show(say('closed'), 'badge-amber'); term.write('\r\n\x1b[2m' + say('closed') + '\x1b[0m\r\n'); };
  ws.onerror = function () { show(say('failed'), 'badge-rose'); };

  term.onData(function (data) { if (ws.readyState === 1) ws.send(encoder.encode(data)); });
  term.onResize(function (size) {
    if (ws.readyState === 1) ws.send(JSON.stringify({ type: 'resize', cols: size.cols, rows: size.rows }));
  });
  var refit = function () { try { fit.fit(); } catch (_) {} };
  window.addEventListener('resize', refit);
  if (typeof ResizeObserver !== 'undefined') new ResizeObserver(refit).observe(box);

  var snippets = document.getElementById('terminal-snippets');
  if (!snippets) return;
  var key = 'mpn:terminal:snippets:v1:' + JSON.stringify([
    snippets.dataset.account, snippets.dataset.site, snippets.dataset.siteUser
  ]);
  var form = snippets.querySelector('form');
  var titleInput = form.elements.namedItem('snippet-name');
  var commandInput = form.elements.namedItem('snippet-command');
  var dialog = snippets.querySelector('dialog');
  var heading = dialog.querySelector('h2');
  var formStatus = dialog.querySelector('[data-snippet-form-status]');
  var status = snippets.querySelector('[data-snippet-status]');
  var list = snippets.querySelector('[data-snippet-list]');
  var row = snippets.querySelector('template');
  var editing = null;
  var busy = false;
  var save = form.querySelector('[type=submit]');

  function valid(title, command) {
    return typeof title === 'string' && title.trim().length > 0 && title.length <= 80 &&
      typeof command === 'string' && command.trim().length > 0 && command.length <= 2048 &&
      !/[\x00-\x1f\x7f-\x9f\u2028\u2029]/.test(command);
  }

  function openSnippetDialog(item) {
    if (busy) return;
    form.reset();
    formStatus.textContent = '';
    editing = item ? item.id : null;
    heading.textContent = item ? heading.dataset.edit : heading.dataset.add;
    if (item) {
      titleInput.value = item.title;
      commandInput.value = item.command;
    }
    dialog.showModal();
    titleInput.focus();
  }

  async function requestSnippet(action, item) {
    var options = { cache: 'no-store', redirect: 'error' };
    if (action) {
      options.method = 'POST';
      options.body = new URLSearchParams({
        csrf: box.dataset.csrf, action: action, id: item.id,
        title: item.title || '', command: item.command || ''
      });
    }
    var response = await fetch(snippets.dataset.url, options);
    if (!response.ok) throw new Error('Snippet request failed');
    return response.json();
  }

  async function updateSnippets(work) {
    if (busy) return false;
    busy = save.disabled = true;
    try {
      renderSnippets(await work());
      return true;
    } catch (_) {
      (dialog.open ? formStatus : status).textContent = snippets.dataset.unavailable;
      return false;
    } finally {
      busy = save.disabled = false;
    }
  }

  async function refreshSnippets() {
    await updateSnippets(async function () {
      var saved = await requestSnippet();
      var previous;
      try { previous = JSON.parse(localStorage.getItem(key) || 'null'); } catch (_) {}
      if (!Array.isArray(previous)) return saved;
      while (previous.length) {
        var item = previous[previous.length - 1];
        try {
          if (item && /^[0-9]{1,10}(-[0-9]{1,10}){3}$/.test(item.id) && valid(item.title, item.command)) {
            saved = await requestSnippet('add', item);
          }
        } catch (error) {
          renderSnippets(saved);
          throw error;
        }
        previous.pop();
        try {
          if (previous.length) localStorage.setItem(key, JSON.stringify(previous));
          else localStorage.removeItem(key);
        } catch (_) {}
      }
      return saved;
    });
  }

  function renderSnippets(saved) {
    var rows = document.createDocumentFragment();
    saved.forEach(function (item) {
      var view = row.content.cloneNode(true);
      view.querySelector('[data-snippet-name]').textContent = item.title;
      view.querySelector('[data-snippet-command]').textContent = item.command;
      view.querySelector('[data-snippet-insert]').addEventListener('click', function () {
        if (ws.readyState !== WebSocket.OPEN) {
          status.textContent = snippets.dataset.offline;
          return;
        }
        // Use the terminal paste path, which honors bracketed paste mode. Never append Enter.
        term.paste(item.command);
        snippets.open = false;
        term.focus();
      });
      view.querySelector('[data-snippet-edit]').addEventListener('click', function () {
        openSnippetDialog(item);
      });
      view.querySelector('[data-snippet-delete]').addEventListener('click', async function () {
        await updateSnippets(function () { return requestSnippet('delete', item); });
      });
      rows.append(view);
    });
    list.replaceChildren(rows);
    status.textContent = '';
  }

  snippets.querySelector('[data-snippet-add]').addEventListener('click', function () { openSnippetDialog(); });
  dialog.querySelector('[data-snippet-cancel]').addEventListener('click', function () { if (!busy) dialog.close(); });
  dialog.addEventListener('cancel', function (event) { if (busy) event.preventDefault(); });
  dialog.addEventListener('close', function () { editing = null; });
  form.addEventListener('submit', async function (event) {
    event.preventDefault();
    var title = titleInput.value.trim();
    var command = commandInput.value;
    if (!valid(title, command)) {
      formStatus.textContent = snippets.dataset.invalid;
      return;
    }
    var item = {
      id: editing || Array.from(crypto.getRandomValues(new Uint32Array(4))).join('-'),
      title: title, command: command
    };
    if (await updateSnippets(function () { return requestSnippet(editing ? 'edit' : 'add', item); })) dialog.close();
  });

  snippets.addEventListener('toggle', function () { if (snippets.open) refreshSnippets(); });
  snippets.hidden = false;
})();
