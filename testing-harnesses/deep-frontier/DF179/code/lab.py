"""Shared by the DF179 lab: a signed client, a server under the postgres user, PostgreSQL on a mounted file tree."""
import atexit, datetime, hashlib, hmac, http.client, json, os, pwd, re, shutil, subprocess, sys, time, urllib.parse

PG = "/usr/lib/postgresql/16/bin/"
KEY, SECRET = "AKIAZEROS3EXAMPLE01", None
USER = pwd.getpwnam("postgres")


def as_user(cmd, mounts=False):
    """cmd as postgres. A server that mounts keeps what opening /dev/fuse and mounting need, nothing else does."""
    caps = ["--inh-caps", "+sys_admin,+dac_override", "--ambient-caps", "+sys_admin,+dac_override"] if mounts else []
    return ["setpriv", "--reuid", "postgres", "--regid", "postgres", "--clear-groups"] + caps + cmd


class S3:
    def __init__(self, port, secret):
        self.host, self.secret, self.c = f"127.0.0.1:{port}", secret, None

    def call(self, method, path, body=b"", query=None, ok=(200, 204)):
        q = "&".join(f"{urllib.parse.quote(k, safe='')}={urllib.parse.quote(str(v), safe='')}" for k, v in sorted((query or {}).items()))
        now = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
        sha = hashlib.sha256(body).hexdigest()
        head = {"host": self.host, "x-amz-content-sha256": sha, "x-amz-date": now}
        signed = ";".join(sorted(head))
        canon = "\n".join([method, urllib.parse.quote(path), q, "".join(f"{k}:{head[k]}\n" for k in sorted(head)), signed, sha])
        scope = f"{now[:8]}/us-east-1/s3/aws4_request"
        k = ("AWS4" + self.secret).encode()
        for p in scope.split("/"):
            k = hmac.new(k, p.encode(), hashlib.sha256).digest()
        sig = hmac.new(k, f"AWS4-HMAC-SHA256\n{now}\n{scope}\n{hashlib.sha256(canon.encode()).hexdigest()}".encode(), hashlib.sha256).hexdigest()
        head["authorization"] = f"AWS4-HMAC-SHA256 Credential={KEY}/{scope}, SignedHeaders={signed}, Signature={sig}"
        if self.c is None:
            self.c = http.client.HTTPConnection(self.host, timeout=120)
        self.c.request(method, urllib.parse.quote(path) + ("?" + q if q else ""), body, head)
        r = self.c.getresponse()
        data = r.read()
        if r.status not in ok:
            raise RuntimeError(f"{method} {path}: {r.status} {data[:300]!r}")
        return data


class Server:
    def __init__(self, z, store, port, mounts=(), extra=()):
        self.z, self.store, self.port = z, store, port
        secret = "df179secretdf179secretdf179secret"
        self.env = dict(os.environ, AWS_ACCESS_KEY_ID=KEY, AWS_SECRET_ACCESS_KEY=secret, NO_PROXY="127.0.0.1", HOME="/tmp")
        cmd = [z, "serve", "-store", store, "-addr", f"127.0.0.1:{port}", *extra]
        for d, src in mounts:
            cmd += ["-mount-rw", f"{d}={src}"]
        self.log = open(store + ".log", "ab")
        self.p = subprocess.Popen(as_user(cmd, bool(mounts)), env=self.env, stdout=self.log, stderr=self.log)
        atexit.register(lambda: self.p.poll() is None and self.p.terminate())
        self.url, self.s3 = f"http://127.0.0.1:{port}", S3(port, secret)
        for _ in range(400):
            try:
                S3(port, secret).call("GET", "/")
                break
            except (OSError, http.client.HTTPException):
                time.sleep(0.02)
        else:
            sys.exit(open(store + ".log").read()[-2000:])

    def client(self):
        return S3(self.port, self.s3.secret)

    def cli(self, *args):
        t = time.monotonic()
        r = subprocess.run([self.z, *args], env=self.env, capture_output=True, text=True)
        if r.returncode:
            raise RuntimeError(f"{args}: {r.stderr}")
        return r.stdout, time.monotonic() - t

    def capture(self, *args):
        out, t = self.cli("capture", args[0], "-endpoint", self.url, *args[1:])
        return json.loads(out), t

    def stop(self):
        self.p.terminate()
        self.p.wait(120)


def offline(z, *args):
    r = subprocess.run(as_user([z, *args]), capture_output=True, text=True)
    if r.returncode:
        raise RuntimeError(f"{args}: {r.stderr}")
    return r.stdout


def own(path):
    os.makedirs(path, exist_ok=True)
    os.chown(path, USER.pw_uid, USER.pw_gid)
    return path


class PgSession:
    """psql on a pipe: one statement in, its rows out."""

    def __init__(self, sock, db="postgres"):
        self.p = subprocess.Popen([PG + "psql", "-h", sock, "-U", "postgres", "-qAtX", "-v", "ON_ERROR_STOP=1", db], stdin=subprocess.PIPE,
                                  stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, bufsize=1)

    def run(self, sql):
        self.p.stdin.write(sql + ";\n\\echo --done\n")
        self.p.stdin.flush()
        out = []
        while True:
            line = self.p.stdout.readline()
            if line == "":
                raise RuntimeError(f"{sql}: {out}")
            if line == "--done\n":
                return out
            out.append(line.rstrip("\n"))

    def close(self):
        self.p.stdin.close()
        self.p.wait()


def pg_init(data):
    subprocess.run(as_user([PG + "initdb", "-D", data, "-A", "trust", "--no-sync", "-E", "UTF8", "--locale=C"]), check=True, capture_output=True)
    conf = "listen_addresses=''\nshared_buffers=32MB\nmax_wal_size=128MB\nautovacuum=off\n"
    subprocess.run(as_user(["sh", "-c", 'cat >> "$0"', data + "/postgresql.conf"]), input=conf, text=True, check=True)


def pg_start(data, sock, log):
    r = subprocess.run(as_user([PG + "pg_ctl", "-D", data, "-w", "-t", "60", "-l", log, "-o", f"-k {sock}", "start"]), capture_output=True, text=True)
    if r.returncode:
        raise RuntimeError(r.stdout + r.stderr + open(log).read()[-1500:])


def pg_stop(data, mode="fast"):
    subprocess.run(as_user([PG + "pg_ctl", "-D", data, "-w", "-m", mode, "stop"]), check=True, capture_output=True)
