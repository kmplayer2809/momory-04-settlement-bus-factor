# Settlement demo

Dịch vụ quyết toán của ví (demo cho MoMory): đối soát giao dịch với sao kê ngân hàng X, sổ cái bút toán kép, chi
tiền cho merchant sau quyết toán, API vận hành nội bộ.

> **MoMory · case 04: bản đồ rủi ro, bàn giao và phỏng vấn.** Lịch sử repo (commit, PR, issue) là hư cấu. Module
> `reconcile` chỉ có một người từng commit (`hoa.le`). Nó đã qua hai sự cố: INC-2024-003 (lọc ngày theo UTC thay vì
> giờ Việt Nam) và INC-2024-044 (sao kê ngân hàng X về trễ nên phải chờ tối đa 90 phút), còn nhiều file không có
> ghi chép "vì sao" nào.
>
> - **Bản đồ rủi ro:** `reconcile` đứng đầu với bus factor 1.
> - **Bàn giao module** `reconcile` của `hoa.le`: bus factor sau bàn giao 1 → 0, mức critical, danh sách file còn
>   trống và câu hỏi phỏng vấn cho `hoa.le`; trả lời câu hỏi → bản ghi nháp → xác minh.
> - **Tuỳ chọn:** mở PR từ nhánh `demo/cutoff-22` (đổi `cutoff_hour` 23 → 22 trong `reconcile/config.toml`):
>   MoMory comment các sự cố cũ của file này và người nên hỏi chỉ còn `hoa.le`.
>
> MoMory chỉ cảnh báo, không duyệt hay chặn PR.

| Module | Nội dung |
| --- | --- |
| `reconcile` | đối soát giao dịch ví với sao kê ngân hàng X theo cửa sổ ngày chốt sổ |
| `ledger` | sổ cái bút toán kép, số dư tài khoản |
| `payout` | gom và gửi lệnh chi tiền cho merchant |
| `api` | API vận hành nội bộ: trạng thái quyết toán, lệnh chi |
