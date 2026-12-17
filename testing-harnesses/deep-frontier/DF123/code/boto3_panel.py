#!/usr/bin/env python3
"""DF123 boto3 panel: the request paths DF123 changed (DeleteObjects bodies,
presigned query parsing, LIST manifests) plus copy, conditional and multipart
control paths, driven by an independent client (boto3/botocore) against a
disposable local store with synthetic credentials.
Usage: boto3_panel.py <zeros3-binary>   Prints one line per case, then a tally."""
import socket, subprocess, sys, tempfile, time, urllib.error, urllib.parse, urllib.request
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

AK, SK = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01"
KEYS = ["plain", "a b", "x&y<z>", "q\"'", "日本/k", "tab\tkey", "nl\nkey", "cr\rkey", "plus+key", "%2F", "~!*()", "dir/deep/k"]
results = []

def case(name, fn):
    try:
        fn()
        results.append(True)
        print("PASS", name)
    except Exception as e:  # noqa: BLE001 - a panel reports every failure
        results.append(False)
        print("FAIL", name, "--", repr(e)[:300])

def expect(cond, msg):
    if not cond:
        raise AssertionError(msg)

def code(fn):
    try:
        fn()
    except ClientError as e:
        return e.response["Error"]["Code"], e.response["ResponseMetadata"]["HTTPStatusCode"]
    return None, 200

def main():
    sock = socket.socket(); sock.bind(("127.0.0.1", 0)); addr = "127.0.0.1:%d" % sock.getsockname()[1]; sock.close()
    store = tempfile.mkdtemp(prefix="df123-boto3-")
    srv = subprocess.Popen([sys.argv[1], "-store", store, "-addr", addr, "-region", "us-east-1",
                            "-access-key", AK, "-secret-key", SK], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        for _ in range(200):
            try:
                socket.create_connection(("127.0.0.1", int(addr.split(":")[1])), 0.2).close(); break
            except OSError:
                time.sleep(0.05)
        s3 = boto3.client("s3", endpoint_url="http://" + addr, aws_access_key_id=AK, aws_secret_access_key=SK,
                          region_name="us-east-1", config=Config(signature_version="s3v4", s3={"addressing_style": "path"},
                                                                 retries={"max_attempts": 1}))
        b = "df123"
        s3.create_bucket(Bucket=b)
        etags = {}
        def put_all():
            for k in KEYS:
                etags[k] = s3.put_object(Bucket=b, Key=k, Body=k.encode() * 3)["ETag"]
        case("put tricky keys", put_all)
        def list_all():
            got, tok, pages = [], None, 0
            while True:
                kw = {"Bucket": b, "MaxKeys": 5}
                if tok: kw["ContinuationToken"] = tok
                r = s3.list_objects_v2(**kw); pages += 1
                got += [(o["Key"], o["ETag"], o["Size"], o["LastModified"]) for o in r.get("Contents", [])]
                if not r["IsTruncated"]: break
                tok = r["NextContinuationToken"]
            expect(sorted(k for k, *_ in got) == sorted(KEYS), got)
            expect(all(etags[k] == e and sz == 3 * len(k.encode()) and lm.year >= 2026 for k, e, sz, lm in got), got)
            expect(pages == 3, pages)
        case("list v2 paged, LastModified on every row", list_all)
        def list_url():
            r = s3.list_objects_v2(Bucket=b, EncodingType="url", Delimiter="/")
            got = sorted(urllib.parse.unquote(p["Prefix"]) for p in r["CommonPrefixes"])  # caller-set encoding is not undone by botocore
            expect(got == ["dir/", "日本/"], r["CommonPrefixes"])
        case("list v2 url encoding with delimiter", list_url)
        def presign_get():
            for k in KEYS:
                u = s3.generate_presigned_url("get_object", Params={"Bucket": b, "Key": k}, ExpiresIn=600)
                expect(urllib.request.urlopen(u).read() == k.encode() * 3, k)
        case("presigned GET of every key", presign_get)
        def presign_bad():
            u = s3.generate_presigned_url("get_object", Params={"Bucket": b, "Key": "plain"}, ExpiresIn=600)
            sig = u.rsplit("X-Amz-Signature=", 1)[1][:64]
            bad = u.replace("X-Amz-Signature=" + sig, "X-Amz-Signature=" + ("0" if sig[0] != "0" else "1") + sig[1:])
            try:
                urllib.request.urlopen(bad); raise AssertionError("tampered signature served")
            except urllib.error.HTTPError as e:
                expect(e.code == 403, e.code)
            try:
                urllib.request.urlopen(u + "&X-Amz-Signature=" + sig); raise AssertionError("duplicate parameter served")
            except urllib.error.HTTPError as e:
                expect(e.code in (400, 403), e.code)
        case("presigned GET refuses a tampered or repeated signature", presign_bad)
        def presign_put():
            u = s3.generate_presigned_url("put_object", Params={"Bucket": b, "Key": "pp &k"}, ExpiresIn=600)
            urllib.request.urlopen(urllib.request.Request(u, data=b"presigned", method="PUT")).read()
            expect(s3.get_object(Bucket=b, Key="pp &k")["Body"].read() == b"presigned", "body")
        case("presigned PUT", presign_put)
        def conditional():
            expect(code(lambda: s3.head_object(Bucket=b, Key="plain", IfNoneMatch=etags["plain"]))[1] == 304, "304")
            expect(code(lambda: s3.get_object(Bucket=b, Key="plain", IfMatch='"0000"'))[1] == 412, "412")
            expect(code(lambda: s3.put_object(Bucket=b, Key="plain", Body=b"x", IfNoneMatch="*"))[1] == 412, "put 412")
        case("conditional HEAD/GET/PUT", conditional)
        def copy():
            for k in ["a b", "x&y<z>", "日本/k", "plus+key"]:
                s3.copy_object(Bucket=b, Key="copy/" + k, CopySource={"Bucket": b, "Key": k})
                expect(s3.get_object(Bucket=b, Key="copy/" + k)["Body"].read() == k.encode() * 3, k)
            c, st = code(lambda: s3.copy_object(Bucket=b, Key="copy/x", CopySource={"Bucket": b, "Key": "plain"}, CopySourceIfMatch='"0000"'))
            expect(st == 412, (c, st))
        case("CopyObject special keys and copy-source-if-match", copy)
        def mpu():
            up = s3.create_multipart_upload(Bucket=b, Key="mp k&")["UploadId"]
            p1 = s3.upload_part(Bucket=b, Key="mp k&", UploadId=up, PartNumber=1, Body=b"a" * (5 << 20))["ETag"]
            p2 = s3.upload_part(Bucket=b, Key="mp k&", UploadId=up, PartNumber=2, Body=b"tail")["ETag"]
            parts = s3.list_parts(Bucket=b, Key="mp k&", UploadId=up)["Parts"]
            expect([p["PartNumber"] for p in parts] == [1, 2], parts)
            ab = s3.create_multipart_upload(Bucket=b, Key="mp abort")["UploadId"]
            ups = {u["UploadId"] for u in s3.list_multipart_uploads(Bucket=b).get("Uploads", [])}
            expect({up, ab} <= ups, ups)
            s3.abort_multipart_upload(Bucket=b, Key="mp abort", UploadId=ab)
            s3.complete_multipart_upload(Bucket=b, Key="mp k&", UploadId=up,
                                         MultipartUpload={"Parts": [{"PartNumber": 1, "ETag": p1}, {"PartNumber": 2, "ETag": p2}]})
            body = s3.get_object(Bucket=b, Key="mp k&")["Body"].read()
            expect(len(body) == (5 << 20) + 4 and body.endswith(b"tail"), len(body))
        case("multipart create/upload/list/abort/complete", mpu)
        def delete_objects():
            objs = [{"Key": k} for k in KEYS] + [{"Key": "missing &"}, {"Key": "plain", "VersionId": "v1"}, {"Key": "a b", "VersionId": "null"}]
            r = s3.delete_objects(Bucket=b, Delete={"Objects": objs, "Quiet": False})
            deleted = sorted(d["Key"] for d in r.get("Deleted", []))
            errs = [(e["Key"], e["Code"]) for e in r.get("Errors", [])]
            expect(deleted == sorted(KEYS + ["missing &", "a b"]), deleted)
            expect(errs == [("plain", "InvalidArgument")], errs)
            left = {o["Key"] for o in s3.list_objects_v2(Bucket=b).get("Contents", [])}
            expect(not (left & set(KEYS)), left)
        case("DeleteObjects tricky keys, missing key, versions", delete_objects)
        def delete_quiet():
            ks = ["q%d &<>" % i for i in range(300)]
            for k in ks[:5]:
                s3.put_object(Bucket=b, Key=k, Body=b"q")
            r = s3.delete_objects(Bucket=b, Delete={"Objects": [{"Key": k} for k in ks], "Quiet": True})
            expect(not r.get("Deleted") and not r.get("Errors"), r)
            expect(code(lambda: s3.head_object(Bucket=b, Key=ks[0]))[1] == 404, "deleted")
        case("DeleteObjects quiet, 300 keys", delete_quiet)
        def delete_refused():
            st = code(lambda: s3.delete_objects(Bucket=b, Delete={"Objects": [{"Key": str(i)} for i in range(1001)]}))
            expect(st[0] == "MalformedXML", st)
        case("DeleteObjects over 1000 keys refused", delete_refused)
    finally:
        srv.terminate(); srv.wait(15)
    print("boto3 %s botocore %s passed=%d failed=%d" % (boto3.__version__, __import__("botocore").__version__,
                                                       results.count(True), results.count(False)))
    sys.exit(0 if all(results) else 1)

main()
