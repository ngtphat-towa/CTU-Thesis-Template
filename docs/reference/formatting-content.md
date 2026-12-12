# Phần nội dung

[Quay lại tổng quan quy tắc định dạng](formatting-rules.md)

## 4. Phần Đầu (Front Matter)

### 4.1 Trang Bìa (Ngoài)

**Các yếu tố bắt buộc** (theo thứ tự, canh giữa):

1. **Tiêu đề Trường** (13pt, in đậm, chữ in hoa):
   ```
   BỘ GIÁO DỤC VÀ ĐÀO TẠO
   TRƯỜNG ĐẠI HỌC CẦN THƠ
   TRƯỜNG CÔNG NGHỆ THÔNG TIN VÀ TRUYỀN THÔNG
   KHOA CÔNG NGHỆ PHẦN MỀM
   ```

2. **Logo Trường** (rộng 3,5cm, canh giữa)

3. **Loại Luận văn** (14pt, in đậm, chữ in hoa):
   ```
   LUẬN VĂN TỐT NGHIỆP
   KỸ SƯ CÔNG NGHỆ THÔNG TIN
   (Chương trình Chất lượng cao)
   ```

4. **Tên Đề tài** (18pt, in đậm, chữ in hoa, tối đa 2-3 dòng)

5. **Thông tin Sinh viên** (13pt, bố cục hai cột):
   ```
   Sinh viên thực hiện: [Họ và Tên]
   Mã số sinh viên:     [B1234567]
   Lớp:                 [Tên Lớp]
   Cán bộ hướng dẫn:    [TS./PGS. Tên Giảng viên]
   ```

6. **Địa điểm và Thời gian** (13pt):
   ```
   Cần Thơ, Tháng/Năm
   ```

**Khung viền**: Viền đơn màu xanh đậm 2pt (#003399, Xanh CTU) cách lề 1,5cm

### 4.2 Trang Bìa Phụ (Trong)

Giống như bìa ngoài nhưng:
- Viền đơn 3pt
- Cách lề 1cm
- Logo cùng kích thước (rộng 3,5cm); tiêu đề 16pt thay vì 18pt

### 4.3 Trang Nhận xét

**Tiêu đề**: "NHẬN XÉT CỦA CÁN BỘ HƯỚNG DẪN" (canh giữa, in đậm, chữ in hoa)

**Nội dung**:
- 20 dòng trống để giáo viên viết nhận xét
- Phần ký tên:
  ```
  Cán bộ hướng dẫn: _______________
  
  [Khoảng trống ký tên]
  
  TS./PGS. [Tên Giảng viên]
  ```

### 4.4 Lời Cảm ơn

**Tiêu đề**: "LỜI CẢM ƠN" (canh giữa, in đậm, chữ in hoa)

**Nội dung** (1-2 trang):
- Cảm ơn giảng viên hướng dẫn
- Cảm ơn nhà trường/khoa/bộ môn
- Cảm ơn gia đình và bạn bè
- Chữ ký cá nhân và ngày tháng

**Định dạng**:
- Thụt đầu dòng: 1cm
- Canh đều hai bên
- Chữ ký: canh phải

### 4.5 Tóm tắt (Abstract)

**Tiêu đề**: "TÓM TẮT" (canh giữa, in đậm, chữ in hoa)

**Yêu cầu**:
- **Độ dài**: 200-350 từ (chỉ kiểm tra ở mức cảnh báo trên tóm tắt chính; chỉ không đạt kiểm tra khi `--strict`. Tóm tắt ngôn ngữ thứ hai trong `frontmatter/abstract-alt.typ` không được kiểm tra)
- **Cấu trúc**:
  1. Bối cảnh và động lực nghiên cứu (2-3 câu)
  2. Mục tiêu và phương pháp luận (3-4 câu)
  3. Kết quả chính và phát hiện (3-4 câu)
  4. Kết luận và ý nghĩa (2-3 câu)

**Từ khóa**:
- **Số lượng**: 3-5 từ khóa
- **Định dạng**: `Từ khóa: từ khóa 1, từ khóa 2, từ khóa 3`
- **Vị trí**: Sau phần tóm tắt, cách 1 dòng (1cm)

Tóm tắt ngôn ngữ thứ hai nằm ngay sau trong `frontmatter/abstract-alt.typ`
(cùng mục tiêu 200-350 từ, nội dung bạn viết bằng ngôn ngữ còn lại), và
trang cam đoan trong `frontmatter/commitment.typ` khép phần đầu trước mục
lục. Xem cây cấu trúc trong [Quy tắc định dạng](formatting-rules.md).

### 4.6 Danh mục Từ viết tắt

**Tiêu đề**: "DANH MỤC TỪ VIẾT TẮT" (canh giữa, in đậm, chữ in hoa)

**Định dạng**: Bảng hai cột

| Từ viết tắt | Giải thích |
|-------------|------------|
| API | Application Programming Interface (Giao diện lập trình ứng dụng) |
| CTU | Can Tho University (Đại học Cần Thơ) |
| HTTP | Hypertext Transfer Protocol |

**Thứ tự**: Theo đúng thứ tự liệt kê trong `thesis.toml` (mẫu không sắp xếp; hãy tự sắp xếp nếu muốn theo bảng chữ cái)

---

## 5. Nội dung Chính

### 5.1 Phần 1: Giới thiệu

**Các mục bắt buộc**:

1. **Bối cảnh và Đặt vấn đề** (2-3 trang)
   - Bối cảnh nghiên cứu
   - Nhận diện vấn đề
   - Lý do chọn đề tài

2. **Các nghiên cứu liên quan** (3-4 trang)
   - Tổng quan tài liệu
   - Các giải pháp hiện có
   - Xác định khoảng trống nghiên cứu

3. **Mục tiêu và Phạm vi** (1-2 trang)
   - Mục tiêu nghiên cứu (danh sách đánh số)
   - Phạm vi đề tài (trong phạm vi/ngoài phạm vi)
   - Kết quả dự kiến

4. **Nội dung nghiên cứu** (2-3 trang)
   - Phương pháp nghiên cứu
   - Cách tiếp cận kỹ thuật
   - Các giai đoạn phát triển

5. **Bố cục luận văn** (1 trang)
   - Tổng quan cấu trúc
   - Tóm tắt các chương

### 5.2 Phần 2: Nội dung Luận văn

**Cấu trúc**: Tối thiểu 3 chương

**Tổ chức Điển hình**:

**Chương 1: Cơ sở lý thuyết và Các công trình liên quan** (10-15 trang)
- Cơ sở lý thuyết
- Tổng quan công nghệ
- Nghiên cứu liên quan
- Phân tích so sánh

**Chương 2: Phân tích và Thiết kế hệ thống** (15-25 trang)
- Kiến trúc hệ thống
- Thiết kế cơ sở dữ liệu
- Thiết kế thuật toán
- Chi tiết hiện thực
- Thiết kế giao diện người dùng

**Chương 3: Kiểm thử và Đánh giá** (8-12 trang)
- Phương pháp kiểm thử
- Các trường hợp kiểm thử (Test cases) và kết quả
- Đánh giá hiệu năng
- Kiểm thử khả năng sử dụng (Usability testing)
- Phân tích kết quả

### 5.3 Phần 3: Kết luận và Hướng phát triển

**I. Kết luận** (3-5 trang)
- Tóm tắt các kết quả đạt được
- Đóng góp của đề tài
- Các hạn chế
- Bài học kinh nghiệm

**II. Hướng phát triển** (2-3 trang)
- Các cải tiến tiềm năng
- Hướng nghiên cứu trong tương lai
- Kiến nghị

---

## 6. Phần Cuối (Back Matter)

### 6.1 Tài liệu tham khảo

**Kiểu trích dẫn**: IEEE theo mặc định, chọn được APA qua `format.citation_style` (đơn vị đào tạo quyết định)

**Định dạng**:
```
[1] A. Author, "Tên bài báo," Tên Tạp chí, vol. X, no. Y, pp. 1-10, Năm.
[2] B. Author, Tên Sách, Tái bản lần thứ. Thành phố: Nhà xuất bản, Năm.
[3] C. Author, "Tên bài báo hội nghị," in Kỷ yếu Tên Hội nghị, Năm, pp. 1-5.
```

**Yêu cầu** (hướng dẫn bên ngoài, mẫu và `check` không thực thi):
- Tối thiểu 15 tài liệu tham khảo
- Ít nhất 5 tài liệu trong những năm gần đây (5 năm trở lại)
- Kết hợp giữa tạp chí, sách và hội nghị
- Trích dẫn đúng trong văn bản sử dụng [1], [2], v.v.

**Sắp xếp**: Theo thứ tự xuất hiện trong văn bản

### 6.2 Phụ lục

**Đánh số**: Đề mục phụ lục dùng mẫu `A.1` (trang phụ lục không đánh số). Mẫu sẵn có giữ tiêu đề tiếng Anh `APPENDICES` ở cả hai ngôn ngữ; hãy đổi tên trong `backmatter/appendices.typ` nếu GVHD yêu cầu ngôn ngữ còn lại.

**Nội dung thường gặp**:
- Phiếu khảo sát
- Biên bản phỏng vấn
- Mẫu mã nguồn
- Bảng dữ liệu bổ sung
- Hướng dẫn sử dụng
- Tài liệu hệ thống

**Định dạng**:
```
PHỤ LỤC

PHỤ LỤC A: PHIẾU KHẢO SÁT
[Nội dung]

PHỤ LỤC B: MẪU MÃ NGUỒN
[Nội dung]
```

---

