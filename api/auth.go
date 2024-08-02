package api

import (
	"crypto/subtle"
	"net/http"
	"os"
)

// RequireAPIKey chặn request không có header X-Api-Key khớp biến môi trường SETTLEMENT_API_KEY.
func RequireAPIKey(next http.Handler) http.Handler {
	want := []byte(os.Getenv("SETTLEMENT_API_KEY"))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		got := []byte(r.Header.Get("X-Api-Key"))
		if len(want) == 0 || subtle.ConstantTimeCompare(got, want) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}


// == ghi chú thay đổi ==
// - Thêm healthz cho cổng vận hành
// - API: kiểm tra định dạng ngày
// - Chuẩn hoá thông báo lỗi API quyết toán
