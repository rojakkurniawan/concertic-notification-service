# Concertic Notification Service

Layanan pengirim email Concertic. Service ini menerima pesan RabbitMQ dari Order Service, lalu mengirim email HTML melalui SMTP.

## Features

- Email petunjuk pembayaran saat pesanan menunggu dibayar
- Email pesanan kedaluwarsa saat batas waktu pembayaran habis
- Email bukti pembayaran dan tiket setelah pesanan lunas
- Health probe, Prometheus metrics, dan Docker

## Tech Stack

Go, Gin, RabbitMQ, SMTP, Zerolog, Prometheus, Docker.

## Requirements

- Go
- Docker dan Docker Compose
- GNU Make

## Environment Configuration

```powershell
Copy-Item .env.example .env
```

Isi environment mengikuti `.env.example`.

## Running with Docker

```powershell
make compose-up
make compose-ps
make compose-logs
make compose-down
```

Aplikasi tersedia di [http://localhost:8083](http://localhost:8083). Kotak masuk Mailpit tersedia di [http://localhost:8025](http://localhost:8025).

## Running Locally

```powershell
make compose-up-deps
make run
```

## Development Commands

```powershell
make format
make deps
make build
```

## RabbitMQ

Exchange direct: `concertic.notification`.

| Perintah | Keterangan |
| --- | --- |
| `order.pending` | Mengirim email petunjuk pembayaran |
| `order.expired` | Mengirim email pesanan kedaluwarsa |
| `order.paid` | Mengirim email bukti pembayaran, tiket pemilik akun, dan tiket peserta lain |

## Health Check

| Method | Path | Keterangan |
| --- | --- | --- |
| GET | `/healthz` | Proses aplikasi hidup |
| GET | `/readyz` | RabbitMQ dan SMTP dapat dihubungi |
| GET | `/metrics` | Metrik Prometheus, jika `METRICS_ENABLED=true` |
