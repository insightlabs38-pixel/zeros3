#!/usr/bin/env python3
"""tagbench.py WORK PIN CAND FILE... : PUT of each file into a new store of a real server, on this processor and with its AES,
carry-less multiply, SHA and AVX2 instructions masked for Go (GODEBUG), as on an ARM board without the crypto extensions.
Three arms, the pin twice (A/A), their order reversed every other round. One JSON line per PUT: wall and server CPU.

Fixed before the first run (2026-12-26): with the masks the candidate's PUT takes at least 25% less server CPU than the pin's
on incompressible data; without them it is within the A/A spread or 2%, whichever is more. The Go source tree is held out:
nothing was tuned on it."""
import json, os, shutil, subprocess, sys, time, urllib.request
work, pin, cand, files = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4:]
mask = "cpu.aes=off,cpu.pclmulqdq=off,cpu.sha=off,cpu.avx2=off,cpu.avx=off,cpu.bmi2=off"
rounds = int(os.environ.get("ROUNDS", "5"))
key, sec = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01"
os.makedirs(work, exist_ok=True)
aa = os.path.join(work, "pin2"); shutil.copy2(pin, aa)
def curl(*a, quiet=False):
    subprocess.run(["curl", "-sf" if quiet else "-sSf", "-o", "/dev/null", "--noproxy", "*", "--aws-sigv4", "aws:amz:us-east-1:s3", "--user", f"{key}:{sec}",
                    "-H", "x-amz-content-sha256: UNSIGNED-PAYLOAD", *a], check=True)
def cpu(pid):
    f = open(f"/proc/{pid}/stat").read().rsplit(")", 1)[1].split()
    return (int(f[11]) + int(f[12])) / os.sysconf("SC_CLK_TCK")
def one(arm, binary, masked, path, port):
    root = os.path.join(work, "store"); shutil.rmtree(root, ignore_errors=True)
    env = dict(os.environ, GODEBUG=mask if masked else "")
    p = subprocess.Popen([binary, "serve", "-store", root, "-addr", f"127.0.0.1:{port}", "-access-key", key, "-secret-key", sec, *os.environ.get("SERVE", "").split()], env=env,
                         stdout=subprocess.DEVNULL, stderr=open(os.path.join(work, "log"), "w"))
    try:
        u = f"http://127.0.0.1:{port}/b"
        for _ in range(100):
            try: curl("-X", "PUT", u, quiet=True); break
            except subprocess.CalledProcessError: time.sleep(0.05)
        c, t = cpu(p.pid), time.monotonic()
        curl("-T", path, u + "/k")
        t, c = time.monotonic() - t, cpu(p.pid) - c
        return dict(arm=arm, masked=masked, file=os.path.basename(path), mb=os.path.getsize(path) / 1e6, wall=round(t, 3), cpu=round(c, 2))
    finally:
        p.terminate(); p.wait()
port = 9300
for r in range(rounds):
    for masked in (False, True):
        for path in files:
            arms = [("pin", pin), ("cand", cand), ("pin2", aa)]
            for arm, b in arms if r % 2 == 0 else arms[::-1]:
                port += 1
                print(json.dumps(dict(round=r, **one(arm, b, masked, path, port))), flush=True)
