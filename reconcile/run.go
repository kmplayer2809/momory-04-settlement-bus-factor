package reconcile

import (
	"context"
	"time"

	"github.com/BurntSushi/toml"
)

// Config đọc từ reconcile/config.toml.
type Config struct {
	Window struct {
		CutoffHour int    `toml:"cutoff_hour"`
		Timezone   string `toml:"timezone"`
	} `toml:"window"`
	Statement struct {
		Dir         string `toml:"dir"`
		WaitMinutes int    `toml:"statement_wait_minutes"`
		PollSeconds int    `toml:"poll_seconds"`
	} `toml:"statement"`
	Match struct {
		ToleranceVND int64 `toml:"amount_tolerance_vnd"`
	} `toml:"match"`
}

// Run đối soát một ngày: chờ sao kê, khớp giao dịch, trả báo cáo chênh lệch.
func Run(ctx context.Context, cfgPath string, day time.Time, ours []Txn) (Report, error) {
	var cfg Config
	if _, err := toml.DecodeFile(cfgPath, &cfg); err != nil {
		return Report{}, err
	}
	loc, err := time.LoadLocation(cfg.Window.Timezone)
	if err != nil {
		return Report{}, err
	}
	w := DayWindow(day, cfg.Window.CutoffHour, loc)
	stmt, err := WaitStatement(ctx, cfg.Statement.Dir, w.To, cfg.Statement.WaitMinutes, cfg.Statement.PollSeconds)
	if err != nil {
		return Report{}, err
	}
	return Match(w, ours, stmt, cfg.Match.ToleranceVND), nil
}


// == ghi chú thay đổi ==
// - Sửa thứ tự cột khi đọc sao kê ngân hàng X
// - Thêm cảnh báo khi báo cáo chênh lệch quá dài
