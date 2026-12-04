<?php
// Written by mpn. Changes are overwritten when Adminer is installed again.
//
// Adminer includes this file after it has started its session and before it reads a login. What it does:
//   - a visit begins at ?mpn_ticket=..., which the panel made for one database; the ticket is traded at the panel (over its socket,
//     with the key only this account and the panel can read) for a temporary role, and Adminer is signed in with it;
//   - without such a sign-in nothing of Adminer is shown, its own login form included: only a page that points back to the panel;
//   - the visit stays on PostgreSQL at localhost, with that role and that one database;
//   - signing out drops the role at the panel and goes back to the panel;
//   - the look is the Mini Panel theme (adminer.css) with the mark of Mini Panel, light or dark as the person picks, and Adminer asks
//     nothing of adminer.org.
declare(strict_types=1);

const MPN_BACKEND = '@BACKEND@';
const MPN_KEYFILE = '@KEYFILE@';
const MPN_PANELPORT = '@PANELPORT@';
const MPN_USER_RE = '/^pma_[0-9a-z]{6,8}_[0-9a-z]{8}$/';
const MPN_DB_RE = '/^[a-z0-9][a-z0-9_]{0,31}$/';
// The mark of Mini Panel (internal/web/assets/logo.svg), shown where Adminer's logo was.
const MPN_LOGO = 'data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjkwMCAxMjIxIDY3MDAgNjcwMCIgd2lkdGg9IjE2MCIgaGVpZ2h0PSIxNjAiIHJvbGU9ImltZyI+CiAgPHRpdGxlPk1pbmkgUGFuZWw8L3RpdGxlPgogIDxwYXRoIGZpbGw9IiMyRjQxOTYiIGQ9Ik0zOTU2LjEzIDIyODguMDljLTg3Ljg2LDAgLTE1OS44LDAuMDEgLTE1OS44LDAuMDcgMCwtMCAtMzUuOTYsNjIuMzUgLTc5LjksMTM4LjQzbC0yMzYxLjI0IDQwODkuNjhjLTQzLjg5LDc2LjA4IC03LjkyLDEzOC4zNyA3OS45MywxMzguMzdsMTIxNS41OSAwYzg3Ljg3LDAgMTk1LjczLC02Mi4yOSAyMzkuNjUsLTEzOC4zN2w4MjYuMDcgLTE0MzAuNzRjNDMuOTQsLTc2LjE0IDc5LjksLTY2LjQ3IDc5LjksMjEuNDFsMCAxMzg3LjkzYzAsODcuODggNzEuOTMsMTU5Ljc4IDE1OS43OSwxNTkuNzhsMTAwOS45MSAwYzg3LjksMCAxNTkuODIsLTcxLjkgMTU5LjgyLC0xNTkuNzhsMCAtNDA0Ni45N2MwLC04Ny45MSAtNzEuOTIsLTE1OS44IC0xNTkuODIsLTE1OS44bC0xMDA5LjkgLTAuMDF6Ii8+CiAgPHBhdGggZmlsbD0iIzU1NjlCRiIgZD0iTTY0NzQuODEgMjI4OC4wOWMtODcuODgsMCAtMTU5LjgxLDAuMDEgLTE1OS44MSwwLjA3IDAsLTAgLTM1Ljk0LDYyLjM1IC03OS45LDEzOC40M2wtMjM2MS4xOSA0MDg5LjY4Yy00My45NCw3Ni4wOCAtOCwxMzguMzcgNzkuOTMsMTM4LjM3bDEyMTUuNTQgMGM4Ny45MiwwIDE5NS43NiwtNjIuMjkgMjM5LjYxLC0xMzguMzdsODI2LjEyIC0xNDMwLjc0YzQzLjk1LC03Ni4xNCA3OS44OSwtNjYuNDcgNzkuODksMjEuNDFsMCAxMzg3LjkzYzAsODcuODggNzEuOTEsMTU5Ljc4IDE1OS44LDE1OS43OGwxMDA5Ljg4IDBjODcuOTEsMCAxNTkuOCwtNzEuOSAxNTkuOCwtMTU5Ljc4bDAgLTQwNDYuOTdjMCwtODcuOTEgLTcxLjksLTE1OS44IC0xNTkuOCwtMTU5LjhsLTEwMDkuODggLTAuMDF6Ii8+CiAgPHBhdGggZmlsbD0iIzM5NDlBQiIgZD0iTTM3OTYuMzQgNTEwNi45NGwwIDEwMjUuMDcgMTMyOS41MiAtMjMwMi43NiAwIC0xMzgxLjM1YzAsLTg3LjkxIC03MS45MiwtMTU5LjggLTE1OS44MiwtMTU5LjhsLTEwMDkuOSAtMC4wMWMtODcuODYsMCAtMTU5LjgsMC4wMSAtMTU5LjgsMC4wNyAwLC0wIC0zNS45Niw2Mi4zNSAtNzkuOSwxMzguNDNsLTIzNjEuMjQgNDA4OS42OGMtNDMuODksNzYuMDggLTcuOTIsMTM4LjM3IDc5LjkzLDEzOC4zN2wxMjE1LjU5IDBjODcuODcsMCAxOTUuNzMsLTYyLjI5IDIzOS42NSwtMTM4LjM3bDgyNi4wNyAtMTQzMC43NGM0My45NCwtNzYuMTQgNzkuOSwtNjYuNDcgNzkuOSwyMS40eiIvPgo8L3N2Zz4K';

function mpn_text(string $key): string {
    static $t = [
        'vi' => ['gate' => 'Hãy mở Adminer từ bảng điều khiển: nút Adminer ở tab Cơ sở dữ liệu của website.', 'used' => 'Liên kết này đã được dùng hoặc đã hết hạn. Hãy mở lại Adminer từ bảng điều khiển.', 'conf' => 'Adminer chưa được cấu hình xong.', 'bad' => 'Bảng điều khiển trả lời không đúng.', 'back' => 'Về bảng điều khiển'],
        'zh' => ['gate' => '请从控制面板打开 Adminer：网站“数据库”标签页中的 Adminer 按钮。', 'used' => '此链接已被使用或已过期。请从控制面板重新打开 Adminer。', 'conf' => 'Adminer 尚未配置完成。', 'bad' => '控制面板的回复无效。', 'back' => '返回控制面板'],
        'en' => ['gate' => 'Open Adminer from the panel: the Adminer button on the Databases tab of a website.', 'used' => 'This link was already used or has expired. Open Adminer again from the panel.', 'conf' => 'Adminer is not fully set up.', 'bad' => 'The panel sent an invalid answer.', 'back' => 'Back to the panel'],
    ];
    $lang = 'en';
    foreach (explode(',', (string) ($_SERVER['HTTP_ACCEPT_LANGUAGE'] ?? '')) as $l) {
        $l = strtolower(substr(trim($l), 0, 2));
        if (isset($t[$l])) {
            $lang = $l;
            break;
        }
    }
    return $t[$lang][$key];
}

function mpn_host(): string {
    $host = preg_replace('/:\d+$/', '', (string) ($_SERVER['HTTP_HOST'] ?? 'localhost'));
    return preg_match('/^(\[[0-9a-fA-F:.]+\]|[A-Za-z0-9.\-]{1,253})$/', $host) ? $host : 'localhost';
}

function mpn_panel_url(): string {
    return 'https://' . mpn_host() . ':' . MPN_PANELPORT . '/';
}

// mpn_gate ends the request with a short page in the panel's look and nothing of Adminer in it.
function mpn_gate(string $message, int $code): void {
    http_response_code($code);
    header('Content-Type: text/html; charset=utf-8');
    header('Cache-Control: no-store');
    header("Content-Security-Policy: default-src 'none'; style-src 'self'; font-src 'self'; img-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'");
    $h = fn(string $s): string => htmlspecialchars($s, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8');
    echo "<!DOCTYPE html>\n<html lang='en' data-theme='light'><meta charset='utf-8'><meta name='viewport' content='width=device-width,initial-scale=1'>"
        . "<meta name='robots' content='noindex'><title>Adminer · Mini Panel</title><link rel='stylesheet' href='adminer.css'>"
        . "<body class='mpn-gate'><main><p class='mpn-gate-brand'><img src='" . MPN_LOGO . "' alt=''>Mini Panel <span>/ Adminer</span></p>"
        . "<p class='mpn-gate-text'>" . $h($message) . "</p><p><a class='mpn-btn' href='" . $h(mpn_panel_url()) . "'>" . $h(mpn_text('back')) . "</a></p></main>";
    exit;
}

function mpn_key(): string {
    $key = trim((string) @file_get_contents(MPN_KEYFILE));
    return strlen($key) >= 32 ? $key : '';
}

// mpn_ask sends one request to the panel over its socket and returns the status and the body.
function mpn_ask(string $path, string $key): array {
    $ch = curl_init('http://localhost' . $path);
    curl_setopt_array($ch, [CURLOPT_UNIX_SOCKET_PATH => MPN_BACKEND, CURLOPT_RETURNTRANSFER => true, CURLOPT_TIMEOUT => 5, CURLOPT_HTTPHEADER => ['X-Mpn-Key: ' . $key]]);
    $body = curl_exec($ch);
    $code = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
    curl_close($ch);
    return [$code, is_string($body) ? $body : ''];
}

function mpn_canonical(array $m): string {
    return '?pgsql=localhost&username=' . rawurlencode($m['user']) . '&db=' . rawurlencode($m['db']) . '&ns=public';
}

function mpn_end_visit(): void {
    $m = $_SESSION['mpn'] ?? null;
    $key = mpn_key();
    if (is_array($m) && preg_match(MPN_USER_RE, (string) ($m['user'] ?? '')) && $key !== '') {
        mpn_ask('/_adminer/end?u=' . $m['user'], $key);
    }
    $_SESSION = [];
    session_destroy();
}

// Neither Adminer's own login nor its permanent login is used: the only way in is a ticket.
unset($_POST['auth'], $_POST['password_less'], $_COOKIE['adminer_permanent']);

// The start of a visit.
if (isset($_GET['mpn_ticket'])) {
    $t = $_GET['mpn_ticket'];
    if (!is_string($t) || !preg_match('/^[A-Za-z0-9_-]{43}$/', $t)) {
        mpn_gate(mpn_text('gate'), 403);
    }
    $key = mpn_key();
    if ($key === '') {
        mpn_gate(mpn_text('conf'), 500);
    }
    [$code, $body] = mpn_ask('/_adminer/ticket?t=' . $t, $key);
    if ($code !== 200) {
        mpn_gate(mpn_text('used'), 403);
    }
    $d = json_decode($body, true);
    if (!is_array($d) || !preg_match(MPN_USER_RE, (string) ($d['user'] ?? '')) || !is_string($d['password'] ?? null)
        || !preg_match(MPN_DB_RE, (string) ($d['database'] ?? '')) || !is_int($d['expires'] ?? null)) {
        mpn_gate(mpn_text('bad'), 502);
    }
    if (is_array($_SESSION['mpn'] ?? null)) { // a visit that is still open in this browser ends here
        $old = $_SESSION['mpn']['user'] ?? '';
        if (is_string($old) && preg_match(MPN_USER_RE, $old)) {
            mpn_ask('/_adminer/end?u=' . $old, $key);
        }
    }
    session_regenerate_id(true);
    $_SESSION = [];
    $m = ['user' => $d['user'], 'password' => $d['password'], 'db' => $d['database'], 'expires' => $d['expires']];
    $_SESSION['mpn'] = $m;
    // Adminer looks for a password under the driver, the server and the user. It holds a marker only: credentials() below gives the
    // real one, so Adminer's own encryption of passwords (with a key in a cookie) is not needed.
    $_SESSION['pwds']['pgsql']['localhost'][$m['user']] = 'mpn';
    $_SESSION['db']['pgsql']['localhost'][$m['user']][$m['db']] = true;
    session_write_close();
    header('Cache-Control: no-store');
    header('Location: ' . mpn_canonical($m));
    exit;
}

$mpn = $_SESSION['mpn'] ?? null;
if (!is_array($mpn) || !preg_match(MPN_USER_RE, (string) ($mpn['user'] ?? '')) || (int) ($mpn['expires'] ?? 0) <= time()) {
    if (is_array($mpn)) {
        mpn_end_visit();
    }
    mpn_gate(mpn_text('gate'), 403);
}

// Signing out. The form token is checked the way Adminer checks it, and only a request from this very page counts.
if (isset($_POST['logout'])) {
    [$token, $rand] = array_pad(explode(':', (string) ($_POST['token'] ?? ''), 2), 2, '');
    $secret = $_SESSION['token'] ?? null;
    $site = (string) ($_SERVER['HTTP_SEC_FETCH_SITE'] ?? '');
    if (is_string($secret) && strlen($rand) === strlen($secret) && hash_equals(bin2hex($rand ^ $secret), $token) && ($site === '' || $site === 'same-origin')) {
        mpn_end_visit();
        header('Location: ' . mpn_panel_url());
        exit;
    }
}

// The visit stays where it was opened: PostgreSQL on localhost, its own role, its own database. Pages about the server's roles and
// sessions are not shown.
$off = isset($_GET['privileges']) || isset($_GET['user']) || isset($_GET['processlist']) || isset($_GET['variables']) || isset($_GET['status']);
if (!isset($_GET['file']) && ((string) ($_GET['pgsql'] ?? '') !== 'localhost' || (string) ($_GET['username'] ?? '') !== $mpn['user']
    || (isset($_GET['db']) && $_GET['db'] !== $mpn['db']) || $off)) {
    header('Location: ' . mpn_canonical($mpn));
    exit;
}

class MpnPanel extends Adminer\Plugin {
    private array $m;

    function __construct(array $m) {
        $this->m = $m;
    }

    function name() {
        return "<a href='" . Adminer\h(mpn_panel_url()) . "' id='h1'><img src='" . MPN_LOGO . "' width='26' height='26' alt='' id='logo'>Mini Panel<span class='mpn-sub'> / Adminer</span></a>";
    }

    // head adds the light and dark switch of the Mini Panel theme (from its theme-switcher plugin): light unless the person picked dark,
    // which this browser remembers. The button sits beside "Logout".
    function head($dark = null) {
        ?>
<script<?php echo Adminer\nonce(); ?>>
(function () {
	var KEY = 'adminer-theme', root = document.documentElement, saved = null;
	try { saved = localStorage.getItem(KEY); } catch (e) {}
	root.setAttribute('data-theme', saved === 'dark' ? 'dark' : 'light');
	var moon = '<svg class="ico-moon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>';
	var sun = '<svg class="ico-sun" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/></svg>';
	function label(b) {
		var d = root.getAttribute('data-theme') === 'dark', t = d ? 'Switch to light mode' : 'Switch to dark mode';
		b.setAttribute('aria-label', t); b.setAttribute('title', t); b.setAttribute('aria-pressed', d ? 'true' : 'false');
	}
	document.addEventListener('DOMContentLoaded', function () {
		var b = document.createElement('button');
		b.type = 'button'; b.className = 'theme-toggle'; b.innerHTML = moon + sun; label(b);
		b.addEventListener('click', function () {
			var next = root.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
			root.setAttribute('data-theme', next);
			try { localStorage.setItem(KEY, next); } catch (e) {}
			label(b);
		});
		var logout = document.getElementById('logout');
		if (logout) { logout.parentNode.insertBefore(b, logout); } else { b.classList.add('theme-toggle-floating'); document.body.appendChild(b); }
	});
})();
</script>
<?php
        return true;
    }

    function credentials() {
        return ['localhost', $this->m['user'], $this->m['password']];
    }

    function login($login, $password) {
        return $login === $this->m['user'] && Adminer\DRIVER === 'pgsql';
    }

    function databases($flush = true) {
        return [$this->m['db']];
    }

    function permanentLogin($create = false) {
        return '';
    }

    function verifyVersion() {
        return false;
    }

    function donation() {
        return '';
    }

    function serviceWorker() {
        // no worker: every page comes from the server, behind the panel's sign-in
    }

    function manifest() {
        return [];
    }

    function css() {
        $f = 'adminer.css';
        return [$f . '?v=' . dechex(crc32((string) @file_get_contents($f))) => 'light'];
    }

    function csp($csp) {
        foreach ($csp as &$c) {
            $c['connect-src'] = "'self'";
            unset($c['frame-src']);
            $c['frame-ancestors'] = "'none'";
        }
        return $csp;
    }

    function bodyClass() {
        echo ' mpn';
    }
}

return [new MpnPanel($mpn)];
