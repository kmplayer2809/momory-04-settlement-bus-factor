package reconcile

import "time"

// Window là khoảng thời gian của một ngày đối soát: [From, To).
type Window struct {
	From time.Time
	To   time.Time
}

// DayWindow trả cửa sổ đối soát của ngày day theo múi giờ loc, kết thúc lúc cutoffHour (giờ chốt sổ của ngân hàng X).
func DayWindow(day time.Time, cutoffHour int, loc *time.Location) Window {
	day = day.In(loc) // ngày theo múi giờ chốt sổ của ngân hàng, không theo giờ server
	end := time.Date(day.Year(), day.Month(), day.Day(), cutoffHour, 0, 0, 0, loc)
	return Window{From: end.AddDate(0, 0, -1), To: end}
}

// Contains cho biết giao dịch lúc t có thuộc cửa sổ không.
func (w Window) Contains(t time.Time) bool {
	return !t.Before(w.From) && t.Before(w.To)
}


// == ghi chú thay đổi ==
// - Đối soát: tách chênh lệch số tiền khỏi thiếu giao dịch
// - Sửa thứ tự cột khi đọc sao kê ngân hàng X
// - Đối soát: xử lý giao dịch hoàn tiền một phần
// - Đối soát: khớp lại giao dịch đảo trong cùng ngày
// - Đối soát: tách chênh lệch số tiền khỏi thiếu giao dịch
