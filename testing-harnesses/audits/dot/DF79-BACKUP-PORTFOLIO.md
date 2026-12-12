# DF79 managed backup and local restore audit

Pinned source: 22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1.
No changes to pack, inventory, restore or remote object formats.
Nothing in this artifact has been integrated into a development branch.

| Independently reusable patch | Best supported evidence |
| --- | --- |
| [MA1982](MA1982/) Capture/restore copy scratch | 192-file ext4 capture: 201.69 → 0.31 MB cumulative allocations; identical inventory and allocated file blocks |
| [MA1987](MA1987/) Remote verification tail | [MA1989](MA1989/) verified ordinary packs 71.52 → 2.00 MB and bundles 56.96 → 7.70 MB over signed loopback; same wire bytes |
| [MA1988](MA1988/) Local verifier I/O scratch | 384-file replay allocated 1.40 → 0.52 MB; all-empty control flat and original EOF checks retained |
| [MA1991](MA1991/) Grouped range reads during local restore | 32 packs in five bundles restored with 9 rather than 32 signed GETs; stock remains for ineligible groups and standalone recall |

[MA1992](MA1992/) combines the four patches with one generated
producer source stamp. Apply the combined patch to the pinned
source instead of stacking the individually stamped variants.
The combined qualification also runs an exhausted-window control
and checks that a failed read leaves no published restore directory.

Boundaries: [MA1981](MA1981/) extent-based local verify was not
selected; it changes live-file observation semantics. The fixed
MA1983 verifier buffer regressed all-empty allocations before
MA1986 adapted it. MA1985 combined inventory parsing did not
uniformly improve memory or CPU. [LR630](LR630/) signed reconstruction
proved the request reduction and exact bytes, not a general latency
speedup. Check bundle density and request concurrency when applying
that result to a deployment.
