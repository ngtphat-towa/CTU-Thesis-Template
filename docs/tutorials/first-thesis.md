# Luận văn đầu tiên của bạn

Hướng dẫn từng bước từ thư mục trống đến PDF hoàn chỉnh.

## 1. Chuẩn bị

```bash
ctu-thesis setup
ctu-thesis new my-thesis
cd my-thesis
```

## 2. Cấu hình

```bash
ctu-thesis configure
```

Trả lời wizard (họ tên, MSSV, lớp, đề tài, ngôn ngữ, GVHD).
Mọi thông tin nằm trong `thesis.toml` — tệp metadata duy nhất bạn sửa.

## 3. Kiểm tra khung

```bash
ctu-thesis check
```

Kỳ vọng có một cảnh báo: tóm tắt còn là văn bản mẫu.

## 4. Viết và xem trước

Thay nội dung mẫu trong `chapters/`, rồi:

```bash
ctu-thesis preview
```

## 5. Hoàn tất

```bash
ctu-thesis check --strict
ctu-thesis build
```

Xem [Viết chương đầu tiên](writing-your-first-chapter.md) và
[Hoàn tất luận văn](completing-your-thesis.md).
