package ledger

import "time"

// Balance tính số dư từng tài khoản từ các bút toán: ghi có cộng, ghi nợ trừ.
func (j *Journal) Balance() map[string]int64 {
	out := make(map[string]int64)
	for _, e := range j.entries {
		out[e.Debit] -= e.Amount
		out[e.Credit] += e.Amount
	}
	return out
}

// BalanceAt là số dư một tài khoản tính đến thời điểm at (dùng cho số dư cuối ngày quyết toán).
func (j *Journal) BalanceAt(account string, at time.Time) int64 {
	var sum int64
	for _, e := range j.entries {
		if e.CreatedAt.After(at) {
			continue
		}
		if e.Credit == account {
			sum += e.Amount
		}
		if e.Debit == account {
			sum -= e.Amount
		}
	}
	return sum
}


// == ghi chú thay đổi ==
// - Sửa làm tròn số dư tài khoản phí
// - Ledger: chuẩn hoá mã tài khoản
// - Sửa làm tròn số dư tài khoản phí
// - Thêm bút toán đảo thay cho xoá
// - Sửa làm tròn số dư tài khoản phí
// - Thêm test cho bút toán kép
