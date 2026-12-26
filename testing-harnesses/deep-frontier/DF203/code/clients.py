"""Ordinary clients give a bucket rules, and the server carries them out: boto3, the AWS CLI, minio-py and s3cmd, unchanged.
usage: clients.py ENDPOINT (credentials AKIATEST / secretsecret). Every step asserts; the last line says what ran."""
import datetime, json, os, subprocess, sys, tempfile, time
import boto3, botocore, minio
from botocore.config import Config
from minio.commonconfig import ENABLED, Filter
from minio.lifecycleconfig import LifecycleConfig, Rule, Expiration, NoncurrentVersionExpiration, AbortIncompleteMultipartUpload

ep = sys.argv[1]
here = os.path.dirname(sys.executable)
env = dict(os.environ, AWS_ACCESS_KEY_ID="AKIATEST", AWS_SECRET_ACCESS_KEY="secretsecret", AWS_DEFAULT_REGION="us-east-1", AWS_CONFIG_FILE="/dev/null", AWS_SHARED_CREDENTIALS_FILE="/dev/null")
s3 = boto3.client("s3", endpoint_url=ep, aws_access_key_id="AKIATEST", aws_secret_access_key="secretsecret", region_name="us-east-1", config=Config(s3={"addressing_style": "path"}))
utc = datetime.timezone.utc
past = datetime.datetime(2020, 1, 1, tzinfo=utc)

def until(what, ok):
    for _ in range(300):
        if ok():
            return
        time.sleep(0.02)
    raise SystemExit("never: " + what)

def refused(code, f, **kw):
    try:
        f(**kw)
    except botocore.exceptions.ClientError as e:
        assert e.response["Error"]["Code"] == code, e
        return
    raise SystemExit("taken: %r" % kw)

# boto3
s3.create_bucket(Bucket="rules")
s3.put_bucket_versioning(Bucket="rules", VersioningConfiguration={"Status": "Enabled"})
refused("NoSuchLifecycleConfiguration", s3.get_bucket_lifecycle_configuration, Bucket="rules")
for i in range(1200):
    s3.put_object(Bucket="rules", Key="tmp/%d" % i, Body=b"x")
s3.put_object(Bucket="rules", Key="keep/1", Body=b"x")
rules = [{"ID": "tmp", "Status": "Enabled", "Filter": {"Prefix": "tmp/"}, "Expiration": {"Date": past}},
         {"ID": "history", "Status": "Enabled", "Filter": {"And": {"Prefix": "keep/", "ObjectSizeGreaterThan": 10}},
          "NoncurrentVersionExpiration": {"NoncurrentDays": 30, "NewerNoncurrentVersions": 5}},
         {"ID": "uploads", "Status": "Enabled", "Filter": {"Prefix": ""}, "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}}]
s3.put_bucket_lifecycle_configuration(Bucket="rules", LifecycleConfiguration={"Rules": rules})
assert s3.get_bucket_lifecycle_configuration(Bucket="rules")["Rules"] == rules
until("tmp/ is empty", lambda: s3.list_objects_v2(Bucket="rules", Prefix="tmp/")["KeyCount"] == 0)
assert s3.list_objects_v2(Bucket="rules")["KeyCount"] == 1
m = s3.list_object_versions(Bucket="rules", Prefix="tmp/7")
assert len(m["DeleteMarkers"]) == len(m["Versions"])
old = [x for x in m["Versions"] if x["Key"] == "tmp/7"][0]["VersionId"]
assert s3.get_object(Bucket="rules", Key="tmp/7", VersionId=old)["Body"].read() == b"x"
up = s3.create_multipart_upload(Bucket="rules", Key="big")
assert up["AbortRuleId"] == "uploads" and up["AbortDate"] > datetime.datetime.now(utc) + datetime.timedelta(days=7)
for f, a in (({"Tag": {"Key": "a", "Value": "b"}}, {"Expiration": {"Days": 1}}), ({"Prefix": ""}, {"Transitions": [{"Days": 30, "StorageClass": "GLACIER"}]})):
    refused("NotImplemented", s3.put_bucket_lifecycle_configuration, Bucket="rules", LifecycleConfiguration={"Rules": [dict(a, ID="t", Status="Enabled", Filter=f)]})
assert len(s3.get_bucket_lifecycle_configuration(Bucket="rules")["Rules"]) == 3
s3.put_bucket_lifecycle_configuration(Bucket="rules", LifecycleConfiguration={"Rules": [{"ID": "a b", "Status": "Enabled", "Filter": {"Prefix": "keep/"}, "Expiration": {"Days": 9}}]})
h = s3.head_object(Bucket="rules", Key="keep/1")
assert h["Expiration"].endswith('rule-id="a+b"') and s3.put_object(Bucket="rules", Key="keep/2", Body=b"")["Expiration"] == h["Expiration"], h
assert "Expiration" not in s3.put_object(Bucket="rules", Key="other", Body=b"")

# AWS CLI
def aws(*a):
    r = subprocess.run([here + "/aws", "--endpoint-url", ep, *a], env=env, capture_output=True, text=True)
    assert r.returncode == 0, r.stderr
    return json.loads(r.stdout) if r.stdout.strip() else None

want = {"Rules": [{"ID": "cli", "Status": "Enabled", "Filter": {"Prefix": "logs/"}, "Expiration": {"Days": 3}}]}
aws("s3api", "put-bucket-lifecycle-configuration", "--bucket", "rules", "--lifecycle-configuration", json.dumps(want))
got = aws("s3api", "get-bucket-lifecycle-configuration", "--bucket", "rules")
assert got["Rules"] == want["Rules"], got
aws("s3api", "delete-bucket-lifecycle", "--bucket", "rules")
refused("NoSuchLifecycleConfiguration", s3.get_bucket_lifecycle_configuration, Bucket="rules")

# minio-py
mc = minio.Minio(ep.split("//")[1], "AKIATEST", "secretsecret", secure=False)
mc.set_bucket_lifecycle("rules", LifecycleConfig([Rule(ENABLED, rule_filter=Filter(prefix="logs/"), rule_id="m", expiration=Expiration(days=5),
    noncurrent_version_expiration=NoncurrentVersionExpiration(noncurrent_days=2, newer_noncurrent_versions=4),
    abort_incomplete_multipart_upload=AbortIncompleteMultipartUpload(days_after_initiation=1))]))
r = mc.get_bucket_lifecycle("rules").rules[0]
assert (r.rule_id, r.expiration.days, r.noncurrent_version_expiration.newer_noncurrent_versions, r.abort_incomplete_multipart_upload.days_after_initiation) == ("m", 5, 4, 1)
mc.delete_bucket_lifecycle("rules")
assert mc.get_bucket_lifecycle("rules") is None

# s3cmd: rules of its own making
with tempfile.TemporaryDirectory() as d:
    conf, host = d + "/c", ep.split("//")[1]
    with open(conf, "w") as f:
        f.write("[default]\naccess_key=AKIATEST\nsecret_key=secretsecret\nhost_base=%s\nhost_bucket=%s\nuse_https=False\nbucket_location=us-east-1\n" % (host, host))
    def s3cmd(*a):
        r = subprocess.run([here + "/s3cmd", "-c", conf, *a], capture_output=True, text=True)
        assert r.returncode == 0, r.stderr + r.stdout
        return r.stdout
    s3cmd("expire", "s3://rules", "--expiry-date=2020-01-01", "--expiry-prefix=other")
    assert "<Date>2020-01-01" in s3cmd("getlifecycle", "s3://rules")
    until("other is gone", lambda: "Contents" not in s3.list_objects_v2(Bucket="rules", Prefix="other"))
    s3cmd("dellifecycle", "s3://rules")
ver = lambda c: subprocess.run([here + "/" + c, "--version"], capture_output=True, text=True).stdout.split()
print("ok: boto3 %s, %s, minio-py %s, s3cmd %s" % (boto3.__version__, ver("aws")[0], minio.__version__, ver("s3cmd")[-1]))
