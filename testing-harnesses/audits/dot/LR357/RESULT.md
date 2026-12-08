# LR357: immediate logical retirement does not free real space

64 actual ext4 lanes on four same-executable histories, two segment widths, two staging allowances and two next requests; 29,024 exact live/retired probes. The previous native prune mask is already durably applied before this experiment, and there are no old read leases. All sound lanes reconcile charged files and stay within the configured per-lane peak cap.

- Retiring each masked key as if its former loose blocks were immediately reusable would admit all 32 requests in either comparison. Whole-dead-only safely admitted 11/32, and budgeted copy-forward admitted 16/32. Logical credit alone therefore falsely admits 21 or 16 cases.
- Five admissions are rescued by true copy-forward, all with 32 KiB staging allowance and 64 KiB demand. They cover each family at least once. The conservative algorithm accounts for staged payload and index coexisting with old files before the atomic replacement.
- Across the copy arm nine mixed copies did work (one could perform a safe compaction without reaching admission); 1,730–49,753 bytes rewritten in the five rescued lanes. Vue's 128 KiB layout reclaimed enough with 1,730 bytes; TypeBox's 32 KiB layout peaked at 868,352 against 872,448-staging budget.
- No room for compaction can be a valid cache admission refusal. Can still serve stored application objects. No prediction about inode cost, power loss, structured multiple writers or disk-full behavior.
