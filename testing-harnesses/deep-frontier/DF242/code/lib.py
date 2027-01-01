"""DF242 lab helpers: a ZeroS3 server on loopback, Spark 3.5 with Iceberg 1.10 through the server's REST catalog, pyiceberg."""
import json, os, subprocess, time, shutil, atexit, socket
A, K = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01"
os.environ.update(AWS_ACCESS_KEY_ID=A, AWS_SECRET_ACCESS_KEY=K, AWS_REGION="us-east-1", AWS_DEFAULT_REGION="us-east-1")
HERE = os.path.dirname(os.path.abspath(__file__))
JARS = os.environ.get("DF242_JARS", "/home/user/jars/iceberg-spark-runtime-3.5_2.12-1.10.0.jar,/home/user/jars/iceberg-aws-bundle-1.10.0.jar")

class Srv:
    def __init__(s, port, store, bin, fresh=True, args=()):
        s.port, s.ep, s.store, s.bin, s.args = port, f"http://127.0.0.1:{port}", store, bin, args
        if fresh: shutil.rmtree(store, ignore_errors=True)
        s.start(); atexit.register(s.stop)
    def start(s):
        s.p = subprocess.Popen([s.bin, "serve", "-addr", f"127.0.0.1:{s.port}", "-store", s.store, *s.args], stdout=open(s.store + ".log", "a"), stderr=subprocess.STDOUT)
        for _ in range(400):
            try: socket.create_connection(("127.0.0.1", s.port), 0.2).close(); return
            except OSError: time.sleep(0.05)
        raise SystemExit("server did not start")
    def stop(s):
        if s.p.poll() is None: s.p.terminate(); s.p.wait()
    def z(s, *a, ok=True, raw=False):
        r = subprocess.run([s.bin, a[0], a[1], "-endpoint", s.ep, *map(str, a[2:])], capture_output=True, text=True)
        if ok and r.returncode: raise Exception(f"{r.stderr.strip()}: {str(a)[:200]}")
        if not ok:
            assert r.returncode, (a, "should fail"); return r.stderr.strip()
        if raw: return r.stdout
        try: return json.loads(r.stdout)
        except Exception: return [json.loads(l) for l in r.stdout.splitlines() if l.strip()]
    def cat(s, name="z"):
        from pyiceberg.catalog.rest import RestCatalog
        return RestCatalog(name, uri=s.ep + "/_zeros3/v1/iceberg", warehouse="wh", **{"rest.sigv4-enabled": "true", "rest.signing-name": "s3", "rest.signing-region": "us-east-1",
            "client.access-key-id": A, "client.secret-access-key": K, "s3.endpoint": s.ep, "s3.access-key-id": A, "s3.secret-access-key": K, "s3.region": "us-east-1"})

def spark(srv, cores=2):
    from pyspark.sql import SparkSession
    c = "spark.sql.catalog.z"
    b = (SparkSession.builder.master(f"local[{cores}]").config("spark.jars", JARS).config("spark.driver.memory", "2g").config("spark.ui.enabled", "false")
         .config("spark.sql.extensions", "org.apache.iceberg.spark.extensions.IcebergSparkSessionExtensions").config("spark.sql.shuffle.partitions", "2")
         .config(c, "org.apache.iceberg.spark.SparkCatalog").config(c + ".type", "rest").config(c + ".uri", srv.ep + "/_zeros3/v1/iceberg").config(c + ".warehouse", "wh")
         .config(c + ".rest.sigv4-enabled", "true").config(c + ".rest.signing-name", "s3").config(c + ".rest.signing-region", "us-east-1")
         .config(c + ".io-impl", "org.apache.iceberg.aws.s3.S3FileIO").config(c + ".s3.endpoint", srv.ep).config(c + ".s3.path-style-access", "true")
         .config(c + ".client.region", "us-east-1").config(c + ".s3.access-key-id", A).config(c + ".s3.secret-access-key", K)
         .config(c + ".cache-enabled", "false").getOrCreate())
    b.sparkContext.setLogLevel("ERROR")
    return b
