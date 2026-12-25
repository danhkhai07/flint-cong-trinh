# Flint Công trình

Module cho công ty xây dựng: **công trường nào đang có ai, máy nào, làm tới đâu và chỗ nào nguy hiểm**. Điểm danh và họp đầu giờ, mối nguy có ảnh, kiểm tra và sửa máy, giấy tờ của người và máy, nhật ký thi công, tiến độ theo khối lượng.

Backend **Go**, giao diện **TypeScript** (React), chia theo nghiệp vụ (**Domain-Driven Design**), cài được như ứng dụng (**PWA**).

Demo: https://flint-cong-trinh.pages.dev

![Trang Hôm nay](docs/hom-nay.webp)

## Chạy

Cần Go 1.26 và Node 22 để build. Máy chủ của khách chỉ cần một file `bin/flint`, giao diện nằm sẵn bên trong.

```bash
make            # build giao diện và máy chủ, ra bin/flint
./bin/flint     # http://127.0.0.1:5240, cấu hình configs/cong-trinh
make test       # test Go, kiểm tra kiểu TypeScript
make demo       # bản demo tĩnh cho Cloudflare Pages, ra web/dist-demo
deploy/release.sh   # gói cài đặt cho máy chủ của khách, ra release/
```

Cài lên máy chủ của khách, đăng nhập lần đầu, HTTPS, sao lưu, nâng cấp: xem [docs/HUONG-DAN-CAI-DAT.md](docs/HUONG-DAN-CAI-DAT.md).

| Biến môi trường | Ý nghĩa |
| --- | --- |
| `HOST`, `PORT` | Địa chỉ và cổng (mặc định 127.0.0.1, 5240) |
| `FLINT_CONFIG` | File cấu hình của khách (mặc định `configs/cong-trinh/config.json`) |
| `FLINT_DB` | File SQLite (mặc định `flint.sqlite`) |
| `FLINT_TRUST_PROXY=1` | Khi chạy sau Caddy, Nginx hoặc Cloudflare Tunnel |
| `FLINT_BASE` | Đặt trang ở một đường dẫn con, ví dụ `/cong-trinh` |
| `FLINT_COOKIE` | Tên cookie đăng nhập. Đặt khác nhau khi nhiều bản chạy chung một địa chỉ |
| `FLINT_BACKUPS`, `FLINT_BACKUP_KEEP` | Thư mục sao lưu và số bản giữ lại (mặc định 14). `off` để tắt |
| `FLINT_BACKUP_HOOK` | Chương trình nhận đường dẫn của mỗi bản sao lưu mới, để chép sang máy khác |
| `FLINT_BACKUP_DAILY=0` | Không tự sao lưu mỗi ngày, khi đã có lịch bên ngoài |
| `FLINT_DEMO=0` | Tắt dữ liệu mẫu |
| `FLINT_FRAME_ANCESTORS` | Các trang được nhúng ứng dụng trong iframe |

Lần đầu mở trang, nhập mã thiết lập mà máy chủ in ra để tạo tài khoản giám đốc. `flint help` liệt kê các lệnh sao lưu, khôi phục, đặt lại mật khẩu.

`GET /healthz` cho biết máy chủ và dữ liệu có sẵn sàng không.

## Khách mới

```bash
./bin/flint new configs/<khách> --name "Tên công ty" --color "#0f766e"
FLINT_CONFIG=configs/<khách>/config.json ./bin/flint
```

Lệnh này tạo thư mục khách mới từ `configs/cong-trinh` và bỏ dữ liệu của bản mẫu. Sửa tiếp trong `config.json` (cách gọi, đơn vị, tiền tố số phiếu), đặt logo và biểu tượng ứng dụng (`icon-192.png`, `icon-512.png`, `icon-maskable-512.png`) trong `configs/<khách>/public/`. Cấu hình sai thì chương trình báo lỗi ngay lúc mở.

## Một ngày ở công trường đi qua phần mềm như thế nào

1. **Điểm danh và họp đầu giờ.** Mọi người được coi là có mặt, chạm vào ai vắng. Người thiếu giấy tờ bắt buộc hiện màu đỏ.
2. **Kiểm tra máy.** Thợ vận hành mở trang Của tôi, ghi đồng hồ giờ máy và những mục chưa ổn. Máy hỏng thì báo ngay tại đó.
3. **Báo mối nguy.** Ai cũng chụp và gửi được, kể cả người không có tài khoản: quét mã QR dán ở cổng. Cán bộ an toàn giao người xử lý, người đó gửi ảnh sau khi làm, cán bộ an toàn xác nhận.
4. **Sửa máy.** Quản lý thiết bị ghi nguyên nhân, cách sửa, hẹn xong; giờ máy dừng tự tính.
5. **Nhật ký thi công.** Nhân lực, máy, nội dung họp và mối nguy tự điền từ các bước trên. Chỉ huy trưởng ghi việc đã làm và khối lượng, tiến độ tự tính từ khối lượng. In được.
6. **Trang Hôm nay** gom những gì phải xử lý, việc gấp ở trên.

## Vai trò

Giám đốc, chỉ huy trưởng, cán bộ an toàn, quản lý thiết bị, thợ vận hành. Quyền `site` là công trình, điểm danh, nhật ký; `safety` là mối nguy; `machine` là máy và sửa máy; `cost` là tiền sửa máy, người không có quyền này không nhận được số tiền từ máy chủ. Thợ vận hành chỉ thấy máy và việc của mình. Sửa quyền và thêm vai trò ở trang Tài khoản.

## Cấu hình

`config.json` là giá trị ban đầu. Những mục sửa trên trang Cấu hình được lưu trong dữ liệu và thắng file. Các khóa chính trong `site`:

| Khóa | Ý nghĩa |
| --- | --- |
| `personPapers`, `machinePapers` | Giấy tờ của người và của máy, giấy nào bắt buộc |
| `warnDays` | Nhắc trước khi giấy tờ hết hạn bao nhiêu ngày |
| `dayHours` | Số giờ của một ngày công |
| `slack` | Kém kế hoạch bao nhiêu phần trăm thì coi là chậm |
| `checklist`, `topics` | Mục kiểm tra máy đầu ngày, nội dung họp đầu giờ |
| `trades`, `units`, `weathers`, `hazards` | Nghề, đơn vị khối lượng, thời tiết, loại mối nguy |

Khóa `layout` chọn menu: `side` bên trái, `top` nằm ngang.

## Quy tắc nghiệp vụ

- **Tiến độ** là trung bình các hạng mục theo tỷ trọng, mỗi hạng mục là khối lượng đã làm trên khối lượng phải làm. Tiến độ đáng ra tính đều theo ngày giữa khởi công và ngày phải xong.
- **Người, máy ở đâu** có lịch sử từng lần điều đi.
- **Số ngày an toàn** đếm từ lần gần nhất có người mất giờ công vì tai nạn, chưa có lần nào thì từ ngày điểm danh đầu tiên.

Giấy tờ bắt buộc trong bản mẫu là giá trị ban đầu, khách cần đối chiếu với quy định đang áp dụng cho mình.

Chưa có: giới hạn tài khoản theo từng công trình, vật tư, hợp đồng và thanh toán, giấy phép làm việc, dùng khi mất mạng.

## Cấu trúc

```
internal/kernel/            thứ mọi nghiệp vụ dùng chung: lỗi, số, chữ, mã
internal/platform/          hạ tầng: dữ liệu, đánh số, sự kiện, đường dẫn API, máy chủ web, cấu hình
internal/access/            Tài khoản, phân quyền, nhật ký
internal/site/              Công trình, nhân lực, máy, an toàn, nhật ký
internal/suite/             ghép các nghiệp vụ thành một ứng dụng; máy chủ, demo và test đều bắt đầu từ đây
cmd/flint, cmd/demo         máy chủ; và cùng chương trình đó chạy trong trình duyệt
web/src/domains/<tên>/      trang và api.ts của từng nghiệp vụ, trùng tên với bên Go
web/src/products/           menu, giao diện và các trang của sản phẩm
configs/<khách>/            cấu hình, dữ liệu mẫu, logo
```

Mỗi nghiệp vụ gồm `domain/` (quy tắc thuần Go, không biết tới database hay web), `app/` (việc người dùng làm được), `sqlite/` (lưu và đọc) và `module.go` (đường dẫn API, kiểu cho TypeScript).

Quy ước:

1. **Quy tắc nằm trong `domain`.** Tiến độ, hạn giấy tờ và giờ máy dừng được tính ở đó, nên trang nào cũng ra cùng một số.
2. **Nghiệp vụ chỉ ghi bảng của mình.** Cần hỏi nghiệp vụ khác thì qua một interface trong `ports.go`. Báo cáo được đọc chéo bảng, không được ghi.
3. **Một yêu cầu là một transaction**, kể cả khi đi qua nhiều nghiệp vụ: hoặc xong hết, hoặc không có gì thay đổi.
4. **Kiểu dữ liệu viết một lần ở Go.** `make types` sinh `types.gen.ts`; đổi tên trường ở Go mà quên giao diện thì không build được.
5. **Đổi cấu trúc bảng** là thêm một bước vào cuối `Migrations`, không sửa bước cũ.
6. **Lỗi cho người dùng** dùng `kernel.Invalid(...)`; lỗi khác được ghi log và người dùng chỉ thấy câu chung.

## Demo không cần máy chủ

Demo nằm trên hosting tĩnh, nơi máy chủ Go không chạy được. `cmd/demo` biên dịch chính chương trình Go này sang WebAssembly, chạy trong trình duyệt trên SQLite; mỗi người xem có dữ liệu riêng trên máy họ. Nhờ vậy demo luôn đúng như bản bàn giao, không phải viết nghiệp vụ hai lần, và không mở thêm cổng nào ra internet. Tải lần đầu khoảng 2 MB sau khi nén.

## Chừa chỗ cho dự án lớn hơn

- Dữ liệu đứng sau interface `Store` và `Reports`: thêm bản PostgreSQL cạnh `sqlite/` là chạy được nhiều máy chủ, quy tắc nghiệp vụ không đổi. Đăng nhập, đánh số và phần báo cáo cũng cần bản PostgreSQL. Hiện chưa làm.
- Trợ lý AI có thể gọi đúng các hàm trong `app/` như người dùng, nên chịu cùng quy tắc. Hiện chưa làm.

## Giấy phép

Bảo lưu mọi quyền, xem [LICENSE](LICENSE).
