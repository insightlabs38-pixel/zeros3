# DF12 · Hierarchical locally consistent byte content

The registered native histories support a negative storage result for
the tested architectures. The study covered actual source tar, ELF,
structured JSON, and original gzip release histories. Smaller chunks,
locally consistent internal groups, selective coarse/fine placement
and cross-boundary exact matching each exposed useful cases. Native
delta or semantic archive retained the same visible histories in less
physical space. Only the separately measured authenticated concat
range reader was retained as an opt-in engine capability.

## Native results

Figures are complete allocated bytes for three live versions. Each
corpus was fetched and verified from its independently registered pins.
The second pass used a new download and reversed family and lane order.

| History | Plain native CDC | Strongest tested native storage control | Best new catalog arm | Locally parsed tree | Exact flat islands |
| --- | ---: | ---: | ---: | ---: | ---: |
| M4 tar | 8,966,144 | 4,902,912 | 9,502,720 | 12,709,888 | 11,157,504 |
| BusyBox ELF | 3,330,048 | 3,121,152 | 3,379,200 | 3,858,432 | 3,612,672 |
| MDN JSON | 2,490,368 | 1,511,424 | 3,026,944 | 6,664,192 | 6,041,600 |
| M4 gzip | 8,507,392 | 6,021,120 | 8,486,912 | 8,761,344 | 8,638,464 |

The strongest raw controls used native delta or the heterogeneous
planner. The compressed-source control used native semantic archive.
The best tested new catalog arm for each history was adaptive splitting.
After snapshot expiration, pruning and GC, plain CDC left survivors of
3,756,032 B for M4 tar and 925,696 B for MDN JSON. Under delta the
survivors occupied 4,431,872 B and 1,212,416 B because the latter
retained dependencies. Adaptive survivors used 4,308,992 B and
1,118,208 B respectively. This compares independent stores at the
same state. Each candidate retains its published representation over
the lifecycle measured here.

A full locally parsed M4 tar tree reached a warm signed 4 KiB median
of 0.258–0.267 ms on the two passes. Its median whole latency was
154.6–155.2 ms. The native delta path had a smaller allocation and
was considerably faster on whole reads. BusyBox's best short and
whole latencies came from existing native alternatives. Cold probes,
including per-request eviction residency, and stage/placement/GC
writes are in the raw receipts. Warm latencies and mixed CPU are
reported separately.

## What determined the result

The complete tree and the flat regular leaf layout have the same unique
leaf set by construction. The local tree shortened the largest root
lists and produced some faster signed short reads. It added packed node
records and derived-child identity fields. The fixed tree over the
same leaf set gave a control for hierarchy without local parsing
above the leaf level. Locally selected groups did not remove enough
metadata for either tree to reach the stronger storage controls.

Selective descent prices the distinct raw and derived closures jointly.
It improved over choosing one leaf scale for every span. Actual placement
still had to pay for compaction, root metadata and carrying the required
records together. In MDN JSON, the smallest leaves reduced the compiled
logical record union from 43,201,807 to 39,893,014 bytes. The native store
expanded from 6,500,352 to 19,419,136 bytes. The smaller leaves required
39,045 physical pack records and 2,030,340 bytes of pack index alone.
The compressed record payload itself rose from 5,648,741 to
13,927,652 bytes, before record headers and indexes. Compression
across longer content regions mattered more than the logical union
reduction. Selective descent reached 3,026,944 bytes with
904 pack records. Native delta reached 1,511,424 bytes with 143.

Exact islands improved the development Lua history over the flat and
hierarchical leaf layouts. The method removed a real source of
fragmentation. It extended seed matches across preexisting boundaries
and shared only the exact intersection needed by several targets.
The stronger native delta still retained Lua in 450,560 bytes versus
618,496 for flat islands. Detached exact spans over the oldest release
missed later matches and reset compression where matched and unmatched
pieces met. Packing extra tree nodes over those spans did not restore
that context. On the high-entropy edit/move control, islands and native
delta used 561,152 and 557,056 bytes respectively. Independent
unrelated and periodic controls favored native CDC.

M4 compressed release bytes form a matched entropy control for the
original M4 tar releases. The semantic archive could share its canonical
body and took 6,021,120 allocated bytes for the visible history.
Adaptive generic splitting took 8,486,912 bytes. Upon retirement
the survivor was smaller in CDC than in the archive because dependent
bases still occupied physical storage. The archive experiment used
DF10's bucket replay and DF11's explicit-header write path.

## Native opt-in concat seeking

The same committed Lua tree was read with the existing authority fallback
and with authenticated subtree descent in an ABBA order. Storage,
namespace, wire, and cache configuration were fixed across the four
rounds. Each read class used 32 single-client signed requests per
round. The 4 KiB median moved from 12.82–12.85 ms to 0.22–0.30 ms,
and CPU from 13.58–15.99 to 0.28–0.38 ms per request. Mean fetched
records fell from 367.0 to 3.2 and mean fetched logical bytes from
1,407,396 to 9,415. The 64 KiB median moved from 13.15–13.42 ms to
0.70–0.73 ms, with 17.7 mean fetched records under descent.

Set `ZEROS3_CONCAT_TREE_RANGES=1` to enable the native reader for exact
unframed concat trees (DF114 later made a framed generalisation the
default and removed the toggle). It reuses the existing representation, authority
proof, source authentication and depth limits. Unsupported derived
shapes still use the normal path. The syntax and ordinary reads keep
their existing defaults. The candidate builders remain in the research
harness. The evidence supports narrower reads on trees already placed
with this syntax. It supplies no storage benefit by itself.

The two confirmation acquisitions produced 3,860 exact signed payload
responses, including 180 cold probes. Each targeted cold payload eviction
left zero recorded resident pages. All 123 allocation state entries
matched across acquisitions, including the separately retried M4 mixed
control. The first M4 mixed control exceeded the inherited 75 s test
deadline. The unchanged policy passed after increasing that test
deadline. The native tree fixture also passed signed upload, native
closure export and import, scoped repair after deliberate local record
damage, and exact verification after reopening. Scoped repair recovered
the object through its native exact-object path.

## Research boundaries

The storage conclusion applies to the tested fixtures, the real
native optimizer policies, and the fixed representation catalog.
Arbitrary locally consistent grammars, dynamic dictionaries, and
format-specific representations fall outside its bounds.
The observed hierarchy costs were isolated from the independent
reuse benefits of smaller leaves, and the adaptive result was
measured after actual native placement. The paper guarantees and
engine bounds are distinguished in the methods. [Method](METHOD.md)

The study leaves normal CDC, archive, selection policy and wire
formats intact. The candidate compilers and experiments are isolated
in research tests. Native storage choices are still governed by the
existing optimizer. Independent fixture copies, signed request traces,
configuration, measured allocation, heap and IO records, cleanup
states, and raw verification evidence are retained with the batch.
[Reproduction](REPRODUCE.md) · [Evidence](raw/)
