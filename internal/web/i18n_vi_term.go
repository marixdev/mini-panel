package web

// Vietnamese text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Đăng nhập bằng chính tài khoản của website.",
		"term.connecting":           "Đang kết nối…",
		"term.connected":            "Đã kết nối",
		"term.closed":               "Phiên đã kết thúc",
		"term.failed":               "Không kết nối được",
		"term.off":                  "Terminal cần bật đăng nhập SSH/SFTP cho website này. Hãy bật ở tab",
		"term.loginfail":            "Không đăng nhập được vào tài khoản của website. Vào tab SSH/SFTP để kiểm tra khóa của bảng điều khiển.",
		"term.toomany":              "Đang có quá nhiều terminal mở. Hãy đóng bớt rồi thử lại.",
		"term.snippets":             "Lệnh đã lưu",
		"term.snippets.add":         "Tạo lệnh mới",
		"term.snippets.insert":      "Chèn vào Terminal",
		"term.snippets.invalid":     "Nhập tên và một dòng lệnh không chứa ký tự điều khiển.",
		"term.snippets.unavailable": "Không đọc hoặc lưu được lệnh trên máy chủ.",
		"site.insights.hint":        "Đo hiệu năng website trên mobile hoặc desktop bằng Google Lighthouse.",
		"site.insights.open":        "Mở kiểm tra hiệu năng",
		"site.insights.mobile":      "Di động",
		"site.insights.desktop":     "Máy tính",
		"site.insights.score":       "Điểm hiệu năng",

		"site.insights.error":       "Google chưa trả kết quả phân tích. Hãy thử lại hoặc mở báo cáo trên Google.",
		"site.insights.quota":       "API PageSpeed đã hết hạn mức. Quản trị viên có thể thêm API key riêng hoặc mở PageSpeed Insights trên Google.",
		"site.insights.key.error":   "Kiểm tra API key, quyền sử dụng PageSpeed Insights API và giới hạn của key trên Google Cloud.",
		"site.insights.audit.error": "Lighthouse không hoàn thành phép đo. Mở PageSpeed Insights trên Google để xem chi tiết.",
		"site.insights.google":      "Mở PageSpeed Insights trên Google",
		"site.insights.key.set":     "Đã lưu",
		"site.dns.hint":             "Kết nối một API token có quyền Zone Read và DNS Edit trên các zone bạn muốn quản lý.",
		"site.dns.error":            "Cloudflare DNS chưa xử lý được yêu cầu. Kiểm tra token, zone và thông tin bản ghi.",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "Dùng kết nối đã lưu của website",
		"site.dns.open":             "Mở zone",
		"site.dns.connect":          "Kết nối Cloudflare",
		"site.dns.disconnect":       "Ngắt kết nối",
		"site.dns.add":              "Thêm bản ghi DNS",
		"site.dns.value":            "Giá trị",
		"site.dns.priority":         "Độ ưu tiên",
		"site.dns.confirm":          "Xác nhận xóa bản ghi này",
		"term.history.notice":       "Quản trị viên có thể xem lệnh gửi tại dấu nhắc Bash trong tối đa 72 giờ.",
		"term.history":              "Lịch sử lệnh",
		"term.history.retention":    "Các lệnh gửi từ dấu nhắc Bash của website trong 72 giờ gần nhất. Thời gian hiển thị theo UTC.",
		"term.history.empty":        "Chưa có lệnh nào được ghi lại.",
		"term.history.error":        "Không đọc được lịch sử lệnh.",
	} {
		vi[k] = v
	}
}
