// Package notice provides the same self-contained error page for the panel and its separate database browsers.
package notice

import (
	"html"
	"strconv"
	"strings"
)

// Policy permits only the stylesheet and SVG markup embedded in Document.
const Policy = "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

const Document = `<!doctype html>
<html lang="@LANG@">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex,nofollow">
<meta name="referrer" content="no-referrer">
<title>@TITLE@ · Mini Panel</title>
<style>
:root{color-scheme:light dark;--bg:#f2f6f4;--card:#fff;--text:#17231e;--muted:#52645c;--border:#dce4df;--primary:#006747;--on-primary:#fff;--warn:#9a5700;--warn-bg:#fff4dc}
@media(prefers-color-scheme:dark){:root{--bg:#101714;--card:#1c2923;--text:#eaf2ed;--muted:#b0c3b9;--border:#34463d;--primary:#53d5a0;--on-primary:#10221a;--warn:#ffd18a;--warn-bg:#382b19}}
*{box-sizing:border-box}body{margin:0;min-height:100vh;min-height:100dvh;display:grid;place-items:center;padding:24px 16px;background:var(--bg);color:var(--text);font:16px/1.6 system-ui,-apple-system,"Segoe UI",sans-serif}
main{width:100%;max-width:490px;min-width:0;background:var(--card);border:1px solid var(--border);border-radius:12px;padding:clamp(22px,5vw,36px);box-shadow:0 12px 40px #0000000a}
.brand{display:flex;align-items:center;gap:10px;font-weight:700;font-size:18px;line-height:1.4;margin:0 0 28px}
.brand svg{flex:none}.tool{color:var(--muted);font-weight:500;font-size:13px;display:block}
.tool:empty{display:none}
.symbol{display:grid;place-items:center;width:54px;height:54px;border-radius:12px;background:var(--warn-bg);color:var(--warn);margin-bottom:18px}
h1{font-size:clamp(22px,5vw,27px);line-height:1.3;margin:0 0 12px;overflow-wrap:anywhere}
.message{color:var(--muted);margin:0 0 24px;overflow-wrap:anywhere;white-space:pre-line}
.code{font-size:12px;color:var(--muted);margin:20px 0 0;font-family:ui-monospace,monospace}
a{display:inline-flex;align-items:center;justify-content:center;gap:8px;min-height:44px;padding:10px 20px;border-radius:8px;background:var(--primary);color:var(--on-primary);text-decoration:none;font-weight:600;text-align:center}
a:focus-visible{outline:3px solid var(--primary);outline-offset:4px}a:hover{filter:brightness(.92)}
@media(max-width:420px){a{display:flex;width:100%}}
</style>
</head>
<body><main>
<div class="brand"><svg xmlns="http://www.w3.org/2000/svg" viewBox="900 1221 6700 6700" width="36" height="36" aria-hidden="true">
  <title>Mini Panel</title>
  <path fill="#2F4196" d="M3956.13 2288.09c-87.86,0 -159.8,0.01 -159.8,0.07 0,-0 -35.96,62.35 -79.9,138.43l-2361.24 4089.68c-43.89,76.08 -7.92,138.37 79.93,138.37l1215.59 0c87.87,0 195.73,-62.29 239.65,-138.37l826.07 -1430.74c43.94,-76.14 79.9,-66.47 79.9,21.41l0 1387.93c0,87.88 71.93,159.78 159.79,159.78l1009.91 0c87.9,0 159.82,-71.9 159.82,-159.78l0 -4046.97c0,-87.91 -71.92,-159.8 -159.82,-159.8l-1009.9 -0.01z"/>
  <path fill="#5569BF" d="M6474.81 2288.09c-87.88,0 -159.81,0.01 -159.81,0.07 0,-0 -35.94,62.35 -79.9,138.43l-2361.19 4089.68c-43.94,76.08 -8,138.37 79.93,138.37l1215.54 0c87.92,0 195.76,-62.29 239.61,-138.37l826.12 -1430.74c43.95,-76.14 79.89,-66.47 79.89,21.41l0 1387.93c0,87.88 71.91,159.78 159.8,159.78l1009.88 0c87.91,0 159.8,-71.9 159.8,-159.78l0 -4046.97c0,-87.91 -71.9,-159.8 -159.8,-159.8l-1009.88 -0.01z"/>
  <path fill="#3949AB" d="M3796.34 5106.94l0 1025.07 1329.52 -2302.76 0 -1381.35c0,-87.91 -71.92,-159.8 -159.82,-159.8l-1009.9 -0.01c-87.86,0 -159.8,0.01 -159.8,0.07 0,-0 -35.96,62.35 -79.9,138.43l-2361.24 4089.68c-43.89,76.08 -7.92,138.37 79.93,138.37l1215.59 0c87.87,0 195.73,-62.29 239.65,-138.37l826.07 -1430.74c43.94,-76.14 79.9,-66.47 79.9,21.4z"/>
</svg><div>Mini Panel<span class="tool">@TOOL@</span></div></div>
<div class="symbol" aria-hidden="true"><svg width="30" height="30" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 7.5v5M12 16h.01"/></svg></div>
<h1>@TITLE@</h1>
<p class="message">@MESSAGE@</p>
<a href="@BACKURL@" rel="noreferrer"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M19 12H5m7 7-7-7 7-7"/></svg>@BACK@</a>
<p class="code">HTTP @STATUS@</p>
</main></body></html>
`

var labels = map[string][2]string{
	"en":  {"Request could not be completed", "Back to the panel"},
	"vi":  {"Không thể hoàn tất yêu cầu", "Về bảng điều khiển"},
	"zh":  {"无法完成请求", "返回控制面板"},
	"de":  {"Anfrage konnte nicht abgeschlossen werden", "Zurück zum Kontrollpanel"},
	"es":  {"No se pudo completar la solicitud", "Volver al panel"},
	"fil": {"Hindi makumpleto ang kahilingan", "Bumalik sa panel"},
	"fr":  {"La demande n’a pas pu aboutir", "Retour au panneau"},
	"id":  {"Permintaan tidak dapat diselesaikan", "Kembali ke panel"},
	"ja":  {"リクエストを完了できませんでした", "パネルに戻る"},
	"ko":  {"요청을 완료할 수 없습니다", "패널로 돌아가기"},
	"pt":  {"Não foi possível concluir a solicitação", "Voltar ao painel"},
	"ru":  {"Не удалось выполнить запрос", "Вернуться в панель"},
	"th":  {"ไม่สามารถดำเนินการตามคำขอได้", "กลับไปที่แผงควบคุม"},
	"tr":  {"İstek tamamlanamadı", "Panele dön"},
}

func Labels(language string) (title, back string) {
	l, ok := labels[language]
	if !ok {
		l = labels["en"]
	}
	return l[0], l[1]
}

// Render escapes every substituted value, including error messages, and does not reprocess replacement values.
func Render(language, tool, title, message, backURL, back string, status int) string {
	return strings.NewReplacer(
		"@LANG@", html.EscapeString(language),
		"@TOOL@", html.EscapeString(tool),
		"@TITLE@", html.EscapeString(title),
		"@MESSAGE@", html.EscapeString(message),
		"@BACKURL@", html.EscapeString(backURL),
		"@BACK@", html.EscapeString(back),
		"@STATUS@", strconv.Itoa(status),
	).Replace(Document)
}
