# Tiêu chuẩn lập trình

- **Go:** sạch `gofmt`, sạch `go vet`; mỗi tệp một trách nhiệm;
  CLI chỉ trình bày, service trả lỗi có mã.
- **Typst:** cây nhúng trong `internal/assets/templates/default/`
  là nguồn sự thật duy nhất — không bao giờ sao chép Typst vào chuỗi Go hay script.
- **Cấu hình:** sinh viên chỉ sửa `thesis.toml`; quy tắc học thuật nằm trong
  preset của người bảo trì, không tự bịa giá trị đo.
- **i18n:** mọi chuỗi người dùng đều có bản Anh và Việt;
  khóa `term()` được thêm vào cả hai từ điển.
- **Tài liệu:** đúng vị trí Diátaxis (tutorial/guide/reference/explanation);
  trang tự sinh (`llms.txt`, ảnh chụp trợ giúp CLI) được tạo lại,
  không sửa tay đầu ra.
- **Commit:** Conventional Commits; không force-push; giữ nguyên lịch sử.
