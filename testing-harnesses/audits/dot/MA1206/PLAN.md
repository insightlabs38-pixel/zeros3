# MA1206: distinguish actual post-write overflow from reserving a future slot

MA1196 located unnecessary peer loss at the post-write next-slot check
when no further writes follow. Independently compare stock and a true
post-write bound (pre-write reservation untouched); run the same split
with and without the changed condition. Confirm exact signed bytes,
cumulative insertion and eviction phases and the sparse physical footprint.
No new format or cache priority. Need a concurrency and over-cap proof
before considering a standalone semantic patch to the disposable cache.
