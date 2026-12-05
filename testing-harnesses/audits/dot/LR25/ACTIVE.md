# LR25 active: verified locator streaming and exact liveness intersection

- Started 2026-12-05T00:34:03Z; run token 8fad208e01c4093ef9d2f28a reserved through 2026-12-05T01:19:03Z.
- Parent 8558ed5a2eb9f1872a4487a22188a649714aac18 (MA35).
- Latest closed test baseline: DF38 7a97e801e273c9a56317590a25b14cfd5549bb70, unmodified source.
- Literature/experiments: exact sorted streaming merge, digest-prefix membership synopsis before exact liveness, and cost of point-probe controls on healthy native runs. Measure whole validation coverage, allocations, wall/process CPU and independent holdouts. Keep storage/retention/row replay validation unchanged; do not replace a stock verified iterator with a partial point-probe.
