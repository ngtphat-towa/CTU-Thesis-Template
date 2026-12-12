## start
Bắt đầu là gì: những bước đầu tiên sau khi tạo dự án khóa luận. Tên, tiêu đề và ngôn ngữ của bạn nằm trong `thesis.toml`, không nằm trong các tệp mẫu.
Khi nào dùng: ngay sau `ctu-thesis new`, trước khi viết bất kỳ chương nào.
Cách làm: chạy `ctu-thesis configure` để điền thông tin của bạn, rồi `ctu-thesis preview` để xem tài liệu trong lúc viết.
Lỗi thường gặp: sửa các tệp trong `template/`, đó là tệp kiểu dùng chung, không phải nội dung của bạn.
Cách sửa: hoàn tác các sửa đổi đó và nhập mọi thông tin cá nhân qua `ctu-thesis configure`.

## project-structure
Cấu trúc dự án là gì: dự án được tạo gồm `thesis.toml` và `main.typ` ở gốc, cộng với `chapters/` (phần bạn viết), `frontmatter/` (trang bìa và tóm tắt), `backmatter/` (danh mục tài liệu tham khảo), `images/` (hình ảnh), `output/` (PDF đã build) và `template/` (kiểu dùng chung).
Khi nào dùng: mỗi khi bạn không tìm được nơi đặt một phần nội dung.
Cách làm: viết nội dung chương trong `chapters/`, đặt hình trong `images/`, và để tài liệu tham khảo trong `backmatter/bibliography.bib`.
Lỗi thường gặp: đổi tên hoặc di chuyển các tệp mẫu mà các lệnh `#include` phụ thuộc vào, khiến tham chiếu bị gãy.
Cách sửa: giữ nguyên tên và vị trí của các tệp mẫu; thêm thư mục con cho hình hay tệp chương mới là được, miễn là bạn khai báo tệp chương mới bằng `#include` trong tệp chứa của nó (xem `chapters`).

## configuration
Cấu hình là gì: `thesis.toml` ở thư mục gốc chứa họ tên và mã số sinh viên, lớp, giảng viên hướng dẫn, đề tài luận văn, năm học, trường và khoa, ngôn ngữ (`en` hoặc `vi`) và các lựa chọn định dạng của bạn.
Khi nào dùng: lúc bắt đầu, và mỗi khi một thông tin đó thay đổi.
Cách làm: chạy `ctu-thesis configure` và trả lời các câu hỏi (wizard hỏi thông tin sinh viên, đề tài, ngôn ngữ, năm học và giảng viên; lựa chọn preset và phông chữ đặt bằng cờ `configure` như `--ruleset`, `--citation-style`, `--font-size`, `--leading-cm`, hoặc trực tiếp trong TOML); bạn cũng có thể sửa `thesis.toml` trực tiếp bằng trình soạn thảo văn bản.
Lỗi thường gặp: sửa tên sinh viên trong `template/` hoặc trong tệp chương, lần biên dịch sau sẽ dùng `thesis.toml`.
Cách sửa: thay đổi giá trị bằng `ctu-thesis configure`, lưu lại, rồi chạy `ctu-thesis check`.

Tùy chọn định dạng: `thesis.toml` `[format]` cũng nhận `font_size_pt` (9-16, mặc định 13) và `leading_cm` (0-0,6, mặc định 0,25) cho cỡ chữ thân bài và giãn dòng. Đặt bằng `ctu-thesis configure --font-size 14 --leading-cm 0.3` hoặc sửa trực tiếp TOML; giá trị ngoài khoảng bị `ctu-thesis check` từ chối. Lưu ý dấu `0`: CLI coi `0` là “chưa đặt” (nên không đặt được đúng `0` qua cờ), còn trong TOML hãy bỏ qua khóa để lấy mặc định thay vì ghi `0` vì Typst sẽ đọc nguyên giá trị đó. Giá trị ngoài khoảng bị chặn ở ba cửa: `configure` từ chối lưu, `build` từ chối biên dịch, và `check` báo cáo. Định nghĩa preset (`ruleset`, `citation_style`, `running_title`) do người bảo trì mẫu quản lý; việc chọn preset là của bạn (cờ `--ruleset`/`--citation-style` hoặc TOML; `running_title` chỉ đặt trong TOML).

## chapters
Chương là gì: mỗi chương là một tệp `.typ` trong `chapters/`; các tệp `part*.typ` chỉ gom các tệp chương lại với nhau.
Khi nào dùng: khi bạn viết hoặc thay thế phần thân của khóa luận.
Cách làm: mở tệp chương thuộc phần bạn đang viết, xóa văn bản mẫu và viết nội dung của riêng bạn. Các tệp phần (`part1-introduction.typ` và tương tự) là tệp chứa, dùng `#include` để gom các tệp chương; các tệp chứa của Phần 2 lại `#include` tệp lá sâu thêm một cấp, và tệp lá mới chỉ xuất hiện trong PDF khi tệp chứa của nó khai báo include.
Lỗi thường gặp: để sót văn bản mẫu về thương mại điện tử trong khóa luận nộp chính thức.
Cách sửa: tìm các từ mẫu trong các chương của bạn và thay mọi đoạn văn còn sót bằng chữ của chính bạn.

## headings
Tiêu đề là gì: tiêu đề chia văn bản thành chương, mục và mục nhỏ, và mẫu tự động đánh số cho bạn.
Khi nào dùng: ở đầu mỗi chương và mỗi mục.
Cách làm: gõ `= Giới thiệu` cho một chương và `== Bối cảnh` cho một mục; đánh số tự động trong thân chính, đừng tự gõ số thứ tự. Giữ nguyên cấp tiêu đề sẵn có trong các tệp mẫu: các mục Phần 1 bắt đầu bằng `==`, còn các chương Phần 2 là tiêu đề `= CHAPTER 1: ...` viết tay trong bản mẫu (hãy sửa các tiêu đề đó tại chỗ, kể cả cụm từ chương viết tay, thay vì gọt số một cách máy móc).
Lỗi thường gặp: tự gõ số bằng tay (như `= 1. Giới thiệu`), số sẽ xuất hiện hai lần.
Cách sửa: xóa các số bạn tự thêm và chỉ giữ dấu `=` cùng tiêu đề; giữ nguyên văn bản và cấp tiêu đề sẵn có của các chương mẫu trừ khi bạn chủ ý tái cấu trúc.

## paragraphs
Đoạn văn là gì: một đoạn văn là khối chữ cách khối tiếp theo bằng một dòng trống; mẫu xử lý thụt đầu dòng và khoảng cách.
Khi nào dùng: cho mọi văn bản thân bài thông thường.
Cách làm: viết một khối câu, để trống một dòng, rồi viết khối tiếp theo.
Lỗi thường gặp: nhấn phím cách nhiều lần để thụt đầu dòng, hoặc thêm dòng trống để giãn văn bản.
Cách sửa: xóa các khoảng trắng và dòng thừa tự thêm; định dạng đã quy định khoảng cách cho bạn.

## figures
Hình là gì: hình là ảnh kèm chú thích, đặt tại chỗ mà văn bản của bạn nhắc đến.
Khi nào dùng: cho sơ đồ, ảnh chụp màn hình, biểu đồ và ảnh trong khóa luận.
Cách làm: chép ảnh vào `images/`, rồi viết `#figure(image("../../../images/my-chart.png", width: 80%), caption: [Biểu đồ của tôi]) <fig-bieudo>` từ một tệp lá như `chapters/part2/chapter1/01-background-intro.typ` (đường dẫn ảnh tính tương đối theo tệp chứa nó, nên chỉnh độ sâu `../` theo vị trí của bạn), và nhắc đến nó trong văn bản bằng `@fig-bieudo`.
Lỗi thường gặp: sai đường dẫn tệp khiến quá trình biên dịch dừng, hoặc ảnh không có chú thích hay nhãn.
Cách sửa: kiểm tra tên tệp và độ sâu tương đối khớp chính xác, và đặt chú thích kèm nhãn `<fig-...>` cho mọi hình.

## tables
Bảng là gì: bảng trình bày dữ liệu theo hàng và cột, với chú thích ở phía trên.
Khi nào dùng: để so sánh số liệu, tính năng hoặc kết quả khảo sát.
Cách làm: viết `#figure(table(columns: 2, [*Mục*], [*Giá trị*], [Cà phê], [10]), caption: [Kết quả]) <tab-bangcuatoi>` và nhắc đến nó trong văn bản bằng `@tab-bangcuatoi` (ô tiêu đề in đậm theo quy ước của các bảng mẫu).
Lỗi thường gặp: quên dấu phẩy hoặc dấu ngoặc đóng, hoặc tổng số ô không phải bội số của `columns` (bảng Typst là luồng ô phẳng, không có cú pháp hàng, chỉ hàng cuối được thiếu ô).
Cách sửa: đếm lại tổng số ô theo số cột, rồi chạy lại `ctu-thesis check`.

## equations
Phương trình là gì: phương trình thể hiện công thức; toán ngắn nằm trong câu, còn công thức dài đứng riêng một dòng.
Khi nào dùng: mỗi khi văn bản cần một công thức toán.
Cách làm: nội dòng: `diện tích là $x^2$`; hiển thị: `$ x^2 + y^2 = z^2 $` (khoảng trắng ngay bên trong dấu `$` tạo thành khối riêng).
Lỗi thường gặp: viết văn bản thường như `x^2` ngoài dấu `$`, nên sẽ in nguyên văn thay vì được định dạng thành toán.
Cách sửa: đặt công thức trong `$ ... $`, và thêm khoảng trắng ngay bên trong hai dấu `$` cho phương trình hiển thị. Lưu ý: mẫu không tự động đánh số phương trình và không có gán nhãn phương trình, nên phương trình hiển thị không tham chiếu được bằng `@eq-...` trừ khi bạn tự đánh số.

## citations
Trích dẫn là gì: trích dẫn như `@smith2020` trỏ từ câu văn của bạn tới một nguồn trong danh mục tham khảo.
Khi nào dùng: mỗi khi bạn dùng ý tưởng, dữ liệu hay lời văn của người khác.
Cách làm: thêm nguồn vào `backmatter/bibliography.bib` (xem `bibliography`), rồi trích dẫn bằng khóa của nó, ví dụ `nghiên cứu trước @smith2020 cho thấy ...`.
Lỗi thường gặp: cho rằng IEEE luôn bắt buộc, mẫu mặc định dùng IEEE, nhưng đơn vị đào tạo chọn APA hoặc IEEE.
Cách sửa: hỏi giảng viên hướng dẫn hoặc khoa áp dụng kiểu nào, đặt kiểu đó bằng `ctu-thesis configure --citation-style apa` (hoặc `ieee`) hoặc `[format] citation_style` trong TOML (wizard không có trường kiểu trích dẫn), và trích dẫn thống nhất.

Tài liệu tham khảo tiếng Việt: BibTeX hỗ trợ đầy đủ tiêu đề UTF-8 có dấu, ví dụ `@nguyen2024thuongmai` trong danh mục mẫu. Giữ nguyên thứ tự họ tên tác giả như trong nguồn đã xuất bản (nguồn tiếng Việt đặt họ trước), ghi tiêu đề đúng như đã công bố, và đặt `[thesis] language = "vi"` nếu tiếng Việt là ngôn ngữ chính để chú thích và tiêu đề chuyển theo. Khóa trích dẫn bắt buộc giữ ASCII (`ctu-thesis check` chỉ nhận chữ cái ASCII, chữ số, `_`, `-` và `:` sau dấu `@`, nên khóa có dấu sẽ bị cắt và báo sai); điều này giữ nhãn Typst và kiểm tra không mơ hồ.

## bibliography
Danh mục tham khảo là gì: `backmatter/bibliography.bib` liệt kê mọi nguồn luận văn trích dẫn, mỗi nguồn một mục.
Khi nào dùng: trước khi trích dẫn một nguồn lần đầu.
Cách làm: thêm các mục đầy đủ như `@article{smith2020, author = {Smith, Anna and Jones, Bo}, title = {A Study}, journal = {Journal Name}, year = {2020}, volume = {10}, pages = {1--15}}`, rồi trích dẫn `@smith2020` (xem các mục mẫu trong thư mục tham khảo sẵn có để biết trường của từng loại mục, như nhà xuất bản/địa chỉ với sách).
Lỗi thường gặp: gõ sai khóa trong văn bản so với mục `.bib`, hoặc thiếu dấu ngoặc đóng. Lưu ý `ctu-thesis check` không phát hiện mục trùng lặp, nên hãy tự giữ khóa duy nhất.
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
Kiểm tra là gì: `ctu-thesis check` xem xét dự án và báo cáo kết quả bằng các dòng PASS, WARN, FAIL hoặc INFO, kèm gợi ý sửa khi áp dụng được. Bảy nhóm kiểm tra chạy độc lập: cấu trúc (gồm cả đích `#include`), cấu hình, nội dung, tham khảo, tài nguyên, định dạng và biên dịch.
Khi nào dùng: sau khi cấu hình, sau khi thêm tham khảo hay hình, và luôn luôn trước khi biên dịch.
Cách làm: chạy `ctu-thesis check` (thêm `--strict` để coi cảnh báo là lỗi, `--dir <đường dẫn>` khi ngoài gốc dự án, hoặc `--no-compile` để bỏ qua bước biên dịch). Khi không có Typst trên PATH, bước biên dịch báo INFO (chưa chạy) thay vì thất bại.
Lỗi thường gặp: bỏ qua các dòng WARN vì tệp PDF vẫn biên dịch được.
Cách sửa: làm theo gợi ý của từng dòng, sửa nguyên nhân, và chạy lại `ctu-thesis check` cho đến khi đạt.

## export
Xuất tệp PDF là gì: xuất tệp PDF là tạo tệp PDF cuối cùng bạn nộp.
Khi nào dùng: khi `ctu-thesis check` đã đạt và giảng viên hài lòng với nội dung.
Cách làm: chạy `ctu-thesis build` (tùy chọn `--dir`, `--output`); tài liệu hoàn chỉnh sẽ xuất hiện tại `output/thesis.pdf`. Lưu ý `build` chỉ kiểm tra lại cấu hình và biên dịch; nó không thực thi một lần `ctu-thesis check` đầy đủ đạt yêu cầu, nên hãy chạy `check` (lý tưởng là `--strict`) trước.
Lỗi thường gặp: nộp tệp PDF cũ từ lần biên dịch trước, hoặc tệp bạn đã tự đổi tên.
Cách sửa: biên dịch lại bằng `ctu-thesis build` và mở `output/thesis.pdf` để xác nhận đó là bản mới nhất.

## submission
Nộp luận văn là gì: nộp luận văn là nộp tệp PDF hoàn chỉnh theo cách khoa yêu cầu.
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
Khi nào dùng: khi `ctu-thesis update --check` báo có bản mới, hoặc khi bạn chủ ý muốn quay về một phiên bản cũ hơn cụ thể (hạ cấp).
Cách làm: chạy `ctu-thesis update --check` để xem tình trạng, rồi `ctu-thesis update` để cài (trên terminal tương tác, lệnh hỏi xác nhận trước; `--no-input` bỏ qua bước đó, còn `--check` không bao giờ cài gì cả). Dùng `--version <phiên-bản-phát-hành>` cho một bản phát hành cụ thể đã công bố, hoặc `--force` để cài lại cùng phiên bản.
Lỗi thường gặp: tưởng cập nhật sẽ sửa tệp luận văn, thực tế cập nhật chỉ thay tệp thực thi ctu-thesis, không bao giờ động vào tệp dự án. Binary cũ hơn v0.3.0 chưa có lệnh `update`; hãy nâng cấp chúng bằng cách chạy lại lệnh cài đặt, lệnh này tự phát hiện phiên bản đã cài. Nâng cấp mẫu chưa khả dụng (`ctu-thesis template upgrade` từ chối và không thay đổi gì; dùng `template status` để xem phiên bản của bạn), còn Typst được quản lý riêng qua `setup`/`doctor`.
Cách sửa: nếu tải xuống sai checksum, cập nhật hủy bỏ và binary hiện tại giữ nguyên; chạy lại khi mạng ổn định.

## localization
Bản địa hóa là gì: ngôn ngữ của dự án nằm trong `thesis.toml` (`thesis.language`, "en" hoặc "vi") và điều khiển chú thích, tiêu đề, trang đầu khi build.
Khi nào dùng: khi bạn chuyển qua lại giữa viết tiếng Anh và tiếng Việt, hoặc bàn giao dự án cho cộng tác viên dùng ngôn ngữ còn lại.
Cách làm: chạy `ctu-thesis locale` để xem thiết lập hiện tại, `ctu-thesis locale set vi` (hoặc `en`, thêm `--dir <đường dẫn>` khi ở ngoài gốc dự án) để thay đổi nguyên tử trong thesis.toml, rồi build lại bằng `ctu-thesis build`. Chỉ các chuỗi mẫu sinh ra (chú thích, nhãn trang đầu) đổi ngôn ngữ; tiêu đề và nội dung chương bạn viết giữ nguyên như đã viết.
Lỗi thường gặp: sửa trực tiếp tệp Typst để đổi ngôn ngữ, thay vì thiết lập duy nhất trong thesis.toml.
Cách sửa: đặt ngôn ngữ bằng lệnh locale; trường locale trống được dự phòng sang locale chính khi hiển thị (trường trống ngay ở locale chính vẫn trống), và `ctu-thesis check` báo các thiếu sót của locale chính (degree, major, độ dài tiêu đề ngắn, số từ khóa).

## preview
Xem trước là gì: `ctu-thesis preview` chạy Typst ở chế độ theo dõi, biên dịch lại PDF mỗi khi bạn lưu tệp.
Khi nào dùng: trong lúc viết, để thấy ngay thay đổi về bố cục, đánh số và chú thích.
Cách làm: chạy `ctu-thesis preview` ở gốc dự án (tùy chọn `--dir <đường dẫn>` và `--output <đường dẫn>`), sửa tệp, và nhấn Ctrl-C để dừng. Mỗi dự án chỉ chạy một phiên xem trước (bảo vệ bởi `.ctu-thesis/preview.lock`); khóa cũ tự được thay thế trừ trên Windows, nơi khóa sót phải xóa bằng tay.
Lỗi thường gặp: khởi động thêm một phiên xem trước thay vì nhìn vào phiên đang chạy, hoặc tưởng preview kiểm tra cấu hình (nó không làm vậy; đó là việc của `ctu-thesis check`).
Cách sửa: dừng tiến trình thừa, và chạy `ctu-thesis check` trước khi build PDF cuối cùng.
