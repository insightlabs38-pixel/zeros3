# real.py BINARY DIR: OpenFlights routes, airports and airlines, and the votes of wiki-Vote (SNAP), as typed collections; relations
# against SQLite's and DuckDB's answers, as bags
import collections, csv, gzip, json, os, shutil, sqlite3, subprocess, sys, tempfile, time, duckdb
B, D = sys.argv[1:3]
st = tempfile.mkdtemp(prefix="df257-real-")
q = sqlite3.connect(":memory:"); k = duckdb.connect()
ids = {}
def load(t, key, fields, rows):
    names = [f.split(":")[0] for f in fields.split()]; kinds = [f.split(":")[1] for f in fields.split()]
    p = st + "/" + t
    json.dump({"fields": [{"name": n, "type": c, **({} if n in key else {"nullable": True})} for n, c in zip(names, kinds)], "key": key}, open(p + ".json", "w"))
    with open(p + ".jsonl", "w") as f:
        for r in rows: f.write(json.dumps(dict(zip(names, r))) + "\n")
    ids[t] = json.loads(subprocess.check_output([B, "typed", "create", p + ".json", "-store", st + "/s"]))["id"]
    subprocess.run([B, "typed", "load", ids[t], p + ".jsonl", "-store", st + "/s"], check=True, stdout=subprocess.DEVNULL)
    sq = {"text": "TEXT", "int64": "INTEGER", "int32": "INTEGER", "float64": "REAL"}; dq = {"text": "VARCHAR", "int64": "BIGINT", "int32": "INTEGER", "float64": "DOUBLE"}
    q.execute(f"create table {t} (" + ",".join(f"{n} {sq[c]}" for n, c in zip(names, kinds)) + ")")
    q.executemany(f"insert into {t} values (" + ",".join("?" * len(names)) + ")", rows)
    k.execute(f"create table {t} (" + ",".join(f"{n} {dq[c]}" for n, c in zip(names, kinds)) + ")")
    k.execute(f"insert into {t} select * from read_json('{p}.jsonl', columns={{{','.join(f'{n}: {chr(39)}{dq[c]}{chr(39)}' for n, c in zip(names, kinds))}}})")
def cell(x): return None if x in ("\\N", "") else x
def num(x, f=int): return None if cell(x) is None else f(x)
R = lambda f: csv.reader(open(f"{D}/{f}", encoding="utf-8"), escapechar="\\") if False else csv.reader(open(f"{D}/{f}", encoding="utf-8"))
load("airports", ["id"], "id:int64 name:text city:text country:text iata:text lat:float64 lon:float64 alt:int32 tz:text", [(int(r[0]), r[1], cell(r[2]), r[3], cell(r[4]), float(r[6]), float(r[7]), int(r[8]), cell(r[11])) for r in R("airports.dat")])
load("airlines", ["id"], "id:int64 name:text iata:text country:text active:text", [(int(r[0]), r[1], cell(r[3]), cell(r[6]), r[7]) for r in R("airlines.dat")])
load("routes", ["n"], "n:int64 airline:int64 src:int64 dst:int64 share:text stops:int32 plane:text", [(i, num(r[1]), num(r[3]), num(r[5]), cell(r[6]), int(r[7]), cell(r[8])) for i, r in enumerate(R("routes.dat"))])
load("votes", ["a", "b"], "a:int64 b:int32", [tuple(map(int, l.split())) for l in gzip.open(f"{D}/wiki-Vote.txt.gz", "rt") if l[0] != "#"])
def scan(t, sel, as_=None, where=None): return {"scan": dict({"from": {"id": ids[t]}, "select": sel.split()}, **({"as": as_} if as_ else {}), **({"where": where} if where else {}))}
def j(kind, l, r, on, **x): return {"join": dict(kind=kind, left=l, right=r, on=[o.split("=") for o in on.split()], method="hash", **x)}
def g(of, by, *aggs, **x): return {"group": dict(of=of, by=by.split(), aggregate=[dict({"op": a.split(":")[0], "as": a.split(":")[2]}, **({"field": a.split(":")[1]} if a.split(":")[1] else {}), **({"distinct": True} if a.endswith(":d") else {})) for a in aggs], **x)}
rt = lambda a: scan("routes", "n airline src dst plane", a)
Q = [("routes with their airports, or none", j("left", rt("r"), scan("airports", "id iata country", "a"), "r.src=a.id", hold="right"), "select r.n,r.airline,r.src,r.dst,r.plane,a.id,a.iata,a.country from routes r left join airports a on r.src=a.id"),
 ("the same, routes held", j("left", rt("r"), scan("airports", "id iata country", "a"), "r.src=a.id", hold="left"), None),
 ("airports without a route", j("anti", scan("airports", "id name city"), rt("r"), "id=r.src"), "select id,name,city from airports where not exists (select 1 from routes r where r.src=id)"),
 ("airports not in the routes' (with nulls)", j("notin", scan("airports", "id name city"), rt("r"), "id=r.src"), "select id,name,city from airports where id not in (select src from routes)"),
 ("airlines and routes, all of both", g(j("full", scan("airlines", "id country active", "l"), rt("r"), "l.id=r.airline"), "l.country l.active", "count:r.n:n", "count:r.plane:p:d", "min:r.plane:x"), "select l.country,l.active,count(r.n),count(distinct r.plane),min(r.plane) from airlines l full join routes r on l.id=r.airline group by 1,2"),
 ("there and back by one airline, two keys", j("inner", rt("r"), rt("b"), "r.src=b.dst r.airline=b.airline", where={"field": "r.dst", "op": "eq", "other": "b.src"}, select=["r.n", "b.n"]), "select r.n,b.n from routes r join routes b on r.src=b.dst and r.airline=b.airline and r.dst=b.src"),
 ("two flights, by country (11M pairs)", g(j("inner", j("inner", rt("r"), rt("s"), "r.dst=s.src", select=["r.src", "s.dst", "s.airline"]), scan("airports", "id country", "a"), "s.dst=a.id"), "a.country", "count::n", "count:r.src:m:d"), "select a.country,count(*),count(distinct r.src) from routes r join routes s on r.dst=s.src join airports a on s.dst=a.id group by 1"),
 ("votes of those who got votes (4.5M pairs)", g(j("inner", scan("votes", "a b", "v"), scan("votes", "a b", "w"), "v.b=w.a", select=["v.a", "w.b"]), "v.a w.b", "count::n"), "select v.a,w.b,count(*) from votes v join votes w on v.b=w.a group by 1,2"),
 ("altitudes and places, floats summed", g(scan("airports", "country lat lon alt"), "country", "sum:alt:s", "avg:alt:m", "max:lat:x", "min:lon:y"), None)]
bad = 0; want = None
for name, plan, sql in Q:
    if "floats" in name:
        import fractions
        gs = collections.defaultdict(list)
        for r in q.execute("select country,lat,lon,alt from airports"): gs[r[0]].append(r)
        want = collections.Counter((c, str(sum(r[3] for r in l)), float(fractions.Fraction(sum(r[3] for r in l), len(l))), max(r[1] for r in l), min(r[2] for r in l)) for c, l in gs.items()); by = "python"
    elif sql:
        by = "both"; want = collections.Counter(tuple(r) for r in k.execute(sql).fetchall())
        if "M pairs" not in name: assert want == collections.Counter(q.execute(sql).fetchall()), name
        else: by = "DuckDB"
    for m in (256, 4):
        t = time.time(); r = subprocess.run([B, "records", "relate", "-", "-store", st + "/s"], input=json.dumps({"version": 1, "plan": plan, "memory": m << 20}), capture_output=True, text=True)
        if r.returncode: print("FAIL", name, r.stderr[:300]); bad += 1; continue
        t = time.time() - t; end = json.loads(r.stderr); got = collections.Counter(tuple(json.loads(l).values()) for l in r.stdout.splitlines())
        ok = got == want; bad += not ok
        print("%-5s %-44s %4d MiB  rows %8d  peak %6.1f  spilled %6.1f MiB  %5.2f s  (%s)" % ("equal" if ok else "WRONG", name, m, sum(got.values()), end["peak"] / 2**20, end["spilled_bytes"] / 2**20, t, by), flush=True)
        if not ok: print("   ", list((got - want).items())[:2], list((want - got).items())[:2])
shutil.rmtree(st); print(bad, "wrong"); sys.exit(bad > 0)
