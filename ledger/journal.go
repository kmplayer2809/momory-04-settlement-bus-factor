package ledger

import (
	"errors"
	"time"
)

// Entry là một bút toán kép: ghi nợ một tài khoản, ghi có một tài khoản khác, cùng số tiền.
type Entry struct {
	ID        string
	Debit     string
	Credit    string
	Amount    int64
	CreatedAt time.Time
}

// ErrUnbalanced: bút toán không hợp lệ (số tiền không dương hoặc ghi nợ và ghi có cùng tài khoản).
var ErrUnbalanced = errors.New("bút toán không cân")

// Journal lưu bút toán theo thứ tự ghi; không sửa, không xoá, sai thì ghi bút toán đảo.
type Journal struct {
	entries []Entry
}

// Post ghi một bút toán sau khi kiểm tra hợp lệ.
func (j *Journal) Post(e Entry) error {
	if e.Amount <= 0 || e.Debit == e.Credit {
		return ErrUnbalanced
	}
	j.entries = append(j.entries, e)
	return nil
}

// PostWithFee ghi giao dịch và phí thành hai bút toán riêng.
func (j *Journal) PostWithFee(e Entry, fee int64, feeAccount string) error {
	if err := j.Post(e); err != nil {
		return err
	}
	if fee == 0 {
		return nil
	}
	return j.Post(Entry{ID: e.ID + "-fee", Debit: e.Credit, Credit: feeAccount, Amount: fee, CreatedAt: e.CreatedAt})
}

// Reverse ghi bút toán đảo cho bút toán id.
func (j *Journal) Reverse(id string, at time.Time) error {
	for _, e := range j.entries {
		if e.ID == id {
			return j.Post(Entry{ID: id + "-rev", Debit: e.Credit, Credit: e.Debit, Amount: e.Amount, CreatedAt: at})
		}
	}
	return errors.New("không tìm thấy bút toán " + id)
}


// == ghi chú thay đổi ==
// - Thêm test cho bút toán kép
// - Ledger: số dư cuối ngày theo giờ chốt
// - Ledger: chuẩn hoá mã tài khoản
// - Ledger: chuẩn hoá mã tài khoản
// - Ledger: số dư cuối ngày theo giờ chốt
// - Ledger: số dư cuối ngày theo giờ chốt
// - Ledger: chuẩn hoá mã tài khoản
// - Sửa làm tròn số dư tài khoản phí
// - Ledger: chuẩn hoá mã tài khoản
