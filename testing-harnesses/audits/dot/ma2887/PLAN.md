# MA2887 — Verify private cold pages on an explicitly ext4-backed corpus

MA2881's Go test temp root was on tmpfs and all sampled pages remained
resident after successful advice. A private 16 MiB smoke displaced
4,096/4,096 pages on workspace ext4 and zero on runtime tmpfs. Move
only this native test fixture to an explicit ext4 workspace path,
sync its test-owned files, and measure sample residency before each
warm and advised pair. Do not change host-wide caches. Use the same
1.114M naturally persisted rows, exact signed outputs and pack tree.
This tests OS page residency, not device cache eviction.
