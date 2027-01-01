"""queries.py IDS OUT: requests of records plan over TPC-H (SF 0.1) and taxi trips, each with the SQL that means the same.
queries.py check OUT DATA: compares the answers that the lab wrote (OUT/NAME.ans) with DuckDB's over the source files of the rows."""
import json, sys, datetime, decimal, re
L = lambda f, op, v: {'field': f, 'op': op, 'value': v}
A = lambda *l: {'and': list(l)}
D = lambda s: s + 'T00:00:00Z'
Q = {}
def q(name, tables, join, sql, **kw): Q[name] = (dict(version=1, tables=[dict(as_=a, t=t, where=w) for a, t, w in tables], join=[dict(zip(('left', 'right'), j.split('='))) for j in join], **kw), sql)
q('q3', [('c','customer',L('c_mktsegment','eq','BUILDING')),('o','orders',L('o_orderdate','lt',D('1995-03-15'))),('l','lineitem',L('l_shipdate','gt',D('1995-03-15')))],
  ['c.c_custkey=o.o_custkey','l.l_orderkey=o.o_orderkey'], "select o_orderkey,o_orderdate,l_extendedprice,l_comment from customer,orders,lineitem where c_mktsegment='BUILDING' and c_custkey=o_custkey and l_orderkey=o_orderkey and o_orderdate<'1995-03-15' and l_shipdate>'1995-03-15' order by l_extendedprice desc, c_custkey, o_orderkey, l_linenumber limit 10",
  select=['o.o_orderkey','o.o_orderdate','l.l_extendedprice','l.l_comment'], order=[dict(field='l.l_extendedprice',desc=True)], limit=10)
q('q5', [('c','customer',None),('o','orders',A(L('o_orderdate','ge',D('1994-01-01')),L('o_orderdate','lt',D('1995-01-01')))),('l','lineitem',None),('s','supplier',None),('n','nation',None),('r','region',L('r_name','eq','ASIA'))],
  ['c.c_custkey=o.o_custkey','l.l_orderkey=o.o_orderkey','l.l_suppkey=s.s_suppkey','c.c_nationkey=s.s_nationkey','s.s_nationkey=n.n_nationkey','n.n_regionkey=r.r_regionkey'],
  "select count(*),sum(l_extendedprice) from customer,orders,lineitem,supplier,nation,region where c_custkey=o_custkey and l_orderkey=o_orderkey and l_suppkey=s_suppkey and c_nationkey=s_nationkey and s_nationkey=n_nationkey and n_regionkey=r_regionkey and r_name='ASIA' and o_orderdate>='1994-01-01' and o_orderdate<'1995-01-01'",
  aggregate=[dict(op='count'),dict(op='sum',field='l.l_extendedprice')])
q('q6', [('l','lineitem',A(L('l_discount','ge','0.05'),L('l_discount','le','0.07'),L('l_shipdate','ge',D('1994-01-01')),L('l_shipdate','lt',D('1995-01-01')),L('l_quantity','lt','24')))], [],
  "select count(*),sum(l_extendedprice) from lineitem where l_shipdate>='1994-01-01' and l_shipdate<'1995-01-01' and l_discount between 0.05 and 0.07 and l_quantity<24", aggregate=[dict(op='count'),dict(op='sum',field='l.l_extendedprice')])
q('q9', [('p','part',L('p_name','prefix','green')),('s','supplier',None),('l','lineitem',None),('ps','partsupp',None),('o','orders',None),('n','nation',None)],
  ['s.s_suppkey=l.l_suppkey','ps.ps_suppkey=l.l_suppkey','ps.ps_partkey=l.l_partkey','p.p_partkey=l.l_partkey','o.o_orderkey=l.l_orderkey','s.s_nationkey=n.n_nationkey'],
  "select count(*),sum(l_extendedprice),sum(ps_supplycost),max(o_orderdate) from part,supplier,lineitem,partsupp,orders,nation where s_suppkey=l_suppkey and ps_suppkey=l_suppkey and ps_partkey=l_partkey and p_partkey=l_partkey and o_orderkey=l_orderkey and s_nationkey=n_nationkey and p_name like 'green%'",
  aggregate=[dict(op='count'),dict(op='sum',field='l.l_extendedprice'),dict(op='sum',field='ps.ps_supplycost'),dict(op='max',field='o.o_orderdate')])
q('q10', [('c','customer',None),('o','orders',A(L('o_orderdate','ge',D('1993-10-01')),L('o_orderdate','lt',D('1994-01-01')))),('l','lineitem',L('l_returnflag','eq','R')),('n','nation',None)],
  ['c.c_custkey=o.o_custkey','l.l_orderkey=o.o_orderkey','c.c_nationkey=n.n_nationkey'],
  "select c_name,c_address,c_phone,c_comment,n_name,l_extendedprice from customer,orders,lineitem,nation where c_custkey=o_custkey and l_orderkey=o_orderkey and c_nationkey=n_nationkey and l_returnflag='R' and o_orderdate>='1993-10-01' and o_orderdate<'1994-01-01' order by l_extendedprice desc,c_custkey,o_orderkey,l_linenumber limit 20",
  select=['c.c_name','c.c_address','c.c_phone','c.c_comment','n.n_name','l.l_extendedprice'], order=[dict(field='l.l_extendedprice',desc=True)], limit=20)
q('q12', [('o','orders',None),('l','lineitem',A({'field':'l_shipmode','op':'in','values':['MAIL','SHIP']},{'field':'l_commitdate','op':'lt','other':'l_receiptdate'},{'field':'l_shipdate','op':'lt','other':'l_commitdate'},L('l_receiptdate','ge',D('1994-01-01')),L('l_receiptdate','lt',D('1995-01-01'))))],
  ['o.o_orderkey=l.l_orderkey'], "select count(*),sum(o_totalprice) from orders,lineitem where o_orderkey=l_orderkey and l_shipmode in ('MAIL','SHIP') and l_commitdate<l_receiptdate and l_shipdate<l_commitdate and l_receiptdate>='1994-01-01' and l_receiptdate<'1995-01-01'",
  aggregate=[dict(op='count'),dict(op='sum',field='o.o_totalprice')])
q('q14', [('l','lineitem',A(L('l_shipdate','ge',D('1995-09-01')),L('l_shipdate','lt',D('1995-10-01')))),('p','part',L('p_type','prefix','PROMO'))], ['l.l_partkey=p.p_partkey'],
  "select count(*),sum(l_extendedprice) from lineitem,part where l_partkey=p_partkey and l_shipdate>='1995-09-01' and l_shipdate<'1995-10-01' and p_type like 'PROMO%'", aggregate=[dict(op='count'),dict(op='sum',field='l.l_extendedprice')])
q('order', [('o','orders',L('o_orderkey','eq',12389)),('l','lineitem',None),('p','part',None)], ['o.o_orderkey=l.l_orderkey','l.l_partkey=p.p_partkey'],
  "select o_orderkey,l_linenumber,p_name from orders,lineitem,part where o_orderkey=l_orderkey and l_partkey=p_partkey and o_orderkey=12389 order by l_linenumber", select=['o.o_orderkey','l.l_linenumber','p.p_name'], order=[dict(field='l.l_linenumber')])
q('parts', [('p','part',A(L('p_brand','eq','Brand#23'),L('p_container','eq','MED BOX'))),('l','lineitem',L('l_quantity','lt','3'))], ['p.p_partkey=l.l_partkey'],
  "select count(*),sum(l_extendedprice) from lineitem,part where l_partkey=p_partkey and p_brand='Brand#23' and p_container='MED BOX' and l_quantity<3", aggregate=[dict(op='count'),dict(op='sum',field='l.l_extendedprice')])
for n in ('trip', 'trip7'):
    day = '2024-01-17' if n == 'trip' else '2024-07-17'
    q(n+'_day', [('t',n,A(L('pickup','ge',D(day)),L('pickup','lt',D(day[:-1]+'8')),L('distance','gt',15)))], [],
      f"select count(*),sum(tip*100)::bigint,max(total) from {n} where pickup>='{day}' and pickup<'{day[:-1]}8' and distance>15", aggregate=[dict(op='count'),dict(op='count'),dict(op='max',field='t.total')])
    q(n+'_queens', [('t',n,L('distance','gt',18)),('z','zone',L('borough','eq','Queens')),('w','zone',L('borough','eq','Manhattan'))], ['t.pu=z.id','t.do_=w.id'],
      f"select t.id,z.zone,w.zone,t.tip,t.pickup from {n} t,zone z,zone w where t.pu=z.id and t.do_=w.id and z.borough='Queens' and w.borough='Manhattan' and distance>18 order by tip desc,t.id,z.id,w.id limit 50",
      select=['t.id','z.zone','w.zone','t.tip','t.pickup'], order=[dict(field='t.tip',desc=True)], limit=50)
    q(n+'_null', [('t',n,A({'field':'passengers','op':'is','state':'null'},L('pu','eq',132)))], [], f"select id,fare,total from {n} where passengers is null and pu=132 order by id limit 200", select=['t.id','t.fare','t.total'], limit=200)
    q(n+'_rare', [('t',n,L('pu','eq',201)),('z','zone',None)], ['t.do_=z.id'], f"select t.id,z.zone,t.total from {n} t,zone z where t.pu=201 and t.do_=z.id order by t.id,z.id limit 1000", select=['t.id','z.zone','t.total'], limit=1000)
for k in (1, 3, 8, 20):
    q(f'far{k}', [('t','trip',L('distance','gt',k))], [], f"select id,pickup,dropoff,fare,tip,total,pay from trip where distance>{k} order by tip desc,id limit 1000", select=['t.id','t.pickup','t.dropoff','t.fare','t.tip','t.total','t.pay'], order=[dict(field='t.tip',desc=True)], limit=1000)

def norm(v):
    if isinstance(v, (datetime.datetime, datetime.date)): return v.strftime('%Y-%m-%dT%H:%M:%S')
    if isinstance(v, decimal.Decimal): return f'{v:.2f}'
    if isinstance(v, str) and re.fullmatch(r'\d{4}-\d\d-\d\dT[\d:.]+Z', v): return v[:19]
    return v
if __name__ == '__main__':
    if sys.argv[1] != 'check':
        ids = dict(l.split() for l in open(sys.argv[1]))
        for n, (r, _) in Q.items():
            r = json.loads(json.dumps(r).replace('"as_"', '"as"'))
            if not all(t['t'] in ids for t in r['tables']): continue
            for t in r['tables']:
                t['from'] = {'id': ids[t.pop('t')]}
                if t['where'] is None: del t['where']
            json.dump(r, open(f'{sys.argv[2]}/{n}.json', 'w'))
    else:
        import duckdb, os
        O, D = sys.argv[2], sys.argv[3]
        c = duckdb.connect(); good = 0; all_ = 0
        for t in ('region','nation','supplier','customer','part','partsupp','orders','lineitem'): c.sql(f"create table {t} as select * from '{D}/tpch/{t}.parquet'")
        for t in ('zone','trip','trip7'): c.sql(f"create table {t} as select * from read_csv('{D}/csv/{t}.csv', header=true)")
        for n, (r, sql) in Q.items():
            if not os.path.exists(f'{O}/{n}.ans'): continue
            all_ += 1
            got = [json.loads(l) for l in open(f'{O}/{n}.ans')]
            want = [[norm(x) for x in w] for w in c.sql(sql).fetchall()]
            if 'aggregate' in r: got = [[norm(x) for x in got]]
            else: got = [[norm(g.get(f)) for f in r['select']] for g in got]
            if n.endswith('_day'): got, want = [[x[0], x[2]] for x in got], [[x[0], x[2]] for x in want]
            ok = got == want; good += ok
            if not ok: print('DIFFERS', n, len(got), len(want), got[:2], want[:2])
        print(f'{good} of {all_} answers equal to DuckDB {duckdb.__version__}')
