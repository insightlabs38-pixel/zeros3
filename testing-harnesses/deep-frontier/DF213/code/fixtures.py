#!/usr/bin/env python3
"""fixtures.py OUT GREEN.parquet...: small files with authentic rows (NYC TLC green taxis), one per writer or layout, and expect.json: what pyarrow
finds in every column chunk, and which row groups DuckDB finds a matching row in, for each of many conditions."""
import bisect, collections, datetime, decimal, json, math, os, random, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lab
import duckdb, polars, pyarrow as pa, pyarrow.compute as pc, pyarrow.parquet as pq

out, src = sys.argv[1], sys.argv[2:]
for d in ("old", "new"):
    os.makedirs(out + "/t/part=" + d, exist_ok=True)
keep = ["VendorID", "lpep_pickup_datetime", "store_and_fwd_flag", "PULocationID", "trip_distance", "fare_amount", "payment_type", "ehail_fee"]
a = pq.read_table(src[0]).select(keep).slice(63200, 5000).combine_chunks()  # the last ones have nulls
a = a.take(pa.array(sorted(random.Random(5).sample(range(5000), 700))))
b = pq.read_table(src[-1]).select(keep).slice(100, 400).combine_chunks()
T = out + "/t/"
strs = [f.name for f in a.schema if pa.types.is_string(f.type) or pa.types.is_large_string(f.type)]
enc = lambda ts, fl, st: {f.name: ts if pa.types.is_integer(f.type) or pa.types.is_timestamp(f.type) else fl if pa.types.is_floating(f.type) else st for f in a.schema if not pa.types.is_null(f.type)}
pq.write_table(a, T + "part=old/a-nostats.parquet", compression="snappy", write_statistics=False, row_group_size=150)
pq.write_table(a, T + "part=old/b-delta.parquet", compression="gzip", use_dictionary=False, data_page_version="2.0", row_group_size=200, column_encoding=enc("DELTA_BINARY_PACKED", "PLAIN", "DELTA_BYTE_ARRAY"))
pq.write_table(a, T + "part=old/c-split.parquet", compression="zstd", use_dictionary=False, row_group_size=300, column_encoding=enc("PLAIN", "BYTE_STREAM_SPLIT", "DELTA_LENGTH_BYTE_ARRAY"))
duckdb.sql("COPY (SELECT * EXCLUDE (payment_type), PULocationID::VARCHAR || ' zone' AS zone FROM b) TO '%s' (FORMAT parquet, COMPRESSION zstd, ROW_GROUP_SIZE 2048)" % (T + "part=new/d-duckdb.parquet"))
polars.from_arrow(b).write_parquet(T + "part=new/e-polars.parquet", row_group_size=130)
pq.write_table(a, T + "part=old/f-int96.parquet", compression="brotli", use_deprecated_int96_timestamps=True, row_group_size=250)
t = a.column("lpep_pickup_datetime")
fare = pc.fill_null(a.column("fare_amount"), 0)
types = pa.table({
    "d": t.cast(pa.date32(), safe=False), "ms": t.cast(pa.timestamp("ms"), safe=False), "utc": t.cast(pa.timestamp("us", tz="UTC")),
    "f": a.column("trip_distance").cast(pa.float32()), "nan": pc.if_else(pc.greater(fare, 30), float("nan"), a.column("fare_amount")),
    "dec": pc.round(fare, 2).cast(pa.decimal128(12, 2), safe=False), "dec30": pc.round(fare, 3).cast(pa.decimal128(30, 3), safe=False),
    "u32": pc.multiply(a.column("PULocationID"), 16000000).cast(pa.uint32()), "u64": pc.multiply(a.column("PULocationID").cast(pa.uint64()), pa.scalar(2**55, pa.uint64())),
    "yes": pc.equal(a.column("PULocationID"), 74), "long": pc.binary_join_element_wise(pc.if_else(pc.greater(fare, 12), "x" * 300, "y" * 260), a.column("PULocationID").cast(pa.string()), "-"),
    "lpep_pickup_datetime": t})
pq.write_table(types, T + "part=old/g-types.parquet", compression="lz4", row_group_size=175, dictionary_pagesize_limit=600)
pq.write_table(types.slice(0, 200).drop_columns(["long"]), T + "part=old/h-types.parquet", compression="none", row_group_size=100, use_dictionary=False, store_decimal_as_integer=True)
pq.write_table(b.drop_columns(["ehail_fee"]), T + "part=new/i-plain.parquet", row_group_size=200)

files = sorted(os.path.relpath(os.path.join(d, f), T) for d, _, l in os.walk(T) for f in l)
ends, chunks = {}, {}
key = lambda v: v.isoformat() if isinstance(v, (datetime.datetime, datetime.date)) else str(v) if isinstance(v, decimal.Decimal) else v
for f in files:
    p = pq.ParquetFile(T + f)
    ends[f] = [0]
    for g in range(p.num_row_groups):
        tab = p.read_row_group(g)
        ends[f].append(ends[f][-1] + tab.num_rows)
        for c in tab.column_names:
            v = tab.column(c).to_pylist()
            nans = sum(1 for x in v if isinstance(x, float) and math.isnan(x))
            w = [x for x in v if x is not None and not (isinstance(x, float) and math.isnan(x))]
            chunks["%s/%d/%s" % (f, g, c)] = [len(v), sum(x is None for x in v), nans] + ([key(min(w)), key(max(w))] if w else [])
random.seed(7)
con = duckdb.connect()
con.sql("SET TimeZone='UTC'")
cols = lab.leaves([T + f for f in files])
cond = [lab.condition(cols, random) for _ in range(260)] + [
    "fare_amount > 0.1 AND fare_amount < 0.2", "f = 0.1", "\"f\" > 1.1 AND f < 1.2", "nan > 1000", "nan != 5", "u64 > 9223372036854775808", "u32 > 4000000000", "yes = true AND dec > 20.005",
    "part = 'new'", "part > 'new' OR zone IS NOT NULL", "part = 'new' AND PULocationID = 74", "part IS NULL", "utc >= '2023-01-31 22:00:00+02' AND utc < '2023-01-31 20:30:00+00'", "zone = '74 zone'", "zone IS NULL AND payment_type = 2",
    "payment_type NOT IN (1, 2)", "PULocationID = 74.0", "PULocationID < 41.5 AND PULocationID > 40.5", "lpep_pickup_datetime < '2010-01-01'", "ehail_fee IS NOT NULL", "store_and_fwd_flag = 'Y'",
    "store_and_fwd_flag > 'N'", "dec30 BETWEEN 100 AND 200", "ms = '2009-01-01 00:00:00'"]
truth = []
for w in cond:
    hit = collections.defaultdict(set)
    try:
        rows = con.sql("SELECT filename, file_row_number FROM read_parquet('%s**/*.parquet', union_by_name=true, filename=true, file_row_number=true, hive_partitioning=true) WHERE %s" % (T, w)).fetchall()
    except duckdb.Error as e:
        print("no", w, str(e)[:120], file=sys.stderr)
        continue
    for f, n in rows:
        f = os.path.relpath(f, T)
        hit[f].add(bisect.bisect_right(ends[f], n) - 1)
    truth.append({"where": w, "rows": len(rows), "groups": {f: sorted(g) for f, g in sorted(hit.items())}})
json.dump({"chunks": chunks, "conditions": truth}, open(out + "/expect.json", "w"), indent=0, separators=(",", ":"))
print(len(truth), "conditions", sum(os.path.getsize(T + f) for f in files), "bytes")
