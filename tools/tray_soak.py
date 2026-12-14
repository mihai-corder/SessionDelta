"""Sample private working set, CPU time and TCP endpoints for an owned synthetic tray test.
Requires psutil. Run after connecting with both switches enabled and hiding the panel.
"""
import argparse
import datetime
import hashlib
import json
import statistics
import time
from pathlib import Path

import psutil

p = argparse.ArgumentParser()
p.add_argument("pid", type=int)
p.add_argument("fixture", type=Path)
p.add_argument("--seconds", type=int, default=1800)
opts = p.parse_args()
root = psutil.Process(opts.pid)
assert Path(root.exe()).name.lower() == "sessiondelta-desktop.exe"
assert opts.fixture.name.startswith("synth-")
assert (opts.fixture / "auth.json").read_bytes() == b"SD_CANARY_AUTH_7Q19"

def digest():
    return {str(f.relative_to(opts.fixture)): (f.stat().st_mtime_ns, hashlib.sha256(f.read_bytes()).digest())
            for f in opts.fixture.rglob("*") if f.is_file()}

def stamp():
    return datetime.datetime.now().isoformat(timespec="seconds")

original = digest()
t0 = time.monotonic()
cpu0 = root.cpu_times()
print("started", stamp(), "fixture files", len(original), flush=True)
rows = []
for second in range(0, opts.seconds+1, 15):
    time.sleep(max(t0 + second - time.monotonic(), 0))
    assert root.is_running()
    tree = [root] + root.children(recursive=True)
    assert len(tree) == 1, "panel still resident or reopened during test"
    c = root.cpu_times()
    cpu = (c.user - cpu0.user) + (c.system - cpu0.system)
    elapsed = time.monotonic() - t0
    tcp = root.net_connections(kind="tcp")
    row = dict(time=stamp(), seconds=round(elapsed, 2), cpu_s=cpu,
               private_ws_mib=round(root.memory_full_info().uss / (1<<20), 3),
               handles=root.num_handles(), tcp=len(tcp))
    rows.append(row)
    print(json.dumps(row), flush=True)
assert digest() == original, "source changed"
mem = [r["private_ws_mib"] for r in rows]
print(json.dumps(dict(samples=len(rows), seconds=round(elapsed,3), logical_cpu=psutil.cpu_count(),
    average_cpu_pct=round(100*cpu/elapsed/psutil.cpu_count(),5),
    core_pct=round(100*cpu/elapsed,4), median_mib=statistics.median(mem),
    peak_mib=max(mem), min_mib=min(mem), max_handles=max(r["handles"] for r in rows),
    tcp_samples=sum(r["tcp"] != 0 for r in rows), fixture_unchanged=True)))
