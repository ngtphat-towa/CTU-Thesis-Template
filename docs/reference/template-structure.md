# Cấu trúc mẫu

Một cây mẫu chuẩn duy nhất được nhúng trong binary
(`internal/assets/templates/default/`). Dự án được tạo sẽ sao chép gần như nguyên vẹn (ngoại trừ `thesis.toml` được sinh và dấu `.ctu-thesis/template-version` được ghi lúc tạo):

```
my-thesis/
├── thesis.toml          # metadata CỦA BẠN (ctu-thesis configure)
├── README.md, QUICKSTART.md, .gitignore   # hướng dẫn dự án + mặc định git
├── main.typ             # điểm vào, wiring, bộ đếm, tài liệu tham khảo
├── template/
│   ├── ctu-styles.typ   # quy tắc trang/chữ/đề mục/hình/bảng (người bảo trì sở hữu)
│   ├── i18n.typ         # từ điển en/vi + term()
│   └── config.typ       # loader toml() + tổng hợp locale (người bảo trì sở hữu)
├── frontmatter/         # bìa, nhận xét, lời cảm ơn,
│                        # tóm tắt (EN+VI), cam đoan, mục lục, danh mục hình/bảng, viết tắt
├── chapters/            # nội dung CỦA BẠN (thay văn bản mẫu)
├── backmatter/          # bibliography.bib (IEEE/APA), appendices.typ
├── images/              # hình của bạn (+ logo/CTU_logo.png)
└── .ctu-thesis/template-version   # phiên bản mẫu đã cài (template status)
```

Quy tắc sở hữu: `template/` và wiring trong `main.typ` thuộc người bảo trì mẫu;
`thesis.toml`, `chapters/`, thân các trang đầu, `bibliography.bib` và
`images/` thuộc sinh viên. Xem [Thiết kế mẫu](../explanation/template-design.md).
