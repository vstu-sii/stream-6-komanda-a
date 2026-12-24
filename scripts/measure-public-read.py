"""Локальная проверка чтения одного учебного события. Запускать из корня проекта."""
import concurrent.futures
import json
import math
import os
import pathlib
import platform
import socket
import statistics
import subprocess
import tempfile
import time
import urllib.request
import uuid

ROOT = pathlib.Path.cwd()
FIXTURES = ROOT / "testdata" / "et-1"
HTTP = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def request(url, data=None, headers=None):
    query = urllib.request.Request(url, data=data, headers=headers or {})
    with HTTP.open(query, timeout=5) as response:
        if response.status not in (200, 201):
            raise RuntimeError(f"HTTP {response.status}")
        return json.load(response)


def load_sample(origin):
    samples = json.loads((FIXTURES / "announcements.json").read_text(encoding="utf-8"))
    sample = next(row for row in samples["cases"] if row["id"] == "two-prices")
    boundary = uuid.uuid4().hex
    fields = [
        f'--{boundary}\r\nContent-Disposition: form-data; name="text"\r\n\r\n'.encode(),
        sample["sourceText"].encode(),
        f'\r\n--{boundary}\r\nContent-Disposition: form-data; name="image"; filename="cover.png"\r\n'.encode(),
        b'Content-Type: image/png\r\n\r\n',
        (FIXTURES / samples["image"]).read_bytes(),
        f'\r\n--{boundary}--\r\n'.encode(),
    ]
    reply = request(origin + "/api/events", b"".join(fields),
                    {"Content-Type": f"multipart/form-data; boundary={boundary}"})
    if reply["card"] != sample["expectedConfirmed"] or len(reply["previews"]) != 5:
        raise ValueError("Карточка или количество вариантов не совпали с эталоном")
    path = "/events/" + reply["id"]
    request(origin + "/api" + path + "/publish", json.dumps({"revision": reply["revision"]}).encode(),
            {"Content-Type": "application/json", "Authorization": "Bearer " + reply["editToken"]})
    return origin + "/api/public" + path, sample["expectedConfirmed"]


def measure(url, expected, workers, count=120):
    def read_one(_):
        start = time.perf_counter()
        try:
            if request(url) != expected:
                return None
        except (OSError, ValueError, RuntimeError):
            return None
        return (time.perf_counter() - start) * 1000

    with concurrent.futures.ThreadPoolExecutor(max_workers=workers) as pool:
        start = time.perf_counter()
        samples = list(pool.map(read_one, range(count)))
        duration = time.perf_counter() - start
    valid = sorted(x for x in samples if x is not None)
    if not valid:
        raise RuntimeError("Нет успешных чтений")
    return {
        "clients": workers, "requests": count, "errors": count - len(valid),
        "correct_per_sec": round(len(valid) / duration, 1),
        "median_ms": round(statistics.median(valid), 2),
        "p95_ms": round(valid[math.ceil(0.95 * len(valid)) - 1], 2),
    }


def main():
    with tempfile.TemporaryDirectory(prefix="sii-read-") as work:
        binary = pathlib.Path(work) / ("server.exe" if os.name == "nt" else "server")
        subprocess.run(["go", "-C", "backend", "build", "-o", str(binary), "./cmd/server"], check=True)
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            address = f"127.0.0.1:{sock.getsockname()[1]}"
        origin = "http://" + address
        with subprocess.Popen([str(binary), "-addr", address, "-db", "measure.sqlite", "-public-base", origin],
                              cwd=work, creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0)) as server:
            try:
                for _ in range(100):
                    if server.poll() is not None:
                        raise RuntimeError("Сервер завершился при запуске")
                    try:
                        if request(origin + "/api/health")["status"] == "ok":
                            break
                    except OSError:
                        time.sleep(0.05)
                else:
                    raise RuntimeError("Сервис не запустился")
                url, expected = load_sample(origin)
                if request(url) != expected:
                    raise ValueError("Проверка прогрева не пройдена")
                batches = [measure(url, expected, n) for n in (1, 4, 8)]
                print(json.dumps({"system": platform.system(), "python": platform.python_version(),
                                  "batches": batches}, indent=2))
                if any(batch["errors"] for batch in batches):
                    raise SystemExit(1)
            finally:
                server.terminate()
                server.wait(timeout=10)


if __name__ == "__main__":
    main()
