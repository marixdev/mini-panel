package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "Không hỗ trợ ionCube",
		"ioncube.selection":    "Vẫn có thể dùng PHP mà không cần ionCube. Hãy chọn phiên bản tương thích nếu ứng dụng yêu cầu.",
		"ioncube.current":      "ionCube Loader không khả dụng cho PHP %s.",
		"ioncube.php80":        "Bộ cài không có loader tương thích PHP 8.0.",
		"ioncube.alpinearm":    "Bộ cài không có loader tương thích Alpine ARM64 (musl).",
		"ioncube.alpinelegacy": "Bộ cài không có loader Alpine tương thích PHP 5.6 hoặc 7.0.",
		"ioncube.elarm":        "Loader ARM64 cũ không tương thích SELinux enforcing trên EL9/10.",
		"ioncube.noloader":     "Loader tương thích chưa có hoặc không vượt qua kiểm tra runtime.",
	} {
		vi[k] = v
	}
}
