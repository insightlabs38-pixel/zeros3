"""prep.py DATA OUT: TPC-H tables (Parquet of tpchgen-cli, SF 0.1) and yellow taxi trips as CSV with schemas of typed collections."""
import duckdb, json, sys
D, O = sys.argv[1], sys.argv[2]
K = {'region':['r_regionkey'],'nation':['n_nationkey'],'supplier':['s_suppkey'],'customer':['c_custkey'],'part':['p_partkey'],
     'partsupp':['ps_partkey','ps_suppkey'],'orders':['o_orderkey'],'lineitem':['l_orderkey','l_linenumber']}
T = lambda t: {'BIGINT':'int64','INTEGER':'int32','VARCHAR':'text','DOUBLE':'float64','DATE':'timestamp','TIMESTAMP':'timestamp','BOOLEAN':'bool'}.get(t) or t.lower()
c = duckdb.connect()
c.sql("set TimeZone='UTC'")
def put(name, sql, key, nullable=()):
    cols = c.sql(f'describe {sql}').fetchall()
    sel = ','.join(f"strftime({n}::timestamp,'%Y-%m-%dT%H:%M:%SZ') as {n}" if T(t)=='timestamp' else n for n,t,*_ in cols)
    c.sql(f"copy (select {sel} from ({sql}) order by {','.join(key)}) to '{O}/{name}.csv' (header)")
    json.dump({'fields':[{'name':n,'type':T(t),**({'nullable':True} if n in nullable else {})} for n,t,*_ in cols],'key':key}, open(f'{O}/{name}.json','w'))
    print(name, c.sql(f'select count(*) from ({sql})').fetchall()[0][0])
for t,k in K.items(): put(t, f"select * from '{D}/tpch/{t}.parquet'", k)
put('zone', f"select LocationID::int as id, Borough as borough, Zone as zone, service_zone from read_csv('{D}/zones.csv')", ['id'], ('borough','zone','service_zone'))
for n,f in (('trip','taxi'),('trip7','taxi7')):
    put(n, f"""select row_number() over (order by tpep_pickup_datetime, file_row_number)::bigint as id, VendorID::int as vendor, tpep_pickup_datetime as pickup, tpep_dropoff_datetime as dropoff,
      passenger_count::int as passengers, trip_distance as distance, RatecodeID::int as rate, store_and_fwd_flag as flag, PULocationID::int as pu, DOLocationID::int as do_, payment_type::int as pay,
      fare_amount as fare, tip_amount as tip, total_amount as total, Airport_fee as airport from read_parquet('{D}/{f}.parquet', file_row_number=true) where file_row_number%10=0""", ['id'], ('passengers','rate','flag','airport'))
