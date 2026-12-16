# OWSEC Go Demo

Demo Go MVC dùng `net/http` và PostgreSQL. Ba thao tác dùng các route tương ứng trong OWSEC.

| Thao tác | API |
| --- | --- |
| Đăng nhập | `POST /api/v1/oauth2` |
| Xem tài khoản hiện tại | `GET /api/v1/oauth2?me=true` |
| Đăng xuất | `DELETE /api/v1/oauth2/{token}` |

## Chạy bằng Docker Compose

```powershell
Set-Location D:\demogo
docker compose up -d --build
docker compose ps
```

API mặc định ở `http://127.0.0.1:16001`. PostgreSQL chạy trong Compose và mở cổng 54329 trên loopback để Go trên Windows kết nối. Đặt `OWSEC_PORT` trước khi chạy Compose nếu muốn dùng cổng khác.

Tài khoản mặc định là `demo@example.com` với mật khẩu `LocalDemo-123!`. Có thể đặt `DEMO_USER_EMAIL` và `DEMO_USER_PASSWORD` trước lần khởi động đầu tiên. Mật khẩu đã lưu cho một email được giữ qua các lần khởi động.

## Chạy Go trực tiếp trên Windows

Dùng Go 1.26 và Docker Desktop. Chỉ cần chạy PostgreSQL trong Docker cho chế độ này.

```powershell
Set-Location D:\demogo
docker compose up -d --wait postgres

$env:DATABASE_URL = 'postgres://owsec:local-db-password@127.0.0.1:54329/owsec?sslmode=disable'
$env:DEMO_USER_EMAIL = 'demo@example.com'
$env:DEMO_USER_PASSWORD = 'LocalDemo-123!'
$env:OWSEC_LISTEN = '127.0.0.1:16002'
go run ./src
```

API chạy bằng Go trên Windows ở `http://127.0.0.1:16002`. Ví dụ bên dưới dùng cổng 16001 cho bản Docker. Đổi thành 16002 để gọi bản Windows. Dùng `Ctrl+C` để dừng `go run`.

## Thử ba API bằng PowerShell

```powershell
$base = 'http://127.0.0.1:16001/api/v1'
$body = @{
    userId = 'demo@example.com'
    password = 'LocalDemo-123!'
} | ConvertTo-Json

$session = Invoke-RestMethod -Method Post -Uri "$base/oauth2" -ContentType 'application/json' -Body $body
$token = $session.access_token
$headers = @{ Authorization = "Bearer $token" }

Invoke-RestMethod -Uri "$base/oauth2?me=true" -Headers $headers
Invoke-RestMethod -Method Delete -Uri "$base/oauth2/$token" -Headers $headers
```

Đăng xuất thành công trả `204`. Gọi lại `GET /api/v1/oauth2?me=true` bằng token cũ sẽ nhận `403`. Token có hạn một giờ. PostgreSQL lưu bản băm của token và xóa phiên khi đăng xuất.

## Cấu trúc

- `src/main.go` khởi tạo dịch vụ, PostgreSQL và HTTP server.
- `src/RESTAPI/` khai báo route và controller OAuth2.
- `src/auth_service.go` xử lý xác thực, xem tài khoản và thu hồi phiên.
- `src/storage/` chứa model, schema và truy vấn PostgreSQL.
- `src/RESTObjects/` định nghĩa các đối tượng JSON. `src/framework/` ghi phản hồi HTTP.
- [openpapi/owsec.yaml](openpapi/owsec.yaml) mô tả ba API.

Docker giữ dữ liệu trong volume `postgres_data` khi dừng bằng `docker compose down`.
