package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "Tổng quan",
		"ui.operations":         "Vận hành",
		"ui.protection":         "Bảo vệ",
		"ui.observability":      "Giám sát",
		"ui.system":             "Hệ thống",
		"ui.keys":               "Phím tắt",
		"ui.keys.single":        "Bật phím tắt một ký tự",
		"ui.search":             "Tìm nhanh",
		"ui.search.placeholder": "Tìm trang hoặc website…",
		"ui.search.empty":       "Không tìm thấy kết quả.",
		"ui.close":              "Đóng",
		"ui.open.source":        "Bảng điều khiển mã nguồn mở",
		"ui.recent":             "Hoạt động gần đây",
		"ui.server":             "Thông tin máy chủ",
		"ui.os":                 "Hệ điều hành",
		"ui.view.all":           "Xem tất cả",
	} {
		vi[k] = v
	}
}
