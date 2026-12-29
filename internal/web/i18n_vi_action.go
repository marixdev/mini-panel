package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "Thay đổi extension PHP",
		"page.action2fa":               "Xác nhận thao tác",
		"action.title":                 "Bảo vệ thao tác",
		"action.scope":                 "Phạm vi bảo vệ",
		"action.login":                 "Chỉ bảo vệ đăng nhập",
		"action.advanced":              "Bảo vệ đăng nhập và các thao tác đã chọn",
		"action.choose":                "Chức năng cần bảo vệ",
		"action.scopehint":             "Chọn các thao tác cần mã mới. Quyền truy cập hiện có vẫn được áp dụng.",
		"action.fresh":                 "Dùng mã mới; không thể dùng lại mã đã đăng nhập hoặc xác nhận thao tác.",
		"action.save":                  "Lưu bảo vệ",
		"action.saved":                 "Đã lưu bảo vệ thao tác",
		"action.invalid":               "Chọn phạm vi hợp lệ và ít nhất một thao tác.",
		"action.expired":               "Xác nhận đã hết hạn hoặc không còn hợp lệ. Hãy thực hiện lại thao tác.",
		"action.locked":                "Quá nhiều lần thử hoặc thao tác đang chờ. Hãy thử lại sau.",
		"action.wrong":                 "Mã sai hoặc đã được sử dụng. Hãy chờ mã tiếp theo.",
		"action.confirmhint":           "Kiểm tra thao tác trước khi nhập mã. Xác nhận hết hạn sau hai phút.",
		"action.confirm":               "Xác thực và tiếp tục",
		"action.group.site_create":     "Tạo website",
		"action.group.site_delete":     "Xóa website",
		"action.group.site_kind":       "Thay đổi loại website",
		"action.group.db_delete":       "Xóa cơ sở dữ liệu",
		"action.group.db_password":     "Đổi mật khẩu cơ sở dữ liệu",
		"action.group.backup_restore":  "Khôi phục bản sao lưu",
		"action.group.vhost":           "Chỉnh sửa cấu hình Nginx",
		"action.group.terminal":        "Mở Terminal",
		"action.group.ssh":             "Quản lý truy cập SSH/SFTP",
		"action.group.users":           "Quản lý tài khoản và phân quyền",
		"action.group.password":        "Đổi mật khẩu tài khoản",
		"action.group.security":        "Thay đổi cấu hình bảo mật",
		"action.group.services":        "Quản lý dịch vụ",
		"action.group.update":          "Cập nhật Mini Panel",
		"action.group.uninstall":       "Gỡ cài đặt Mini Panel",
	} {
		vi[k] = v
	}
}
