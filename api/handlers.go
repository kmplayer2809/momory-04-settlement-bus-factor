package api

import (
	"encoding/json"
	"net/http"
	"time"
)

// Status là trạng thái quyết toán của một ngày.
type Status struct {
	Day        string `json:"day"`
	Reconciled bool   `json:"reconciled"`
	Clean      bool   `json:"clean"`
	PaidOut    bool   `json:"paid_out"`
}

// Store đọc trạng thái quyết toán đã lưu.
type Store interface {
	Status(day time.Time) (Status, error)
	Payouts(merchantID string, day time.Time) ([]Payout, error)
}

// Handlers gom các handler HTTP của API quyết toán.
type Handlers struct {
	Store Store
}

// SettlementStatus trả trạng thái quyết toán của ngày dạng YYYY-MM-DD.
func (h *Handlers) SettlementStatus(w http.ResponseWriter, r *http.Request) {
	day, err := time.Parse("2006-01-02", r.PathValue("day"))
	if err != nil {
		http.Error(w, "ngày không hợp lệ, dùng YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	st, err := h.Store.Status(day)
	if err != nil {
		http.Error(w, "không đọc được trạng thái quyết toán", http.StatusInternalServerError)
		return
	}
	writeJSON(w, st)
}

// Payout là một lệnh chi đã gửi ngân hàng.
type Payout struct {
	BatchID string `json:"batch_id"`
	Amount  int64  `json:"amount"`
	Status  string `json:"status"`
}

// MerchantPayouts trả lệnh chi của merchant trong ngày ?day=YYYY-MM-DD.
func (h *Handlers) MerchantPayouts(w http.ResponseWriter, r *http.Request) {
	day, err := time.Parse("2006-01-02", r.URL.Query().Get("day"))
	if err != nil {
		http.Error(w, "ngày không hợp lệ, dùng YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	ps, err := h.Store.Payouts(r.PathValue("id"), day)
	if err != nil {
		http.Error(w, "không đọc được lệnh chi", http.StatusInternalServerError)
		return
	}
	writeJSON(w, ps)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}


// == ghi chú thay đổi ==
// - API: so khớp API key thời gian hằng
// - API: kiểm tra định dạng ngày
// - API: so khớp API key thời gian hằng
// - API: đặt ReadHeaderTimeout
// - Thêm healthz cho cổng vận hành
// - API: đặt ReadHeaderTimeout
// - Thêm Content-Type cho phản hồi JSON
// - API: kiểm tra định dạng ngày
