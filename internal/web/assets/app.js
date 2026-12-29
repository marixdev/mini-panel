// Common panel interactions, including the helpers of the "add a website" form.
// Without JavaScript the website form still works: the server picks the account
// name from the domain and makes a random password itself.

var SECOND_LEVEL = ['co', 'com', 'net', 'org', 'gov', 'edu', 'ac'];

// The same rule as siteUserFrom in siteuser.go, so the form shows what the server would choose:
// the top-level domain and a leading "www." go, so "acme.io" gives "acme" and "blog.example.com" gives "blog-example".
function deriveUser(value, reserved) {
  var host = (value.trim().split(/[\s,]+/)[0] || '').toLowerCase().replace(/^www\./, '');
  var labels = host.split('.');
  if (labels.length >= 2) {
    var tld = labels.pop();
    if (tld.length === 2 && labels.length >= 2 && SECOND_LEVEL.indexOf(labels[labels.length - 1]) >= 0) labels.pop();
  }
  var u = labels.join('-').replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
  if (!u) return 'site';
  if (/^[0-9]/.test(u)) u = 'u' + u;
  if (u.length > 32) u = u.slice(0, 32).replace(/-+$/, '');
  if (reserved.indexOf(u) >= 0 || u.indexOf('systemd-') === 0) u = u.slice(0, 28).replace(/-+$/, '') + '-web';
  return u;
}

function randomPassword() {
  var alphabet = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789', out = '';
  var bytes = new Uint8Array(24);
  crypto.getRandomValues(bytes);
  for (var i = 0; i < bytes.length; i++) out += alphabet[bytes[i] % alphabet.length];
  return out;
}

// Typing a domain fills in the account name until the person edits that field themselves.
document.addEventListener('input', function (e) {
  var user = document.querySelector('[data-user]');
  if (!user) return;
  if (e.target.matches('[data-hosts]') && !user.dataset.touched) {
    user.value = deriveUser(e.target.value, (user.getAttribute('data-reserved') || '').split(','));
  } else if (e.target === user) {
    user.dataset.touched = '1';
  }
});

// The details of WordPress are asked only when WordPress is chosen. They are required only while shown, because a browser refuses to
// send a form that has a required field it is hiding.
function syncApp(sel) {
  var form = sel.closest('form'), box = form && form.querySelector('[data-app-wp]');
  if (!box) return;
  var wp = sel.value === 'wordpress';
  box.hidden = !wp;
  box.querySelectorAll('[data-app-req]').forEach(function (f) { f.required = wp; });
}
document.addEventListener('change', function (e) {
  if (e.target.matches('[data-app-select]')) syncApp(e.target);
});
document.querySelectorAll('[data-app-select]').forEach(syncApp);

// A random password is put in the field when the form opens, and again each time the link is used.
document.querySelectorAll('[data-password]').forEach(function (field) {
  if (!field.value) field.value = randomPassword();
});

// Copies text to the clipboard. The panel is served over HTTPS, where the clipboard API works; a page opened in a way that
// hides it falls back to selecting a hidden box and asking the browser to copy.
function copyText(text) {
  if (navigator.clipboard && window.isSecureContext) return navigator.clipboard.writeText(text);
  return new Promise(function (ok, fail) {
    var box = document.createElement('textarea');
    box.value = text;
    box.setAttribute('readonly', '');
    box.className = 'sr-only';
    document.body.appendChild(box);
    box.select();
    var done = false;
    try { done = document.execCommand('copy'); } catch (_) {}
    document.body.removeChild(box);
    if (done) ok(); else fail();
  });
}

// The menu under the name of the signed-in person: the button opens it, a press anywhere else or Escape closes it, and the
// arrow keys move between its entries.
function setMenu(menu, open) {
  var panel = menu.querySelector('[data-menu-panel]'), button = menu.querySelector('[data-menu-button]');
  panel.hidden = !open;
  button.setAttribute('aria-expanded', open ? 'true' : 'false');
  if (open && panel.hasAttribute('data-notification-summary')) loadNotifications(panel);
  if (open) { var first = panel.querySelector('[role^=menuitem]'); if (first) first.focus(); }
}
function loadNotifications(panel) {
  if (panel.getAttribute('aria-busy') === 'true') return;
  var status = panel.querySelector('[data-notification-status]');
  panel.setAttribute('aria-busy', 'true');
  fetch('/activity/summary', { cache: 'no-store', headers: { Accept: 'application/json' } })
    .then(function (response) {
      if (!response.ok) throw new Error('Notification status unavailable');
      return response.json();
    })
    .then(function (summary) {
      if (!summary.items.length) {
        status.textContent = summary.empty;
        return;
      }
      var list = document.createElement('ul');
      summary.items.forEach(function (entry) {
        var item = document.createElement('li');
        item.textContent = entry;
        list.appendChild(item);
      });
      status.replaceChildren(list);
    })
    .catch(function () { status.textContent = panel.dataset.error; })
    .finally(function () { panel.removeAttribute('aria-busy'); });
}
document.addEventListener('click', function (e) {
  var button = e.target.closest('[data-menu-button]');
  document.querySelectorAll('[data-menu]').forEach(function (menu) {
    if (button && menu.contains(button)) setMenu(menu, menu.querySelector('[data-menu-panel]').hidden);
    else if (!menu.contains(e.target)) setMenu(menu, false);
  });
});
document.addEventListener('keydown', function (e) {
  var menu = e.target.closest && e.target.closest('[data-menu]');
  if (!menu) return;
  var panel = menu.querySelector('[data-menu-panel]');
  if (e.key === 'Escape' && !panel.hidden) {
    setMenu(menu, false);
    menu.querySelector('[data-menu-button]').focus();
  } else if ((e.key === 'ArrowDown' || e.key === 'ArrowUp') && !panel.hidden) {
    var items = Array.prototype.slice.call(panel.querySelectorAll('[role^=menuitem]'));
    var at = items.indexOf(document.activeElement);
    items[(at + (e.key === 'ArrowDown' ? 1 : items.length - 1)) % items.length].focus();
    e.preventDefault();
  }
});

document.addEventListener('click', function (e) {
  var gen = e.target.closest('[data-gen-password]');
  if (gen) {
    document.getElementById(gen.getAttribute('data-gen-password')).value = randomPassword();
    return;
  }
  var eye = e.target.closest('[data-toggle-pw]');
  if (eye) { // the show/hide button of a password field: the field's id is in the attribute
    var field = document.getElementById(eye.getAttribute('data-toggle-pw'));
    var show = field.type === 'password';
    field.type = show ? 'text' : 'password';
    eye.textContent = eye.getAttribute(show ? 'data-hide' : 'data-show');
    eye.setAttribute('aria-pressed', show ? 'true' : 'false');
    return;
  }
  if (e.target.closest('[data-history-back]')) { // "back" on the page for a missing address; without history it leaves the link to "/"
    if (history.length > 1) { history.back(); e.preventDefault(); }
    return;
  }
  var toggle = e.target.closest('[data-theme-toggle]');
  if (toggle) {
    var dark = !document.documentElement.classList.contains('dark');
    document.documentElement.classList.toggle('dark', dark);
    try { localStorage.setItem('mpn-theme', dark ? 'dark' : 'light'); } catch (_) {}
    return;
  }
  var copy = e.target.closest('[data-copy]');
  if (copy) {
    copyText(copy.getAttribute('data-copy')).then(function () {
      var status = copy.querySelector('[data-copy-status]');
      if (status) { // a chip: the check mark shows for a moment, and a screen reader hears the words
        copy.classList.add('is-copied');
        status.textContent = copy.getAttribute('data-copied') || 'OK';
        setTimeout(function () { copy.classList.remove('is-copied'); status.textContent = ''; }, 1500);
        return;
      }
      var before = copy.textContent; // a plain button: its own words change for a moment
      copy.textContent = copy.getAttribute('data-copied') || 'OK';
      setTimeout(function () { copy.textContent = before; }, 1500);
    }, function () {});
  }
});

// The notice of a new release. It is drawn hidden and shown here unless this browser closed it for that very release; closing it
// remembers the version, so the next release shows it again. Once the panel runs the release, the server no longer draws it at all.
(function () {
  var box = document.querySelector('[data-up-float]');
  if (!box) return;
  var v = box.getAttribute('data-version');
  var closed = null;
  try { closed = localStorage.getItem('mpn-up-closed'); } catch (_) {}
  if (closed !== v) box.hidden = false;
  var btn = box.querySelector('[data-up-close]');
  if (btn) btn.addEventListener('click', function () {
    box.hidden = true;
    try { localStorage.setItem('mpn-up-closed', v); } catch (_) {}
  });
})();

// The page that opens the database browser has one link; it is followed at once. The link stays on the page for a browser
// that does not run this script, or for somebody who wants to open it again.
(function () {
  var go = document.querySelector('[data-autonav]');
  if (go) setTimeout(function () { location.href = go.href; }, 50);
})();

// The search box of the off-site storage list hides the storage whose name does not match. Without the script every storage stays shown.
document.querySelectorAll('[data-cld-search]').forEach(function (box) {
  var list = document.querySelector('[data-cld-list]');
  if (!list) return;
  var empty = list.querySelector('[data-cld-empty]');
  box.addEventListener('input', function () {
    var words = box.value.toLowerCase().split(/\s+/).filter(Boolean), shown = 0;
    list.querySelectorAll('[data-cld-item]').forEach(function (item) {
      var text = (item.getAttribute('data-cld-item') + ' ' + item.querySelector('summary').textContent).toLowerCase();
      var hit = words.every(function (w) { return text.indexOf(w) >= 0; });
      item.hidden = !hit;
      if (hit) shown++;
    });
    if (empty) empty.hidden = shown > 0;
  });
});
// Keep navigation visible without JavaScript, and collapse it behind the menu on narrow screens.
(function () {
  var toggle = document.querySelector('[data-panel-nav]');
  if (!toggle) return;
  var sidebar = document.getElementById(toggle.getAttribute('aria-controls'));
  var shell = sidebar.closest('.panel-shell');
  var scrim = shell.querySelector('[data-panel-nav-scrim]');
  var closeSidebar = sidebar.querySelector('[data-panel-nav-close]');
  var desktop = window.matchMedia('(min-width: 56rem)');
  var background = Array.from(shell.children).filter(function (child) {
    return child !== sidebar && child !== scrim;
  });
  function showSidebar(open) {
    var modal = open && !desktop.matches;
    sidebar.hidden = !open;
    scrim.hidden = closeSidebar.hidden = !modal;
    toggle.setAttribute('aria-expanded', String(open));
    background.forEach(function (child) { child.inert = modal; });
    if (modal) {
      sidebar.setAttribute('role', 'dialog');
      sidebar.setAttribute('aria-modal', 'true');
    } else {
      sidebar.removeAttribute('role');
      sidebar.removeAttribute('aria-modal');
    }
  }
  function dismissSidebar() {
    showSidebar(false);
    toggle.focus();
  }
  shell.setAttribute('data-nav-ready', '');
  toggle.hidden = false;
  showSidebar(desktop.matches);
  desktop.addEventListener('change', function () {
    var focusInSidebar = sidebar.contains(document.activeElement);
    var closeFocused = document.activeElement === closeSidebar;
    showSidebar(desktop.matches);
    if (!desktop.matches && focusInSidebar) toggle.focus();
    if (desktop.matches && closeFocused) sidebar.querySelector('.brand').focus();
  });
  toggle.addEventListener('click', function () {
    if (!desktop.matches) {
      showSidebar(true);
      closeSidebar.focus();
    }
  });
  closeSidebar.addEventListener('click', dismissSidebar);
  scrim.addEventListener('click', dismissSidebar);
  sidebar.addEventListener('keydown', function (event) {
    if (event.key === 'Escape' && !desktop.matches) {
      event.preventDefault();
      dismissSidebar();
    }
  });

  var open = document.querySelector('[data-panel-search]');
  var dialog = document.querySelector('[data-panel-palette]');
  var input = dialog.querySelector('input');
  var results = dialog.querySelector('[data-panel-results]');
  var empty = dialog.querySelector('[data-panel-no-results]');
  var commands = dialog.querySelector('[data-panel-commands]');
  var help = document.querySelector('[data-panel-key-help]');
  var singleKeys = help.querySelector('[data-panel-single-keys]');
  var logoutForm = shell.querySelector('[data-panel-logout]');
  function logout() { logoutForm.requestSubmit(); }
  var trigger;
  var mac = /Mac|iPhone|iPad/.test(navigator.platform);
  document.querySelectorAll('[data-panel-mod]').forEach(function (key) {
    key.textContent = (mac ? '⌘' : 'Ctrl') + (key.hasAttribute('data-panel-search-key') ? ' K' : '');
  });
  open.setAttribute('aria-keyshortcuts', mac ? 'Meta+K' : 'Control+K');
  try { singleKeys.checked = localStorage.getItem('mpn-single-keys') !== 'off'; } catch (_) {}
  singleKeys.addEventListener('change', function () {
    try { localStorage.setItem('mpn-single-keys', singleKeys.checked ? 'on' : 'off'); } catch (_) {}
  });

  function filter() {
    var needle = input.value.trim().toLocaleLowerCase();
    var sources = [
      document.querySelectorAll('.site-nav-wide .side-tab'),
      commands.querySelectorAll('a, button'),
      sidebar.querySelectorAll('.nav-link'),
      document.querySelectorAll('[data-panel-site]')
    ];
    var seen = new Set();
    var matches = document.createDocumentFragment();
    sources.forEach(function (links) {
      Array.from(links).forEach(function (link) {
        var label = link.textContent.trim();
        var terms = label + ' ' + (link.dataset.panelSite || '');
        if (link.matches('.side-tab')) terms += ' ' + link.pathname.split('/').slice(3).join(' ');
        if (!terms.toLocaleLowerCase().includes(needle)) return;
        var id = link.href || label;
        if (seen.has(id)) return;
        seen.add(id);
        var item = document.createElement(link.tagName.toLowerCase());
        if (link.href) {
          item.href = link.href;
        } else {
          item.type = 'button';
          item.addEventListener('click', link.dataset.panelCommand === 'logout' ? logout : showHelp);
        }
        item.textContent = label;
        matches.appendChild(item);
      });
    });
    results.replaceChildren(matches);
    empty.hidden = results.childElementCount > 0;
  }

  function showSearch() {
    trigger = document.activeElement;
    input.value = '';
    filter();
    dialog.showModal();
    input.focus();
  }

  function showHelp() {
    if (dialog.open) dialog.close();
    else trigger = document.activeElement;
    help.showModal();
  }

  function restoreFocus() {
    if (!help.open && trigger && trigger !== document.body && trigger.isConnected) trigger.focus();
  }

  open.hidden = false;
  open.addEventListener('click', showSearch);
  input.addEventListener('input', filter);
  results.addEventListener('click', function (event) {
    if (event.target.closest('a')) dialog.close();
  });
  dialog.addEventListener('keydown', function (event) {
    if (event.isComposing || event.keyCode === 229) return;
    if (event.key === 'Escape') {
      event.preventDefault();
      dialog.close();
      return;
    }
    var items = Array.from(results.children);
    if (!items.length) return;
    if (event.target === input && event.key === 'Enter') {
      event.preventDefault();
      items[0].click();
      return;
    }
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
    var index = items.indexOf(event.target);
    if (event.target !== input && index < 0) return;
    event.preventDefault();
    if (event.key === 'ArrowDown') items[(index + 1) % items.length].focus();
    else items[index <= 0 ? items.length - 1 : index - 1].focus();
  });
  dialog.addEventListener('close', restoreFocus);
  help.addEventListener('close', restoreFocus);

  document.addEventListener('keydown', function (event) {
    if (event.defaultPrevented || event.isComposing || event.keyCode === 229 || event.repeat ||
        event.target.closest('input:not([type=checkbox]):not([type=radio]), textarea, select, [contenteditable], #edit-form, #terminal') ||
        document.querySelector('dialog[open]') || !scrim.hidden) return;
    if ((event.ctrlKey || event.metaKey) && !event.altKey && !event.shiftKey && event.key.toLowerCase() === 'k') {
      event.preventDefault();
      showSearch();
      return;
    }
    if (event.ctrlKey && !event.metaKey && !event.altKey && !event.shiftKey && event.key.toLowerCase() === 'l') {
      event.preventDefault();
      logout();
      return;
    }
    if (!singleKeys.checked || event.ctrlKey || event.metaKey || event.altKey) return;
    if (event.key === '?') {
      event.preventDefault();
      showHelp();
    } else if (event.key === '/') {
      var field = document.querySelector('#fm-filter, #log-q');
      if (field && (event.target === document.body || event.target.closest('main'))) {
        event.preventDefault();
        field.focus();
      }
    }
  });

})();

(function () {
  var shell = document.querySelector('.panel-shell');
  if (!shell || !window.ResizeObserver) return;
  var footer = shell.querySelector('.app-footer');
  var header = shell.querySelector('.app-header');
  var observer = new ResizeObserver(function () {
    if (footer) shell.style.setProperty('--panel-footer-height', footer.offsetHeight + 'px');
    if (header) shell.style.setProperty('--panel-header-height', header.offsetHeight + 'px');
  });
  if (footer) observer.observe(footer);
  if (header) observer.observe(header);
})();

function loadWebsiteRegistration(dialog) {
  if (!dialog.registrationRequest) {
    dialog.registrationRequest = fetch(dialog.dataset.whoisUrl, { cache: 'no-store', redirect: 'error' })
      .then(function (response) {
        if (!response.ok) throw new Error('Domain lookup failed');
        return response.json();
      })
      .catch(function (error) {
        dialog.registrationRequest = null;
        throw error;
      });
  }
  return dialog.registrationRequest;
}

var registrationDialog = document.querySelector('[data-whois-url]');
var domainExpiry = document.querySelector('[data-domain-expiry]');
if (registrationDialog && domainExpiry) {
  loadWebsiteRegistration(registrationDialog).then(function (details) {
    if (!Number.isInteger(details.days)) return;
    domainExpiry.textContent = details.expired ? domainExpiry.dataset.expired : domainExpiry.dataset.days.replace('COUNT', details.days);
    domainExpiry.hidden = false;
    if (details.warning) {
      var banner = document.querySelector('[data-domain-warning]');
      banner.textContent = details.expired ? banner.dataset.expired : banner.dataset.days.replace('COUNT', details.days);
      banner.hidden = false;
    }
  }).catch(function () {});
}

// Shared native dialogs, including the website registration lookup.
document.addEventListener('click', async function (event) {
  var button = event.target.closest('[data-dialog-open]');
  if (!button) return;
  var dialog = document.getElementById(button.dataset.dialogOpen);
  if (!dialog || dialog.open) return;
  dialog.showModal();
  if (!dialog.dataset.whoisUrl || dialog.dataset.loaded || dialog.dataset.pending) return;
  var status = dialog.querySelector('[data-whois-status]');
  dialog.dataset.pending = '1';
  status.textContent = dialog.dataset.loading;
  try {
    var details = await loadWebsiteRegistration(dialog);
    dialog.querySelectorAll('[data-whois-field]').forEach(function (field) {
      var value = details[field.dataset.whoisField];
      if (!value || !value.length) return;
      field.textContent = Array.isArray(value) ? value.join('\n') : value;
      field.parentElement.hidden = false;
    });
    status.textContent = '';
    dialog.dataset.loaded = '1';
  } catch (_) {
    status.textContent = dialog.dataset.error;
  } finally {
    delete dialog.dataset.pending;
  }
});

var dnsZone = document.querySelector('[data-dns-zone]');
if (dnsZone) dnsZone.addEventListener('change', function () {
  if (dnsZone.value) dnsZone.form.requestSubmit();
});

(function () {
  var form = document.querySelector('[data-speed-form]');
  if (!form) return;
  var run = form.querySelector('button');
  if (run) {
    form.addEventListener('submit', function () {
      run.disabled = true;
      document.querySelector('[data-speed-loading]').hidden = false;
    });
    window.addEventListener('pageshow', function () {
      run.disabled = false;
      document.querySelector('[data-speed-loading]').hidden = true;
    });
  }
  var timings = Array.from(document.querySelectorAll('[data-speed-ms]'));
  var max = Math.max(1, ...timings.map(function (cell) { return Number(cell.dataset.speedMs); }));
  timings.forEach(function (cell) {
    var bar = document.createElement('meter');
    bar.max = max;
    bar.value = Number(cell.dataset.speedMs);
    bar.setAttribute('aria-label', cell.textContent);
    bar.className = 'speed-latency-bar';
    cell.after(bar);
  });
  function saveReport(content, type, name) {
    var blob = URL.createObjectURL(new Blob(content, { type: type }));
    var link = document.createElement('a');
    link.href = blob;
    link.download = name;
    link.click();
    setTimeout(function () { URL.revokeObjectURL(blob); }, 1000);
  }
  var htmlExport = document.querySelector('[data-speed-export-html]');
  if (htmlExport) htmlExport.addEventListener('click', function () {
    var report = document.querySelector('[data-speed-report]');
    var title = document.querySelector('main h1');
    var exportTitle = document.createElement('title');
    exportTitle.textContent = title.textContent;
    var heading = '<!doctype html><html lang="' + document.documentElement.lang + '"><meta charset="utf-8"><meta name="viewport" content="width=device-width">' + exportTitle.outerHTML;
    var style = '<style>body{font:16px system-ui;margin:2rem auto;max-width:72rem;padding:0 1rem}section{margin-bottom:2rem}td,th{padding:.45rem;border-bottom:1px solid #ddd;text-align:left}dd{margin-bottom:.5rem}meter{margin-left:.5rem}</style>';
    saveReport([heading, style, title.outerHTML, report.outerHTML], 'text/html;charset=utf-8', 'website-speed-test.html');
  });
  var download = document.querySelector('[data-speed-export]');
  if (!download) return;
  download.addEventListener('click', function () {
    var rows = [];
    var report = document.querySelector('[data-speed-report]');
    report.querySelectorAll('[data-speed-metrics] > div').forEach(function (item) {
      rows.push([item.querySelector('dt').textContent, item.querySelector('dd').textContent]);
    });
    report.querySelectorAll('[data-speed-export-table] tr').forEach(function (row) {
      rows.push(Array.from(row.cells, function (cell) { return cell.textContent; }));
    });
    var csv = rows.map(function (row) {
      return row.map(function (value) {
        value = value.trim();
        if (/^[=+\-@]/.test(value)) value = "'" + value;
        return '"' + value.replaceAll('"', '""') + '"';
      }).join(',');
    }).join('\r\n');
    saveReport(['\ufeff', csv], 'text/csv;charset=utf-8', 'website-speed-test.csv');
  });
})();

(function () {
  var form = document.querySelector('[data-kind-change]');
  if (!form) return;
  var button = form.querySelector('button[type="submit"]');
  var progress = form.querySelector('[data-kind-progress]');
  form.addEventListener('submit', function () {
    form.setAttribute('aria-busy', 'true');
    button.disabled = true;
    progress.hidden = false;
  });
  window.addEventListener('pageshow', function () {
    form.removeAttribute('aria-busy');
    button.disabled = false;
    progress.hidden = true;
  });
})();

// Local DNS agent setup. Observe the SSH host key before sending the password,
// then render each installation stage as it arrives from the panel.
document.querySelectorAll('[data-dns-agent-install]').forEach(function (form) {
  var button = form.querySelector('button[type="submit"]');
  var log = form.querySelector('[data-dns-install-log]');
  var messages = form.dataset;
  var reload = form.querySelector('[data-dns-install-reload]');
  function line(text) {
    var item = document.createElement('li');
    item.textContent = text;
    log.appendChild(item);
  }
  async function stream(data, onEvent) {
    var response = await fetch(form.action, { method: 'POST', body: data });
    if (!response.ok || !response.body || !(response.headers.get('content-type') || '').includes('application/x-ndjson')) {
      throw new Error('install request failed');
    }
    var reader = response.body.getReader();
    var decoder = new TextDecoder();
    var tail = '';
    while (true) {
      var chunk = await reader.read();
      if (chunk.done) break;
      tail += decoder.decode(chunk.value, { stream: true });
      var lines = tail.split('\n');
      tail = lines.pop();
      lines.forEach(function (text) { if (text) onEvent(JSON.parse(text)); });
    }
  }
  if (!window.fetch || !window.TextDecoder) return;
  button.disabled = false;
  form.addEventListener('submit', async function (event) {
    event.preventDefault();
    if (button.disabled) return;
    var data = new FormData(form);
    var password = data.get('password');
    data.delete('password');
    form.elements.password.value = '';
    button.disabled = true;
    log.replaceChildren();
    reload.hidden = true;
    try {
      line(messages.probe);
      data.set('mode', 'probe');
      var fingerprint = '';
      await stream(data, function (status) { fingerprint = status.fingerprint || ''; });
      if (!fingerprint) throw new Error('host key discovery failed');
      if (!window.confirm(messages.confirm + '\n\n' + fingerprint)) return;
      data.set('mode', 'install');
      data.set('fingerprint', fingerprint);
      data.set('password', password);
      var finished = false;
      var ongoing;
      await stream(data, function (status) {
        if (!status.step) return;
        var text = messages[status.step] || messages.failed;
        if (status.failed) {
          if (ongoing) ongoing.textContent = messages.failed + ' ' + text;
          else line(messages.failed + ' ' + text);
        } else {
          ongoing = document.createElement('li');
          ongoing.textContent = text;
          log.appendChild(ongoing);
        }
        finished = !!status.failed || status.step === 'done';
        if (status.step === 'done') reload.hidden = false;
      });
      if (!finished) line(messages.interrupted);
    } catch (_) {
      line(messages.interrupted);
    } finally {
      data.delete('password');
      password = '';
      button.disabled = false;
    }
  });
});

// Account action-protection choices remain usable without JavaScript.
(function () {
  var choices = document.querySelector('[data-action-choices]');
  if (!choices) return;
  var form = choices.closest('form');
  function update() { choices.disabled = form.elements.mode.value !== 'actions'; choices.hidden = choices.disabled; }
  form.querySelectorAll('input[name="mode"]').forEach(function (radio) { radio.addEventListener('change', update); });
  update();
})();
