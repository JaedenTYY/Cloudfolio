"""Read-only checks for the team's own CloudFolio release. Python 3 standard library."""
import argparse
import http.client
import json
import math
import re
import ssl
import sys
import time
from concurrent.futures import ThreadPoolExecutor
from threading import Barrier, Event
from urllib.parse import urlsplit

TLS = ssl.create_default_context()


def report(**values):
    print(json.dumps(dict(utc=time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), **values)), flush=True)


def require(ok, message):
    if not ok:
        raise ValueError(message)


def get(origin, path, release, types):
    if origin.scheme == "https":
        conn = http.client.HTTPSConnection(origin.hostname, origin.port, timeout=5, context=TLS)
    else:
        conn = http.client.HTTPConnection(origin.hostname, origin.port, timeout=5)
    try:
        conn.request("GET", path)
        response = conn.getresponse()
        require(response.status == 200, f"unexpected HTTP {response.status}")
        require(response.getheader("X-Release") == release, "unexpected release")
        require(response.headers.get_content_type() in types, "unexpected content type")
        data = response.read(4_000_001)
        if response.getheader("Content-Length") is not None:
            require(len(data) == int(response.getheader("Content-Length")), "truncated response")
        require(0 < len(data) <= 4_000_000, "empty or oversized response")
        return data, response.getheader("X-Served-By")
    finally:
        conn.close()


def check_release(origin, release):
    health, server = get(origin, "/healthz", release, {"application/json"})
    status = json.loads(health)
    require(status.get("status") == "ok" and status.get("service") == "cloudfolio", "health check failed")
    html, _ = get(origin, "/", release, {"text/html"})
    require(b"<title>CloudFolio</title>" in html, "unexpected HTML")
    files = re.findall(rb'(?:src|href)="(/assets/[-.\w]+\.(?:js|css))"', html)
    require({path.rsplit(b".", 1)[1] for path in files} == {b"css", b"js"}, "missing JS or CSS")
    for path in set(files):
        types = {"text/css"} if path.endswith(b".css") else {"text/javascript", "application/javascript"}
        data, _ = get(origin, path.decode("ascii"), release, types)
        require(not data.lstrip().startswith(b"<"), "HTML in asset response")
    report(check="release", release=release, server=server, assets=len(set(files)))
    return html


def stats(samples):
    elapsed = sorted(seconds for seconds, ok in samples)
    failed = sum(not ok for seconds, ok in samples)
    p95 = elapsed[math.ceil(len(elapsed) * .95) - 1]
    return dict(attempts=len(samples), failed=failed, p95_ms=round(p95 * 1000, 3),
                passed=p95 < 1 and failed * 100 < len(samples))


def measure(read):
    # Separate workers start together. Include TLS setup and failed connections.
    ready = Barrier(20, timeout=15)

    def reader(_):
        ready.wait()
        results = []
        for _ in range(10):
            start = time.monotonic()
            ok = read()
            results.append((time.monotonic() - start, ok))
        return results

    start = time.monotonic()
    with ThreadPoolExecutor(max_workers=20) as pool:
        samples = [entry for batch in pool.map(reader, range(20)) for entry in batch]
    return dict(readers=20, duration_s=round(time.monotonic() - start, 3), **stats(samples))


def scale(read, seconds):
    # Stagger 12 workers. No catch-up bursts if a request takes over a second.
    start = time.monotonic()
    stopped = Event()
    report(check="scaling-start", max_rps=12)

    def worker(index):
        count = 0
        stopped.wait(index / 12)
        while not stopped.is_set() and time.monotonic() - start < seconds:
            tick = time.monotonic()
            if not read():
                stopped.set()
                break
            count += 1
            stopped.wait(max(0, tick + 1 - time.monotonic()))
        return count

    with ThreadPoolExecutor(max_workers=12) as pool:
        total = sum(pool.map(worker, range(12)))
    report(check="scaling-end", successes=total, stopped=stopped.is_set(),
           duration_s=round(time.monotonic() - start, 3))
    require(not stopped.is_set(), "scaling stopped after an unexpected response")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("origin", help="team HTTPS origin or HTTP localhost")
    parser.add_argument("release", help="expected X-Release (local for make build)")
    parser.add_argument("--slug", help="published synthetic portfolio for read checks")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--performance", action="store_true", help="20 readers per route, ten GETs each")
    mode.add_argument("--watch", action="store_true", help="sample availability for up to 11 minutes")
    mode.add_argument("--scale", action="store_true", help="at most 12 page GETs/s for five minutes")
    args = parser.parse_args()
    origin = urlsplit(args.origin)
    require(origin.hostname and origin.username is None and origin.path in ("", "/")
            and not origin.query and not origin.fragment, "expected an origin without credentials or paths")
    require(origin.scheme == "https" or (origin.scheme == "http" and
            origin.hostname in ("localhost", "127.0.0.1", "::1")), "HTTPS required outside loopback")
    require(re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,63}", args.release), "invalid release")
    html = check_release(origin, args.release)
    if not args.slug:
        require(not (args.performance or args.watch or args.scale), "supply --slug for this test")
        return
    require(3 <= len(args.slug) <= 40 and re.fullmatch(r"[a-z0-9]+(-[a-z0-9]+)*", args.slug), "invalid slug")
    api = "/api/v1/public/" + args.slug
    snapshot, _ = get(origin, api, args.release, {"application/json"})
    require(json.loads(snapshot).get("profile", {}).get("displayName"), "missing public profile")

    def sample(path, mime, expected):
        try:
            data, server = get(origin, path, args.release, {mime})
            return data == expected, server
        except (OSError, http.client.HTTPException, ValueError):
            return False, None

    passed = True
    for name, path, mime, expected in [
        ("page", "/p/" + args.slug, "text/html", html),
        ("api", api, "application/json", snapshot),
    ]:
        require(sample(path, mime, expected)[0], f"unexpected {name} content")
        if args.performance:
            result = measure(lambda: sample(path, mime, expected)[0])
            report(check=name, **result)
            passed &= result["passed"]
    require(passed, "performance targets missed")
    if args.scale:
        scale(lambda: sample("/p/" + args.slug, "text/html", html)[0], 300)
    elif args.watch:
        start = time.monotonic()
        while time.monotonic() - start < 660:
            tick = time.monotonic()
            ok, server = sample(api, "application/json", snapshot)
            report(check="public-read", elapsed_s=round(time.monotonic() - start, 2), ok=ok, server=server)
            time.sleep(max(0, tick + 1 - time.monotonic()))
    else:
        report(check="public-read", ok=True)


if __name__ == "__main__":
    try:
        main()
    except (OSError, http.client.HTTPException, ValueError, AttributeError) as exc:
        sys.exit(f"Verification failed: {exc}")
