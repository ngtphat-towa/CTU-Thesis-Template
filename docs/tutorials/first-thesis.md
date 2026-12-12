# Luận văn đầu tiên của bạn

Hướng dẫn định hướng học tập từng bước từ thư mục trống đến PDF hoàn chỉnh.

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

Trả lời wizard (họ tên, MSSV, lớp, đề tài, ngôn ngữ, năm học, GVHD).
`new` tương tác ở trên đã hỏi các câu này rồi, nên chỉ chạy lại `configure`
khi cần sửa câu trả lời. Mọi thông tin nằm trong `thesis.toml`, tệp khai báo
thông tin duy nhất bạn sửa cho metadata (các tệp chương vẫn do bạn viết bằng Typst).

## 3. Kiểm tra khung

```bash
ctu-thesis check
```

Kỳ vọng có một cảnh báo: tóm tắt còn là văn bản mẫu.

## 4. Viết và xem trước

Thay nội dung mẫu trong `chapters/`, điền cả hai bản tóm tắt
(`frontmatter/abstract.typ` và bản ngôn ngữ thứ hai
`frontmatter/abstract-alt.typ`), rồi:

```bash
ctu-thesis preview
```

## 5. Hoàn tất

Chỉ khi đó `--strict` mới đạt; trước khi thay hai bản tóm tắt, nó sẽ không
đạt vì cảnh báo văn bản mẫu theo đúng thiết kế:

```bash
ctu-thesis check --strict
ctu-thesis build
```

Xem [Viết chương đầu tiên](writing-your-first-chapter.md) và
[Hoàn tất luận văn](completing-your-thesis.md).
