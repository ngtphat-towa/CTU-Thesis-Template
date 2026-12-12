## start
Bắt đầu là gì: những bước đầu tiên sau khi tạo dự án khóa luận. Tên, tiêu đề và ngôn ngữ của bạn nằm trong `thesis.toml`, không nằm trong các tệp mẫu.
Khi nào dùng: ngay sau `ctu-thesis new`, trước khi viết bất kỳ chương nào.
Cách làm: chạy `ctu-thesis configure` để điền thông tin của bạn, rồi `ctu-thesis preview` để xem tài liệu trong lúc viết.
Lỗi thường gặp: sửa các tệp trong `template/`, đó là tệp kiểu dùng chung, không phải nội dung của bạn.
Cách sửa: hoàn tác các sửa đổi đó và nhập mọi thông tin cá nhân qua `ctu-thesis configure`.

## project-structure
Cấu trúc dự án là gì: các thư mục trong dự án: `chapters/` (phần bạn viết), `frontmatter/` (trang bìa và tóm tắt), `backmatter/` (danh mục tài liệu tham khảo), `images/` (hình ảnh) và `template/` (kiểu dùng chung).
Khi nào dùng: mỗi khi bạn không tìm được nơi đặt một phần nội dung.
Cách làm: viết nội dung chương trong `chapters/`, đặt hình trong `images/`, và để tài liệu tham khảo trong `backmatter/bibliography.bib`.
Lỗi thường gặp: tự tạo thư mục mới hoặc di chuyển tệp, mẫu yêu cầu giữ nguyên bố cục sẵn có.
Cách sửa: đặt lại từng mục vào thư mục ở trên và giữ nguyên tên tệp đã cho.

## configuration
Cấu hình là gì: `thesis.toml` ở thư mục gốc chứa họ tên, mã số sinh viên, giảng viên hướng dẫn, tiêu đề khóa luận và ngôn ngữ (`en` hoặc `vi`) của bạn.
Khi nào dùng: lúc bắt đầu, và mỗi khi một thông tin đó thay đổi.
Cách làm: chạy `ctu-thesis configure` và trả lời các câu hỏi; bạn cũng có thể sửa `thesis.toml` trực tiếp bằng trình soạn thảo văn bản.
Lỗi thường gặp: sửa tên sinh viên trong `template/` hoặc trong tệp chương, lần biên dịch sau sẽ dùng `thesis.toml`.
Cách sửa: thay đổi giá trị bằng `ctu-thesis configure`, lưu lại, rồi chạy `ctu-thesis check`.

Tùy chọn định dạng: `thesis.toml` `[format]` cũng nhận `font_size_pt` (9-16, mặc định 13) và `leading_cm` (0-0,6, mặc định 0,25) cho cỡ chữ thân bài và giãn dòng. Đặt bằng `ctu-thesis configure --font-size 14 --leading-cm 0.3` hoặc sửa trực tiếp TOML; giá trị ngoài khoảng bị `ctu-thesis check` từ chối. Các preset (`ruleset`, `citation_style`, `running_title`) vẫn là lựa chọn do người bảo trì mẫu quản lý, không phải giá trị đo.

## chapters
Chương là gì: mỗi chương là một tệp `.typ` trong `chapters/`; các tệp `part*.typ` chỉ gom các tệp chương lại với nhau.
Khi nào dùng: khi bạn viết hoặc thay thế phần thân của khóa luận.
Cách làm: mở tệp chương thuộc phần bạn đang viết, xóa văn bản mẫu và viết nội dung của riêng bạn.
Lỗi thường gặp: để sót văn bản mẫu về thương mại điện tử trong khóa luận nộp chính thức.
Cách sửa: tìm các từ mẫu trong các chương của bạn và thay mọi đoạn văn còn sót bằng chữ của chính bạn.

## headings
Tiêu đề là gì: tiêu đề chia văn bản thành chương, mục và mục nhỏ, và mẫu tự động đánh số cho bạn.
Khi nào dùng: ở đầu mỗi chương và mỗi mục.
Cách làm: gõ `= Introduction` cho một chương và `== Background` cho một mục; đừng tự gõ số thứ tự.
Lỗi thường gặp: tự gõ số bằng tay (như `= 1. Introduction`), số sẽ xuất hiện hai lần.
Cách sửa: xóa các số bạn đã gõ và chỉ giữ dấu `=` cùng tiêu đề.

## paragraphs
Đoạn văn là gì: một đoạn văn là khối chữ cách khối tiếp theo bằng một dòng trống; mẫu xử lý thụt đầu dòng và khoảng cách.
Khi nào dùng: cho mọi văn bản thân bài thông thường.
Cách làm: viết một khối câu, để trống một dòng, rồi viết khối tiếp theo.
Lỗi thường gặp: nhấn phím cách nhiều lần để thụt đầu dòng, hoặc thêm dòng trống để giãn văn bản.
Cách sửa: xóa các khoảng trắng và dòng thừa tự thêm; định dạng đã quy định khoảng cách cho bạn.

## figures
Hình là gì: hình là ảnh kèm chú thích, đặt tại chỗ mà văn bản của bạn nhắc đến.
Khi nào dùng: cho sơ đồ, ảnh chụp màn hình, biểu đồ và ảnh trong khóa luận.
Cách làm: chép ảnh vào `images/`, rồi viết `#figure(image("images/my-chart.png", width: 80%), caption: [My chart])`.
Lỗi thường gặp: sai đường dẫn tệp khiến quá trình biên dịch dừng, hoặc ảnh không có chú thích.
Cách sửa: kiểm tra tên tệp và thư mục khớp chính xác, và đặt chú thích cho mọi hình.

## tables
Bảng là gì: bảng trình bày dữ liệu theo hàng và cột, với chú thích ở phía trên.
Khi nào dùng: để so sánh số liệu, tính năng hoặc kết quả khảo sát.
Cách làm: viết `#figure(table(columns: 2, [Item], [Value], [Coffee], [10]), caption: [Results])`.
Lỗi thường gặp: quên dấu phẩy hoặc dấu ngoặc đóng, hoặc một hàng thiếu ô so với số cột.
Cách sửa: đếm số ô trong mỗi hàng theo số cột, rồi chạy lại `ctu-thesis check`.

## equations
Phương trình là gì: phương trình thể hiện công thức; toán ngắn nằm trong câu, còn công thức dài đứng riêng một dòng.
Khi nào dùng: mỗi khi văn bản cần một công thức toán.
Cách làm: nội dòng: `the area is $x^2$`; hiển thị: `$ x^2 + y^2 = z^2 $` (khoảng trắng bên trong dấu đô-la tạo thành khối riêng).
Lỗi thường gặp: viết văn bản thường như `x^2` ngoài dấu đô-la, nên sẽ in nguyên dạng thay vì thành toán.
Cách sửa: đặt công thức trong `$ ... $`, và thêm khoảng trắng ngay bên trong hai dấu đô-la cho phương trình hiển thị.

## citations
Trích dẫn là gì: trích dẫn như `@smith2020` trỏ từ câu văn của bạn tới một nguồn trong danh mục tham khảo.
Khi nào dùng: mỗi khi bạn dùng ý tưởng, dữ liệu hay lời văn của người khác.
Cách làm: thêm nguồn vào `backmatter/bibliography.bib` (xem `bibliography`), rồi trích dẫn bằng khóa của nó, ví dụ `prior work @smith2020 shows ...`.
Lỗi thường gặp: cho rằng IEEE luôn bắt buộc, mẫu mặc định dùng IEEE, nhưng đơn vị đào tạo chọn APA hoặc IEEE.
Cách sửa: hỏi giảng viên hướng dẫn hoặc khoa áp dụng kiểu nào, đặt kiểu đó bằng `ctu-thesis configure`, và trích dẫn thống nhất.

Tài liệu tham khảo tiếng Việt: BibTeX hỗ trợ đầy đủ tiêu đề UTF-8 có dấu, ví dụ `@nguyen2024thuongmai` trong danh mục mẫu. Giữ nguyên thứ tự họ tên tác giả như trong nguồn đã xuất bản (nguồn tiếng Việt đặt họ trước), ghi tiêu đề đúng như đã công bố, và đặt `language = "vi"` nếu tiếng Việt là ngôn ngữ chính để chú thích và tiêu đề chuyển theo. Khóa trích dẫn nên giữ ASCII (ví dụ `nguyen2024thuongmai`) để nhãn Typst và `ctu-thesis check` không mơ hồ.

## bibliography
Danh mục tham khảo là gì: `backmatter/bibliography.bib` liệt kê mọi nguồn khóa luận trích dẫn, mỗi nguồn một mục.
Khi nào dùng: trước khi trích dẫn một nguồn lần đầu.
Cách làm: thêm các mục như `@article{smith2020, author = {Smith, Anna}, title = {A Study}, year = {2020}}`, rồi trích dẫn `@smith2020`.
Lỗi thường gặp: gõ sai khóa trích dẫn, hoặc mục bị trùng hay thiếu dấu ngoặc đóng.
Cách sửa: làm cho khóa trong mục `.bib` khớp chính xác với `@key` của bạn, rồi chạy `ctu-thesis check`.

## appendices
Phụ lục là gì: phụ lục chứa tài liệu hỗ trợ quá chi tiết cho các chương chính, như bảng hỏi hay bảng lớn.
Khi nào dùng: sau các chương chính, khi tài liệu thêm vào sẽ làm gián đoạn lập luận.
Cách làm: viết nội dung phụ lục trong các tệp phụ lục do mẫu cung cấp; cách đánh số tự đổi sang chữ cái (A.1, A.2, ...).
Lỗi thường gặp: tự đánh số mục phụ lục bằng tay, hoặc giấu kết quả thiết yếu chỉ trong phụ lục.
Cách sửa: bỏ các số tự gõ và đặt kết quả chính trong bản thân các chương.

## formatting
Định dạng là gì: định dạng sẵn `ctu-primary` quy định diện mạo: lề L3/R2/T2/B2 cm, Times New Roman 13pt, giãn dòng 1.2.
Khi nào dùng: trước khi bạn đánh giá giao diện các trang; định dạng áp dụng cho toàn bộ tài liệu cùng lúc.
Cách làm: chọn định dạng sẵn qua `ctu-thesis configure`; đừng bao giờ sửa số đo trong `template/`.
Lỗi thường gặp: tự đổi lề hoặc phông chữ trong tệp chương, hoặc cho rằng một định dạng phù hợp mọi khoa.
Cách sửa: yêu cầu thay đổi theo khoa và giảng viên hướng dẫn, hãy xác nhận định dạng cuối cùng với giảng viên; đạt `ctu-thesis check` không bao giờ bảo đảm được chấp nhận.

## validation
Kiểm tra là gì: `ctu-thesis check` xem xét dự án và báo lỗi bằng các dòng PASS, WARN hoặc FAIL, kèm gợi ý sửa cho từng dòng.
Khi nào dùng: sau khi cấu hình, sau khi thêm tham khảo hay hình, và luôn luôn trước khi biên dịch.
Cách làm: chạy `ctu-thesis check` (thêm `--strict` để coi cảnh báo là lỗi).
Lỗi thường gặp: bỏ qua các dòng WARN vì tệp PDF vẫn biên dịch được.
Cách sửa: làm theo gợi ý của từng dòng, sửa nguyên nhân, và chạy lại `ctu-thesis check` cho đến khi đạt.

## export
Xuất bản là gì: xuất bản là tạo tệp PDF cuối cùng bạn nộp.
Khi nào dùng: khi `ctu-thesis check` đã đạt và giảng viên hài lòng với nội dung.
Cách làm: chạy `ctu-thesis build`; tài liệu hoàn chỉnh sẽ xuất hiện tại `output/thesis.pdf`.
Lỗi thường gặp: nộp tệp PDF cũ từ lần biên dịch trước, hoặc tệp bạn đã tự đổi tên.
Cách sửa: biên dịch lại bằng `ctu-thesis build` và mở `output/thesis.pdf` để xác nhận đó là bản mới nhất.

## submission
Nộp bài là gì: nộp bài là nộp tệp PDF hoàn chỉnh theo cách khoa yêu cầu.
Khi nào dùng: ở bước cuối cùng, sau khi giảng viên phê duyệt bản cuối.
Cách làm: chạy `ctu-thesis check`, rồi `ctu-thesis build`, và nộp `output/thesis.pdf` tạo ra theo hướng dẫn.
Lỗi thường gặp: cho rằng định dạng sẵn mặc định khớp với khoa của bạn, quy định thay đổi theo khoa và giảng viên.
Cách sửa: xác nhận định dạng và tên tệp yêu cầu với giảng viên trước; kiểm tra không bao giờ bảo đảm được chấp nhận.

## compilation-errors
Lỗi biên dịch là gì: lỗi biên dịch nghĩa là Typst không thể biến các tệp của bạn thành PDF, thường do lỗi cú pháp.
Khi nào dùng: khi `ctu-thesis build` hoặc `ctu-thesis preview` dừng với thông báo lỗi.
Cách làm: chạy `ctu-thesis check`, đọc lỗi đầu tiên cùng tệp và dòng của nó, sửa chỗ đó, rồi biên dịch lại.
Lỗi thường gặp: chỉ đọc lỗi cuối cùng, các lỗi sau thường là hệ quả của lỗi đầu tiên.
Cách sửa: sửa vị trí được báo đầu tiên (thường là thiếu dấu phẩy, ngoặc hoặc nháy), rồi biên dịch lại.

## fonts
Phông chữ là gì: nếu thiếu Times New Roman trên máy, Typst sẽ thay bằng phông khác và chỉ in cảnh báo, tệp PDF vẫn biên dịch được.
Khi nào dùng: khi bạn thấy cảnh báo phông chữ trong `ctu-thesis build` hoặc `ctu-thesis preview`.
Cách làm: cài Times New Roman hợp pháp (ví dụ qua hệ điều hành hoặc bộ văn phòng có bản quyền) rồi biên dịch lại.
Lỗi thường gặp: tải phông chữ độc quyền từ các trang không chính thức, đừng làm vậy.
Cách sửa: cài phông qua kênh hợp pháp, chạy `ctu-thesis doctor` để kiểm tra, hoặc mở dự án trong ứng dụng Typst trên web.

## missing-references
Tham khảo thiếu là gì: tham khảo thiếu là trích dẫn có khóa không có mục tương ứng trong `backmatter/bibliography.bib`, hiển thị thành chỗ trống trong PDF.
Khi nào dùng: sau khi thêm trích dẫn như `@smith2020` chưa có trong danh mục tham khảo.
Cách làm: chạy `ctu-thesis check`; chương trình liệt kê mọi khóa đã trích dẫn nhưng chưa có mục.
Lỗi thường gặp: gõ sai chính tả, `@smiht2020` trong văn bản so với `smith2020` trong tệp `.bib`.
Cách sửa: thêm mục còn thiếu vào `backmatter/bibliography.bib` hoặc sửa `@key`, rồi chạy lại `ctu-thesis check`.

## updating
Cập nhật là gì: `ctu-thesis update` kiểm tra GitHub Releases và cài bản binary mới hơn đè lên bản hiện tại, xác minh SHA256SUMS trước khi thay thế.
Khi nào dùng: khi `ctu-thesis update --check` báo có bản mới, hoặc khi bạn chủ ý muốn một bản cũ hơn cụ thể (hạ cấp phiên bản).
Cách làm: chạy `ctu-thesis update --check` để xem tình trạng, rồi `ctu-thesis update` để cài; dùng `--no-input` để bỏ qua xác nhận, `--version 0.1.0` cho một bản phát hành cụ thể, hoặc `--force` để cài lại cùng phiên bản.
Lỗi thường gặp: tưởng cập nhật sẽ sửa tệp luận văn, thực tế cập nhật chỉ thay binary ctu-thesis; không bao giờ động vào tệp dự án.
Cách sửa: nếu tải xuống sai checksum, cập nhật hủy bỏ và binary hiện tại giữ nguyên; chạy lại khi mạng ổn định.

## localization
Bản địa hóa là gì: ngôn ngữ của dự án nằm trong `thesis.toml` (`thesis.language`, "en" hoặc "vi") và điều khiển chú thích, tiêu đề, trang đầu khi build.
Khi nào dùng: khi bạn chuyển qua lại giữa viết tiếng Anh và tiếng Việt, hoặc bàn giao dự án cho cộng tác viên dùng ngôn ngữ còn lại.
Cách làm: chạy `ctu-thesis locale` để xem thiết lập hiện tại, `ctu-thesis locale set vi` (hoặc `en`) để thay đổi nguyên tử trong thesis.toml, rồi build lại bằng `ctu-thesis build`.
Lỗi thường gặp: sửa trực tiếp tệp Typst để đổi ngôn ngữ, thay vì thiết lập duy nhất trong thesis.toml.
Cách sửa: đặt ngôn ngữ bằng lệnh locale; trường locale trống sẽ dự phòng sang locale còn lại thay vì làm hỏng biên dịch, và `ctu-thesis check` báo các thiếu sót.
