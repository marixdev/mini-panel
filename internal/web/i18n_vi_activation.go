package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "Kích hoạt Mini Panel",
		"activation.description":  "Liên kết VPS này với tài khoản Mini Panel Community.",
		"activation.active":       "Đã kích hoạt",
		"activation.servers":      "Máy chủ của tôi",
		"activation.instructions": "Sao chép mã và xác nhận trên tài khoản Community, sau đó kiểm tra kích hoạt.",
		"activation.link":         "Mở trang kích hoạt Community",
		"activation.poll":         "Kiểm tra kích hoạt",
		"activation.privacy":      "Chỉ sử dụng tên hệ điều hành và mã định danh IP được bảo vệ. Không gửi mật khẩu cục bộ hoặc dữ liệu website.",
		"activation.begin":        "Bắt đầu kích hoạt miễn phí",
		"activation.unavailable":  "Tạm thời không thể kích hoạt. Vui lòng thử lại.",
		"activation.expired":      "Mã kích hoạt đã hết hạn. Hãy bắt đầu lại.",
	} {
		vi[k] = v
	}
}
