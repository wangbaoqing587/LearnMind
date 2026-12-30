"""Run the packaged server twice in an isolated directory using loopback mail."""
import contextlib
import json
import os
from pathlib import Path
import re
import socket
import socketserver
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request


class TestMailbox(socketserver.StreamRequestHandler):
    """Capture mail issued only by this isolated test server."""
    def handle(self):
        def reply(text):
            self.wfile.write(text.encode() + b"\r\n")

        reply("220 localhost")
        while True:
            line = self.rfile.readline(8192)
            if not line:
                return
            command = line.split()[0].upper()
            if command == b"DATA":
                reply("354 ready")
                message = bytearray()
                while True:
                    part = self.rfile.readline(8192)
                    if part in (b".\r\n", b""):
                        break
                    message.extend(part)
                self.server.last_message = message.decode()
                reply("250 accepted")
            elif command == b"QUIT":
                reply("221 closing")
                return
            else:
                reply("250 OK")


def post(host, path, body, token=""):
    headers = {"Content-Type": "application/json", "Authorization": "Bearer " + token}
    req = urllib.request.Request(host + "/api/v1/" + path, json.dumps(body).encode(), headers)
    with urllib.request.urlopen(req, timeout=10) as response:
        return json.load(response)


@contextlib.contextmanager
def start(binary, data, mailbox):
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        addr = "127.0.0.1:" + str(sock.getsockname()[1])
    host = "http://" + addr
    env = {k: v for k, v in os.environ.items() if not k.startswith(("LEARNMIND_", "SMTP_", "SYSTEM_AES_KEY"))}
    env.update(LEARNMIND_DATA=str(data), LEARNMIND_ADDR=addr, SMTP_HOST="127.0.0.1",
               SMTP_FROM="learnmind@example.invalid", SMTP_PORT=str(mailbox.server_address[1]), PUBLIC_URL=host)
    p = subprocess.Popen([str(binary)], env=env)
    try:
        for _ in range(100):
            if p.poll() is not None:
                raise RuntimeError("packaged service exited early")
            try:
                with urllib.request.urlopen(host + "/health", timeout=1) as response:
                    assert json.load(response)["status"] == "ok"
                break
            except urllib.error.URLError:
                time.sleep(.1)
        with urllib.request.urlopen(host, timeout=2) as response:
            assert b"/assets/" in response.read()
        yield host
    finally:
        if p.poll() is None:
            p.terminate()
            p.wait(timeout=15)


def check(binary, root, mailbox):
    data = root / "trial"
    email = "release@example.invalid"
    with start(binary, data, mailbox) as host:
        issued = post(host, "account", dict(Action="verify", Email=email))
        assert "LocalCode" not in issued
        code = re.search(r"验证码为 (\w+)", mailbox.last_message).group(1)
        user = post(host, "account", dict(Action="register", Email=email, Code=code, Password="example-test-only"))
        for kind, count in (("chat", 27), ("embedding", 20), ("rerank", 17)):
            catalog = urllib.request.Request(
                host + "/api/v1/models/providers?model_type=" + kind,
                headers={"Authorization": "Bearer " + user["Token"]},
            )
            with urllib.request.urlopen(catalog, timeout=10) as response:
                providers = json.load(response)["data"]
            assert len(providers) == count and providers[0]["value"] == "generic"
            assert all(kind in p["modelTypes"] for p in providers)
        library = post(host, "libraries", {"Name": "离线备份演练"}, user["Token"])
    snapshots = list((data / "backups").glob("????-??-??"))
    assert len(snapshots) == 1
    target = root / "restored data"
    subprocess.run([str(binary), "-restore", str(snapshots[0]), "-into", str(target)], check=True)
    with start(binary, target, mailbox) as host:
        try:
            post(host, "workspace", {}, user["Token"])
            raise AssertionError("old session still valid")
        except urllib.error.HTTPError as e:
            assert e.code == 401
        post(host, "account", dict(Action="forgot", Email=email))
        reset = re.search(r"/#reset=(\w+)", mailbox.last_message).group(1)
        post(host, "account", dict(Action="reset", Email=email, Code=reset, Password="new-test-only"))
        session = post(host, "account", dict(Action="login", Email=email, Password="new-test-only"))
        result = post(host, "workspace", {}, session["Token"])
        assert result["Libraries"][0]["ID"] == library["ID"]
    print(binary, "OK health / assets / catalog / SMTP / backup / restore / password reset / library")


if __name__ == "__main__":
    with socketserver.TCPServer(("127.0.0.1", 0), TestMailbox) as box:
        threading.Thread(target=box.serve_forever, daemon=True).start()
        for path in sys.argv[1:]:
            with tempfile.TemporaryDirectory(prefix="learnmind-release-") as temp:
                check(Path(path).resolve(), Path(temp), box)
        box.shutdown()
