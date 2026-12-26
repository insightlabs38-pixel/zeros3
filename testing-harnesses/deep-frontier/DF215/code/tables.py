"""Shared by the DF215 scripts: a server, a pyiceberg catalog, and tables with a history out of real Parquet files."""
import atexit, os, shutil, subprocess, time, json, urllib.request, urllib.error, socket
import boto3, pyarrow as pa, pyarrow.parquet as pq
from botocore.config import Config
from pyiceberg.catalog.sql import SqlCatalog

ENV = dict(os.environ, AWS_ACCESS_KEY_ID="labkey", AWS_SECRET_ACCESS_KEY="labsecretkey0123", AWS_REGION="us-east-1", AWS_EC2_METADATA_DISABLED="true")
os.environ.update({k: ENV[k] for k in ("AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_REGION", "AWS_EC2_METADATA_DISABLED")})
os.environ["NO_PROXY"] = os.environ["no_proxy"] = "127.0.0.1,localhost"


class Server:
    def __init__(self, binary, store, port):
        self.binary, self.store, self.port, self.url = binary, store, port, f"http://127.0.0.1:{port}"
        self.start()
        atexit.register(self.stop)

    def start(self):
        self.p = subprocess.Popen([self.binary, "serve", "-store", self.store, "-addr", f"127.0.0.1:{self.port}"], env=ENV,
                                  stdout=open(self.store + ".log", "a"), stderr=subprocess.STDOUT)
        for _ in range(300):
            try:
                socket.create_connection(("127.0.0.1", self.port), 1).close()
                return
            except OSError:
                time.sleep(0.05)
        raise SystemExit("server did not start: " + self.store)

    def stop(self):
        if self.p.poll() is None:
            self.p.terminate()
        self.p.wait()

    def s3(self):
        return boto3.client("s3", endpoint_url=self.url, region_name="us-east-1", config=Config(s3={"addressing_style": "path"}))

    def cpu(self):
        f = open(f"/proc/{self.p.pid}/stat").read().rsplit(")", 1)[1].split()
        return (int(f[11]) + int(f[12])) / os.sysconf("SC_CLK_TCK")


def z3(binary, *a, ok=True):
    p = subprocess.run([binary, *a], env=ENV, capture_output=True, text=True)
    if ok and p.returncode:
        raise SystemExit(f"{a}: {p.returncode}: {p.stderr}{p.stdout[-2000:]}")
    return json.loads(p.stdout) if ok else p


def catalog(name, server, work, warehouse="s3://lake/wh"):
    return SqlCatalog(name, uri=f"sqlite:///{work}/{name}.db", warehouse=warehouse, **{
        "s3.endpoint": server.url, "s3.access-key-id": "labkey", "s3.secret-access-key": "labsecretkey0123", "s3.region": "us-east-1",
        "s3.path-style-access": "true", "py-io-impl": "pyiceberg.io.pyarrow.PyArrowFileIO"})


def duck(server):
    import duckdb
    c = duckdb.connect()
    c.execute("INSTALL httpfs; LOAD httpfs; INSTALL iceberg; LOAD iceberg;")
    c.execute(f"CREATE SECRET (TYPE s3, KEY_ID 'labkey', SECRET 'labsecretkey0123', REGION 'us-east-1', ENDPOINT '127.0.0.1:{server.port}', URL_STYLE 'path', USE_SSL false)")
    return c


def du(d):
    return sum(os.lstat(os.path.join(r, f)).st_blocks * 512 for r, _, fs in os.walk(d) for f in fs)
