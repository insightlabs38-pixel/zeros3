# MA3419: qualify optional earlier notification for completed followers

MA3410 synchronized bursts did not justify a default. MA3414
fixed arrival tests did improve loaded-tail latency in both
lanes at two rates under the same injected flush wait. Keep the
tested patch optional: actual device and client topology still
matter. Only fully completed, durable follower submissions may
signal. Keep all commit/block ordering, leader ownership, batch
boundaries and unpublished/failure outcomes. Prove later error
and panic do not rewrite returned results; test native signed
sync, in-flight durability, existing import process cuts and
both Linux builds. No production rollout here.
