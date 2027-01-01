# load.py BINARY STORE CSVDIR [tables...]: TPC-H tables (tpchgen-cli csv) as typed collections; writes STORE.ids.json {table: id}
import json, subprocess, sys, tempfile, os
D2, D4 = "decimal(15,2)", "decimal(15,2)"
T = {
 "region": (["r_regionkey"], "r_regionkey:int32 r_name:text r_comment:text"),
 "nation": (["n_nationkey"], "n_nationkey:int32 n_name:text n_regionkey:int32 n_comment:text"),
 "supplier": (["s_suppkey"], f"s_suppkey:int64 s_name:text s_address:text s_nationkey:int32 s_phone:text s_acctbal:{D2} s_comment:text"),
 "customer": (["c_custkey"], f"c_custkey:int64 c_name:text c_address:text c_nationkey:int32 c_phone:text c_acctbal:{D2} c_mktsegment:text c_comment:text"),
 "part": (["p_partkey"], f"p_partkey:int64 p_name:text p_mfgr:text p_brand:text p_type:text p_size:int32 p_container:text p_retailprice:{D2} p_comment:text"),
 "partsupp": (["ps_partkey", "ps_suppkey"], f"ps_partkey:int64 ps_suppkey:int64 ps_availqty:int32 ps_supplycost:{D2} ps_comment:text"),
 "orders": (["o_orderkey"], f"o_orderkey:int64 o_custkey:int64 o_orderstatus:text o_totalprice:{D2} o_orderdate:text o_orderpriority:text o_clerk:text o_shippriority:int32 o_comment:text"),
 "lineitem": (["l_orderkey", "l_linenumber"], f"l_orderkey:int64 l_partkey:int64 l_suppkey:int64 l_linenumber:int32 l_quantity:{D2} l_extendedprice:{D2} l_discount:{D2} l_tax:{D2} l_returnflag:text l_linestatus:text l_shipdate:text l_commitdate:text l_receiptdate:text l_shipinstruct:text l_shipmode:text l_comment:text"),
}
b, store, d = sys.argv[1:4]
ids = {}
for t in sys.argv[4:] or T:
    key, fs = T[t]
    sch = {"fields": [dict(zip(("name", "type"), f.split(":"))) for f in fs.split()], "key": key}
    p = tempfile.mktemp(); open(p, "w").write(json.dumps(sch))
    ids[t] = json.loads(subprocess.check_output([b, "typed", "create", p, "-store", store]))["id"]
    subprocess.run([b, "typed", "load", ids[t], f"{d}/{t}.csv", "-store", store, "-batch", "100000"], check=True, stdout=subprocess.DEVNULL)
    os.remove(p); json.dump(ids, open(store + ".ids.json", "w")); print(t, ids[t], flush=True)
