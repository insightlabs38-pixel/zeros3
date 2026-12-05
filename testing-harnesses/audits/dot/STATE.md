# ZeroS3 Dot research state

- Status: MA36 complete. Run token 8fad208e01c4093ef9d2f28a retains the campaign lease below.
- Tested baseline: DF38 7a97e801e273c9a56317590a25b14cfd5549bb70. Read-only upstream observation: DF39 active at 4eef381b with no engine diff at that claim.
- Last completed: MA36 owned scratch plus capped run buffers cut allocated bytes 9.50 MB to 0.26 MB and 144,311 to 8 allocations per complete large scan. Native archive CPU down 36–56%; every row still verified. 444 signed responses, full outputs, race, standalone and LR25 composition smoke checked. Alternate view and independent patches preserved.
- Previous: LR25 1c4109f6 verified prefix membership; MA35 8558ed5a pack usage accounting.
- Next: LR26 revisit persisted-run residency and packing/fan-in economics after eliminating transient scan-buffer pressure. Measure maintenance work, reopened disk and memory, ingest and point reads with current literature and a frozen corpus.
- Heartbeat: 2026-12-05T00:49:12Z. Lease until: 2026-12-05T01:34:12Z.
