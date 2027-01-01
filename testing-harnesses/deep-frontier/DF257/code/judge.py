# judge.py BINARY STORE CSVDIR [memory]: relations of a plan against DuckDB, as bags (or rows in order); prints one line per query
import json, subprocess, sys, time, collections, decimal, fractions, duckdb
B, ST, D = sys.argv[1:4]; MEMS = [int(x) << 20 for x in (sys.argv[4] if len(sys.argv) > 4 else "256,16").split(",")]
ids = json.load(open(ST + ".ids.json"))
con = duckdb.connect()
con.execute("set threads=1")
for t in ids:
    con.execute(f"create table {t} as select * from read_csv('{D}/{t}.csv', header=true, all_varchar=true)")
T = {"int32": "INTEGER", "int64": "BIGINT"}
import importlib.util, os
src = open(os.path.join(os.path.dirname(__file__), "load.py")).read().split("b, store, d =")[0]
ns = {}; exec(src, ns)
for t in ids:
    for f in ns["T"][t][1].split():
        n, k = f.split(":")
        if k != "text": con.execute(f"alter table {t} alter {n} type {T.get(k, k)}")
def scan(t, sel, where=None, as_=None):
    s = {"from": {"id": ids[t]}, "select": sel.split()}
    if where: s["where"] = where
    if as_: s["as"] = as_
    return {"scan": s}
def j(kind, l, r, on, **k): return {"join": dict(kind=kind, left=l, right=r, on=[o.split("=") for o in on.split()], **k)}
def g(of, by, *aggs, **k):
    a = []
    for x in aggs:
        p = x.split(":"); a.append({"op": p[0], "as": p[-1]} | ({"field": p[1]} if p[1] else {}) | ({"distinct": True} if "d" in p[2:-1] else {}))
    return {"group": dict(of=of, by=by.split(), aggregate=a, **k)}
def lt(f, v): return {"field": f, "op": "lt", "value": v}
def ge(f, v): return {"field": f, "op": "ge", "value": v}
def eq(f, v): return {"field": f, "op": "eq", "value": v}
L, O, C, P, S, PS, N = "lineitem orders customer part supplier partsupp nation".split()
def order(of, by, limit=None): return {"order": {"of": of, "by": [{"field": b.strip("-"), "desc": b[0] == "-", "nulls": "last"} for b in by.split()]} | ({"limit": limit} if limit is not None else {})}
Q = {
 "orders x lineitem, merged (Q12's join)": (j("inner", scan(O, "o_orderkey o_orderpriority"), scan(L, "l_orderkey l_shipmode l_quantity"), "o_orderkey=l_orderkey"),
   "select o_orderkey,o_orderpriority,l_orderkey,l_shipmode,l_quantity from orders join lineitem on o_orderkey=l_orderkey", 0),
 "the same, hashed": (j("inner", scan(O, "o_orderkey o_orderpriority"), scan(L, "l_orderkey l_shipmode l_quantity"), "o_orderkey=l_orderkey", method="hash", hold="left"), None, 0),
 "the same, hashed, the larger side held": (j("inner", scan(O, "o_orderkey o_orderpriority"), scan(L, "l_orderkey l_shipmode l_quantity"), "o_orderkey=l_orderkey", method="hash", hold="right"), None, 0),
 "the same, sorted and merged": (j("inner", order(scan(O, "o_orderkey o_orderpriority"), "o_orderpriority"), order(scan(L, "l_orderkey l_shipmode l_quantity"), "l_shipmode"), "o_orderkey=l_orderkey", method="merge"), None, 0),
 "customers left join orders (Q13)": (order(g(g(j("left", scan(C, "c_custkey"), scan(O, "o_custkey o_orderkey"), "c_custkey=o_custkey"), "c_custkey", "count:o_orderkey:n"), "n", "count::m"), "-m -n"),
   "select n,count(*) m from (select c_custkey,count(o_orderkey) n from customer left join orders on c_custkey=o_custkey group by 1) group by 1 order by 2 desc,1 desc", 1),
 "parts of a supplier, two keys (Q9's join)": (g(j("inner", scan(L, "l_partkey l_suppkey l_quantity"), scan(PS, "ps_partkey ps_suppkey ps_supplycost"), "l_partkey=ps_partkey l_suppkey=ps_suppkey"), "ps_suppkey", "sum:ps_supplycost:cost", "sum:l_quantity:q", "count::n", "avg:ps_supplycost:mean"),
   "select ps_suppkey,sum(ps_supplycost),sum(l_quantity),count(*),{'s':sum(ps_supplycost),'n':count(*)} from lineitem join partsupp on l_partkey=ps_partkey and l_suppkey=ps_suppkey group by 1", 0),
 "late lines of other suppliers (Q21)": (j("anti", j("semi", scan(L, "l_orderkey l_suppkey l_linenumber", {"field": "l_receiptdate", "op": "gt", "other": "l_commitdate"}, "a"), scan(L, "l_orderkey l_suppkey", None, "b"), "a.l_orderkey=b.l_orderkey", where={"field": "a.l_suppkey", "op": "ne", "other": "b.l_suppkey"}),
     scan(L, "l_orderkey l_suppkey", {"field": "l_receiptdate", "op": "gt", "other": "l_commitdate"}, "c"), "a.l_orderkey=c.l_orderkey", where={"field": "a.l_suppkey", "op": "ne", "other": "c.l_suppkey"}),
   "select l_orderkey,l_suppkey,l_linenumber from lineitem a where l_receiptdate>l_commitdate and exists(select 1 from lineitem b where a.l_orderkey=b.l_orderkey and a.l_suppkey<>b.l_suppkey) and not exists(select 1 from lineitem c where c.l_receiptdate>c.l_commitdate and a.l_orderkey=c.l_orderkey and a.l_suppkey<>c.l_suppkey)", 0),
 "flags and status (Q1 without prices)": (order(g(scan(L, "l_returnflag l_linestatus l_quantity l_extendedprice l_discount", {"field": "l_shipdate", "op": "le", "value": "1998-09-02"}), "l_returnflag l_linestatus", "sum:l_quantity:a", "sum:l_extendedprice:b", "avg:l_quantity:c", "avg:l_discount:d", "count::e"), "l_returnflag l_linestatus"),
   "select l_returnflag,l_linestatus,sum(l_quantity),sum(l_extendedprice),{'s':sum(l_quantity),'n':count(*)},{'s':sum(l_discount),'n':count(*)},count(*) from lineitem where l_shipdate<='1998-09-02' group by 1,2 order by 1,2", 1),
 "suppliers of a part kind (Q16)": (order(g(j("notin", j("inner", scan(PS, "ps_partkey ps_suppkey"), scan(P, "p_partkey p_brand p_type p_size", {"and": [{"field": "p_brand", "op": "ne", "value": "Brand#45"}, {"field": "p_size", "op": "in", "values": [49, 14, 23, 45, 19, 3, 36, 9]}]}), "ps_partkey=p_partkey"), scan(S, "s_suppkey", lt("s_acctbal", "0")), "ps_suppkey=s_suppkey"), "p_brand p_type p_size", "count:ps_suppkey:d:n"), "-n p_brand p_type p_size", 1000),
   "select p_brand,p_type,p_size,count(distinct ps_suppkey) n from partsupp join part on p_partkey=ps_partkey where p_brand<>'Brand#45' and p_size in (49,14,23,45,19,3,36,9) and ps_suppkey not in (select s_suppkey from supplier where s_acctbal<0) group by 1,2,3 order by 4 desc,1,2,3 limit 1000", 1),
 "groups of nearly every row": (g(scan(L, "l_partkey l_suppkey l_quantity l_comment"), "l_partkey l_suppkey", "sum:l_quantity:q", "min:l_comment:c", "max:l_comment:e", method="hash"),
   "select l_partkey,l_suppkey,sum(l_quantity),min(l_comment),max(l_comment) from lineitem group by 1,2", 0),
 "customers and suppliers of a nation (full)": (g(j("full", scan(C, "c_custkey c_nationkey c_acctbal", ge("c_acctbal", "9000"), None), scan(S, "s_suppkey s_nationkey s_acctbal", ge("s_acctbal", "9000")), "c_nationkey=s_nationkey", where={"field": "c_acctbal", "op": "lt", "other": "s_acctbal"}), "s_nationkey c_nationkey", "count::n", "max:c_acctbal:x", "min:s_acctbal:y"),
   "select s_nationkey,c_nationkey,count(*),max(c_acctbal),min(s_acctbal) from (select * from customer where c_acctbal>=9000) full join (select * from supplier where s_acctbal>=9000) on c_nationkey=s_nationkey and c_acctbal<s_acctbal group by 1,2", 0),
 "modes of ship, distinct": ({"distinct": {"of": scan(L, "l_shipmode l_shipinstruct l_returnflag")}}, "select distinct l_shipmode,l_shipinstruct,l_returnflag from lineitem", 0),
 "the largest orders, in order": (order(scan(O, "o_totalprice o_orderdate o_orderkey o_clerk"), "-o_totalprice o_orderdate", 100), "select o_totalprice,o_orderdate,o_orderkey,o_clerk from orders order by 1 desc,2,3 limit 100", 1),
 "all lines by text": (order(scan(L, "l_comment l_orderkey l_linenumber"), "l_comment"), "select l_comment,l_orderkey,l_linenumber from lineitem order by l_comment collate c,2,3".replace(" collate c", ""), 1),
}
def norm(v):
    if isinstance(v, dict): return repr(float(fractions.Fraction(v['s']) / v['n']))  # the exact mean, rounded once
    if isinstance(v, decimal.Decimal): return str(v)
    if isinstance(v, float): return repr(v)
    return v if v is None or isinstance(v, (int, str)) else str(v)
def rows_of(out):
    fs = None
    for l in out.splitlines():
        x = json.loads(l, parse_float=lambda s: float(s))
        yield tuple(norm(float(v)) if isinstance(v, float) else v for v in x.values())
last = None; bad = 0
only = sys.argv[5] if len(sys.argv) > 5 else ''
for name, (plan, sql, ordered) in Q.items():
    if only not in name: continue
    if sql:
        t = time.time(); last = con.execute(sql).fetchall(); dt = time.time() - t
        cols = [d[1] for d in con.description]; last = [tuple(norm(v) for v in r) for r in last]
        # floats that are whole print without a point in JSON
        isf = [str(c) == "DOUBLE" or str(c).startswith("STRUCT") for c in cols]
    for m in MEMS:
        t = time.time()
        r = subprocess.run([B, "records", "relate", "-", "-store", ST], input=json.dumps({"version": 1, "plan": plan, "memory": m}), capture_output=True, text=True)
        wt = time.time() - t
        if r.returncode: print("FAIL", name, m >> 20, r.stderr[:300]); bad += 1; continue
        end = json.loads(r.stderr)
        got = [tuple(repr(float(v)) if f and v is not None else v for v, f in zip(x, isf)) for x in rows_of(r.stdout)]
        ok = got == last if ordered else collections.Counter(got) == collections.Counter(last)
        bad += not ok
        print("%-5s %-46s %4d MiB  rows %8d  peak %6.1f MiB  spilled %7.1f MiB  file %6.1f  %6.2f s (DuckDB %5.2f)" % ("equal" if ok else "WRONG", name, m >> 20, len(got), end["peak"] / 2**20, end["spilled_bytes"] / 2**20, end["spill_file_bytes"] / 2**20, wt, dt), flush=True)
        if not ok:
            a, b = collections.Counter(got), collections.Counter(last); print("   got", list((a - b).items())[:2], "want", list((b - a).items())[:2])
print("%d wrong" % bad); sys.exit(bad > 0)
