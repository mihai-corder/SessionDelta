"""Black-box rolling-window test for the extracted Windows CLI, about 330 s.

All mutations below happen in a freshly generated temporary fixture. No
existing Codex root, credentials or session data are used.
"""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time

if not __debug__:
    raise RuntimeError("assertions must be enabled")
exe = Path(sys.argv[1]).resolve(strict=True)
ids = ["facade01-1111-4111-8111-000000000001", "facade01-1111-4111-8111-000000000002"]
env = {k: v for k, v in os.environ.items() if not k.startswith("CODEX_")}
with tempfile.TemporaryDirectory(prefix="SessionDelta-synth-") as tmp:
    root = Path(tmp)
    sessions = root / "sessions"
    archive = root / "archived_sessions"
    sessions.mkdir()
    archive.mkdir()
    files = [sessions / "root.jsonl", sessions / "task.jsonl", root / "shared.sqlite"]
    for i, name in enumerate(ids):
        meta = dict(id=name, session_id=ids[0], source="cli")
        if i:
            meta.update(parent_thread_id=ids[0],
                        source={"subagent": {"thread_spawn": {"parent_thread_id": ids[0]}}})
        header = json.dumps({"type": "session_meta", "payload": meta}) + "\n"
        files[i].write_bytes(header.encode("ascii"))
    files[2].write_bytes(b"SD_CANARY_DB")
    initial = [f.stat().st_size for f in files]
    sizes = [initial[:]]
    start = time.monotonic()
    print("started", time.strftime("%H:%M:%S"), flush=True)
    with subprocess.Popen([exe, "watch", "--metadata", "--tree", "--json", "--samples", "23",
                           "--home", tmp], stdout=subprocess.PIPE, cwd=exe.parent, env=env,
                          creationflags=subprocess.CREATE_NO_WINDOW) as p:
        try:
            for i in range(23):
                line = p.stdout.readline()
                assert line and not any(m in line for m in (b"SD_CANARY", b"facade01", root.name.encode()))
                data = json.loads(line)
                assert not data["coverage_gaps"] and not data.get("event")
                assert len(data["groups"]) == 1 and len(data["shared"]) == 1
                g, db = data["groups"][0], data["shared"][0]
                main, child = g["members"]
                assert main["kind"] == "main" and child["kind"] == "spawn" and child["parent"] == g["id"]
                assert g["archived_files"] == int(i >= 6)
                assert [main["bytes"], child["bytes"], db["bytes"]] == sizes[i]
                if i < 20:
                    assert data["status"] == "warming_up" and "trend" not in g
                else:
                    assert data["status"] == "ready"
                    for steps, metric in [(4, "net_1m"), (20, "net_5m")]:
                        a, b, c = [end-begin for end, begin in zip(sizes[i], sizes[i-steps])]
                        assert [row["trend"][metric] for row in (main, child, g, db)] == [a, b, a+b, c]
                    print("sample", i+1, "root", a, "child", b, "group", a+b, "db", c, flush=True)
                if i == 22:
                    break
                if i == 5:
                    files[1] = files[1].rename(archive / "moved.jsonl")
                # Byte lengths grow with each tick, so stale windows cannot pass.
                expected = sizes[-1][:]
                for j, f in enumerate(files):
                    payload = b'{"synthetic":"SD_CANARY_BODY' + b'x'*((i+1)*(j+1)*31) + b'"}\n'
                    with f.open("ab") as stream:
                        stream.write(payload)
                    expected[j] += len(payload)
                sizes.append(expected)
            assert p.wait(timeout=10) == 0
        finally:
            if p.poll() is None:
                p.terminate()
    print("23 observations verified in", round(time.monotonic()-start, 2), "seconds")
