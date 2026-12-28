"""Send a real request and wait for its spans in the local Jaeger query API."""
import json
import time
from urllib.request import urlopen


def wait_for(operation, seconds=60):
    deadline = time.monotonic() + seconds
    last = None
    while time.monotonic() < deadline:
        try:
            return operation()
        except (OSError, ValueError, KeyError) as err:
            last = err
            time.sleep(1)
    raise SystemExit(f"{operation.__name__} timed out: {last}")


def get_trace_id():
    with urlopen("http://127.0.0.1:8080/orders", timeout=4) as response:
        trace_id = response.headers.get("X-Trace-ID")
        if not trace_id or len(trace_id) != 32:
            raise ValueError("missing X-Trace-ID")
        return trace_id


def check_trace():
    url = f"http://127.0.0.1:16686/api/traces/{trace_id}"
    with urlopen(url, timeout=4) as response:
        traces = json.load(response).get("data") or []
    names = {
        span["operationName"]
        for trace in traces for span in trace["spans"]
        if span["traceID"] == trace_id
    }
    missing = {"GET /orders", "inventory.lookup", "pricing.quote"} - names
    if missing:
        raise ValueError(f"waiting for {missing} in {trace_id}")


if __name__ == "__main__":
    trace_id = wait_for(get_trace_id)
    wait_for(check_trace)
    print(f"Verified http://127.0.0.1:16686/trace/{trace_id}")
