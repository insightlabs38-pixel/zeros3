# MA1199: measure same-remote-object fanout before changing scheduling

The remote range plan currently groups by local pack body, not verified
remote object identity. A single cold bundle can therefore receive
multiple separate prefetch calls in one plan. Observe exact merged
page intervals only, retain existing request order and proof, and test
whether independent plans have adjacent or overlapping work. Compare
real repacked curl and Pingora objects before and after bundled offload.
Projected request counts exclude cache state and pending-fill dedup;
only actual signed bytes/GET counts are measured end-to-end.
