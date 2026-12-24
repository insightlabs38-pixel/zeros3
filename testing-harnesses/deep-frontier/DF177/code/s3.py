"""Minimal signed S3 requests for the DF177 lab (controls use their own code path, not the engine's client)."""
import hashlib, hmac, datetime, http.client, urllib.parse, sys
AK, SK, RG = 'AKIAZEROS3EXAMPLE01', None, 'us-east-1'
import os
SK = os.environ.get('Z3SK', '')
class S3:
    def __init__(s, host='127.0.0.1:9177'):
        s.host = host; s.c = http.client.HTTPConnection(host); s.n = s.down = s.up = 0
    def req(s, m, path, q='', body=b'', h=None):
        h = dict(h or {}); now = datetime.datetime.now(datetime.timezone.utc); d = now.strftime('%Y%m%dT%H%M%SZ')
        hh = {'host': s.host, 'x-amz-date': d, 'x-amz-content-sha256': hashlib.sha256(body).hexdigest()}
        for k, v in h.items(): hh[k.lower()] = v
        names = ';'.join(sorted(hh)); p = urllib.parse.quote(path)
        can = '\n'.join([m, p, q, ''.join(f'{k}:{hh[k]}\n' for k in sorted(hh)), names, hh['x-amz-content-sha256']])
        sc = f'{d[:8]}/{RG}/s3/aws4_request'; sts = '\n'.join(['AWS4-HMAC-SHA256', d, sc, hashlib.sha256(can.encode()).hexdigest()])
        k = ('AWS4' + SK).encode()
        for x in (d[:8], RG, 's3', 'aws4_request'): k = hmac.new(k, x.encode(), hashlib.sha256).digest()
        hh['authorization'] = f'AWS4-HMAC-SHA256 Credential={AK}/{sc}, SignedHeaders={names}, Signature={hmac.new(k, sts.encode(), hashlib.sha256).hexdigest()}'
        s.c.request(m, p + ('?' + q if q else ''), body, hh); r = s.c.getresponse(); b = r.read()
        s.n += 1; s.down += len(b); s.up += len(body)
        return r.status, dict((a.lower(), b) for a, b in r.getheaders()), b
if __name__ == '__main__':
    print(S3().req(sys.argv[1], sys.argv[2])[::2])
