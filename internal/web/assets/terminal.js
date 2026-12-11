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
  var cancel = form.querySelector('[type=reset]');
  var status = snippets.querySelector('[data-snippet-status]');
  var list = snippets.querySelector('[data-snippet-list]');
  var row = snippets.querySelector('template');
  var editing = null;

  function valid(title, command) {
    return typeof title === 'string' && title.trim().length > 0 && title.length <= 80 &&
      typeof command === 'string' && command.trim().length > 0 && command.length <= 2048 &&
      !/[\x00-\x1f\x7f-\x9f\u2028\u2029]/.test(command);
  }

  function readSnippets() {
    var saved = JSON.parse(localStorage.getItem(key) || '[]');
    if (!Array.isArray(saved)) throw new Error('Invalid snippet storage');
    return saved.filter(function (item) {
      return item && typeof item.id === 'string' && valid(item.title, item.command);
    });
  }

  function resetEdit() {
    editing = null;
    cancel.hidden = true;
    status.textContent = '';
  }

  function updateSnippets(change) {
    try {
      var saved = change(readSnippets());
      localStorage.setItem(key, JSON.stringify(saved));
      renderSnippets(saved);
      return true;
    } catch (_) {
      status.textContent = snippets.dataset.unavailable;
      return false;
    }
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
        editing = item.id;
        titleInput.value = item.title;
        commandInput.value = item.command;
        cancel.hidden = false;
        titleInput.focus();
      });
      view.querySelector('[data-snippet-delete]').addEventListener('click', function () {
        if (updateSnippets(function (items) {
          return items.filter(function (current) { return current.id !== item.id; });
        }) && editing === item.id) form.reset();
      });
      rows.append(view);
    });
    list.replaceChildren(rows);
    status.textContent = '';
  }

  form.addEventListener('reset', resetEdit);
  form.addEventListener('submit', function (event) {
    event.preventDefault();
    var title = titleInput.value.trim();
    var command = commandInput.value;
    if (!valid(title, command)) {
      status.textContent = snippets.dataset.invalid;
      return;
    }
    if (updateSnippets(function (items) {
      if (editing) return items.map(function (item) {
        return item.id === editing ? { id: editing, title: title, command: command } : item;
      });
      var id = Array.from(crypto.getRandomValues(new Uint32Array(4))).join('-');
      return [{ id: id, title: title, command: command }].concat(items);
    })) form.reset();
  });

  function refreshSnippets() {
    try { renderSnippets(readSnippets()); }
    catch (_) { status.textContent = snippets.dataset.unavailable; }
  }
  snippets.addEventListener('toggle', function () { if (snippets.open) refreshSnippets(); });
  window.addEventListener('storage', function (event) {
    if (event.key === key || event.key === null) refreshSnippets();
  });
  snippets.hidden = false;
})();
