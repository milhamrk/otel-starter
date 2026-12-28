<p align="center"><img src="icon.svg" width="82" alt=""></p>
<h1 align="center">OpenTelemetry Starter</h1>
<p align="center">Telusuri request Go melalui OpenTelemetry Collector hingga Jaeger.</p>
<p align="center">
  <a href="https://github.com/milhamrk/otel-starter/actions/workflows/test.yml"><img src="https://github.com/milhamrk/otel-starter/actions/workflows/test.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/milhamrk/otel-starter/releases/latest"><img src="https://img.shields.io/github/v/release/milhamrk/otel-starter?color=4455bb" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-188565" alt="MIT"></a>
</p>
<p align="center">
  <a href="README.md">English</a> · <b>Bahasa Indonesia</b> · <a href="https://github.com/milhamrk/otel-starter/releases/latest">Unduh</a>
</p>

## Mencari sumber request lambat

Satu request dapat memakan waktu lama saat mengecek stok atau menghitung harga. Demo Go ini memperlihatkan kedua tahap tersebut di Jaeger dan menandai kegagalan sebagai error pada span.

## Jalankan demo

Unduh **otel-starter-demo.zip** dari [halaman rilis](https://github.com/milhamrk/otel-starter/releases/latest) dan ekstrak, atau clone repo ini. Untuk demo lengkap, cukup pasang Docker dengan Compose.

```sh
docker compose up -d --build
curl -i http://127.0.0.1:8080/orders
```

Salin nilai header `X-Trace-ID` ke kolom pencarian [Jaeger](http://127.0.0.1:16686). Tunggu beberapa detik hingga batch diterima. Jalankan `python3 scripts/smoke.py` untuk memverifikasi ketiga span secara otomatis.

| Endpoint | Hasil |
| --- | --- |
| `/orders` | Pemeriksaan stok lalu perhitungan harga |
| `/orders?mode=slow` | Pemeriksaan stok memakan waktu 350 ms |
| `/orders?mode=error` | Respons 503 dan event kegagalan pada span stok |
| `/ping` | Respons pong |
| `/hello?name=Ilham` | Salam dalam teks biasa |

## Pengembangan lokal

Matikan layanan dengan `docker compose down`. Jalankan `docker compose up -d jaeger otel-collector`, lalu gunakan binary rilis atau `go run .` dengan Go 1.26 ke atas. Default lokal menggunakan `127.0.0.1:8080` untuk HTTP dan `http://127.0.0.1:4317` untuk OTLP gRPC.

Atur `HTTP_ADDR`, `OTEL_SERVICE_NAME`, atau `OTEL_EXPORTER_OTLP_ENDPOINT` sesuai kebutuhan. Endpoint khusus `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` lebih diutamakan. Header W3C `traceparent` menyambungkan request ke trace sebelumnya.

## Batasan

Data pesanan berupa simulasi. Jaeger menggunakan penyimpanan sementara dan koneksi OTLP lokal tanpa TLS. Gunakan untuk pengembangan lokal. Pengujian unit dan penerima gRPC lokal dapat dijalankan tanpa Docker.

## Kontribusi

Jalankan `go test ./...` sebelum mengirim perubahan. Untuk laporan bug, sertakan langkah reproduksi dan contoh sintetis tanpa data pribadi.

## Lisensi

[MIT](LICENSE) · Ilham Karyanto
