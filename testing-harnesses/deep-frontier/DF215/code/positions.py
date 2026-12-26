"""pyarrow reads the files that DF215_OUT=DIR TestDF215Positions wrote. positions.py DIR"""
import glob, sys
import pyarrow.parquet as pq
want = ["s3://elsewhere/a/long/way/t/data/" + c for c in "aabccd"]
files = sorted(glob.glob(sys.argv[1] + "/*.parquet"))
for f in files:
    t = pq.read_table(f)
    assert t.column("file_path").cast("string").to_pylist() == want and t.column("pos").to_pylist() == list(range(6)), f
print(len(files), "files read by pyarrow")
assert len(files) == 16
