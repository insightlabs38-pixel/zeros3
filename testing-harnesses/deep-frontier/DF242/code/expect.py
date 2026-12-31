import pyarrow.parquet as pq, pyarrow as pa, hashlib, json, struct, sys, glob
out = {}
for f in sorted(glob.glob("*.parquet")):
    pf = pq.ParquetFile(f); md = pf.metadata
    cols = {}
    for ci in range(md.num_columns):
        c = md.schema.column(ci)
        if c.max_repetition_level > 0 or "." in c.path: continue
        phys = c.physical_type
        per = []
        for g in range(md.num_row_groups):
            arr = pf.read_row_group(g, columns=[c.path]).column(0).combine_chunks()
            t = arr.type
            h = hashlib.sha256()
            ok = True
            for v in arr.to_pylist() if not (pa.types.is_timestamp(t) or pa.types.is_date(t)) else arr.cast(pa.int64() if pa.types.is_timestamp(t) else pa.int32()).to_pylist():
                if v is None: h.update(b"N"); continue
                h.update(b"V")
                if phys == "INT32": h.update(struct.pack("<i", v))
                elif phys == "INT64": h.update(struct.pack("<q", v))
                elif phys == "DOUBLE": h.update(struct.pack("<d", v))
                elif phys == "FLOAT": h.update(struct.pack("<f", v))
                elif phys == "BOOLEAN": h.update(bytes([1 if v else 0]))
                elif phys in ("BYTE_ARRAY", "FIXED_LEN_BYTE_ARRAY"): h.update(v.encode() if isinstance(v, str) else v)
                else: ok = False; break
            if not ok or pa.types.is_decimal(t): per = None; break
            per.append([len(arr), h.hexdigest()])
        if per: cols[c.path] = per
    out[f] = cols
json.dump(out, open("expect.json", "w"), indent=0, sort_keys=True)
print({f: list(c) for f, c in out.items()})
