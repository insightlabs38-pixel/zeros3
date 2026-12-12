# MA2357: qualified binary liveness for remote offload planning

Clean two-call port of MA2354 mode 1 on DF82/83. Offload runs the same verified reachability scan and root observer, directly reusing existing binary digests instead of materializing hex maps and rebuilding a binary set. Full exact pack usage still decides which packs keep live inline metadata. No cohort, budgeting, integrity, journal, uploader or format changes. The more aggressive targeted manifest lookup is not included.

MA2354 preserved every ordered plan and report and used 25–28% fewer allocated bytes on four native dry-run lanes. Paired median CPU was 6–33% lower; do not read those as applied offload throughput. The clean candidate adds an actual mixed cold-data and inline-metadata test: a metadata pack stays local, real data packs offload, downloaded object readback is counted, and contents plus live set remain valid after reopen.

Patched engine `4b1810a9fba2b7d4dc90d58a714f4833edf42af9`: all nine focused tests, all four race tests, producer stamps, exact patch reapplication, Linux amd64/arm64 builds. No full suite or ARM execution. Reproduce using the pinned source, MA2354 pilot receipts, and `bash ma2357/run.sh`.
