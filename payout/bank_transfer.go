package payout

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Transfer gửi lệnh chi sang ngân hàng X qua API chuyển khoản theo lô.
type Transfer struct {
	BaseURL string
	Client  *http.Client
}

// NewTransfer tạo client gọi ngân hàng X.
func NewTransfer(baseURL string) *Transfer {
	return &Transfer{BaseURL: baseURL, Client: &http.Client{Timeout: 20 * time.Second}}
}

// Send gửi cả lô; ngân hàng trả 202 khi đã nhận, kết quả từng lệnh về sau qua file phản hồi.
func (t *Transfer) Send(ctx context.Context, batchID string, orders []Order) error {
	body, err := json.Marshal(map[string]any{"batch_id": batchID, "orders": orders})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.BaseURL+"/payout/batches", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", batchID)
	resp, err := t.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("ngân hàng X trả %d cho lô %s", resp.StatusCode, batchID)
	}
	return nil
}


// == ghi chú thay đổi ==
// - Thêm Idempotency-Key khi gửi lô chi
// - Log mã lô khi ngân hàng X từ chối
// - Thêm Idempotency-Key khi gửi lô chi
// - Payout: bỏ lệnh chi số tiền không dương
// - Log mã lô khi ngân hàng X từ chối
// - Log mã lô khi ngân hàng X từ chối
