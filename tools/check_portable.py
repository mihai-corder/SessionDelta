"""Exercise a verified local ZIP extraction on a synthetic tools/perf directory only."""
import argparse
import ctypes as ct
from ctypes import wintypes as wt
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

parser = argparse.ArgumentParser()
parser.add_argument("extracted", type=Path)
parser.add_argument("fixture", type=Path)
parser.add_argument("--window", action="store_true", help="also monitor 21 real samples, about 300 seconds")
opts = parser.parse_args()
folder, home = opts.extracted.resolve(), opts.fixture.resolve()
if not home.name.startswith("synth-") or (home / "auth.json").read_bytes() != b"SD_CANARY_AUTH_7Q19":
    raise RuntimeError("a synthetic perf fixture is required")
if not __debug__:
    raise RuntimeError("do not disable assertions")
files = (folder / "SHA256SUMS.txt").read_text(encoding="ascii").splitlines()
assert len(files) == 8
assert "Apache License" in (folder / "LICENSE").read_text(encoding="utf-8")
assert "Copyright 2026 mihai-corder" in (folder / "NOTICE").read_text(encoding="utf-8")
for item in files:
    digest, name = item.split("  ")
    assert Path(name).name == name
    assert hashlib.sha256((folder / name).read_bytes()).hexdigest() == digest
binary = folder / "sessiondelta.exe"
env = {k: v for k, v in os.environ.items() if not k.startswith("CODEX_")}
env["CODEX_HOME"] = str(home)
kernel = ct.WinDLL("kernel32", use_last_error=True)
kernel.FindFirstChangeNotificationW.argtypes = (wt.LPCWSTR, wt.BOOL, wt.DWORD)
kernel.FindFirstChangeNotificationW.restype = wt.HANDLE
kernel.WaitForSingleObject.argtypes = (wt.HANDLE, wt.DWORD)
kernel.WaitForSingleObject.restype = wt.DWORD
kernel.FindCloseChangeNotification.argtypes = (wt.HANDLE,)
kernel.FindCloseChangeNotification.restype = wt.BOOL

def state(directory):
    return {f.relative_to(directory): (f.stat().st_mtime_ns, hashlib.sha256(f.read_bytes()).digest())
            for f in directory.rglob("*") if f.is_file()}

def run(*arguments, code=0, identified=False):
    p = subprocess.run([binary, *arguments], cwd=folder, env=env, capture_output=True,
                       timeout=345, creationflags=subprocess.CREATE_NO_WINDOW)
    assert p.returncode == code, (arguments[0], p.returncode)
    result = p.stdout.decode("utf-8")
    all_text = result + p.stderr.decode("utf-8")
    if identified:
        assert "SD_CANARY_TITLE_7Q19" in result and "facade01-1111-" in result
        all_text = all_text.replace("SD_CANARY_TITLE_7Q19", "")
    else:
        assert "facade01-1111-" not in all_text
    assert "SD_CANARY" not in all_text and home.name not in all_text
    return result

# Watch names, directories, attributes, size, last write, creation and ACLs.
# Last access time is deliberately omitted because the tests also read files.
watch = kernel.FindFirstChangeNotificationW(str(home), True, 0x15F)
if watch in (None, ct.c_void_p(-1).value):
    raise ct.WinError(ct.get_last_error())
try:
    before, extracted = state(home), state(folder)
    count = len(before) - 3
    print("Source files", len(before), "package files", len(extracted), flush=True)
    assert run("--version").strip() == "SessionDelta 0.3.0-rc.1"
    attr = json.loads(run("scan", "--json"))
    assert attr["header_reads"] == 0 and attr["totals"]["roots"] == 0
    run("scan", "--metadata", "--tree")
    default = json.loads(run("scan", "--metadata", "--tree", "--json"))
    assert default["totals"]["assigned_files"] == count and default["totals"]["spawns"] == count*9//10
    local = json.loads(run("scan", "--metadata", "--local", "--titles", "--json", identified=True))
    assert local["totals"]["named_roots"] == count//10
    run("scan", "--metadata", "--titles", code=2)
    run("scan", "--metadata", "--find", "SD_CANARY_FIND", code=1)
    run("scan", "--top", "SD_CANARY_ARGUMENT", code=2)
    run("scan", "--home", str(home/"SD_CANARY_PATH"), code=1)
    print("CLI access modes, errors and privacy controls passed", flush=True)
    if opts.window:
        start = time.monotonic()
        reports = [json.loads(line) for line in run("watch", "--samples", "21", "--metadata", "--json").splitlines()]
        assert len(reports) == 21
        assert all(x["coverage_gaps"] == 0 and x["totals"] == default["totals"] for x in reports)
        r = reports[-1]
        assert r["status"] == "ready" and r["complete_minutes"] == 5
        assert all(row["trend"]["net_5m"] == 0 for row in r["groups"]+r["shared"])
        print("21 samples, elapsed", round(time.monotonic()-start, 2), "s, all deltas zero", flush=True)
    assert state(home) == before and state(folder) == extracted
    assert kernel.WaitForSingleObject(watch, 0) == 258, "source change notification received"
    print("No source changes detected, hashes and modification times match", flush=True)
finally:
    kernel.FindCloseChangeNotification(watch)
