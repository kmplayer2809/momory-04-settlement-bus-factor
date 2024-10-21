package api

import (
	"log"
	"net/http"
	"time"
)

// NewServer gắn các route quyết toán cho cổng vận hành nội bộ.
func NewServer(addr string, h *Handlers) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /settlements/{day}", h.SettlementStatus)
	mux.HandleFunc("GET /merchants/{id}/payouts", h.MerchantPayouts)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	return &http.Server{
		Addr:              addr,
		Handler:           RequireAPIKey(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
}

// Serve chạy server đến khi lỗi.
func Serve(srv *http.Server) {
	log.Printf("settlement api lắng nghe ở %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}


// == ghi chú thay đổi ==
// - API: kiểm tra định dạng ngày
// - Thêm healthz cho cổng vận hành
// - Chuẩn hoá thông báo lỗi API quyết toán
// - Thêm Content-Type cho phản hồi JSON
