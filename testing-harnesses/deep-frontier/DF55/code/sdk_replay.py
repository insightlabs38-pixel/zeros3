# DF55 D55-V: boto3 replay of version/subresource calls against a scratch `zeros3 serve`.
# usage: python sdk_replay.py ENDPOINT AK SK HISTORICAL_VERSION_ID   (bucket vb, keys k1..k4 pre-populated)
import sys, boto3, botocore
from botocore.config import Config
ep, ak, sk, hist = sys.argv[1:5]
c = boto3.client("s3", endpoint_url=ep, aws_access_key_id=ak, aws_secret_access_key=sk, region_name="us-east-1",
                 config=Config(s3={"addressing_style": "path"}, retries={"max_attempts": 1}))
def run(name, f):
    try:
        r = f(); r.pop("ResponseMetadata", None)
        b = r.get("Body"); 
        if b is not None: r["Body"] = "%d bytes" % len(b.read())
        print("%-34s OK %s" % (name, {k: v for k, v in r.items() if k in ("Body", "VersionId", "DeleteMarker", "Deleted", "Errors", "TagSet", "Versions", "ContentLength")}))
    except botocore.exceptions.ClientError as e:
        print("%-34s %s %s" % (name, e.response["ResponseMetadata"]["HTTPStatusCode"], e.response["Error"].get("Code")))
def state():
    for k in ("k1", "k2", "k3", "k4"):
        try: print("  state %s %d bytes" % (k, len(c.get_object(Bucket="vb", Key=k)["Body"].read())))
        except botocore.exceptions.ClientError as e: print("  state %s %s" % (k, e.response["Error"].get("Code")))
run("get_object VersionId=hist", lambda: c.get_object(Bucket="vb", Key="k1", VersionId=hist))
run("head_object VersionId=hist", lambda: c.head_object(Bucket="vb", Key="k1", VersionId=hist))
run("delete_object VersionId=hist", lambda: c.delete_object(Bucket="vb", Key="k1", VersionId=hist))
run("delete_objects VersionId=hist", lambda: c.delete_objects(Bucket="vb", Delete={"Objects": [{"Key": "k1", "VersionId": hist}]}))
run("copy_object CopySource VersionId", lambda: c.copy_object(Bucket="vb", Key="k5", CopySource={"Bucket": "vb", "Key": "k1", "VersionId": hist}))
run("put_object_tagging", lambda: c.put_object_tagging(Bucket="vb", Key="k2", Tagging={"TagSet": [{"Key": "a", "Value": "b"}]}))
run("get_object_tagging", lambda: c.get_object_tagging(Bucket="vb", Key="k2"))
run("delete_object_tagging", lambda: c.delete_object_tagging(Bucket="vb", Key="k3"))
run("put_object_acl", lambda: c.put_object_acl(Bucket="vb", Key="k4", ACL="private"))
run("list_object_versions", lambda: c.list_object_versions(Bucket="vb"))
run("put_bucket_versioning", lambda: c.put_bucket_versioning(Bucket="vb", VersioningConfiguration={"Status": "Enabled"}))
run("delete_bucket_cors (empty bucket)", lambda: c.delete_bucket_cors(Bucket="eb"))
run("head_bucket eb", lambda: c.head_bucket(Bucket="eb"))
run("get_object VersionId=null", lambda: c.get_object(Bucket="vb", Key="k1", VersionId="null"))
state()
