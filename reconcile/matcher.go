package reconcile

import "time"

// Txn là một giao dịch phía ví.
type Txn struct {
	ID     string
	Amount int64
	At     time.Time
}

// Match khớp giao dịch của ví trong cửa sổ w với sao kê theo mã giao dịch.
// Lệch số tiền lớn hơn tolerance (amount_tolerance_vnd) thì ghi vào chênh lệch.
func Match(w Window, ours []Txn, stmt []StatementLine, tolerance int64) Report {
	bank := make(map[string]StatementLine, len(stmt))
	for _, l := range stmt {
		bank[l.TxnID] = l
	}
	var r Report
	for _, t := range ours {
		if !w.Contains(t.At) {
			continue
		}
		l, ok := bank[t.ID]
		if !ok {
			r.MissingAtBank = append(r.MissingAtBank, t.ID)
			continue
		}
		delete(bank, t.ID)
		if d := t.Amount - l.Amount; d > tolerance || d < -tolerance {
			r.AmountMismatch = append(r.AmountMismatch, t.ID)
		}
	}
	for id := range bank {
		r.UnknownAtBank = append(r.UnknownAtBank, id)
	}
	return r
}


// == ghi chú thay đổi ==
// - Thêm cảnh báo khi báo cáo chênh lệch quá dài
// - Đối soát: log số dòng sao kê đã đọc
// - Đối soát: bỏ qua giao dịch test của merchant nội bộ
// - Sửa thứ tự cột khi đọc sao kê ngân hàng X
// - Đối soát: xử lý giao dịch hoàn tiền một phần
