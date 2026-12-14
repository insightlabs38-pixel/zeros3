# MA3072 · Genuine signed contention replay

MA3069's pinned-capture candidate passed 8,640 exact concurrent signed
LISTs and 1,008 signed PUTs across six pairs per cache setting, plus
unchanged A/A. A separate race pass checked 1,440 LISTs and 168 PUTs
and the two MA3069 exact view/HTTP controls. Output and page reads
stayed identical: two cache warm-up reads, or 268 with admission off,
for every timed arm. The disk page cache was not disabled.

Warm signed PUT p95 had a 0.775× paired median vs stock (five of six
pairs faster) vs 0.933× unchanged A/A. With page admission disabled,
PUT p95 was 0.930× (five of six) vs 1.016× A/A. The warm PUT p50
was mixed and LIST p95 improved in four of six pairs in each lane,
as did the unchanged LIST control. Do not claim an overall LIST
speedup or a general production tail bound.

The strong result is the isolated lock boundary and exact namespace
behavior. Continue to the clean MA3075 patch on DF94; keep the policy
and benchmark timers out of production.
