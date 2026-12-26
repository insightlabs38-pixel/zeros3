"""Ordinary clients in a bucket with versions: boto3, the AWS CLI, minio-py and rclone, unchanged, against one server.
usage: clients.py ENDPOINT RCLONE   (credentials AKIATEST / secretsecret). Every step asserts; the last line says what ran."""
import datetime, io, json, os, subprocess, sys, tempfile, time
import boto3, botocore, minio
from botocore.config import Config
from minio.commonconfig import CopySource, ENABLED
from minio.versioningconfig import VersioningConfig, SUSPENDED

ep, rclone = sys.argv[1], sys.argv[2]
env = dict(os.environ, AWS_ACCESS_KEY_ID="AKIATEST", AWS_SECRET_ACCESS_KEY="secretsecret", AWS_DEFAULT_REGION="us-east-1",
           AWS_CONFIG_FILE="/dev/null", AWS_SHARED_CREDENTIALS_FILE="/dev/null")
s3 = boto3.client("s3", endpoint_url=ep, aws_access_key_id="AKIATEST", aws_secret_access_key="secretsecret", region_name="us-east-1",
                  config=Config(signature_version="s3v4", s3={"addressing_style": "path"}))
ran = []

# boto3
s3.create_bucket(Bucket="v")
assert "Status" not in s3.get_bucket_versioning(Bucket="v")
s3.put_bucket_versioning(Bucket="v", VersioningConfiguration={"Status": "Enabled"})
assert s3.get_bucket_versioning(Bucket="v")["Status"] == "Enabled"
ids = [s3.put_object(Bucket="v", Key="d/f.txt", Body=b"v%d" % i, Metadata={"n": str(i)})["VersionId"] for i in range(5)]
g = s3.get_object(Bucket="v", Key="d/f.txt", VersionId=ids[1])
assert g["Body"].read() == b"v1" and g["VersionId"] == ids[1] and g["Metadata"] == {"n": "1"}
assert s3.head_object(Bucket="v", Key="d/f.txt")["VersionId"] == ids[4]
m = s3.delete_object(Bucket="v", Key="d/f.txt")
assert m["DeleteMarker"] is True
try:
    s3.get_object(Bucket="v", Key="d/f.txt")
    raise SystemExit("a deleted object was served")
except s3.exceptions.NoSuchKey as e:
    assert e.response["ResponseMetadata"]["HTTPHeaders"]["x-amz-delete-marker"] == "true"
pages = list(s3.get_paginator("list_object_versions").paginate(Bucket="v", PaginationConfig={"PageSize": 2}))
vs = [v["VersionId"] for p in pages for v in p.get("Versions", [])]
assert vs == ids[::-1] and [d["VersionId"] for p in pages for d in p.get("DeleteMarkers", [])] == [m["VersionId"]]
r = s3.copy_object(Bucket="v", Key="d/f.txt", CopySource={"Bucket": "v", "Key": "d/f.txt", "VersionId": ids[2]})
assert r["CopySourceVersionId"] == ids[2] and s3.get_object(Bucket="v", Key="d/f.txt")["Body"].read() == b"v2"
s3.delete_object(Bucket="v", Key="d/f.txt", VersionId=r["VersionId"])
s3.delete_object(Bucket="v", Key="d/f.txt", VersionId=m["VersionId"])
assert s3.head_object(Bucket="v", Key="d/f.txt")["VersionId"] == ids[4]
big = os.urandom(20 << 20)
s3.upload_fileobj(io.BytesIO(big), "v", "big")  # multipart
first = s3.head_object(Bucket="v", Key="big")["VersionId"]
s3.upload_fileobj(io.BytesIO(b"small"), "v", "big")
out = io.BytesIO()
s3.download_fileobj("v", "big", out, ExtraArgs={"VersionId": first})  # ranges in parallel
assert out.getvalue() == big
s3.copy({"Bucket": "v", "Key": "big", "VersionId": first}, "v", "big2", Config=boto3.s3.transfer.TransferConfig(multipart_threshold=8 << 20))  # UploadPartCopy
assert s3.get_object(Bucket="v", Key="big2")["Body"].read() == big
url = s3.generate_presigned_url("get_object", Params={"Bucket": "v", "Key": "d/f.txt", "VersionId": ids[0]})
import urllib.request
assert urllib.request.urlopen(url).read() == b"v0"
b = boto3.resource("s3", endpoint_url=ep, aws_access_key_id="AKIATEST", aws_secret_access_key="secretsecret", region_name="us-east-1").Bucket("v")
b.object_versions.delete()  # what every recipe for emptying a bucket does
assert not list(b.object_versions.all())
s3.delete_bucket(Bucket="v")
ran.append("boto3 " + boto3.__version__)

# AWS CLI
def aws(*a, ok=True):
    p = subprocess.run([os.path.dirname(sys.executable) + "/aws", "--endpoint-url", ep, *a], env=env, capture_output=True, text=True)
    assert (p.returncode == 0) == ok, (a, p.stdout, p.stderr)
    return json.loads(p.stdout) if p.stdout.startswith("{") else p.stdout
with tempfile.TemporaryDirectory() as t:
    aws("s3", "mb", "s3://cli")
    aws("s3api", "put-bucket-versioning", "--bucket", "cli", "--versioning-configuration", "Status=Enabled")
    open(t + "/a", "w").write("1"); open(t + "/b", "w").write("1")
    aws("s3", "sync", t, "s3://cli/x")
    open(t + "/a", "w").write("22"); os.remove(t + "/b")
    aws("s3", "sync", "--delete", t, "s3://cli/x")
    l = aws("s3api", "list-object-versions", "--bucket", "cli", "--prefix", "x/")
    assert [(v["Key"], v["IsLatest"], v["Size"]) for v in l["Versions"]] == [("x/a", True, 2), ("x/a", False, 1), ("x/b", False, 1)]
    assert [(v["Key"], v["IsLatest"]) for v in l["DeleteMarkers"]] == [("x/b", True)]
    aws("s3api", "delete-object", "--bucket", "cli", "--key", "x/b", "--version-id", l["DeleteMarkers"][0]["VersionId"])
    aws("s3api", "get-object", "--bucket", "cli", "--key", "x/a", "--version-id", l["Versions"][1]["VersionId"], t + "/old")
    assert open(t + "/old").read() == "1" and aws("s3", "ls", "s3://cli/x/").count("\n") == 2
    aws("s3", "rb", "s3://cli", ok=False)
ran.append(subprocess.run([os.path.dirname(sys.executable) + "/aws", "--version"], capture_output=True, text=True).stdout.split()[0])

# minio-py
c = minio.Minio(endpoint=ep.removeprefix("http://"), access_key="AKIATEST", secret_key="secretsecret", secure=False, region="us-east-1")
c.make_bucket(bucket_name="mnio")
c.set_bucket_versioning(bucket_name="mnio", config=VersioningConfig(ENABLED))
assert c.get_bucket_versioning(bucket_name="mnio").status == ENABLED
try:
    c.set_bucket_versioning(bucket_name="mnio", config=VersioningConfig(SUSPENDED))
    raise SystemExit("suspended")
except minio.error.S3Error as e:
    assert e.code == "NotImplemented"
a = [c.put_object(bucket_name="mnio", object_name="k/ü &+", data=io.BytesIO(x), length=len(x)).version_id for x in (b"one", b"two")]
assert c.get_object(bucket_name="mnio", object_name="k/ü &+", version_id=a[0]).read() == b"one"
c.copy_object(bucket_name="mnio", object_name="c", source=CopySource(bucket_name="mnio", object_name="k/ü &+", version_id=a[0]))
assert c.get_object(bucket_name="mnio", object_name="c").read() == b"one"
c.remove_object(bucket_name="mnio", object_name="k/ü &+")
l = [(o.object_name, o.version_id, o.is_latest, o.is_delete_marker) for o in c.list_objects(bucket_name="mnio", prefix="k/", recursive=True, include_version=True)]
assert sorted((x[1] for x in l if not x[3])) == sorted(a) and [str(x[2]).lower() for x in l if x[3]] == ["true"], l
c.remove_object(bucket_name="mnio", object_name="k/ü &+", version_id=[x[1] for x in l if x[3]][0])
assert c.get_object(bucket_name="mnio", object_name="k/ü &+").read() == b"two"
ran.append("minio-py " + minio.__version__)

# rclone: its own versioned view, its time travel, its cleanup
flags = ["--config", "/dev/null", "--s3-provider", "Other", "--s3-endpoint", ep, "--s3-access-key-id", "AKIATEST", "--s3-secret-access-key", "secretsecret", "--s3-force-path-style"]
def rc(*a, ok=True):
    p = subprocess.run([rclone, *a, *flags], env=env, capture_output=True, text=True)
    assert (p.returncode == 0) == ok, (a, p.stdout, p.stderr)
    return p.stdout
with tempfile.TemporaryDirectory() as t:
    rc("mkdir", ":s3:rcl")
    rc("backend", "versioning", ":s3:rcl", "Enabled")
    assert "Enabled" in rc("backend", "versioning", ":s3:rcl")
    for i in range(3):
        os.makedirs(t + "/src", exist_ok=True)
        open(t + "/src/data.csv", "w").write("release %d" % i)
        open(t + "/src/only%d" % i, "w").write(str(i))
        if i: os.remove(t + "/src/only%d" % (i - 1))
        rc("sync", t + "/src", ":s3:rcl/set")
        if i == 1:
            time.sleep(1.1); at = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"); time.sleep(1.1)
    old = rc("lsf", "--s3-versions", ":s3:rcl/set").split()
    assert len(old) == 6 and sum("-v" in x for x in old) >= 4, old  # data.csv three times, and all three others
    rc("copy", "--s3-version-at", at, ":s3:rcl/set", t + "/then")
    assert open(t + "/then/data.csv").read() == "release 1" and sorted(os.listdir(t + "/then")) == ["data.csv", "only1"]
    rc("backend", "cleanup-hidden", ":s3:rcl")
    assert rc("lsf", "--s3-versions", ":s3:rcl/set").split() == ["data.csv", "only2"]
    rc("purge", "--s3-versions", ":s3:rcl")
ran.append(subprocess.run([rclone, "version"], capture_output=True, text=True).stdout.split("\n")[0])
print("all assertions hold:", ", ".join(ran))
