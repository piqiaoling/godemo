"""简易压测：uv run python stage08-capstone/contract/bench.py http://127.0.0.1:8080 500 8"""

import statistics
import sys
import time
from concurrent.futures import ThreadPoolExecutor

import httpx2


def bench(base_url: str, total: int, concurrency: int, path: str = "/healthz") -> None:
    url = base_url.rstrip("/") + path

    def one(_: int) -> float:
        start = time.perf_counter()
        with httpx2.Client(timeout=10.0) as client:
            resp = client.get(url)
            assert resp.status_code == 200
        return (time.perf_counter() - start) * 1000

    start = time.perf_counter()
    with ThreadPoolExecutor(max_workers=concurrency) as pool:
        latencies = list(pool.map(one, range(total)))
    elapsed = time.perf_counter() - start
    latencies.sort()
    p50 = statistics.median(latencies)
    p99 = latencies[min(len(latencies) - 1, int(len(latencies) * 0.99))]
    print(
        f"{base_url} {path}: requests={total} concurrency={concurrency} "
        f"rps={total / elapsed:.1f} p50={p50:.2f}ms p99={p99:.2f}ms"
    )


if __name__ == "__main__":
    base = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8080"
    count = int(sys.argv[2]) if len(sys.argv) > 2 else 500
    conc = int(sys.argv[3]) if len(sys.argv) > 3 else 8
    bench(base, count, conc)
