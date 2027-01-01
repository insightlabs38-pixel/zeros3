select count(*), sum(v), min(d), max(d), count(distinct s) from t
select id, d, ts, w from t where d between date '2021-03-01' and date '2021-03-20' order by id
select id, d + 30, d - date '2021-01-01', d - 1 from t where id < 12 order by 1
select extract(year from d) y, extract(month from d) m, count(*), sum(v) from t group by 1, 2 order by 1, 2
select id from t where d = '2021-05-05' or ts < timestamp '2020-01-03 00:00:00' order by id
select cast(ts as date) x, count(*) from t where id % 50 = 0 group by 1 order by 1
select id, cast(d as varchar) from t where id < 9 order by id
select t.id, a.id, a.s from t join a on t.k = a.k and t.s = a.s where t.id < 150 order by 1, 2
select a.id, count(t.id), min(t.d) from a left join t on a.id = t.k group by a.id order by a.id
select s, count(*) n, avg(f) from t where s like '%e%' group by s order by n desc, s limit 8
select sum(w), sum(w * 2), max(w) from t
select w, w * v from t where id in (3, 5, 7, 11, 13) order by id
select id from t where v > (select avg(v) from t x where x.k = t.k) and id < 60 order by id
select k, count(*) from t where exists (select 1 from c where c.w = t.k and c.s = t.s) group by k order by k
select id from t where s is null and k not in (select k from a where k is not null) order by id limit 10
select t.k, c.s, sum(t.v) from t, c where t.k = c.k and c.v > 0 group by t.k, c.s order by 1, 2
select b, count(*), count(b) from t group by b order by b
select id from t where f = 0.5 or f > 1e6 order by f desc nulls last, id limit 20
select d from t where id < 300 union select cast(d as date) from a where d is not null order by 1 limit 15
select max(d) - min(d), count(distinct d) from t where b
select id, case when d < date '2021-01-01' then 'old' when d is null then 'none' else s end z from t where id > 480 order by id
select t.id from t join (select max(id) m, k from t group by k) x on t.id = x.m order by 1
select count(*) from t where not (s like 'x%' or s like '%z') and d is not null
