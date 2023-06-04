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

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}


// == ghi chú thay đổi ==
// - API: so khớp API key thời gian hằng
