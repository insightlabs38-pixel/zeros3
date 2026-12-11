# Dot audit handoff: DF77/78

Engine base `6f3505b4ce112793e6ea6245bd2485b0f8933416`;
`zeros3.go` Git blob `4eda202b6796f965c3d532772ecff10648ae3a61`.
The prior [DF73/74 handoff](AUDIT-HANDOFF-DF7374.md) remains for
that engine. Do not apply prior-version source seals on this one.

| Result | Disposition |
|---|---|
| [MA1634: encode-once manifest spill](MA1634/RESULT.md) | Standalone patch; keeps DF75 writer/barrier order. |
| [MA1637: DF78 multipart read workspace](MA1637/RESULT.md) | Private buffers in assembly and prefix reads; does not change the small segment path. |
| [MA1639: omit unused prefix wait](MA1639/RESULT.md) | Full additional checksum still covers the entire body; SHA/no-extra reuse unchanged. |
| [MA1641: combined multipart and publication](MA1641/RESULT.md) | Use this instead of stacking the three standalone patches. |
| [MA1645: retire background reads after multipart abort](MA1645/RESULT.md) | Standalone, with durable abort and unchanged sibling checks; not in MA1641. |
| [MA1646: confirmed transaction unit workspace](MA1646/RESULT.md) | Independently qualified; retains exact HMAC and byte comparisons. |
| [MA1652: exact segment digest filter](MA1652/RESULT.md) | Smaller allocation in scan confirmation; no change to digest equality or repeat ordering. |
| [MA1633: grouped multipart digest text](MA1633/RESULT.md) | Hold; fewer allocations did not materially lower total memory or time. |
| [MA1655: bounded segment entry staging](MA1655/RESULT.md) | Standalone; no estimate from file length. |
| [MA1658: combined startup improvements](MA1658/RESULT.md) | Use this instead of stacking MA1646, MA1652 and MA1655. [MA1657](MA1657/RESULT.md) prices all three together against stock. |
| [MA1667: bounded first plain list reservation](MA1667/RESULT.md) | Standalone allocation-only patch; prefix, continuation and grouping unchanged. |
| [MA1674: private packed-record listing buffer](MA1674/RESULT.md) | Standalone verified read allocation patch. Does not change verification or manifest placement. |
| [MA1675: capped listing allocation bundle](MA1675/RESULT.md) | Intermediate qualified bundle. Limits retained request scratch to 64 KiB and leaves oversized reads on the incumbent path. |

| [MA1680: add compact decode isolation](MA1680/RESULT.md) | Qualified intermediate LIST bundle; selected independently of compressed scratch. |
| [MA1681: full LIST allocation bundle](MA1681/RESULT.md) | Preferred combined LIST patch; raw and decoded scratch are independent and each capped at 64 KiB. Do not stack source seals. |

| [MA1693: LIST and reachability scratch](MA1693/RESULT.md) | Preferred verified scratch portfolio; includes MA1681 and adds private analysis workers. |
| [MA1688: dry GC metadata walk](MA1688/RESULT.md) | Separate optional patch includes MA1685; preserves full metadata and application order. |

| [MA1697: listing and GC memory portfolio](MA1697/RESULT.md) | Preferred combined patch when taking both; use instead of stacking MA1693 and MA1688, adds current-root projection. Exact holdout in MA1698. |


DF78 routes non-segment multipart completion through seam-aware
assembly. Do not infer that DF73/74's multipart reader allocation
savings apply there. Retest the selected workload and source route.

The listing workload and lifecycle controls did not justify broad admission changes or parallel timestamp extraction. The [raw](LR547/RESULT.md) and [ZIP](LR548/RESULT.md) retention controls do not justify a new sparse pack format; stock repack remained the stronger strategy on the tested histories.
