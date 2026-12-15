"""Q1: isolated local server, five minutes of paced requests. Python 3.9+."""
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from time import monotonic, sleep
import csv
import json
import math
import os
import socket
import subprocess
import sys
import tempfile
import urllib.request as http

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "results"
CARD = "0123456789012345"
PHONE = "+70000000000"
CASES = [
    ("Заблокируйте карту " + CARD, CARD, "", "block"),
    (f"Разблокируйте карту {CARD}, тел. {PHONE}", CARD, PHONE, "unblock"),
    ("Заблокируйте или разблокируйте", "", "", "unknown"),
    ("Позвоните " + PHONE, "", PHONE, "unknown"),
    ("ЗАБЛОКИРУЙТЕ", "", "", "block"),
]
RATE, MINUTES = 500, 5
INTERVAL = 60 / RATE
CLIENT = http.build_opener(http.ProxyHandler({}))


def count(url):
    with CLIENT.open(url + "/metrics", timeout=5) as r:
        key, value = r.read().split()
        if key != b"sms_processed_total":
            raise ValueError("unexpected metric")
        return int(value)


def send(url, index, start):
    text, card, phone, kind = CASES[index % len(CASES)]
    data = json.dumps({"text": text}, ensure_ascii=False).encode()
    req = http.Request(url + "/parse", data, {"Content-Type": "application/json"})
    begin = monotonic()
    status, valid = 0, False
    try:
        with CLIENT.open(req, timeout=60) as r:
            status = r.status
            valid = json.load(r) == dict(card=card, phone=phone, type=kind)
    except (OSError, ValueError) as e:
        status = getattr(e, "code", 0)
    duration = monotonic() - begin
    return (index + 1, index % len(CASES) + 1, begin - start, duration * 1000,
            status, int(valid and status == 200 and duration <= 60))


def exercise(url, audit):
    for _ in range(100):
        try:
            initial = count(url)
            break
        except OSError:
            sleep(0.1)
    else:
        raise RuntimeError("server unavailable")
    jobs = []
    with ThreadPoolExecutor(16) as pool:
        start = monotonic()
        for i in range(RATE * MINUTES):
            sleep(max(0, start + INTERVAL * i - monotonic()))
            jobs.append(pool.submit(send, url, i, start))
        sleep(max(0, start + 60 * MINUTES - monotonic()))
        rows = [job.result() for job in jobs]
    elapsed = monotonic() - start
    delta = count(url) - initial
    log = audit.read_text(encoding="utf-8")
    with (OUT / "requests.csv").open("w", encoding="utf-8", newline="") as f:
        writer = csv.writer(f)
        writer.writerow(["request", "case", "start_s", "latency_ms", "http", "ok"])
        writer.writerows(rows)
    minutes = []
    for i in range(MINUTES):
        batch = [r for r in rows if i * 60 <= r[2] < (i + 1) * 60]
        times = sorted(r[3] for r in batch)
        minutes.append(dict(minute=i+1, sent=len(batch), ok=sum(r[5] for r in batch),
                            p95_ms=round(times[math.ceil(.95*len(times))-1], 3) if times else None))
    markers = sum(m in log for m in [CARD, PHONE] + [case[0] for case in CASES])
    total = len(rows)
    success = all(m["sent"] == m["ok"] == RATE for m in minutes)
    report = dict(seconds=round(elapsed, 3), sent=total, ok=sum(r[5] for r in rows),
                  minutes=minutes, max_ms=round(max(r[3] for r in rows), 3),
                  p95_ms=round(sorted(r[3] for r in rows)[math.ceil(.95*total)-1], 3),
                  metric_delta=delta, records=len(log.splitlines()), audit_markers=markers,
                  passed=success and delta == total == len(log.splitlines()) and not markers)
    output = json.dumps(report, indent=2)
    (OUT / "load.json").write_text(output + "\n", encoding="utf-8")
    print(output)
    if not report["passed"]:
        raise SystemExit(1)


def main():
    OUT.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        audit = Path(tmp) / "audit.log"
        with socket.socket() as s:
            s.bind(("127.0.0.1", 0))
            addr = "127.0.0.1:" + str(s.getsockname()[1])
        env = dict(os.environ, SMS_ADDR=addr, SMS_AUDIT=str(audit))
        with subprocess.Popen([str(Path(sys.argv[1]).resolve())], cwd=ROOT, env=env) as server:
            try:
                exercise("http://" + addr, audit)
            finally:
                server.terminate()


if __name__ == "__main__":
    main()
