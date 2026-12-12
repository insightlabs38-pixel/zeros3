# MA1716 | Price the correct physical pack framing

DF77/78 still uses the 44-byte format-1 header in both current and planned whole-record window estimates. Actual format-2 headers occupy 16 bytes. This is a placement-price accuracy issue, not an object reader defect.

Write, publish, independently verify and replay 24 native two-record packs. Align the second record around a 128 KiB boundary and compare the current/planned one-probe estimate with that record's exact interval from the verified index. Format 1: all 12 stock and format-aware cases exact. Format 2: stock overcounts current windows in four and undercounts planned windows in three of 12; format-aware was exact in all. The prototype preserves the grouping threshold and changes only header geometry. This proves an edge in the proxy, not actual device I/O or general planner quality. The physical replay holdout is separate.
