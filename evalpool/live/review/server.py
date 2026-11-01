"""Hand-check app for every pool file (evalpool/live and evalpool/out).

Serves index.html, every row of every pool file with the REVIEW.md notes,
and saves each verdict to verdicts.json next to this file. Run with ./run.
"""
import json
import re
from http.server import HTTPServer, SimpleHTTPRequestHandler
from pathlib import Path

HERE = Path(__file__).resolve().parent
LIVE = HERE.parent
VERDICTS = HERE / "verdicts.json"


def review_notes():
    notes, current = {}, None
    for line in (LIVE / "REVIEW.md").read_text().splitlines():
        if line.startswith("## "):
            current = line[3:].strip()
        m = re.match(r"\|\s*(\d+)\s*\|\s*(.+?)\s*\|$", line)
        if current and m:
            notes[f"{current}:{m.group(1)}"] = m.group(2)
    return notes


def rows():
    notes = review_notes()
    out = []
    for path in sorted(LIVE.glob("*.jsonl")) + sorted((LIVE.parent / "out").glob("*.jsonl")):
        for n, line in enumerate(path.read_text().splitlines(), 1):
            r = json.loads(line)
            key = f"{path.name}:{n}"
            out.append({"key": key, "file": path.name, "line": n, "prompt": r["prompt"],
                        "chosen": r["chosen"], "rejected": r["rejected"],
                        "source_url": r["provenance"].get("source_url"), "note": notes.get(key)})
    return out


def load_verdicts():
    return json.loads(VERDICTS.read_text()) if VERDICTS.exists() else {}


class Handler(SimpleHTTPRequestHandler):
    def __init__(self, *a, **kw):
        super().__init__(*a, directory=str(HERE), **kw)

    def send_json(self, obj):
        body = json.dumps(obj).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path == "/api/rows":
            return self.send_json({"rows": rows(), "verdicts": load_verdicts()})
        if self.path in ("/verdicts.json", "/server.py"):
            return self.send_error(404)
        super().do_GET()

    def do_POST(self):
        if self.path != "/api/verdict":
            return self.send_error(404)
        v = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        verdicts = load_verdicts()
        if v.get("status"):
            verdicts[v["key"]] = {k: v[k] for k in ("status", "checks", "note")}
        else:
            verdicts.pop(v["key"], None)
        VERDICTS.write_text(json.dumps(verdicts, indent=1, sort_keys=True) + "\n")
        self.send_json({"ok": True})


if __name__ == "__main__":
    print("Open http://localhost:8765", flush=True)
    HTTPServer(("0.0.0.0", 8765), Handler).serve_forever()
