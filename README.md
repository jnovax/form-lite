# Biểu mẫu HTML bằng Go

Chạy từ thư mục dự án với Go 1.24 trở lên.

```sh
go run .
```

Mở http://localhost:3000/dang-ky/. Trang gốc chuyển tới mẫu dang-ky. Thiết lập ADDR, FORMS_DIR, DATA_DIR hoặc HOME_FORM để đổi cổng, thư mục mẫu, thư mục lưu phản hồi hoặc mẫu mặc định.

```text
forms/
  dang-ky/
    config.yml
    static/
      index.html
      style.css
      ban-in.jpg
```

## Tạo mẫu

Sao chép forms/dang-ky thành forms/lien-he rồi sửa config.yml và static/index.html. Mở /lien-he/. Máy chủ đọc các tệp khi có yêu cầu. Đặt tên thư mục bằng chữ thường a–z, chữ số, dấu gạch ngang hoặc gạch dưới. Bắt đầu tên bằng chữ hoặc số.

Trong config.yml, fields là danh sách trường theo thứ tự hiển thị. Mỗi trường có name riêng (bắt đầu bằng chữ thường, có thể chứa chữ thường, số, dấu gạch dưới), label, type, placeholder, rules và options cho select/radio. Mẫu CSS minh họa dùng wide để hiển thị trường trên cả hàng. Các kiểu hỗ trợ gồm text, email, tel, number, date, textarea, select và radio.

```yaml
- name: email
  type: email
  label: Địa chỉ email
  rules:
    - kind: required
      message: Bạn vui lòng nhập email để nhận xác nhận.
    - kind: email
      message: Email chưa đúng định dạng.
```

Các quy tắc gồm required, email, digits, min_length, max_length và pattern. Rule digits chỉ chấp nhận chữ số ASCII 0–9; có thể kết hợp với các rule độ dài. Với trường text hoặc tel có digits, trình duyệt tự bỏ ký tự khác khi nhập hoặc dán và giới hạn theo max_length; server vẫn kiểm tra độc lập. Hai quy tắc độ dài nhận value là số ký tự Unicode. Pattern dùng biểu thức chính quy của Go. Thêm ^ và $ nếu cần kiểm tra toàn bộ giá trị. Mỗi quy tắc có message tùy chọn. Server bỏ qua quy tắc định dạng với trường tùy chọn để trống, kiểm tra theo thứ tự đã khai báo và hiển thị lỗi đầu tiên của từng trường. Server cũng kiểm tra giá trị lựa chọn, kiểu số, ngày và email.

## Thiết kế bằng HTML

Mẫu HTML dùng html/template của Go. Có thể hiển thị mọi trường theo cấu hình hoặc gọi từng trường tại vị trí mong muốn.

```html
<form method="post" novalidate>
  {{field "email"}}
  <button type="submit">{{.Submit}}</button>
</form>
```

Dùng {{.Title}}, {{.Description}}, {{.Sent}} và {{.Success}} cho phần giới thiệu và xác nhận. Trường bắt buộc cần xuất hiện trong form. Đặt ảnh, CSS và JavaScript tùy chọn vào static, rồi tham chiếu tương đối như static/ban-in.jpg. Người quản lý thêm hoặc thay ảnh trực tiếp trong thư mục này. Các tệp trong static là tài nguyên hiển thị công khai.

## Lưu phản hồi

Mỗi lần gửi hợp lệ tạo một tệp submissions/<tên-mẫu>/<id>.json gồm submitted_at theo UTC và values theo tên trường. Máy chủ chuyển hướng sau khi lưu để tải lại trang xác nhận an toàn. Nếu dữ liệu sai, máy chủ trả HTTP 422 và render lại biểu mẫu cùng các giá trị đã nhập và lỗi tương ứng. Khi triển khai, gắn ổ đĩa bền vững vào DATA_DIR để giữ dữ liệu. Tệp cấu hình và thư mục phản hồi nằm ngoài đường dẫn phục vụ tệp tĩnh.
