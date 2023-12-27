package reconcile

import (
	"encoding/csv"
	"io"
	"sort"
)

// Report là kết quả đối soát một ngày; payout chỉ chi khi báo cáo sạch.
type Report struct {
	MissingAtBank  []string // ví có, sao kê không có
	UnknownAtBank  []string // sao kê có, ví không có
	AmountMismatch []string // lệch số tiền quá amount_tolerance_vnd
}

// Clean là không còn chênh lệch nào.
func (r Report) Clean() bool {
	return len(r.MissingAtBank)+len(r.UnknownAtBank)+len(r.AmountMismatch) == 0
}

// WriteCSV ghi báo cáo chênh lệch cho đội vận hành, mỗi dòng một giao dịch.
func (r Report) WriteCSV(w io.Writer) error {
	out := csv.NewWriter(w)
	if err := out.Write([]string{"loai", "txn_id"}); err != nil {
		return err
	}
	groups := []struct {
		kind string
		ids  []string
	}{
		{"thieu_o_ngan_hang", r.MissingAtBank},
		{"la_o_ngan_hang", r.UnknownAtBank},
		{"lech_so_tien", r.AmountMismatch},
	}
	for _, g := range groups {
		sort.Strings(g.ids)
		for _, id := range g.ids {
			if err := out.Write([]string{g.kind, id}); err != nil {
				return err
			}
		}
	}
	out.Flush()
	return out.Error()
}


// == ghi chú thay đổi ==
// - Đối soát: tách chênh lệch số tiền khỏi thiếu giao dịch
// - Thêm cảnh báo khi báo cáo chênh lệch quá dài
// - Đối soát: log số dòng sao kê đã đọc
