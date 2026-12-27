#!/usr/bin/env python3
"""DF221 build-cache rounds: Bazel 2.1 builds of two upstream projects against four caches.

bench.py OUT ROUNDS [PROJECTS] [ARMS]: arms none (local only), disk (--disk_cache), remote (bazel-remote, HTTP, its zstd disk store) and
zeros3 (zeros3 actions serve in front of a zeros3 server), interleaved, each round in a rotated order. Every arm builds
the same steps on the same workspaces with its own Bazel output root; outputs are compared with arm none's.
Run with python3 -I. Paths come from the environment (see ENV below)."""
import hashlib, json, os, shutil, signal, subprocess, sys, time

ENV = {k: os.environ[k] for k in ("BAZEL", "ZEROS3", "BAZEL_REMOTE", "WS", "LAB")}
ALT = os.environ.get("ZEROS3_ALT", "")  # arm zeros3-alt: another build of the engine, for A/B
BAZEL, Z, BR, WS, LAB = ENV["BAZEL"], ENV["ZEROS3"], ENV["BAZEL_REMOTE"], ENV["WS"], ENV["LAB"]
CRED = {"AWS_ACCESS_KEY_ID": "lab", "AWS_SECRET_ACCESS_KEY": "labsecretlabsecret", "AWS_REGION": "us-east-1"}
PROJECTS = {
    "brotli": ("brotli-1.1.0", "brotli-1.2.0", "c/common/platform.h", "c/tools/brotli.c"),
    "libuv": ("libuv-1.46.0", "libuv-1.48.0", "include/uv.h", "src/version.c"),
    "cmark": ("cmark-2022.10.27", "cmark-2025.10.22", "third_party/cmark/src/cmark-gfm.h", "third_party/cmark/src/main.c"),  # held out
}
TARGETS = ["//:dist", "//:all"]


def cpu_host():
    with open("/proc/stat") as f:
        v = [int(x) for x in f.readline().split()[1:8]]
    return (v[0] + v[1] + v[2] + v[5] + v[6]) / os.sysconf("SC_CLK_TCK")


def cpu_pids(pids):
    t = 0.0
    for p in pids:
        try:
            with open(f"/proc/{p}/stat") as f:
                v = f.read().rsplit(")", 1)[1].split()
            t += (int(v[11]) + int(v[12])) / os.sysconf("SC_CLK_TCK")
        except OSError:
            pass
    return t


def du(path):
    n = 0
    for root, _, files in os.walk(path):
        for x in files:
            try:
                n += os.lstat(os.path.join(root, x)).st_blocks * 512
            except OSError:
                pass
    return n


def wait_port(port):
    import socket
    for _ in range(200):
        try:
            socket.create_connection(("127.0.0.1", port), 0.2).close()
            return
        except OSError:
            time.sleep(0.05)
    raise SystemExit(f"nothing on port {port}")


class Backend:
    def __init__(self, arm, base):
        self.arm, self.base, self.procs, self.flags = arm, base, [], []
        shutil.rmtree(base, ignore_errors=True)
        os.makedirs(base)
        env = dict(os.environ, **CRED)
        if arm == "disk":
            self.flags = ["--disk_cache=" + base + "/dc"]
        elif arm == "remote":
            self.procs.append(subprocess.Popen([BR, "--dir", base + "/br", "--max_size", "20", "--http_address", "127.0.0.1:9301",
                                                "--grpc_address", "none"], stdout=open(base + "/br.log", "w"), stderr=subprocess.STDOUT))
            wait_port(9301)
            self.flags = ["--remote_cache=http://127.0.0.1:9301"]
        elif arm.startswith("zeros3"):
            self.bin = ALT if arm == "zeros3-alt" else Z
            self.start_zeros3(env, create=True)
            self.flags = ["--remote_cache=http://127.0.0.1:9303"]

    def start_zeros3(self, env, create):
        b = self.base
        Z = self.bin
        self.procs.append(subprocess.Popen([Z, "serve", "-store", b + "/store", "-addr", "127.0.0.1:9302"], env=env,
                                           stdout=open(b + "/srv.log", "a"), stderr=subprocess.STDOUT))
        wait_port(9302)
        if create:
            self.tree = subprocess.check_output([Z, "actions", "create", "-endpoint", "http://127.0.0.1:9302"], env=env, text=True).strip()
        self.procs.append(subprocess.Popen([Z, "actions", "serve", "-endpoint", "http://127.0.0.1:9302", "-tree", self.tree,
                                            "-listen", "127.0.0.1:9303", "-dir", b + "/fe"], env=env,
                                           stdout=open(b + "/fe.log", "a"), stderr=subprocess.STDOUT))
        wait_port(9303)

    def stats(self):
        if not self.arm.startswith("zeros3"):
            return {}
        import urllib.request
        return json.load(urllib.request.urlopen("http://127.0.0.1:9303/_zeros3/stats"))

    def size(self):
        return {"disk": lambda: du(self.base + "/dc"), "remote": lambda: du(self.base + "/br"),
                "zeros3": lambda: du(self.base + "/store"), "none": lambda: 0}[self.arm.split("-")[0]]()

    def stop(self):
        for p in reversed(self.procs):
            p.send_signal(signal.SIGTERM)
            try:
                p.wait(20)
            except subprocess.TimeoutExpired:
                p.kill()
        self.procs = []


def bazel(root, ws, *args):
    return subprocess.run([BAZEL, "--output_user_root=" + root, *args], cwd=ws, capture_output=True, text=True)


def outputs(ws):
    h, n = hashlib.sha256(), 0
    base = os.path.join(ws, "bazel-bin", "dist")
    for root, dirs, files in sorted(os.walk(base)):
        dirs.sort()
        for x in sorted(files):
            p = os.path.join(root, x)
            with open(p, "rb") as f:
                b = f.read()
            h.update(os.path.relpath(p, base).encode() + b"\0" + hashlib.sha256(b).digest())
            n += len(b)
    return h.hexdigest()[:16], n


def usable(project, ws):
    d = os.path.join(ws, "bazel-bin", "dist", "bin")
    if project == "cmark":
        md = b"# DF221\n\n| a | b |\n|---|---|\n| 1 | ~~2~~ |\n\nhttps://example.org and <script>x</script>\n"
        r = subprocess.run([d + "/cmark-gfm", "-e", "table", "-e", "strikethrough", "-e", "autolink", "-e", "tagfilter"], input=md, capture_output=True)
        return r.returncode == 0 and b"<table>" in r.stdout and b"<del>2</del>" in r.stdout and b"raw HTML omitted" in r.stdout
    if project == "brotli":
        data = open(os.path.join(ws, "c/enc/encode.c"), "rb").read() * 8
        c = subprocess.run([d + "/brotli", "-c", "-q", "9"], input=data, capture_output=True).stdout
        return subprocess.run([d + "/brotli", "-d", "-c"], input=c, capture_output=True).stdout == data
    import tempfile  # libuv's tests refuse to run as root: as nobody, in a directory of its own
    with tempfile.TemporaryDirectory() as tmp:
        shutil.copy(d + "/uv_run_tests", tmp)
        os.chmod(tmp, 0o777)
        return all(subprocess.run(["setpriv", "--reuid=65534", "--regid=65534", "--clear-groups", "./uv_run_tests", t], cwd=tmp,
                                  capture_output=True, timeout=60).returncode == 0 for t in ("loop_alive", "timer", "fs_file_noent", "tcp_ping_pong"))


def processes(text):
    for line in text.splitlines():
        if "processes:" in line:
            return line.split("processes:", 1)[1].strip().rstrip(".")
    return ""


def edit(path, kind, undo=False):
    keep = path + ".df221"
    if undo:
        os.replace(keep, path)
        return
    shutil.copyfile(path, keep)
    with open(path, "a") as f:
        f.write("\n/* DF221: a comment changes keys, not outputs */\n" if kind == "comment" else "")
    if kind == "code":
        s = open(keep).read()
        s = s.replace("\"Usage:", "\"DF221 usage:", 1) if path.endswith("brotli.c") else s.replace("return UV_VERSION_HEX;", "return UV_VERSION_HEX + 0;", 1)
        if s == open(keep).read():
            s += "\nint df221_changed(void) { return 221; }\n"
        open(path, "w").write(s)


def run_arm(arm, project, rnd, out, ref):
    v1, v2, header, source = PROJECTS[project]
    root, back = f"{LAB}/bench/bz-{arm}", Backend(arm, f"{LAB}/bench/{arm}")
    pids = [p.pid for p in back.procs]
    flags = ["-c", "opt", "--jobs=4", *back.flags]
    steps = [("cold", v1, None), ("warm", v1, None), ("next", v2, None), ("warm2", v2, None), ("comment", v2, ("comment", header)),
             ("code", v2, ("code", source))]
    for step, wsname, change in steps:
        ws = f"{WS}/{wsname}"
        bazel(root, ws, "build", "--nobuild", *flags, *TARGETS)  # analysis and the server, outside the timing
        bazel(root, ws, "clean")
        bazel(root, ws, "build", "--nobuild", *flags, *TARGETS)
        if change:
            edit(f"{ws}/{change[1]}", change[0])
        st0, c0, b0, t0 = back.stats(), cpu_host(), cpu_pids(pids), time.time()
        r = bazel(root, ws, "build", *flags, *TARGETS)
        wall, cpu, bcpu, st1 = time.time() - t0, cpu_host() - c0, cpu_pids(pids) - b0, back.stats()
        h, nbytes = outputs(ws) if r.returncode == 0 else ("", 0)
        rec = {"round": rnd, "arm": arm, "project": project, "step": step, "ws": wsname, "ok": r.returncode == 0, "wall_s": round(wall, 3),
               "host_cpu_s": round(cpu, 2), "cache_cpu_s": round(bcpu, 2), "processes": processes(r.stderr), "outputs": h, "output_bytes": nbytes,
               "cache_bytes": back.size()}
        if r.returncode == 0:
            rec["usable"] = usable(project, ws)
            key = (project, step)
            ref.setdefault(key, h)
            rec["same_outputs"] = ref[key] == h
        if st1:
            rec["zeros3"] = {k: st1[k] - st0.get(k, 0) for k in ("ac_gets", "ac_hits", "ac_puts", "cas_gets", "cas_puts", "cas_put_bytes", "cas_get_bytes", "commits", "commit_us", "lookups", "lookup_us")}
            rec["zeros3"]["sent_bytes"] = st1["chunks"].get("sent_bytes", 0) - st0.get("chunks", {}).get("sent_bytes", 0)
            rec["zeros3"]["fetched_bytes"] = st1["chunks"].get("fetched_bytes", 0) - st0.get("chunks", {}).get("fetched_bytes", 0)
        if change:
            edit(f"{ws}/{change[1]}", change[0], undo=True)
        out.write(json.dumps(rec) + "\n")
        out.flush()
        print(json.dumps(rec), flush=True)
        if not r.returncode == 0:
            print(r.stderr[-3000:], file=sys.stderr)
    if arm.startswith("zeros3"):
        env = dict(os.environ, **CRED)
        v = subprocess.run([back.bin, "actions", "verify", "-endpoint", "http://127.0.0.1:9302", "-tree", back.tree], env=env, capture_output=True, text=True)
        out.write(json.dumps({"round": rnd, "arm": arm, "project": project, "verify": json.loads(v.stdout or "{}")}) + "\n")
    back.stop()
    bazel(root, f"{WS}/{v1}", "shutdown")
    bazel(root, f"{WS}/{v2}", "shutdown")


def life(path):
    """Interruption, reopen, pruning and the layout at rest, on libuv 1.46 with the zeros3 arm."""
    env = dict(os.environ, **CRED)
    ws, root, flags = f"{WS}/libuv-1.46.0", f"{LAB}/bench/bz-life", ["-c", "opt", "--jobs=4", "--remote_cache=http://127.0.0.1:9303"]
    back = Backend("zeros3", f"{LAB}/bench/life")
    out = open(path, "a")

    def note(**kv):
        out.write(json.dumps(kv) + "\n")
        out.flush()
        print(json.dumps(kv), flush=True)

    def build(step, kill_after=None):
        bazel(root, ws, "build", "--nobuild", *flags, *TARGETS)
        bazel(root, ws, "clean")
        bazel(root, ws, "build", "--nobuild", *flags, *TARGETS)
        t0 = time.time()
        p = subprocess.Popen([BAZEL, "--output_user_root=" + root, "build", *flags, *TARGETS], cwd=ws, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
        if kill_after:
            time.sleep(kill_after)
            for q in back.procs:
                q.send_signal(signal.SIGKILL)
                q.wait()
            back.procs = []
        so, se = p.communicate()
        h, n = outputs(ws) if p.returncode == 0 else ("", 0)
        rec = {"life": step, "ok": p.returncode == 0, "wall_s": round(time.time() - t0, 3), "processes": processes(se), "outputs": h,
               "usable": p.returncode == 0 and usable("libuv", ws), "warnings": sum(1 for l in se.splitlines() if l.startswith("WARNING"))}
        note(**rec)
        return rec

    def verify():
        v = subprocess.run([Z, "actions", "verify", "-endpoint", "http://127.0.0.1:9302", "-tree", back.tree], env=env, capture_output=True, text=True)
        return json.loads(v.stdout or "{}")

    ref = build("reference: cold, whole")["outputs"]
    back.stop()
    back = Backend("zeros3", f"{LAB}/bench/life")
    cut = build("cold, server and front end killed after 4 s", kill_after=4)
    back.start_zeros3(env, create=False)  # the store opened again
    v = verify()
    note(life="after the kill, reopened", verify=v)
    r = build("warm after the kill")
    note(life="published before the kill are hits", expected_hits=v.get("actions"), processes=r["processes"], same=r["outputs"] == ref)
    r = build("warm again")
    note(life="whole again", same=r["outputs"] == ref, verify=verify())
    v = verify()
    most = v["blob_bytes"] // 2
    t = subprocess.run([Z, "actions", "trim", "-endpoint", "http://127.0.0.1:9302", "-tree", back.tree, "-max-mib", str(max(1, most >> 20))],
                       env=env, capture_output=True, text=True)
    note(life="trimmed to half of its bytes", trim=json.loads(t.stdout or "{}"), verify=verify())
    r = build("after the trim")
    note(life="after the trim, same outputs", same=r["outputs"] == ref)
    exp = f"{LAB}/bench/life/export"
    shutil.rmtree(exp, ignore_errors=True)
    e = subprocess.run([Z, "tree", "export", "-endpoint", "http://127.0.0.1:9302", "-out", exp, back.tree], env=env, capture_output=True, text=True)
    lay = subprocess.run([sys.executable, "-I", os.path.join(os.path.dirname(os.path.abspath(__file__)), "oracle.py"), "layout", exp], capture_output=True, text=True)
    note(life="exported generation, checked by oracle.py", export_ok=e.returncode == 0, layout=json.loads(lay.stdout or "{}"))
    back.stop()
    back.start_zeros3(env, create=False)
    r = build("after a clean restart")
    note(life="retained across a restart", processes=r["processes"], same=r["outputs"] == ref)
    back.stop()
    bazel(root, ws, "shutdown")


def main():
    if sys.argv[1] == "life":
        return life(sys.argv[2])
    path, rounds = sys.argv[1], int(sys.argv[2])
    projects = sys.argv[3].split(",") if len(sys.argv) > 3 else list(PROJECTS)
    arms = sys.argv[4].split(",") if len(sys.argv) > 4 else ["none", "disk", "remote", "zeros3"]
    ref = {}
    with open(path, "a") as out:
        for rnd in range(rounds):
            for project in projects:
                order = arms[rnd % len(arms):] + arms[:rnd % len(arms)]
                for arm in order:
                    run_arm(arm, project, rnd, out, ref)


if __name__ == "__main__":
    main()
