"""SigV4-signed requests for the DF227 lab, on a keep-alive connection (credentials from AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY)."""
import datetime, hashlib, hmac, http.client, os, urllib.parse


class S3:
    def __init__(self, host, region="us-east-1"):
        self.host, self.region = host, region
        self.ak, self.sk = os.environ["AWS_ACCESS_KEY_ID"], os.environ["AWS_SECRET_ACCESS_KEY"]
        self.c = http.client.HTTPConnection(host)
        self.requests = self.up = self.down = 0

    def req(self, method, path, query="", body=b"", headers=None):
        d = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
        h = {"host": self.host, "x-amz-date": d, "x-amz-content-sha256": hashlib.sha256(body).hexdigest()}
        for k, v in (headers or {}).items():
            h[k.lower()] = v
        names = ";".join(sorted(h))
        p = urllib.parse.quote(path)
        q = "&".join(sorted(f"{urllib.parse.quote(k, safe='')}={urllib.parse.quote(v, safe='')}" for k, v in urllib.parse.parse_qsl(query, keep_blank_values=True)))
        can = "\n".join([method, p, q, "".join(f"{k}:{h[k]}\n" for k in sorted(h)), names, h["x-amz-content-sha256"]])
        sc = f"{d[:8]}/{self.region}/s3/aws4_request"
        sts = "\n".join(["AWS4-HMAC-SHA256", d, sc, hashlib.sha256(can.encode()).hexdigest()])
        k = ("AWS4" + self.sk).encode()
        for x in (d[:8], self.region, "s3", "aws4_request"):
            k = hmac.new(k, x.encode(), hashlib.sha256).digest()
        h["authorization"] = f"AWS4-HMAC-SHA256 Credential={self.ak}/{sc}, SignedHeaders={names}, Signature={hmac.new(k, sts.encode(), hashlib.sha256).hexdigest()}"
        self.c.request(method, p + ("?" + q if q else ""), body, h)
        r = self.c.getresponse()
        b = r.read()
        self.requests, self.up, self.down = self.requests + 1, self.up + len(body), self.down + len(b)
        return r.status, dict((a.lower(), v) for a, v in r.getheaders()), b
