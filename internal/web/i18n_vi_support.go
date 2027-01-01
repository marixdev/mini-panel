package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "Trung tâm hỗ trợ",
		"support.activate":    "Kích hoạt Mini Panel để sử dụng hỗ trợ.",
		"support.unavailable": "Tạm thời không thể kết nối hỗ trợ. Vui lòng thử lại.",
		"support.staff":       "Nhân viên hỗ trợ",
		"support.you":         "Bạn",
		"support.reply":       "Phản hồi",
		"support.privacy":     "Không gửi mật khẩu, khóa riêng hoặc dữ liệu website nhạy cảm.",
		"support.send":        "Gửi",
		"support.new":         "Tạo phiếu hỗ trợ",
		"support.subject":     "Tiêu đề",
		"support.message":     "Mô tả vấn đề",
		"support.tickets":     "Phiếu hỗ trợ của tôi",
		"support.empty":       "Chưa có phiếu hỗ trợ.",
	} {
		vi[k] = v
	}
}
