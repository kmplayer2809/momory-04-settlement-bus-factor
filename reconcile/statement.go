package reconcile

import (
	"context"
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// StatementLine là một dòng sao kê ngân hàng X: mã giao dịch của ví, số tiền, giờ ngân hàng ghi nhận.
type StatementLine struct {
	TxnID  string
	Amount int64
	At     time.Time
}

// ErrStatementLate: hết statement_wait_minutes mà sao kê chưa về (INC-2024-044).
var ErrStatementLate = errors.New("sao kê ngân hàng X chưa về")

// WaitStatement chờ file sao kê của ngày chốt, tối đa waitMinutes phút sau giờ chốt.
func WaitStatement(ctx context.Context, dir string, cutoff time.Time, waitMinutes, pollSeconds int) ([]StatementLine, error) {
	path := filepath.Join(dir, cutoff.Format("20060102")+".csv")
	deadline := cutoff.Add(time.Duration(waitMinutes) * time.Minute)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return parseStatement(path)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(pollSeconds) * time.Second):
		}
	}
	return nil, ErrStatementLate
}

func parseStatement(path string) ([]StatementLine, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil || len(rows) < 2 {
		return nil, err
	}
	lines := make([]StatementLine, 0, len(rows)-1)
	for _, r := range rows[1:] { // bỏ dòng tiêu đề
		amount, _ := strconv.ParseInt(r[1], 10, 64)
		at, _ := time.Parse(time.RFC3339, r[2])
		lines = append(lines, StatementLine{TxnID: r[0], Amount: amount, At: at})
	}
	return lines, nil
}


// == ghi chú thay đổi ==
// - Đối soát: log số dòng sao kê đã đọc
// - Thêm cảnh báo khi báo cáo chênh lệch quá dài
// - Đối soát: tách chênh lệch số tiền khỏi thiếu giao dịch
