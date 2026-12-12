# Quy tắc định dạng (preset mẫu)

**Cách mẫu CTU Thesis định dạng luận văn của bạn**  
**Trường Công nghệ Thông tin và Truyền thông**

---

!!! warning "Miễn trừ trách nhiệm & Đóng góp từ Cộng đồng"

    Trang này tóm tắt preset `ctu-primary` của mẫu và mẫu chiếm ưu thế trong
    các nguồn chính thống của ĐHCT [1], [3], [4] (xem
    [Nghiên cứu chuẩn ĐHCT](../explanation/ctu-standard-research.md)); đây
    không phải quy định bắt buộc của trường. Sai sót là điều khó tránh khỏi.

    1. **Luôn đối chiếu** các quy định với **Giảng viên hướng dẫn** và **Văn
       phòng Khoa** để đảm bảo tính cập nhật và chính xác tuyệt đối.
    2. Nếu bạn phát hiện lỗi hoặc có thông tin mới, vui lòng **[báo lỗi (Issue)](https://github.com/ngtphat-towa/CTU-Thesis-Template/issues/new?template=bug_report.md)**
       hoặc gửi **Pull Request**. Sự đóng góp của bạn sẽ giúp ích rất nhiều
       cho các bạn sinh viên khóa sau!

    Nguồn đầy đủ: [Danh mục tham chiếu](references.md).

---

## 1. Yêu cầu Chung

### 1.1 Loại Tài liệu
- **Loại Luận văn**: Luận văn tốt nghiệp
- **Bằng cấp**: Kỹ sư Công nghệ Thông tin
- **Ngôn ngữ**: Tiếng Anh hoặc Tiếng Việt (xác định ngôn ngữ chính)

### 1.2 Thiết lập Trang

| Thành phần | Quy định |
|------------|----------|
| **Khổ giấy** | A4 (210mm × 297mm) |
| **Hướng giấy** | Dọc (Portrait) |
| **Lề** | Trái: 3.0 cm<br>Phải: 2.0 cm<br>Trên: 2.0 cm<br>Dưới: 2.0 cm |
| **Gáy sách** | Bên trái (lề 3cm để đóng bìa) |

Preset `ctu-legacy` dùng lề trái 4cm và các lề còn lại 2,5cm. Chọn bằng `format.ruleset` trong `thesis.toml`; hãy xác nhận với giảng viên hướng dẫn.

### 1.3 Kiểu chữ

| Thành phần | Quy định |
|------------|----------|
| **Phông chữ** | Times New Roman |
| **Cỡ chữ** | 13 pt (văn bản chính, mặc định của preset; `format.font_size_pt` 9-16) |
| **Giãn dòng** | Tương đương 1.2 (văn bản chính, qua `format.leading_cm`, mặc định 0,25cm)<br>Giãn đơn trong chú thích hình/bảng và khối mã (leading 0,15cm) |
| **Đoạn văn** | Thụt đầu dòng: 1.0 cm<br>Canh đều hai bên (Justified) |
| **Ngôn ngữ** | Tiếng Anh hoặc Tiếng Việt |

---

## 2. Cấu trúc Tài liệu

### 2.1 Cấu trúc Luận văn Hoàn chỉnh

```
LUẬN VĂN TỐT NGHIỆP
├── PHẦN ĐẦU (Số La Mã: i, ii, iii...)
│   ├── Trang Bìa (bìa ngoài)
│   ├── Trang Bìa Phụ (bìa trong)
│   ├── Trang Nhận xét (dành cho giáo viên hướng dẫn)
│   ├── Lời Cảm ơn
│   ├── Tóm tắt (200-350 từ, ngôn ngữ chính)
│   ├── Tóm tắt (200-350 từ, ngôn ngữ thứ hai)
│   ├── Trang cam đoan
│   ├── Mục lục
│   ├── Danh mục Hình ảnh
│   ├── Danh mục Bảng biểu
│   └── Danh mục Từ viết tắt
│
├── NỘI DUNG CHÍNH (Số Ả Rập: 1, 2, 3...)
│   ├── PHẦN 1: GIỚI THIỆU
│   │   ├── 1. Bối cảnh và Đặt vấn đề
│   │   ├── 2. Các nghiên cứu liên quan
│   │   ├── 3. Mục tiêu và Phạm vi
│   │   ├── 4. Nội dung nghiên cứu
│   │   └── 5. Bố cục luận văn
│   │
│   ├── PHẦN 2: NỘI DUNG LUẬN VĂN
│   │   ├── CHƯƠNG 1: Cơ sở lý thuyết và Các công trình liên quan
│   │   ├── CHƯƠNG 2: Phân tích và Thiết kế hệ thống
│   │   └── CHƯƠNG 3: Kiểm thử và Đánh giá
│   │
│   └── PHẦN 3: KẾT LUẬN VÀ HƯỚNG PHÁT TRIỂN
│       ├── I. Kết luận
│       └── II. Hướng phát triển
│
└── PHẦN CUỐI
    ├── Tài liệu tham khảo (IEEE mặc định, chọn được APA)
    └── Phụ lục (tùy chọn)
```

### 2.2 Yêu cầu Số trang Tối thiểu

Chỉ là hướng dẫn: mẫu và `ctu-thesis check` không thực thi số trang.

| Phần | Số trang tối thiểu |
|------|--------------------|
| Giới thiệu (Phần 1) | 8-12 trang |
| Nội dung chính (Phần 2) | 30-50 trang |
| Kết luận (Phần 3) | 5-8 trang |
| **Tổng Nội dung Chính** | **50-80 trang** |

---

## 3. Tiêu chuẩn Định dạng

### 3.1 Tiêu đề

#### Tiêu đề Phần (Part)
- **Định dạng**: Canh giữa, in đậm, chữ in hoa, 14pt (kiểu tiêu đề cấp 1)
- **Khoảng cách**: Tiêu đề Phần thêm 2cm phía trên qua `part-heading` trong `main.typ`; quy tắc cấp 1 tự nó chỉ thêm 12pt phía dưới
- **Đánh số**: Không (chỉ phân chia trực quan; chặn đánh số tự động)
- **Ví dụ**: `PHẦN 1: GIỚI THIỆU`

#### Tiêu đề Chương (Cấp 1)
- **Định dạng**: Canh giữa, in đậm, chữ in hoa, 14pt
- **Khoảng cách**: 12pt phía dưới (không thêm khoảng phía trên; ngắt trang xử lý trong `main.typ`)
- **Đánh số**: Tiền tố tự động từ bộ đếm tiêu đề (mẫu `1.1.1.1`); các chương mẫu cũng ghi `CHAPTER 1:` vào sẵn nội dung tiêu đề, nên hãy sửa tại chỗ các tiêu đề đó thay vì tự thêm số
- **Ví dụ**: `CHƯƠNG 1: CƠ SỞ LÝ THUYẾT VÀ CÁC CÔNG TRÌNH LIÊN QUAN`

#### Tiêu đề Mục (Cấp 2)
- **Định dạng**: Canh trái, in đậm, chữ in hoa, 13pt
- **Khoảng cách**: 0,6cm phía dưới
- **Đánh số**: `1.1`, `1.2`, v.v.
- **Ví dụ**: `1.1 LÝ DO CHỌN ĐỀ TÀI`

#### Tiêu đề Tiểu mục (Cấp 3)
- **Định dạng**: Canh trái, in đậm, chữ thường (Sentence case), 13pt
- **Khoảng cách**: 0.3cm trên và dưới
- **Đánh số**: `1.1.1`, `1.1.2`, v.v.
- **Ví dụ**: `1.1.1 Đặt vấn đề`

#### Tiêu đề Tiểu mục nhỏ (Cấp 4)
- **Định dạng**: Không có quy tắc riêng cho cấp 4 trong mẫu; thừa hưởng kiểu văn bản thân với đánh số tự động
- **Đánh số**: `1.1.1.1`, `1.1.1.2`, v.v. (từ mẫu tiêu đề `1.1.1.1`)
- **Ví dụ**: `1.1.1.1 Thách thức kỹ thuật`

### 3.2 Đánh số trang

#### Phần Đầu (Front Matter)
- **Kiểu**: Số La Mã thường (i, ii, iii, iv...)
- **Vị trí**: Dưới cùng, canh giữa
- **Bắt đầu**: Kiểu đánh số đặt tại trang phần đầu đầu tiên; trang bìa ẩn số hiển thị nên số La Mã nhìn thấy đầu tiên có thể không phải `i`
- **Loại trừ**: Các trang bìa (ẩn số)

#### Nội dung Chính
- **Kiểu**: Số Ả Rập (1, 2, 3, 4...)
- **Vị trí**: Dưới cùng, canh giữa
- **Bắt đầu**: Từ Phần 1 Giới thiệu (trang 1)
- **Tiêu đề trang (Header)**: Không có theo mặc định. Bật tùy chọn bằng `format.running_title = true` để có đầu trang tiêu đề ngắn (in nghiêng, 9pt, khuyến nghị tối đa 50 ký tự)

### 3.3 Đầu trang và Chân trang (Headers and Footers)

#### Đầu trang (tùy chọn, chỉ nội dung chính)
```
Tên Luận văn Rút gọn (tối đa 50 ký tự, in nghiêng, 9pt)
_______________________________________________ (đường kẻ 0.5pt)
```

#### Chân trang (chỉ các trang có đánh số; bìa và phụ lục ẩn)
```
_______________________________________________ (đường kẻ 0.5pt)
                    Số trang
```

---

