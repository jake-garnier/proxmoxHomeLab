#!/usr/bin/env python3
"""Tiny HTTP server serving vnstat JSON on the tailnet only.

Binds this node's Tailscale IP (auto-discovered) and never the public one, so
the stats are only reachable from inside the tailnet.
"""
import json
import os
import subprocess
import sys
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

PORT = int(os.environ.get("TRAFFIC_PORT", "9090"))


def _ts_tailscale_ip() -> str:
    """First Tailscale IPv4 of this node (100.64.0.0/10)."""
    try:
        out = subprocess.run(
            ["tailscale", "ip", "-4"], capture_output=True, text=True, timeout=10
        ).stdout.strip()
        for line in out.splitlines():
            if line.startswith("100."):
                return line.strip()
    except Exception:
        pass
    return ""


def _discover_bind_ip() -> str:
    """Node's tailnet IP, retrying briefly at boot; env override wins.

    Exits non-zero if tailscaled never reports an IP so systemd restarts us
    (Restart=on-failure) instead of silently binding loopback.
    """
    override = os.environ.get("TRAFFIC_BIND_IP", "")
    if override:
        return override
    for _ in range(60):
        ip = _ts_tailscale_ip()
        if ip:
            return ip
        time.sleep(1)
    sys.exit("no tailscale IP found; refusing to bind")


BIND_IP = _discover_bind_ip()


def get_traffic():
    try:
        result = subprocess.run(
            ["/usr/local/bin/exit-traffic.sh"],
            capture_output=True, text=True, timeout=5
        )
        if result.returncode != 0:
            return {"error": "exit-traffic.sh failed", "stderr": result.stderr}
        return json.loads(result.stdout)
    except subprocess.TimeoutExpired:
        return {"error": "exit-traffic.sh timeout"}
    except Exception as e:
        return {"error": str(e)}


def get_uptime():
    try:
        with open("/proc/uptime") as f:
            return float(f.read().split()[0])
    except Exception:
        return 0.0


def get_conntrack():
    try:
        with open("/proc/sys/net/netfilter/nf_conntrack_count") as f:
            cur = int(f.read().strip())
        with open("/proc/sys/net/netfilter/nf_conntrack_max") as f:
            mx = int(f.read().strip())
        return {"current": cur, "max": mx, "pct": round(100.0 * cur / mx, 1)}
    except Exception:
        return {}


class Handler(BaseHTTPRequestHandler):
    timeout = 5  # drop clients that connect and send nothing

    def log_message(self, format, *args):
        pass

    def _send_json(self, payload, status=200):
        body = json.dumps(payload).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path == "/" or self.path == "/traffic":
            traffic = get_traffic()
            self._send_json({
                "traffic": traffic,
                "conntrack": get_conntrack(),
                "uptime_s": get_uptime(),
                "server_time": time.time(),
            })
        elif self.path == "/health":
            self._send_json({"ok": True})
        else:
            self._send_json({"error": "not found"}, 404)


if __name__ == "__main__":
    server = ThreadingHTTPServer((BIND_IP, PORT), Handler)
    print("Traffic server listening on http://%s:%d" % (BIND_IP, PORT))
    server.serve_forever()
