# MA4988: whole remote object ranking versus strict per-pack budget

DF118 prices the reclaim of a complete remote object, then feeds individual
live member packs to source-count/byte and staging admission. Check whether a
strict source-count cap can admit a real partial rewrite without releasing a
single provider byte in that pass. Use actual signed loopback offload, a
proven multi-pack bundle, one surviving body in every member, and preserved
stubs and exact reads. Independently use a roomy pass to verify that the same
fixture can release the old object. This is a stock behavior/measurement,
not a request to relax a cap, retire held data, or enforce all-or-nothing
without testing multi-epoch starvation and progress.
