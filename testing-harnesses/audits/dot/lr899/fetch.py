"""Fetch bounded original prefix samples from the public publisher."""
import hashlib
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from urllib.request import Request, urlopen

SIZE = 8 << 20
SOURCES = {
    "sea2025": ("sea1c01_20250414_20250421_1.0000.csv",38111259088,
                "94a47c0e5a0f94aed4e85a49d7c1ea33a83760fcf13878131a0b69b107b6c7e3"),
    "nha2023": ("rnha0c01_20230315_20230322_0.8000.csv",16842373731,
                "0e11880e4bedc46692d83a6b0ef94e07516baf641a332e9a3fa6f68950a02a28"),
}
HOLDOUT = {
    "sea2025": (12700352512,"eefaaf92f620e101598495123c2dbc1b620ffa11501171e4f13b42e94cc858d0"),
    "nha2023": (5611978752,"ed2ac9a9fa662d76f5a913905caa137c7a152ded0ca057b6fb863412847278bf"),
}
def fetch(row):
    name, file, total, offset, want = row
    url = 'https://cachelib-workload-sharing.s3.amazonaws.com/pub/cdn/' + file
    req = Request(url, headers={"Range": f"bytes={offset}-{offset+SIZE-1}", "Accept-Encoding": "identity"})
    with urlopen(req, timeout=20) as res:
        expected = f"bytes {offset}-{offset+SIZE-1}/{total}"
        assert res.status == 206 and res.headers.get("Content-Range") == expected
        buf = res.read(SIZE)
        etag = res.headers.get("ETag")
    assert len(buf) == SIZE and hashlib.sha256(buf).hexdigest() == want
    out = Path(__file__).resolve().parent / "tmp" / f"{name}.csv"
    out.parent.mkdir(exist_ok=True); out.write_bytes(buf)
    return name, file, expected, etag, want

if __name__ == "__main__":
    with ThreadPoolExecutor(len(SOURCES)) as pool:
        jobs = [(name,file,total,0,want) for name,(file,total,want) in SOURCES.items()]
        jobs += [(name+"_holdout",file,total,*HOLDOUT[name])
                 for name,(file,total,_) in SOURCES.items()]
        for line in pool.map(fetch,jobs): print(*line)
