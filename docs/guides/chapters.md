# Chương, tiêu đề và đoạn văn

Viết nội dung theo cấu trúc chương và hệ thống tiêu đề của mẫu.

## Chương

Chương là gì: mỗi chương là một tệp `.typ` trong `chapters/`; các tệp `part*.typ` chỉ gom các tệp chương lại với nhau.
Khi nào dùng: khi bạn viết hoặc thay thế phần thân của khóa luận.
Cách làm: mở tệp chương thuộc phần bạn đang viết, xóa văn bản mẫu và viết nội dung của riêng bạn. Các tệp phần (`part1-introduction.typ` và tương tự) là tệp chứa, dùng `#include` để gom các tệp chương; các tệp chứa của Phần 2 lại `#include` tệp lá sâu thêm một cấp, và tệp lá mới chỉ xuất hiện trong PDF khi tệp chứa của nó khai báo include.
Lỗi thường gặp: để sót văn bản mẫu về thương mại điện tử trong khóa luận nộp chính thức.
Cách sửa: tìm các từ mẫu trong các chương của bạn và thay mọi đoạn văn còn sót bằng chữ của chính bạn.

## Tiêu đề

Tiêu đề là gì: tiêu đề chia văn bản thành chương, mục và mục nhỏ, và mẫu tự động đánh số cho bạn.
Khi nào dùng: ở đầu mỗi chương và mỗi mục.
Cách làm: gõ `= Giới thiệu` cho một chương và `== Bối cảnh` cho một mục; đánh số tự động trong thân chính, đừng tự gõ số thứ tự. Giữ nguyên cấp tiêu đề sẵn có trong các tệp mẫu: các mục Phần 1 bắt đầu bằng `==`, còn các chương Phần 2 là tiêu đề `= CHAPTER 1: ...` viết tay trong bản mẫu (hãy sửa các tiêu đề đó tại chỗ, kể cả cụm từ chương viết tay, thay vì gọt số một cách máy móc).
Lỗi thường gặp: tự gõ số bằng tay (như `= 1. Giới thiệu`), số sẽ xuất hiện hai lần.
Cách sửa: xóa các số bạn tự thêm và chỉ giữ dấu `=` cùng tiêu đề; giữ nguyên văn bản và cấp tiêu đề sẵn có của các chương mẫu trừ khi bạn chủ ý tái cấu trúc.

## Đoạn văn

Đoạn văn là gì: một đoạn văn là khối chữ cách khối tiếp theo bằng một dòng trống; mẫu xử lý thụt đầu dòng và khoảng cách.
Khi nào dùng: cho mọi văn bản thân bài thông thường.
Cách làm: viết một khối câu, để trống một dòng, rồi viết khối tiếp theo.
Lỗi thường gặp: nhấn phím cách nhiều lần để thụt đầu dòng, hoặc thêm dòng trống để giãn văn bản.
Cách sửa: xóa các khoảng trắng và dòng thừa tự thêm; định dạng đã quy định khoảng cách cho bạn.
