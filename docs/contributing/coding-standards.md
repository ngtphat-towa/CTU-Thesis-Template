# Tiêu chuẩn lập trình

- **Go:** sạch `gofmt`, sạch `go vet`; mỗi tệp một trách nhiệm;
  CLI chỉ trình bày, service trả lỗi có mã.
- **Typst:** cây nhúng trong `internal/assets/templates/default/`
  là nguồn sự thật duy nhất, không bao giờ sao chép Typst vào chuỗi Go hay script.
- **Cấu hình:** sinh viên chỉ sửa `thesis.toml`; quy tắc học thuật nằm trong
  preset của người bảo trì, không tự bịa giá trị đo.
- **i18n:** mọi chuỗi người dùng đều có bản Anh và Việt;
  khóa `term()` được thêm vào cả hai từ điển.
- **Tài liệu:** đúng vị trí Diátaxis (tutorial/guide/reference/explanation);
  `llms.txt` được sinh tự động lúc build (không bao giờ sửa tay), còn trang
  tham chiếu CLI là bản chụp trợ giúp được duy trì thủ công, cập nhật trong
  cùng PR với thay đổi CLI.
- **Commit:** Conventional Commits; không force-push; giữ nguyên lịch sử.
