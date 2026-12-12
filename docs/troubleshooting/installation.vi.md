# Vấn đề cài đặt

- **`ctu-thesis: command not found`** — thư mục cài chưa có trong PATH.
  Trình cài đặt in đúng dòng cần thêm; mở terminal mới sau đó.
- **Sai checksum** — trình cài đặt từ chối. Chạy lại một lần; nếu vẫn lỗi,
  báo upstream kèm các hash đã in. Không bao giờ bỏ qua kiểm chứng.
- **Kiến trúc không được hỗ trợ** — chỉ có bản amd64/arm64 cho
  Windows/Linux/macOS.
- **Không xác định được bản mới nhất** — truyền `-Version` /
  `CTU_THESIS_VERSION` rõ ràng, hoặc kiểm tra kết nối tới github.com.
- **Vẫn tắc** — chạy `ctu-thesis doctor` (nếu binary chạy được) và xem
  [Vấn đề thường gặp](common-problems.md).
