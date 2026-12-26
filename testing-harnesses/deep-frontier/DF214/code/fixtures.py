"""fixtures.py OUT: small files of pyarrow, Polars, DuckDB, and what they are: Iceberg's names of their types, and bounds as Iceberg's appendix D writes them, from the values."""
import sys, json, struct, datetime as dt, decimal, uuid
import pyarrow as pa, pyarrow.parquet as pq, polars as pl, duckdb
O = sys.argv[1]; D = decimal.Decimal; out = {}
le = lambda f: lambda x: struct.pack("<" + f, x).hex()
us = lambda x: le("q")(round((x.replace(tzinfo=dt.timezone.utc) - dt.datetime(1970, 1, 1, tzinfo=dt.timezone.utc)) / dt.timedelta(microseconds=1)))
day = lambda x: le("i")((x - dt.date(1970, 1, 1)).days)
def two(n):
    k = 1
    while not -(1 << 8 * k - 1) <= n < 1 << 8 * k - 1: k += 1
    return n.to_bytes(k, "big", signed=True).hex()
s = lambda x: x.encode().hex()
def note(name, types, enc, bad=()):
    t = pq.read_table(f"{O}/{name}")
    b = {c: {"Lo": f(min(v)), "Hi": f(max(v))} for c, f in enc.items() if (v := [x for x in t[c].to_pylist() if x is not None])}
    out[name] = {"records": t.num_rows, "types": types, "bad": sorted(bad), "bounds": b}
ts = [dt.datetime(1969, 12, 31, 23, 59, 59, 123000), None, dt.datetime(2026, 5, 5, 1, 2, 3, 456000)]
t = pa.table({"i": pa.array([3, -200, None], pa.int32()), "l": pa.array([2**40, -1, 5]), "i8": pa.array([-1, 5, None], pa.int8()), "u16": pa.array([1, 65535, 2], pa.uint16()), "b": [True, False, None],
  "s": ["ä", "zebra", None], "tm": pa.array(ts, pa.timestamp("ms")), "tu": pa.array(ts, pa.timestamp("us", "UTC")), "d": pa.array([dt.date(1960, 1, 1), dt.date(2026, 1, 1), None]),
  "f": pa.array([1.5, None, float("nan")]), "dec": pa.array([D("-1.28"), D("1.27"), None], pa.decimal128(5, 2)), "ls": [[1], None, []], "st": [{"x": 1, "y": "a"}] * 3,
  "m": pa.array([[("a", 1)], [], None], pa.map_(pa.string(), pa.int32())), "bin": [b"\xff", b"", None], "u": pa.array([uuid.UUID(int=5).bytes] * 3, pa.uuid()), "fx": pa.array([b"ab"] * 3, pa.binary(2))})
pq.write_table(t, f"{O}/arrow.parquet", row_group_size=2, store_decimal_as_integer=True)
T = {"i": "int", "l": "long", "i8": "int", "u16": "int", "b": "boolean", "s": "string", "tm": "timestamp", "tu": "timestamptz", "d": "date", "f": "double", "dec": "decimal(5, 2)", "ls": "list<long>", "st": 'struct<"x": long, "y": string>',
     "m": "map<string required, int>", "bin": "binary", "u": "uuid", "fx": "fixed[2]"}
E = {"i": le("i"), "l": le("q"), "i8": le("i"), "u16": le("i"), "b": lambda x: "01" if x else "00", "s": s, "tm": us, "tu": us, "d": day, "dec": lambda x: two(int(x.scaleb(2)))}
note("arrow.parquet", T, E)
b = pa.table({"u32": pa.array([1], pa.uint32()), "u64": pa.array([1], pa.uint64()), "ns": pa.array([ts[0]], pa.timestamp("ns")), "h": pa.array([1.5], pa.float16()), "nil": pa.nulls(1), "t": pa.array([dt.time(1)], pa.time32("ms")), "ok": [1]})
pq.write_table(b, f"{O}/refused.parquet")
note("refused.parquet", {"u32": "uint32", "u64": "uint64", "ns": "timestamp_ns", "h": "float16", "nil": "null", "t": "time_ms", "ok": "long"}, {"ok": le("q")}, ["u32", "u64", "ns", "h", "t"])
pq.write_table(pa.table({"t": pa.array(ts, pa.timestamp("us")), "l": [[1], None, []]}), f"{O}/old.parquet", use_deprecated_int96_timestamps=True, use_compliant_nested_type=False)
note("old.parquet", {"t": "timestamptz", "l": "list<long>"}, {})
pl.DataFrame({"i": pl.Series([1, None, 7], dtype=pl.Int16), "s": ["a", "b", None], "t": [dt.datetime(2026, 1, 1)] * 3, "c": pl.Series(["u", "v", "u"], dtype=pl.Categorical), "l": [[1.5], [], None]}).write_parquet(f"{O}/polars.parquet")
note("polars.parquet", {"i": "int", "s": "string", "t": "timestamp", "c": "string", "l": "list<double>"}, {"i": le("i"), "s": s, "t": us, "c": s})
duckdb.sql("select i::int i, i*1000000000000 l, 'v'||i s, i::hugeint h, md5(i::varchar)::uuid u, [i] a, {'x':i} st, timestamptz '2026-01-01 00:00:00+00' tz, date '2026-01-01'+i::int d, (i/4)::decimal(9,3) e from range(5) t(i)").write_parquet(f"{O}/duckdb.parquet")
note("duckdb.parquet", {"i": "int", "l": "long", "s": "string", "h": "double", "u": "uuid", "a": "list<long>", "st": 'struct<"x": long>', "tz": "timestamptz", "d": "date", "e": "decimal(9, 3)"},
     {"i": le("i"), "l": le("q"), "s": s, "tz": us, "d": day, "e": lambda x: two(int(x.scaleb(3)))})
pq.write_table(pa.table({"s": ["x" * 40, "y" * 40]}), f"{O}/long.parquet")
note("long.parquet", {"s": "string"}, {})
out["long.parquet"]["bounds"] = {"s": {"Lo": s("x" * 16), "Hi": s("y" * 15 + "z")}}
json.dump(out, open(f"{O}/types.json", "w"), indent=1, sort_keys=True)
