# bench.py ZEROS3 WORKDIR ROUNDS [JOB...]: the same fio jobs (its libnbd engine) against zeros3 in the server, `zeros3 nbd` over the
# native API, and qemu-nbd on a raw and a qcow2 file, interleaved. zeros3 runs twice per round (A/A). One JSON line per run.
# Every target starts as the same 512 MiB of half compressible data; caches are warm. server_cpu_us: CPU of the serving processes per request.
import json, os, random, shutil, signal, subprocess, sys, time
Z, W, ROUNDS = sys.argv[1], sys.argv[2], int(sys.argv[3])
SIZE = 512 << 20
SECS = 2
JOBS = {
    "randread4k-1": ["--rw=randread", "--bs=4k", "--iodepth=1"],
    "randread4k-16": ["--rw=randread", "--bs=4k", "--iodepth=16"],
    "randwrite4k-1": ["--rw=randwrite", "--bs=4k", "--iodepth=1"],
    "randwrite4k-16": ["--rw=randwrite", "--bs=4k", "--iodepth=16"],
    "syncwrite4k-1": ["--rw=randwrite", "--bs=4k", "--iodepth=1", "--fsync=1"],
    "seqread1m-4": ["--rw=read", "--bs=1m", "--iodepth=4"],
    "seqwrite1m-4": ["--rw=write", "--bs=1m", "--iodepth=4", "--end_fsync=1"],
    "randread4k-4x4": ["--rw=randread", "--bs=4k", "--iodepth=4", "--numjobs=4", "--group_reporting"],
}
jobs = sys.argv[4:] or list(JOBS)
shutil.rmtree(W, ignore_errors=True); os.makedirs(W)
HZ = os.sysconf("SC_CLK_TCK")
def cpu(pids):
    t = 0
    for p in pids:
        f = open(f"/proc/{p}/stat").read().rsplit(")", 1)[1].split()
        t += int(f[11]) + int(f[12])
    return t / HZ
def hwm(pids): return sum(int(l.split()[1]) for p in pids for l in open(f"/proc/{p}/status") if l.startswith("VmHWM")) // 1024
rng = random.Random(160)
with open(W + "/src.raw", "wb") as f:
    for _ in range(SIZE >> 20): f.write(b"".join(rng.randbytes(2048) + bytes(2048) for _ in range(256)))
log = open(W + "/log", "w")
def sock(p):
    while not os.path.exists(p): time.sleep(.02)
    time.sleep(.1)
EP = "http://127.0.0.1:19160"
srv = subprocess.Popen([Z, "serve", "-store", W + "/st", "-addr", EP[7:], "-nbd", W + "/z.sock", "-nbd-write"], stderr=log); sock(W + "/z.sock")
vols = []
for i in range(3):
    v = json.loads(subprocess.run([Z, "volume", "create", "-endpoint", EP, "-size", str(SIZE)], capture_output=True, check=True).stdout)["volume"]
    subprocess.run(["nbdcopy", "--flush", W + "/src.raw", f"nbd+unix:///{v}?socket={W}/z.sock"], check=True); vols.append(v)
rem = subprocess.Popen([Z, "nbd", "-endpoint", EP, "-listen", W + "/r.sock", "-write", vols[2]], stderr=log); sock(W + "/r.sock")
subprocess.run(["cp", W + "/src.raw", W + "/q.raw"], check=True)
subprocess.run(["qemu-img", "convert", "-O", "qcow2", W + "/src.raw", W + "/q.qcow2"], check=True)
qs = []
for f in ("raw", "qcow2"):
    qs.append(subprocess.Popen(["qemu-nbd", "-t", "-e", "16", "-f", f, "-k", f"{W}/{f}.sock", "--discard=unmap", f"{W}/q.{f}"], stderr=log)); sock(f"{W}/{f}.sock")
T = {"zeros3": (vols[0], "z", [srv]), "zeros3-again": (vols[1], "z", [srv]), "zeros3-api": (vols[2], "r", [srv, rem]), "qemu-raw": ("", "raw", qs[:1]), "qemu-qcow2": ("", "qcow2", qs[1:])}
try:
    for r in range(ROUNDS):
        for j in jobs:
            order = list(T); rng.shuffle(order)
            for name in order:
                exp, s, ps = T[name]; pids = [p.pid for p in ps]
                os.sync(); c0 = cpu(pids)
                out = subprocess.run(["fio", "--name=j", "--ioengine=nbd", f"--uri=nbd+unix:///{exp}?socket={W}/{s}.sock", f"--size={SIZE}", "--time_based", f"--runtime={SECS}",
                                      "--buffer_compress_percentage=50", "--randrepeat=0", "--norandommap", "--output-format=json", *JOBS[j]], capture_output=True, text=True)
                d = json.loads(out.stdout[out.stdout.index("{"):])["jobs"][0]
                x = d["read"] if "read" in JOBS[j][0] else d["write"]
                p = x["clat_ns"].get("percentile", {})
                n = max(1, x["total_ios"])
                res = dict(job=j, target=name, round=r, iops=round(x["iops"]), mbps=round(x["bw_bytes"] / 1e6, 1), p50_us=p.get("50.000000", 0) / 1e3, p99_us=p.get("99.000000", 0) / 1e3,
                           server_cpu_us=round(1e6 * (cpu(pids) - c0) / n, 1), hwm_mb=hwm(pids), err=d["error"])
                if "--fsync=1" in JOBS[j]:
                    sp = d["sync"]["lat_ns"].get("percentile", {}); res["sync_p50_us"] = sp.get("50.000000", 0) / 1e3; res["sync_p99_us"] = sp.get("99.000000", 0) / 1e3
                print(json.dumps(res), flush=True)
finally:
    for p in [rem, *qs, srv]: p.send_signal(signal.SIGTERM); p.wait()
    shutil.rmtree(W)
