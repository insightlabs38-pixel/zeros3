# LR142 candidate priorities

**DOT-I-LR142-01, measure intent before reserving network slots.**
Native LR80 shows ordinary pack prefetch windows generally collapse to
one contiguous physical component. New synthetic pressure cells show
an admission rejection may be a better result than cap-and-retry.
Do not add a planner or deadline field. First record native per-object
demand vs speculative bytes, occupied slots and promotion/wait time in
an opt-in sampling build. Seek verified noncontiguous manifest demand
and cross-request interference before a bounded admission change.
Risk: foreground priority can starve an existing promised consumer;
do not create pending page state for spec work that cannot dispatch.

**DOT-I-LR142-02, measure cache slot allocation geometry.**
MA202 confirms real sparse ext4 cache can use about 20 KiB per 16 KiB
page. Compare current inline tag, same-format marker-first access and
shared tag sectors without weakening CRC or payload checks. Avoid a
format migration unless native persistence and throughput support it.
