import os, sys, json, time
os.environ.setdefault("AWS_ACCESS_KEY_ID", "AKIAZEROS3EXAMPLE01")
os.environ.setdefault("AWS_SECRET_ACCESS_KEY", "zeros3exampleSecretKeyForM1TestingOnly01")
os.environ.setdefault("AWS_DEFAULT_REGION", "us-east-1")
import s3fs
def fs(port=9100):
    return s3fs.S3FileSystem(key=os.environ["AWS_ACCESS_KEY_ID"], secret=os.environ["AWS_SECRET_ACCESS_KEY"],
        client_kwargs={"endpoint_url": f"http://127.0.0.1:{port}", "region_name": "us-east-1"},
        config_kwargs={"s3": {"addressing_style": "path"}}, use_listings_cache=False)
if __name__ == "__main__":
    cmd = sys.argv[1]
    f = fs(int(os.environ.get("PORT", "9100")))
    if cmd == "mb":
        f.mkdir(sys.argv[2])
    elif cmd == "put":  # put LOCAL... s3://bucket/prefix/
        dst = sys.argv[-1]
        for p in sys.argv[2:-1]:
            t = time.time(); f.put_file(p, dst.rstrip("/") + "/" + os.path.basename(p)); print(p, round(time.time()-t, 3), "s")
    elif cmd == "ls":
        for x in f.ls(sys.argv[2], detail=True): print(x["name"], x["size"], x.get("ETag"))
