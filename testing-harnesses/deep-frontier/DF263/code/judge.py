#!/usr/bin/env python3
"""Answers of `zeros3 sql` with GRAPH_TABLE over Debian's graph (debprep.py) against DuckDB (recursive queries and joins over the same CSV files) and, where it knows
the pattern, DuckPGQ. usage: judge.py ZEROS3 STORE DEBDIR GRAPH POPCON CVE [GENERATION=DATE ...]"""
import sys, subprocess, csv, io, time, random
import duckdb
z, store, deb, g, pop, cve = sys.argv[1:7]
gens = dict(x.split('=') for x in sys.argv[7:])
rnd = random.Random(263)
def ask(q, *params):
    t = time.time()
    r = subprocess.run([z, 'sql', '-store', store, '-from', f'g={g}', '-from', f'pop={pop}', '-from', f'cve={cve}', '-format', 'csv', q], capture_output=True, text=True)
    if r.returncode: raise SystemExit(f'{q}\n{r.stderr}')
    return sorted(tuple(x) for x in list(csv.reader(io.StringIO(r.stdout)))[1:]), time.time() - t
c = duckdb.connect(); c.execute("set threads=4")
c.execute(f"create table pop as from read_csv('{deb}/pop-u.csv', all_varchar=false, types={{'name':'varchar'}})")
c.execute(f"create table cve as from read_csv('{deb}/cve-u.csv', all_varchar=true)")
for gen, d in gens.items():
    c.execute(f"create table v{gen} as from read_csv('{deb}/v-{d}.csv', types={{'id':'bigint','name':'varchar','label':'varchar','version':'varchar','section':'varchar','source':'varchar','size':'bigint'}})")
    c.execute(f"create table e{gen} as from read_csv('{deb}/e-{d}.csv', types={{'id':'bigint','type':'varchar','src':'bigint','dst':'bigint','grp':'int','alt':'int','constr':'varchar'}})")
def judge(q):
    t = time.time()
    rows = c.execute(q).fetchall()
    return sorted(tuple('' if x is None else str(x) for x in r) for r in rows), time.time() - t
names = [r[0] for r in c.execute("select v.name from v6 v join pop using (name) where v.label='Package' order by inst desc limit 3000").fetchall()]
libs = [n for n in names if n.startswith('lib')]
bad = total = 0; tz = td = 0.0
def check(what, q, j):
    global bad, total, tz, td
    a, s = ask(q); b, t = judge(j); total += 1; tz += s; td += t
    if a != b: bad += 1; print('DIFFERENT', what, len(a), len(b), q, [x for x in a if x not in b][:3], [x for x in b if x not in a][:3])
    return len(a)
counts = {}
def add(kind, n): counts.setdefault(kind, []).append(n)
for gen in gens:
    for _ in range(6):
        p = rnd.choice(libs)
        V = f"g FOR SYSTEM_VERSION AS OF {gen}"
        add('one hop back, properties, popcon', check('hop', f"select t.*, inst from graph_table ({V} match (a where a._key = '{p}')<-[e is DEPENDS]-(b) columns (b._key as name, b.version as version, e.constraint as c)) t left join pop using (name)",
            f"select b.name, b.version, e.constr, inst from v{gen} a join e{gen} e on e.dst=a.id and e.type='DEPENDS' join v{gen} b on b.id=e.src left join pop on pop.name=b.name where a.name='{p}'"))
        most = rnd.choice([2, 3, 99]); t = 'DEPENDS|PREDEPENDS'; d = "'DEPENDS','PREDEPENDS'"
        quant = '+' if most == 99 else '{1,%d}' % most
        # breadth-first search up to a depth: the least length of each
        bfs = lambda back, start, most=most: f"""with recursive r(id, len) using key (id) as (select id, 0 from v{gen} where name = '{start}' union select e.{'src' if back else 'dst'}, min(r.len)+1 from r join e{gen} e on e.{'dst' if back else 'src'} = r.id and e.type in ({d})
            left join recurring.r k on k.id = e.{'src' if back else 'dst'} where k.id is null and r.len < {most} group by 1) """
        for back in (False, True):
            add('shortest lengths', check('bfs', f"select * from graph_table ({V} match p = any shortest (a where a._key = '{p}'){'<-' if back else '-'}[e is {t}]{'-' if back else '->'}{quant}(b) where not vertex_equal(a, b) columns (b._key as name, path_length(p) as len))",
                bfs(back, p) + f"select name, len from r join v{gen} using (id) where name <> '{p}'"))
        q = rnd.choice(names)
        add('advisories below a package', check('cve', f"""select c.cve, min(t.len) from graph_table ({V} match p = any shortest (a where a._key = '{q}')-[e is {t}]->{{0,4}}(b is Package) columns (b.source as source, path_length(p) as len)) t
              join cve c on c.source = t.source and c.status = 'open' group by c.cve""",
            bfs(False, q, 4) + f"select cve.cve, min(len) from r join v{gen} v using (id) join cve on cve.source=v.source and status='open' where v.label='Package' group by 1"))
        add('walks of 2 and 3 edges, counted', check('walks', f"select len, count(*) from graph_table ({V} match p = (a where a._key = '{p}')<-[e is DEPENDS]-{{2,3}}(b) columns (path_length(p) as len)) group by len",
            f"select 2, count(*) from v{gen} a join e{gen} x on x.dst=a.id and x.type='DEPENDS' join e{gen} y on y.dst=x.src and y.type='DEPENDS' where a.name='{p}' having count(*)>0 union all select 3, count(*) from v{gen} a join e{gen} x on x.dst=a.id and x.type='DEPENDS' join e{gen} y on y.dst=x.src and y.type='DEPENDS' join e{gen} w on w.dst=y.src and w.type='DEPENDS' where a.name='{p}' having count(*)>0"))
    add('triangles and sections, the whole graph', check('whole', f"select s, count(*) from graph_table ({V} match (a)-[x is DEPENDS]->(b)-[y is DEPENDS]->(c), (a)-[z is DEPENDS]->(c) columns (a.section as s)) group by s",
        f"select a.section, count(*) from e{gen} x join e{gen} y on x.dst=y.src join e{gen} z on z.src=x.src and z.dst=y.dst join v{gen} a on a.id=x.src where x.type='DEPENDS' and y.type='DEPENDS' and z.type='DEPENDS' group by 1"))
# two generations in one question: what came to depend on a library since
l = list(gens)
for _ in range(6):
    p = rnd.choice(libs)
    one = lambda gen: f"graph_table (g for system_version as of {gen} match (a where a._key = '{p}')<-[e is DEPENDS]-(b) columns (b._key as name, b.version as version))"
    add('dependents that are new since the first revision', check('history', f"select distinct n.name, n.version from {one(l[-1])} n where not exists (select 1 from {one(l[0])} o where o.name = n.name)",
        f"select distinct b.name, b.version from v{l[-1]} a join e{l[-1]} e on e.dst=a.id and e.type='DEPENDS' join v{l[-1]} b on b.id=e.src where a.name='{p}' and not exists (select 1 from v{l[0]} a join e{l[0]} e on e.dst=a.id and e.type='DEPENDS' join v{l[0]} o on o.id=e.src where a.name='{p}' and o.name=b.name)"))
# DuckPGQ: the same language over the same tables. It works in DuckDB 1.4, not in 2.0
if duckdb.__version__ < '2': c.execute("install duckpgq from community; load duckpgq")
c.execute("create table d6 as select * from e6 where type='DEPENDS'")
if duckdb.__version__ < '2': c.execute("create property graph pg vertex tables (v6 label P) edge tables (d6 source key (src) references v6 (id) destination key (dst) references v6 (id) label D)")
for _ in range(8 if duckdb.__version__ < '2' else 0):
    p = rnd.choice(libs)
    add('DuckPGQ: two edges', check('pgq', f"select * from graph_table (g match (a where a._key = '{p}')<-[x is DEPENDS]-(b)<-[y is DEPENDS]-(c) columns (b._key as b, c._key as c))",
        f"select * from graph_table (pg match (a:P where a.name = '{p}')<-[x:D]-(b:P)<-[y:D]-(c:P) columns (b.name as b, c.name as c))"))
    q = rnd.choice(names)
    add('DuckPGQ: shortest', check('pgq', f"select * from graph_table (g match p = any shortest (a where a._key = '{q}')-[x is DEPENDS]->{{1,4}}(b) columns (b._key as b, path_length(p) as n))",
        f"select * from graph_table (pg match p = any shortest (a:P where a.name = '{q}')-[x:D]->{{1,4}}(b:P) columns (b.name as b, path_length(p) as n))"))
for k, v in counts.items(): print(f'{k}: {len(v)} questions, {sum(v)} rows, {sum(1 for x in v if x)} not empty')
print(f'{total} questions, {bad} different; DuckDB {duckdb.__version__}; zeros3 {tz:.1f} s (a new process each), DuckDB {td:.1f} s')
