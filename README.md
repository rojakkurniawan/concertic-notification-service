# Concertic Notification Service

Layanan pengirim email Concertic. Service ini menerima pesan RabbitMQ dari Order Service, lalu mengirim email HTML melalui SMTP.

## Features

- Email petunjuk pembayaran saat pesanan menunggu dibayar
- Email pesanan kedaluwarsa saat batas waktu pembayaran habis
- Email bukti pembayaran setelah pesanan lunas
- Email tiket ke pemilik akun, lengkap dengan kode QR
- Email satu tiket ke peserta lain
- Health dan readiness probe
- Prometheus metrics
- Docker support

## Tech Stack

- Go
- Gin
- RabbitMQ
- SMTP
- Mailpit
- Zerolog
- Prometheus
- Docker

## Requirements

Pastikan tools dan dependensi berikut sudah tersedia:

- Go sesuai versi pada `go.mod` untuk menjalankan aplikasi secara lokal
- Docker dan Docker Compose
- GNU Make
- RabbitMQ yang digunakan oleh Concertic Order Service

## Environment Configuration

Salin `.env.example` menjadi `.env`:

```powershell
Copy-Item .env.example .env
```

Konfigurasi utama:

```env
APP_NAME=concertic-notification-service
APP_VERSION=1.0.0

GIN_MODE=debug
HTTP_PORT=8083

LOG_LEVEL=debug

RABBITMQ_URL=amqp://concertic:concertic@localhost:5672/

SMTP_HOST=localhost
SMTP_PORT=1025
SMTP_FROM=noreply@concertic.local
SMTP_USERNAME=
SMTP_PASSWORD=
SMTP_TLS=false

METRICS_ENABLED=true
```

`RABBITMQ_URL` harus mengarah ke RabbitMQ yang sama dengan Order Service. Notification Service tidak menyimpan pesanan dan tidak menyediakan endpoint login.

`SMTP_HOST` dan `SMTP_PORT` mengarah ke Mailpit saat pengembangan. Antarmuka Mailpit ada di [http://localhost:8025](http://localhost:8025). Biarkan `SMTP_USERNAME` dan `SMTP_PASSWORD` kosong, serta `SMTP_TLS=false`.

Untuk SMTP produksi, isi host, port, pengirim, username, dan password penyedia, lalu set `SMTP_TLS=true`. Port `587` memakai STARTTLS. Port `465` memakai TLS implisit.

## Running with Docker

Pastikan RabbitMQ Order Service sudah berjalan dan dapat diakses melalui port `5672` pada host.

Jalankan stack Notification Service:

```powershell
make compose-up
```

Perintah ini membangun aplikasi dan menjalankan Mailpit serta Notification Service. RabbitMQ tidak disediakan dalam Docker Compose proyek ini.

Pada konfigurasi Docker Compose saat ini, aplikasi menggunakan:

- RabbitMQ melalui `host.docker.internal:5672`.
- SMTP Mailpit melalui `mailpit:1025` di jaringan Docker.

Nilai `RABBITMQ_URL`, `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, dan `SMTP_TLS` untuk container ditetapkan di `docker-compose.yml` dan menimpa nilai pada `.env`, sehingga container lokal tetap memakai Mailpit tanpa autentikasi.

Lihat status container:

```powershell
make compose-ps
```

Lihat log:

```powershell
make compose-logs
```

Hentikan stack Notification Service:

```powershell
make compose-down
```

Aplikasi tersedia di [http://localhost:8083](http://localhost:8083). Kotak masuk Mailpit tersedia di [http://localhost:8025](http://localhost:8025).

## Running Locally

Pastikan RabbitMQ sudah berjalan dan `RABBITMQ_URL` pada `.env` mengarah ke RabbitMQ tersebut.

Jalankan Mailpit:

```powershell
make compose-up-deps
```

Jalankan aplikasi:

```powershell
make run
```

## HTTP Endpoints

| Method | Path | Description |
| --- | --- | --- |
| GET | `/healthz` | Proses aplikasi hidup |
| GET | `/readyz` | RabbitMQ dan SMTP dapat dihubungi |
| GET | `/metrics` | Metrik Prometheus, jika `METRICS_ENABLED=true` |

## RabbitMQ

Exchange direct: `concertic.notification`.

| Queue | Pengirim | Email |
| --- | --- | --- |
| `order.pending` | Order Service, setelah stok terpesan | Petunjuk pembayaran |
| `order.expired` | Order Service, setelah batas waktu habis | Pesanan kedaluwarsa |
| `order.paid` | Order Service, setelah pembayaran dikonfirmasi | Bukti pembayaran, tiket pemilik akun, dan tiket peserta lain |

Subjek email memakai nama event dan nomor pesanan dalam huruf besar. Satu pesanan boleh berisi beberapa event. Nama event digabung dengan koma.

Waktu di email ditampilkan dalam WIB. Kode tiket dikirim sebagai gambar QR PNG yang dilampirkan di dalam email, plus teks kode di bawahnya.

## Development Commands

```powershell
make help
make deps
make format
make build
make run
```
