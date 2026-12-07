"""Run against a local server with a separate audit file."""
import concurrent.futures
import json
import time
import urllib.request

def request(_):
    start = time.perf_counter()
    req = urllib.request.Request("http://127.0.0.1:8080/parse",
        data=json.dumps({"text":"Заблокировать карту 1234"}).encode(),
        headers={"Content-Type":"application/json"})
    with urllib.request.urlopen(req, timeout=5) as response:
        if json.load(response) != {"card":"","phone":"","type":"block"}:
            raise ValueError("Unexpected result")
    return time.perf_counter() - start

if __name__ == "__main__":
    start = time.perf_counter()
    with concurrent.futures.ThreadPoolExecutor(max_workers=16) as pool:
        times = sorted(pool.map(request, range(500)))
    elapsed = time.perf_counter() - start
    print(f"500 responses in {elapsed:.2f}s, p95={times[474]:.3f}s")
    raise SystemExit(int(elapsed > 60))
