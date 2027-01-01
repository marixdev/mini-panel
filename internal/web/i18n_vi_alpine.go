package web

func init() {
	for k, v := range map[string]string{
		"alpine.site.local":          "HTTP của website chỉ có thể truy cập từ chính máy chủ (loopback).",
		"alpine.ssh.local":           "SSH/SFTP chỉ truy cập được từ chính máy chủ. Để truy cập tệp từ xa, hãy dùng Trình quản lý tệp hoặc Terminal trong panel.",
		"alpine.backup.note":         "Sao lưu cục bộ hằng ngày có trên cấu hình từ 512 MiB RAM; cấu hình thấp hơn sử dụng sao lưu thủ công. Khôi phục ghi đè các tệp và bảng đã sao lưu nhưng giữ các tệp mới không liên quan.",
		"alpine.ssl.local":           "Chỉ hỗ trợ chứng chỉ tùy chỉnh. HTTPS chỉ truy cập được từ chính máy chủ; không hỗ trợ cấp và gia hạn chứng chỉ tự động.",
		"alpine.website.unsupported": "Loại website, phiên bản PHP hoặc ứng dụng đã chọn không được hỗ trợ. Trên Alpine, các ứng dụng PHP cần PHP 8.3–8.5 gốc.",
		"alpine.webmail.local":       "Webmail chỉ lắng nghe nội bộ. Sử dụng đường hầm SSH hoặc tắt rồi bật lại với tùy chọn truy cập công khai.",
		"alpine.webmail.public":      "Cho phép truy cập Webmail từ xa (cổng HTTPS; cần cho phép tại tường lửa máy chủ/nhà cung cấp)",
		"alpine.runtime.title":       "Môi trường chạy ứng dụng",
	} {
		vi[k] = v
	}
}
