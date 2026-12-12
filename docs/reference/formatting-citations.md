# Trích dẫn và nộp bài

[Quay lại tổng quan quy tắc định dạng](formatting-rules.md)

## 7. Trích dẫn và Tài liệu tham khảo

### 7.1 Trích dẫn trong văn bản

**Kiểu IEEE** (đánh số):

- Một tài liệu: `Theo Smith [1], hệ thống...`
- Nhiều tài liệu: `Nhiều nghiên cứu [1], [3], [5] đã chỉ ra rằng...`
- Tài liệu liên tiếp: `Các công trình gần đây [1]-[4] chứng minh...`

### 7.2 Định dạng Danh sách Tài liệu tham khảo

**Bài báo Tạp chí**:
```
[1] J. Smith and M. Johnson, "Machine learning in e-commerce," 
    IEEE Trans. Software Eng., vol. 45, no. 3, pp. 123-135, Mar. 2023.
```

**Sách**:
```
[2] D. Brown, Software Engineering Principles, 3rd ed. 
    New York, NY, USA: McGraw-Hill, 2024.
```

**Bài báo Hội nghị**:
```
[3] A. Lee, "Microservices architecture," in Proc. Int. Conf. 
    Software Eng., May 2023, pp. 45-52.
```

**Website** (hạn chế sử dụng):
```
[4] "React Documentation," Meta Platforms, 2024. [Online]. 
    Available: https://react.dev. [Accessed: Jan. 1, 2026].
```

---

## 8. Hình ảnh và Bảng biểu

### 8.1 Yêu cầu về Hình ảnh

**Đánh số**: Tuần tự trong mỗi chương (Hình 1.1, 1.2, 2.1, 2.2...)

**Định dạng Chú thích**:
```
Hình 1.1. Sơ đồ Kiến trúc Hệ thống
```

**Vị trí**:
- Canh giữa trang
- Chú thích nằm dưới hình
- Khoảng cách 0.3cm giữa hình và chú thích
- Khoảng cách 0.6cm trước và sau khối hình

**Chất lượng**:
- Tối thiểu 300 DPI cho hình ảnh
- Ưu tiên đồ họa vector (SVG, PDF)
- Văn bản trong sơ đồ rõ ràng, dễ đọc
- Trình bày chuyên nghiệp

**Tham chiếu**: `Như được thể hiện trong Hình 1.1, hệ thống...`

### 8.2 Yêu cầu về Bảng biểu

**Đánh số**: Tuần tự trong mỗi chương (Bảng 1.1, 1.2, 2.1, 2.2...)

**Định dạng Chú thích**:
```
Bảng 2.1. Kết quả So sánh Hiệu năng
```

**Vị trí**:
- Canh giữa trang
- Chú thích nằm trên bảng
- Khoảng cách 0.3cm giữa chú thích và bảng
- Khoảng cách 0.6cm trước và sau khối bảng

**Định dạng**:
- Đường viền đơn giản (không dùng nét đậm)
- Hàng tiêu đề in đậm
- Văn bản canh trái, số liệu canh phải
- Độ rộng cột nhất quán

**Tham chiếu**: `Bảng 2.1 cho thấy các chỉ số hiệu năng...`

### 8.3 Công thức Toán học

**Đánh số**: Tuần tự trong mỗi chương (1.1, 1.2, 2.1...)

**Định dạng**:
```
    E = mc²                                    (1.1)
```

**Vị trí**:
- Canh giữa
- Số thứ tự công thức canh phải trong ngoặc đơn
- Khoảng cách 0.3cm trên và dưới

**Tham chiếu**: `Công thức (1.1) mô tả...`

---

## 9. Mã nguồn và Nội dung Kỹ thuật

### 9.1 Đoạn mã (Code Listings)

**Định dạng**:
- **Phông chữ**: Courier New hoặc Consolas, 10pt
- **Nền**: Xám nhạt (#F5F5F5)
- **Viền**: Viền xám 0.5pt
- **Đệm**: 0.3cm các cạnh
- **Giãn dòng**: Đơn (1.0)

**Tô màu cú pháp**: Khuyến khích nhưng không bắt buộc

**Ví dụ**:
```python
def calculate_total(items):
    """Calculate total price of items."""
    return sum(item.price for item in items)
```

**Chú thích** (nếu cần):
```
Đoạn mã 2.1. Hàm tính tổng giá tiền
```

### 9.2 Giải thuật

**Định dạng**: Mã giả (Pseudocode) hoặc văn bản có cấu trúc

**Ví dụ**:
```
Algorithm 1: Binary Search
Input: Sorted array A, target value x
Output: Index of x in A, or -1 if not found

1: left ← 0
2: right ← length(A) - 1
3: while left ≤ right do
4:     mid ← ⌊(left + right) / 2⌋
5:     if A[mid] = x then
6:         return mid
7:     else if A[mid] < x then
8:         left ← mid + 1
9:     else
10:        right ← mid - 1
11: end while
12: return -1
```

### 9.3 Sơ đồ Kỹ thuật

**Loại**:
- Sơ đồ kiến trúc hệ thống
- Sơ đồ UML (class, sequence, use case)
- Sơ đồ thực thể liên kết (ERD)
- Lưu đồ (Flowcharts)
- Sơ đồ mạng

**Công cụ**: Draw.io, Lucidchart, PlantUML, Microsoft Visio

**Yêu cầu**:
- Nhãn rõ ràng
- Ký hiệu nhất quán
- Trình bày chuyên nghiệp
- Độ phân giải cao

---

## 10. Yêu cầu Nộp bài

### 10.1 Nộp bản Điện tử (File mềm)

**Định dạng**: PDF/A (định dạng lưu trữ)

**Đặt tên File**: `[MSSV]_[HoTen]_[Nam].pdf`

**Ví dụ**: `B2026001_NguyenVanA_LuanVan_2026.pdf`

**Dung lượng**: Tối đa 50 MB

### 10.2 Nộp bản In (File cứng)

**Số lượng**:
- 3 bản đóng bìa cứng (mạ vàng)
- 1 bản đóng bìa lò xo (cho giảng viên hướng dẫn)

**Đóng bìa**:
- Bìa cứng: Màu xanh đậm (#003399 - Xanh CTU)
- Chữ mạ vàng ở gáy sách:
  ```
  [TÊN SINH VIÊN] | [NĂM] | ĐHCT
  ```

### 10.3 Tài liệu Bổ sung

**CD/DVD** (nếu có):
- Mã nguồn
- File cơ sở dữ liệu
- Video demo
- Hướng dẫn sử dụng

**Định dạng Nhãn đĩa**:
```
[Tên Sinh viên] - [MSSV]
Luận văn Tốt nghiệp - [Năm]
Trường Đại học Cần Thơ
```

### 10.4 Danh sách Kiểm tra Nộp bài

- [ ] Trang bìa đầy đủ thông tin
- [ ] Các phần đầu (front matter) đầy đủ
- [ ] Đánh số trang đúng (La Mã → Ả Rập)
- [ ] Tất cả hình và bảng đều được đánh số và có chú thích
- [ ] Tất cả tài liệu tham khảo được trích dẫn trong bài
- [ ] Tài liệu tham khảo đúng chuẩn IEEE
- [ ] Đủ số trang tối thiểu (50+ trang)
- [ ] Tóm tắt trong giới hạn từ (200-350 từ)
- [ ] Có 3-5 từ khóa
- [ ] Có lời cảm ơn
- [ ] Có chữ ký của GVHD trên trang nhận xét
- [ ] File PDF dưới 50 MB
- [ ] Các bản in được đóng bìa đúng quy cách

---

## 11. Các Lỗi Thường gặp Cần tránh

### 11.1 Lỗi Định dạng

❌ **Sai**: Dùng font Arial hoặc Calibri  
✅ **Đúng**: Times New Roman 13pt

❌ **Sai**: Tự đoán lề trái mà không kiểm tra preset/quy định của bộ môn  
✅ **Đúng**: Dùng preset đã chọn (`ctu-primary`: lề trái 3cm, các lề còn lại 2cm) và xác nhận với giảng viên hướng dẫn

❌ **Sai**: Giãn dòng đôi (2.0)  
✅ **Đúng**: Giãn dòng 1.2 cho văn bản chính

❌ **Sai**: Không thụt đầu dòng  
✅ **Đúng**: Thụt đầu dòng 1cm cho các đoạn văn

### 11.2 Lỗi Nội dung

❌ **Sai**: Tóm tắt hơn 400 từ  
✅ **Đúng**: Tóm tắt 200-350 từ

❌ **Sai**: Chỉ có 2 từ khóa  
✅ **Đúng**: 3-5 từ khóa

❌ **Sai**: Ít hơn 15 tài liệu tham khảo  
✅ **Đúng**: Tối thiểu 15 tài liệu, tốt nhất là 20+

❌ **Sai**: Tất cả tài liệu tham khảo đều từ website  
✅ **Đúng**: Kết hợp tạp chí, sách, hội nghị

### 11.3 Lỗi Trích dẫn

❌ **Sai**: Kiểu trích dẫn APA hoặc MLA  
✅ **Đúng**: Chỉ sử dụng kiểu trích dẫn IEEE

❌ **Sai**: Hình hoặc bảng không được tham chiếu  
✅ **Đúng**: Tất cả hình/bảng phải được tham chiếu trong văn bản

❌ **Sai**: Thiếu chú thích hình  
✅ **Đúng**: Tất cả hình phải có chú thích mô tả

---

## 12. Tài nguyên Hữu ích

### 12.1 Tài liệu Chính thức

- Hướng dẫn Luận văn ĐHCT: [Liên hệ văn phòng khoa]
- Hướng dẫn Trích dẫn IEEE: https://ieee-dataport.org/sites/default/files/analysis/27/IEEE%20Citation%20Guidelines.pdf

### 12.2 Công cụ Khuyên dùng

**Soạn thảo**:
- Microsoft Word (với mẫu của ĐHCT)
- LaTeX (cho các luận văn kỹ thuật)
- Typst (giải pháp hiện đại thay thế)

**Quản lý Tài liệu tham khảo**:
- Zotero (miễn phí, mã nguồn mở)
- Mendeley (miễn phí)
- EndNote (trả phí)

**Vẽ sơ đồ**:
- Draw.io (miễn phí, trực tuyến)
- Lucidchart (có gói miễn phí)
- PlantUML (miễn phí, dựa trên văn bản)

**Kiểm tra Ngữ pháp**:
- Grammarly
- LanguageTool
- Microsoft Editor

### 12.3 Thông tin Liên hệ

**Văn phòng Khoa**:
- Trường Công nghệ Thông tin và Truyền thông
- Trường Đại học Cần Thơ
- Khu II, Đường 3/2, Quận Ninh Kiều, TP. Cần Thơ

**Email**: [Liên hệ văn phòng khoa để lấy email hiện tại]

**Giờ làm việc**: Thứ Hai - Thứ Sáu, 7:30 Sáng - 4:30 Chiều

---

## 13. Mốc Thời gian và Tiến độ

### Tiến độ Luận văn Điển hình (6 tháng)

| Tháng | Cột mốc | Sản phẩm bàn giao |
|-------|---------|-------------------|
| 1 | Chọn đề tài và đề cương | Bản đề cương (5-10 trang) |
| 2 | Tổng quan tài liệu | Bản thảo Chương 1 |
| 3-4 | Thiết kế và hiện thực | Bản thảo Chương 2-3 |
| 5 | Kiểm thử và đánh giá | Bản thảo hoàn chỉnh |
| 6 | Chỉnh sửa và nộp bài | Luận văn hoàn thiện |

### Chuẩn bị Bảo vệ

**Thời gian**: 2-3 tuần trước khi bảo vệ

**Yêu cầu**:
- Slide thuyết trình PowerPoint (15-20 slide)
- Video demo (5-10 phút)
- Tài liệu phát tay cho hội đồng (tùy chọn)

**Thời lượng Bảo vệ**: 30-45 phút
- Thuyết trình: 15-20 phút
- Hỏi đáp: 15-25 phút

---

## Phụ lục: Tham khảo Nhanh

### Tóm tắt Thiết lập Trang

```
Giấy: A4
Lề: Trái:3cm, Phải:2cm, Trên:2cm, Dưới:2cm
Phông chữ: Times New Roman, 13pt
Giãn dòng: 1.2
Thụt đầu dòng: 1cm
```

### Kiểu Tiêu đề

```
Phần (Part): 14pt, In đậm, In hoa, Canh giữa
Chương:      14pt, In đậm, In hoa, Canh giữa
Mục:         13pt, In đậm, In hoa, Canh trái
Tiểu mục:    13pt, In đậm, Chữ thường, Canh trái
```

### Đánh số

```
Phần Đầu:     i, ii, iii, iv...
Nội dung chính: 1, 2, 3, 4...
Chương:       CHƯƠNG 1, CHƯƠNG 2...
Mục:          1.1, 1.2, 2.1, 2.2...
Hình:         Hình 1.1, Hình 2.1...
Bảng:         Bảng 1.1, Bảng 2.1...
```

---

**Phiên bản Tài liệu**: 1.0  
**Cập nhật lần cuối**: Tháng 1, 2026  
**Biên soạn bởi**: Phat Nguyen Th.

**Lưu ý**: Các hướng dẫn này dựa trên các yêu cầu chính thức của ĐHCT cho năm học 2025-2026. Luôn kiểm tra lại với bộ môn/khoa của bạn để có các yêu cầu cập nhật nhất.

---

## 14. Nguồn Tham Khảo Chính Thức

Các hướng dẫn này được xây dựng dựa trên các văn bản và tài liệu chính thức từ Trường Đại học Cần Thơ (ĐHCT):

1.  **Quy chế Chung (2024)**:
    *   *Văn bản*: Quy định về hình thức trình bày báo cáo khoa học (Kèm theo Quyết định số 4125/QĐ-ĐHCT ngày 06/08/2024).
    *   *Phạm vi*: Quy định chung toàn trường cho luận văn và luận án.

2.  **Hướng dẫn của Trường CNTT&TT (CICT)**:
    *   *Nguồn*: [Website Trường CNTT&TT - Luận văn tốt nghiệp](https://cict.ctu.edu.vn/)
    *   *Chi tiết*: Các yêu cầu đặc thù về cấu trúc, mã nguồn và tiêu chí đánh giá.

3.  **Tài nguyên Thư viện**:
    *   *Nguồn*: [Trung tâm Học liệu ĐHCT (LRC)](http://lrc.ctu.edu.vn/)
    *   *Sử dụng*: Tham khảo mẫu bìa, quy cách đóng quyển và lưu chiểu.

4.  **Chuẩn Trích dẫn**:
    *   *Chuẩn*: IEEE Editorial Style.
    *   *Tài liệu*: [IEEE Editorial Style Manual](https://journals.ieeeauthorcenter.ieee.org/your-role-in-article-production/ieee-editorial-style-manual/).
