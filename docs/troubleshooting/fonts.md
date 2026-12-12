# Font chữ

Mẫu dùng **Times New Roman** (văn bản) và **Courier New** (mã).
Nếu thiếu, Typst thay bằng font khác và cảnh báo
`unknown font family`, PDF vẫn tạo được nhưng diện mạo khác.

- `ctu-thesis doctor` báo cáo Times New Roman có được phát hiện hay không,
  nhưng phát hiện chạy qua fontconfig (`fc-list`), vốn chủ yếu là Linux:
  trên Windows/macOS không có fontconfig có thể báo “không phát hiện” dù
  font đã cài. Doctor không bao giờ dò Courier New, và trạng thái font tự nó
  không bao giờ làm `doctor` hay `check` thất bại (sẵn sàng chỉ phụ thuộc
  hiện diện và phiên bản Typst).
- Cài font **hợp lệ** (gói font của hệ điều hành hoặc giấy phép font của cơ quan bạn).
  Dự án này không bao giờ phát hành lại font độc quyền.
- Không có font phù hợp tại máy? Dùng [Typst web app](https://typst.app/),
  nơi có sẵn font phù hợp, nhưng hãy kiểm tra diện mạo PDF cuối.

Cảnh báo font tự nó không bao giờ làm `ctu-thesis check` thất bại.
