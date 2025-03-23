package payout

import (
	"sort"
	"time"
)

// Order là một lệnh chi tiền cho merchant sau quyết toán.
type Order struct {
	MerchantID string `json:"merchant_id"`
	Amount     int64  `json:"amount"`
	Day        string `json:"day"`
}

// Build gom số tiền đã quyết toán của ngày thành lệnh chi, mỗi merchant một lệnh, bỏ số không dương.
func Build(day time.Time, settled map[string]int64) []Order {
	orders := make([]Order, 0, len(settled))
	for m, amt := range settled {
		if amt > 0 {
			orders = append(orders, Order{MerchantID: m, Amount: amt, Day: day.Format("2006-01-02")})
		}
	}
	sort.Slice(orders, func(i, k int) bool { return orders[i].MerchantID < orders[k].MerchantID })
	return orders
}

// ReconcileResult là phần báo cáo đối soát mà payout cần.
type ReconcileResult interface {
	Clean() bool
}

// Release chỉ trả lệnh chi khi đối soát của ngày đã sạch; còn chênh lệch thì giữ cả lô.
func Release(r ReconcileResult, orders []Order) ([]Order, bool) {
	if r == nil || !r.Clean() {
		return nil, false
	}
	return orders, true
}


// == ghi chú thay đổi ==
// - Log mã lô khi ngân hàng X từ chối
// - Thêm Idempotency-Key khi gửi lô chi
// - Log mã lô khi ngân hàng X từ chối
// - Payout: gom lệnh chi theo merchant
// - Payout: gom lệnh chi theo merchant
// - Payout: sắp xếp lệnh chi để file phản hồi dễ khớp
