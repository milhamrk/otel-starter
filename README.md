<p align="center"><img src="icon.svg" width="82" alt=""></p>
<h1 align="center">OpenTelemetry Starter</h1>
<p align="center">Follow a Go request through the OpenTelemetry Collector to Jaeger, including slow and failed requests.</p>
<p align="center">
  <a href="https://github.com/milhamrk/otel-starter/actions/workflows/test.yml"><img src="https://github.com/milhamrk/otel-starter/actions/workflows/test.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/milhamrk/otel-starter/releases/latest"><img src="https://img.shields.io/github/v/release/milhamrk/otel-starter?color=4455bb" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-188565" alt="MIT"></a>
</p>
<p align="center">
  <b>English</b> · <a href="README.id.md">Bahasa Indonesia</a> · <a href="https://github.com/milhamrk/otel-starter/releases/latest">Download</a>
</p>

[Download the demo](https://github.com/milhamrk/otel-starter/releases/latest) for Docker Compose or choose a standalone service binary for your platform. The binary still needs a Collector and Jaeger. Use the command below to run the full stack from source.

```mermaid
flowchart LR
  A[Go HTTP service] ---|OTLP gRPC| B[Collector]
  B ---|OTLP gRPC| C[Jaeger]
  C --- D[Trace viewer]
```

## Run the demo

Install Docker with Compose v2 or newer. No local Go installation is needed for this path.

```sh
git clone https://github.com/milhamrk/otel-starter.git
cd otel-starter
docker compose up -d --build
curl -i http://127.0.0.1:8080/orders
```

Copy the `X-Trace-ID` response header into the search box in [Jaeger](http://127.0.0.1:16686). Allow a few seconds for the batches to arrive. Alternatively, run `python3 scripts/smoke.py` to send a request, verify all three spans and print a direct link.

| Request | What to look for |
| --- | --- |
| `GET /orders` | A server span with two sequential child spans |
| `GET /orders?mode=slow` | The simulated inventory lookup grows from 20 ms to 350 ms |
| `GET /orders?mode=error` | A 503 response, an exception event on inventory and no pricing span |
| `GET /ping` | A simple `pong` with a trace ID |
| `GET /hello?name=Ilham` | A plain text greeting |

The order endpoint only simulates reads. The demo uses in-memory storage and local plaintext OTLP. Keep it on a development machine. Stop the stack with `docker compose down`.

## Follow a request across services

```sh
curl -i -H 'traceparent: 00-1234567890abcdef1234567890abcdef-1111111111111111-01' http://127.0.0.1:8080/orders
```

The response carries the same trace ID. The supplied parent lives outside this example, so Jaeger may display a missing parent. Use a different trace ID for each independent request.

## Develop locally

With Go 1.26 or newer, start only the dependencies to keep port 8080 available. Run `docker compose down` first if you started the full stack.

```sh
docker compose up -d jaeger otel-collector
go run .
```

| Setting | Local default |
| --- | --- |
| `HTTP_ADDR` | `127.0.0.1:8080` |
| `OTEL_SERVICE_NAME` | `otel-starter` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `http://127.0.0.1:4317` |
| `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` | Overrides the general endpoint when set |

Start at [the HTTP handlers](handlers/http_handlers.go) for propagation and child spans, [the provider](tracing/tracer.go) for batching and [main.go](main.go) for graceful shutdown.

`go test ./...` and `go vet ./...` run without Docker. Tests use an in-memory span recorder and a loopback gRPC receiver. CI also exercises the complete Compose stack.

## Contributing

Run `go test ./...` before opening a pull request. For bug reports, include steps to reproduce and a synthetic example free of personal data.

## License

[MIT](LICENSE) · Ilham Karyanto
