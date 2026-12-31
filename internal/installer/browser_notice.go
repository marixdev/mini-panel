package installer

import "mpn/internal/notice"

// Browser sign-on pages run on separate origins. Embed the shared document instead of relying on the panel's static assets.
const browserNoticePHP = `
function mpn_notice_language(): string {
    $labels = json_decode('{"en":["Request could not be completed","Back to the panel"],"vi":["Không thể hoàn tất yêu cầu","Về bảng điều khiển"],"zh":["无法完成请求","返回控制面板"],"de":["Anfrage konnte nicht abgeschlossen werden","Zurück zum Kontrollpanel"],"es":["No se pudo completar la solicitud","Volver al panel"],"fil":["Hindi makumpleto ang kahilingan","Bumalik sa panel"],"fr":["La demande n’a pas pu aboutir","Retour au panneau"],"id":["Permintaan tidak dapat diselesaikan","Kembali ke panel"],"ja":["リクエストを完了できませんでした","パネルに戻る"],"ko":["요청을 완료할 수 없습니다","패널로 돌아가기"],"pt":["Não foi possível concluir a solicitação","Voltar ao painel"],"ru":["Не удалось выполнить запрос","Вернуться в панель"],"th":["ไม่สามารถดำเนินการตามคำขอได้","กลับไปที่แผงควบคุม"],"tr":["İstek tamamlanamadı","Panele dön"]}', true);
    $cookie = $_COOKIE['mpn_language'] ?? '';
    if (is_string($cookie) && isset($labels[$cookie])) return $cookie;
    $best = 'en';
    $quality = 0.0;
    foreach (explode(',', (string) ($_SERVER['HTTP_ACCEPT_LANGUAGE'] ?? '')) as $preference) {
        $parts = explode(';', trim($preference));
        $lang = strtolower(explode('-', trim($parts[0]))[0]);
        if (!isset($labels[$lang])) continue;
        $q = 1.0;
        foreach (array_slice($parts, 1) as $param) {
            if (str_starts_with(trim($param), 'q=')) {
                $value = substr(trim($param), 2);
                $q = is_numeric($value) ? (float) $value : 0.0;
            }
        }
        if ($q > $quality && $q <= 1.0) { $best = $lang; $quality = $q; }
    }
    return $best;
}
function mpn_browser_text(string $tool, string $key): string {
    $texts = json_decode('{"en":{"gate":"Open %s from the database list in the panel.","used":"This link was already used or has expired. Open %s again from the panel.","conf":"%s is not fully set up.","bad":"The panel sent an invalid answer."},"vi":{"gate":"Hãy mở %s từ danh sách cơ sở dữ liệu trong bảng điều khiển.","used":"Liên kết này đã được dùng hoặc đã hết hạn. Hãy mở lại %s từ bảng điều khiển.","conf":"%s chưa được cấu hình xong.","bad":"Bảng điều khiển trả lời không đúng."},"zh":{"gate":"请从控制面板的数据库列表打开 %s。","used":"此链接已被使用或已过期。请从控制面板重新打开 %s。","conf":"%s 尚未配置完成。","bad":"控制面板的回复无效。"},"de":{"gate":"Öffnen Sie %s über die Datenbankliste im Kontrollpanel.","used":"Dieser Link wurde bereits verwendet oder ist abgelaufen. Öffnen Sie %s erneut über das Kontrollpanel.","conf":"%s ist noch nicht vollständig eingerichtet.","bad":"Das Kontrollpanel hat eine ungültige Antwort gesendet."},"es":{"gate":"Abra %s desde la lista de bases de datos del panel.","used":"Este enlace ya se utilizó o ha caducado. Abra %s de nuevo desde el panel.","conf":"%s aún no está configurado por completo.","bad":"El panel envió una respuesta no válida."},"fil":{"gate":"Buksan ang %s mula sa listahan ng mga database sa panel.","used":"Nagamit na o nag-expire na ang link na ito. Buksan muli ang %s mula sa panel.","conf":"Hindi pa ganap na naka-set up ang %s.","bad":"Nagpadala ang panel ng hindi wastong tugon."},"fr":{"gate":"Ouvrez %s depuis la liste des bases de données du panneau.","used":"Ce lien a déjà été utilisé ou a expiré. Ouvrez de nouveau %s depuis le panneau.","conf":"%s n’est pas entièrement configuré.","bad":"Le panneau a envoyé une réponse non valide."},"id":{"gate":"Buka %s dari daftar basis data di panel.","used":"Tautan ini sudah digunakan atau kedaluwarsa. Buka kembali %s dari panel.","conf":"%s belum selesai dikonfigurasi.","bad":"Panel mengirim respons yang tidak valid."},"ja":{"gate":"パネルのデータベース一覧から %s を開いてください。","used":"このリンクは使用済みか期限切れです。パネルから %s を開き直してください。","conf":"%s の設定が完了していません。","bad":"パネルから無効な応答がありました。"},"ko":{"gate":"패널의 데이터베이스 목록에서 %s을(를) 여세요.","used":"이미 사용했거나 만료된 링크입니다. 패널에서 %s을(를) 다시 여세요.","conf":"%s 설정이 완료되지 않았습니다.","bad":"패널에서 잘못된 응답을 보냈습니다."},"pt":{"gate":"Abra %s a partir da lista de bases de dados do painel.","used":"Este link já foi utilizado ou expirou. Abra %s novamente a partir do painel.","conf":"%s ainda não foi totalmente configurado.","bad":"O painel enviou uma resposta inválida."},"ru":{"gate":"Откройте %s из списка баз данных в панели.","used":"Эта ссылка уже использована или срок её действия истёк. Откройте %s заново из панели.","conf":"Настройка %s ещё не завершена.","bad":"Панель отправила недопустимый ответ."},"th":{"gate":"เปิด %s จากรายการฐานข้อมูลในแผงควบคุม","used":"ลิงก์นี้ถูกใช้แล้วหรือหมดอายุ โปรดเปิด %s จากแผงควบคุมอีกครั้ง","conf":"ยังตั้งค่า %s ไม่เสร็จ","bad":"แผงควบคุมส่งการตอบกลับที่ไม่ถูกต้อง"},"tr":{"gate":"%s aracını paneldeki veritabanı listesinden açın.","used":"Bu bağlantı daha önce kullanılmış veya süresi dolmuş. %s aracını panelden tekrar açın.","conf":"%s henüz tam olarak yapılandırılmadı.","bad":"Panel geçersiz bir yanıt gönderdi."}}', true);
    $text = $texts[mpn_notice_language()][$key];
    return $key === 'bad' ? $text : sprintf($text, $tool);
}
function mpn_notice(string $tool, string $message, int $code, string $back): void {
    $language = mpn_notice_language();
    $labels = json_decode('{"en":["Request could not be completed","Back to the panel"],"vi":["Không thể hoàn tất yêu cầu","Về bảng điều khiển"],"zh":["无法完成请求","返回控制面板"],"de":["Anfrage konnte nicht abgeschlossen werden","Zurück zum Kontrollpanel"],"es":["No se pudo completar la solicitud","Volver al panel"],"fil":["Hindi makumpleto ang kahilingan","Bumalik sa panel"],"fr":["La demande n’a pas pu aboutir","Retour au panneau"],"id":["Permintaan tidak dapat diselesaikan","Kembali ke panel"],"ja":["リクエストを完了できませんでした","パネルに戻る"],"ko":["요청을 완료할 수 없습니다","패널로 돌아가기"],"pt":["Não foi possível concluir a solicitação","Voltar ao painel"],"ru":["Не удалось выполнить запрос","Вернуться в панель"],"th":["ไม่สามารถดำเนินการตามคำขอได้","กลับไปที่แผงควบคุม"],"tr":["İstek tamamlanamadı","Panele dön"]}', true);
    [$title, $button] = $labels[$language];
    http_response_code($code);
    header('Content-Type: text/html; charset=utf-8');
    header('Content-Language: ' . $language);
    header('Cache-Control: no-store');
    header('Referrer-Policy: no-referrer');
    header('X-Content-Type-Options: nosniff');
    header('X-Frame-Options: DENY');
    header("Content-Security-Policy: ` + notice.Policy + `");
    $h = fn(string $s): string => htmlspecialchars($s, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8');
    $html = <<<'MPN_NOTICE_DOCUMENT'
` + notice.Document + `
MPN_NOTICE_DOCUMENT;
    echo strtr($html, ['@LANG@' => $h($language), '@TOOL@' => $h($tool),
        '@TITLE@' => $h($title), '@MESSAGE@' => $h($message), '@BACKURL@' => $h($back),
        '@BACK@' => $h($button), '@STATUS@' => (string) $code]);
    exit;
}
`
