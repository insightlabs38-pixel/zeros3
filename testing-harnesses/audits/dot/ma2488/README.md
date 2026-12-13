# MA2488: qualify identical proof sharing independently

Build a clean candidate from MA2487 on exact active cbc3466, with no benchmark counters or output changes. Keep the original read plan, and share a reconstructed digest only for identical ordered chunks, digest and length when the original physical read identities already coincide. Validate a real mixed set of identical and edited files across serial/parallel and zero/tight/ample reuse, plus the existing fault/report comparison and independent race coverage. Treat the CPU gain as specific to duplicate bodies with fully shared reads; no claim about actual GETs, final owner integration or near-edited defaults.

## Result
The clean no-hook candidate ff1bb9cdbc62cf96621ac84ca41df8fd1cdb1cf4 reapplied with zero fuzz. All five native focused tests and two races passed. The mixed identical/edited fixture produced exact reports at both worker counts and all three reuse budgets, and the existing reread damage comparison stayed exact. The separate timed MA2487 warning about near-edited copies still applies.

The frozen DF87 README describes hashing copies separately. This independent candidate preserves the original physical read plan and reports under its strict identity guard, but intentionally replaces duplicate SHA work; do not silently fold it into the owner's independent-copy policy. The mixed byte-real workload follow-up is MA2494.
