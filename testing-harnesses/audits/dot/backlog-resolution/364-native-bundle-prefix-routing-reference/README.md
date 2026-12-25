# 364: Native DF151 in-place bundle digest-prefix routing
Exact owner DF151 41fabe8c60e7769a411d3dde0321347790e42840. Actual 4MiB ELF volume plus 8/32/63 real single-block edited generations and native delta bundles given in reverse order; every bundle whole checksum and native root proof, 256 actual 4/64KiB ranges with exact comparison plus all generations' full exact bytes. Test-only exact 8-/12-bit first digest prefix bitmask of native file ordinals (up to64 files for this reference); final native binary search, native decoder and file precedence unchanged. Masks built from actual verified native index, same native per-record reads, no probabilistic result.
| files | unchanged file probes | 8 bit | 12 bit | exact verified chunk calls |
|---:|---:|---:|---:|---:|
|9|6837|818|779|777|
|33|58597|2333|1913|1901|
|64|213560|5520|3799|3771|
Exact 97–98% fewer file probes at64 files with 2KiB/32KiB tables, route build ~4–217us. Native range wall (actual payload decoding plus instrumentation) mixed/no consistent large win; at64 files 44–47ms native, 40–53ms 8bit, 45–72ms12bit. Probe counters alter raw probe overhead. Bytes and proof identical. Hold selective later native routing for truly metadata-bound/high file-count workloads, not universal default. Independent new issue: reverse delta dependency open time grows much more than routing cost; unit366 explores stable ready queue. No new native format or cumulative.
