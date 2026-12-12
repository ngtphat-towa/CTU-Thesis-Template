# Vấn đề cài đặt

- **`ctu-thesis: command not found`**, thư mục cài chưa có trong PATH.
  Trình cài đặt in đúng dòng cần thêm; mở terminal mới sau đó.
- **Sai checksum**, trình cài đặt từ chối. Chạy lại một lần; nếu vẫn lỗi,
  báo upstream kèm các hash đã in. Không bao giờ bỏ qua kiểm chứng.
- **Kiến trúc không được hỗ trợ**, chỉ có bản amd64/arm64 cho
  Windows/Linux/macOS.
- **Không xác định được bản mới nhất**, truyền phiên bản rõ ràng: shell dùng
  `--version <x.y.z>`, PowerShell dùng `-Version <x.y.z>`, hoặc biến môi
  trường `CTU_THESIS_VERSION` ở cả hai. Cũng kiểm tra kết nối tới github.com.
  (Với base URL phát hành không phải GitHub thì không có tra cứu “mới nhất”:
  phải truyền phiên bản.)
- **Kiểm tra cập nhật**: cả hai trình cài đặt đều hỗ trợ `--check`/`-Check`,
  thoát `0` khi bản đã cài khớp đích và `3` khi có bản mới (hoặc chưa cài).
  Khác với `ctu-thesis update --check` luôn thoát `0` và chỉ in quan hệ.
  Chạy lại trình cài đặt ở đúng phiên bản đã cài là không-op trừ khi có
  `--force` (hoặc `CTU_THESIS_FORCE=1`); thư mục đích ghi đè bằng
  `CTU_THESIS_INSTALL_DIR` (mặc định `~/.local/bin`), trên Windows là
  `%LOCALAPPDATA%\Programs\ctu-thesis`.
- **Vẫn tắc**, chạy `ctu-thesis doctor` (nếu binary chạy được) và xem
  [Vấn đề thường gặp](common-problems.md).
