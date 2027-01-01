select * from a where k in (1,2,null)
select id from a where k not in (1,2,null)
select id from a where k not in (1,2)
select id from a where k not in (select k from c)
select id from a where k not in (select k from c where k is not null)
select id from a where k not in (select k from c where c.s = a.s)
select id from a where not (k in (select k from c where c.s = a.s))
select id from a where k not in (select k from e)
select id, k from a where k in (select k from c where w > 2)
select a.id, c.id from a join c on a.k = c.k and a.s = c.s
select a.id, c.id from a left join c on a.k = c.k and a.id > 30
select a.id, c.id from a left join c on a.k = c.k and c.w > 3
select a.id, c.id from a left join c on a.k = c.k where c.w > 3
select a.id, c.id from a left join c on a.k = c.k where c.id is null
select a.id, c.id from a right join c on a.k = c.k and a.id > 50
select a.id, c.id, k from a left join c using (k)
select a.id, c.id, k from a right join c using (k)
select k, count(*), count(v), sum(v), min(v), max(v), avg(v) from a group by k
select count(*), sum(v), avg(f), min(s), max(d) from e, a where 1=0
select count(*) c, sum(v) from a where id < 0
select count(*) from a where id < 0 group by k
select k, count(distinct s), sum(distinct v) from a group by k having count(*) > 3
select distinct k, b from a
select distinct s from a order by s desc
select id, v from a order by v desc, id limit 7 offset 3
select id, v from a order by v nulls first, id limit 7
select id, v from a order by v desc nulls last, id
select id, case when k > 4 then 'big' when k is null then 'none' else s end x from a
select id, case k when 1 then 1.5 when 2 then 2 end x from a
select id, coalesce(v, k, 0) x from a
select id, v + k, v - k, v * k, -v, k - 5 from a
select id, v * v * v from a
select id, k / 3, k % 3, -7 / 2, -7 % 2 from a
select id, v / 3 from a
select id, v / nullif(k, 0) from a
select id from a where s like '%a%' or s like '_'
select id from a where s like 'z_' escape ''
select id from a where s not like '%x%'
select id, substring(s from 2), substring(s from 1 for 1), substring(s, 0, 2), length(s) from a
select id, s || '-' || coalesce(s, '?') from a
select id, extract(year from d), extract(month from d), extract(day from d) from a where d >= date '2021-06-15'
select id from a where d between '2021-01-01' and date '2021-01-01' + interval '1 year' - interval '1 day'
select id from a where not b
select id from a where b is not true
select id from a where b is false or b is null
select id from a where (k = 1 and s = 'x') or (k = 1 and s = 'y')
select id from a where (k = 1 or v > 2) is null
select id, f from a order by f, id
select f, count(*) from a group by f
select id from a where f > v
select id from a where f = 0.1
select id, cast(v as integer), cast(v as decimal(5,1)), cast(k as double), cast(id as varchar) from a
select a.id, (select max(c.v) from c where c.k = a.k) m from a
select a.id, (select count(*) from c where c.k = a.k) m from a
select a.id, (select count(*) + sum(c.w) from c where c.k = a.k) m from a
select id from a where v > (select avg(c.v) from c where c.k = a.k)
select id from a where (select count(*) from c where c.k = a.k) = 0
select id from a where v = (select max(v) from a)
select id from a where exists (select 1 from c where c.k = a.k and c.v > a.v)
select id from a where not exists (select * from c where c.k = a.k and c.v > a.v)
select id from a where exists (select * from e)
select id from a where not exists (select * from e) and id < 5
select id from a where exists (select * from c where c.k > a.k)
select id, (select max(w) from c) x, (select id from e) y from a where id < 3
select x.k, y.n from (select distinct k from a) x join (select k, count(*) n from c group by k) y on x.k = y.k
with t as (select k, sum(v) s from a group by k), u as (select max(s) m from t) select t.k from t, u where t.s = u.m
with t(p, q) as (select id, k from a) select t1.p, t2.p from t t1, t t2 where t1.q = t2.q and t1.p < t2.p
select k from a union all select k from c
select k from a union select k from c order by 1
select k, v from a union all select w, v from c order by 2 desc nulls last, k limit 9
select k, 'a' t from a where k > 5 union all select id, s from c
select x from (select k x from a union all select id from c) t where x > 5
select count(*) from a, c
select count(*) from a cross join c where a.id < c.id
select a.id, x.id from a, a x where a.k = x.id
select s, k, count(*) from a group by 1, 2 order by 3 desc, 1, 2
select k + 1 z, sum(w) from c group by k + 1 order by z
select k + 1, max(k + 1 + w) from c group by k + 1
select sum(v) / count(v), sum(w) from c
select k from c group by k having max(v) > (select avg(v) from c) order by k
select k from c group by k having k in (select k from a where v > 0)
select k, sum(v) from a group by k order by sum(v) desc, k
select k from a group by k order by count(*) desc, k limit 3
select id from a where k = 1 and id in (select id from c where s in (select s from a where b))
select min(d), max(d), count(d) from a
select count(*), count(distinct k), count(distinct f) from a
select id from a where v in (1, 2.5, k)
select id from a where 1 = 1 and null is null
select id from a where null
select 1 as one, 'x' as t, null is null as n, true and null as u
select nullif(k, 1), abs(v), abs(k - 4) from a
select a.k, c.s from a left join c on a.k = c.k and a.s = c.s left join c c2 on c2.id = c.id where c2.w is null or c2.w > 1
select t.id from (select id, v / 2 h from a) t where t.h > 1
select id from (select id, k from a order by k desc nulls last, id limit 10) t where k < 6
select u, count(*) from a where u <> 0 and 10 / u > 2 group by u
select case when u = 0 then 0 else 10 / u end, id from a
select id from a where k = 1 or id in (1, 2) and v is null
select a.* from a where id = 2
select id i from a order by i desc limit 2
select -v z, id from a order by z, id limit 5
select id from a where not (k > 2 and v < 1)
select count(*) from a where s < 'y' and s >= ''
select id from a where (b = true) = (k > 2)
select a.id from a join c on a.id = c.id join e on e.id = a.id
select a.id, e.id from a left join e on true where a.id < 3
select a.id, c.id from a left join c on a.v > c.v where a.id < 4
select d, count(*) from a group by d having d > '2022-01-01' order by d
select extract(year from d) y, count(*) from a where d is not null group by y order by y
select a.id, x.n from a left join (select k, count(*) n from c group by k) x on a.k = x.k where coalesce(x.n, 0) < 3
select id from a where (k in (1, 2) and s = 'x') or (k in (1, 2) and v > 0) or (k in (1, 2) and b)
select a.id, c.id from a join c on (a.k = c.k and c.s = 'x') or (a.k = c.k and a.s = 'y')
select count(*) from a, c, (select distinct k from c) z where a.k = c.k and c.k = z.k
select distinct a.k, c.w from a join c using (k) order by 1, 2
select id, (select count(distinct c.s) from c where c.k = a.k and c.w > 0) n from a where k < 4
select k from a where k is not null group by k having sum(v) > (select sum(v) / 20 from a) order by k
select id from a where k in (select w from c where w in (select k from a where s = 'x'))
select x.id from a x where x.v = (select min(y.v) from a y where y.k = x.k)
select w, count(*) n, min(s), max(k) from c group by w having min(s) is not null order by n desc, w limit 3 offset 1
select id from a where not exists (select 1 from c where c.k = a.k and c.s = a.s and c.w <> a.u)
select id, case when v > 0 and k > 0 then v * k when v < 0 then -v else 0 end z from a order by z desc, id limit 12
select a.id from a where a.k not in (select c.k from c where c.w = a.u and c.k is not null)
select cast(k as varchar) || ':' || coalesce(s, '') z, count(*) from a group by 1 order by 1 nulls first limit 20
select sum(case when b then 1 else 0 end), sum(case when b then v end), count(*) - count(b) from a
select min(f), max(f), sum(f), avg(k), avg(u) from a
select id from a where d >= timestamp '2021-06-15' and d < timestamp '2022-06-15 12:00:00' order by d, id
select extract(year from d) y, extract(month from d) m, count(*) from a group by 1, 2 having count(*) > 1
select id from a where d = '2020-01-01 00:00:00' or d is null
select k from a where k > 2 union select w from c where w > 1 union select k from c where k > 8 order by 1
select * from (select k, v from a union all select k, v from c) t where k = 3 and v > 0
select t.k, count(*) from (select k from a union all select k from c) t group by t.k order by 2 desc, 1 limit 5
select a.id, c.id, x.id from a left join (c join a x on c.id = x.id) on a.k = c.k and x.k = 1 where a.id < 12
select id from a where coalesce(v, 1) > 0 and nullif(s, 'x') is null
select count(*), sum(t5.id), min(coalesce(t1.s, t2.s)), max((- t3.v)) from a t1, c t2, a t3, a t4, c t5 where t1.k = t2.w and t1.k = t3.u and t1.v = t4.v and t2.id = t5.w and t1.id < 13 and t2.id < 23 and t3.id < 13 and t4.id < 14 and t5.id < 22 and t4.id >= (select max(t6.k) from a t6 where t4.v = t6.v) and (t5.k + t5.id) <= (select max(t7.id) from c t7 where t5.k = t7.w)
select count(*), sum(coalesce(t3.id, 7)), min(t2.s), max(t2.v) from c t1, a t2, c t3 where t1.w = t2.u and t2.u = t3.w and t1.id < 19 and t2.id < 19 and t3.id < 23 and t2.d between t2.d and t2.d and t1.k in (select t4.id from a t4 where (t4.s || t4.s) <= t4.s)
select count(*), sum(coalesce(5, t2.w)), min((t2.s || t3.s)), max((t1.v * t2.k)) from c t1, c t2, c t3 where t1.w = t2.w and t2.s = t3.s and t1.id < 13 and t2.id < 16 and t3.id < 19 and t3.w in (select t4.id from c t4 where t4.k is not null) and t1.w not in (select t5.k from c t5 where not t5.s is not null)
select count(*), sum(t3.u), min('y'), max(t1.v) from c t1, c t2, a t3, a t4, a t5 where t1.w = t2.k and t1.id = t3.k and t3.u = t4.id and t4.v = t5.v and t1.id < 13 and t2.id < 20 and t3.id < 14 and t4.id < 23 and t5.id < 8 and (coalesce(t3.d, t3.d) >= t3.d or t2.id is null or t3.b) and t1.k <> t2.w and t4.u in (select t6.k from a t6 where (t6.v * t6.id) > 0.01)
select count(*), sum(t4.id), min('x'), max(t2.v) from c t1, c t2, a t3, a t4 where t1.id = t2.w and t2.id = t3.id and t3.id = t4.id and t1.id < 20 and t2.id < 22 and t3.id < 13 and t4.id < 10 and t3.k in (select t5.u from a t5 where t5.s between t5.s and t5.s) and t1.v >= (select sum(t6.v) from c t6 where t1.v = t6.v)
select count(*), sum(coalesce(t4.id, t5.k)), min(t5.s), max(coalesce(t4.v, t1.v)) from c t1, a t2, c t3, c t4, c t5 where t1.k = t2.id and t1.s = t3.s and t2.id = t4.id and t4.k = t5.k and t1.id < 21 and t2.id < 22 and t3.id < 9 and t4.id < 22 and t5.id < 20 and t1.w < (t4.v * t1.v) and t4.k not in (select t6.w from c t6 where date '2020-05-15' <> date '2020-02-15')
select count(*), sum(8), min(substring(t1.s, 2, 2)), max((- t4.v)) from a t1, a t2, a t3, c t4 where t1.u = t2.k and t1.v = t3.v and t3.u = t4.id and t1.id < 12 and t2.id < 20 and t3.id < 17 and t4.id < 17 and (- t3.v) <> t3.v and not exists (select 1 from c t5 where t3.s = t5.s and t3.d <= date '2021-07-15')
select count(*), sum(t1.id), min(substring('y', 0, 1)), max(coalesce(t5.v, t3.v)) from c t1, c t2, a t3, a t4, c t5 where t1.w = t2.id and t1.k = t3.id and t1.id = t4.id and t1.w = t5.id and t1.id < 15 and t2.id < 12 and t3.id < 12 and t4.id < 24 and t5.id < 13 and not exists (select 1 from a t6 where t1.v = t6.v and t6.id > t1.k) and t3.u not in (select t7.k from a t7 where 0.01 is null)
select count(*), sum(t1.id), min((t2.s || t1.s)), max(3) from c t1, c t2, a t3 where t1.s = t2.s and t2.id = t3.k and t1.id < 20 and t2.id < 14 and t3.id < 22 and exists (select 1 from a t4 where t1.s = t4.s and (t4.s || t1.s) like '%z%')
select count(*), sum(t1.id), min(t5.s), max((1.5 * t3.v)) from a t1, a t2, a t3, a t4, c t5 where t1.s = t2.s and t1.s = t3.s and t3.id = t4.u and t3.k = t5.id and t1.id < 18 and t2.id < 18 and t3.id < 10 and t4.id < 24 and t5.id < 15 and not exists (select 1 from c t6 where t5.s = t6.s and t5.s in ('zz')) and not exists (select 1 from a t7 where t4.id = t7.id and t7.k >= 0)
select t2.w, (- t2.v), 'x' from c t1, c t2, a t3 where t1.k = t2.k and t1.k = t3.id and t1.id < 12 and t2.id < 17 and t3.id < 20 and t3.b and (- 0.01) >= (select min(t4.v) from a t4 where t3.s = t4.s)
select count(*), sum(case when t2.v not in (1.5, 3) then t2.k else t1.k end), min(t2.s), max((t1.v + t4.v)) from c t1, a t2, c t3, a t4 where t1.s = t2.s and t2.id = t3.w and t2.s = t4.s and t1.id < 16 and t2.id < 21 and t3.id < 19 and t4.id < 8 and (- t2.v) > t3.v and not exists (select 1 from a t5 where t4.v = t5.v and coalesce(t5.f, t5.f) <= t4.f) and not exists (select 1 from c t6 where t4.s = t6.s and t4.b)
select count(*), sum(0), min(t3.s), max(t3.v) from c t1, c t2, c t3 where t1.id = t2.id and t1.w = t3.id and t1.id < 24 and t2.id < 16 and t3.id < 13 and t3.id in (select t4.k from a t4 where not length(t4.s) between t4.u and t4.id)
select 0, t3.v, t2.s from a t1, a t2, c t3 where t1.k = t2.id and t2.k = t3.w and t1.id < 17 and t2.id < 15 and t3.id < 19 and t1.b and (- t2.v) <= (select max(t4.v) from a t4 where t2.v = t4.v)
select count(*), sum(a.id) from a join c on a.v = c.v
select a.id, c.id from a join c on a.k = c.v order by 1, 2
select id, substring(s, 2, 0) from a where id < 20
select id from a where s || 'xaybzab' like '%a%b%ab' and id < 30
select id, s from a where s like '_t_' or s like '%\_%' escape '\' or s like 'z%z' order by id
select count(*) from a where s || s || 'aab' like '%aab%' or s like '%%'
