# 341 — opportunistic local refill for mostly dead offloaded packs
F36-I004 Cumulus-style write-path expiry. Same genuine32 ELF roots, managed owned loopback and protected backup lifetime as337, alternating16 current delete + exact history prune, actual native partial pack utilization51.139%. Matched baseline and one idealized complete live-payload arrival. For refill arm the original local content bytes are already available (reference represents a reupload, does not invoke ordinary automatic dedup bypass); exact native manifest chunk boundaries and SHA verified, distinct36 live data records. Actual native stagePack and publishPack at cold tier, including full native pack proof, publish replacement locally size787790B, zero remote GET/bytes during refill including manifest lookup. Native primary/live graph now counts old payload fully dead, existing cleanup can avoid reading it. Existing repack, offload, managed backup verify/protection/release/collect entirely unmodified; old remote body stays protected and retained until test backup released. All current roots exact reopened and native deep.

| actual paired result | baseline | complete local refill |
|---|---:|---:|
|old remote bytes|1576043|1576043|
|local refill staged bytes|0|787790|
|dry threshold40 selected / fully dead|0/0|1/1|
|native cold rewritten packs|2|1|
|repack replacement bytes written|791422|3632|
|clean GET count|33|2|
|clean GET response bytes|1952728|802669|
|clean PUT payload bytes|787790|787790|
|protected peak remote bytes|2363833|2363833|
|final remote bytes|787790|787790|

Actual cleaning GET response bytes −58.9%, total measured GET+PUT transfer −42.0%; old remote reclaimed788253B in both, fully verified native protection unchanged. Cleaning wall2.430s→83.47ms excludes local refill stage, no total speed claim. This is strong conditional native reference, no automatic write-path mechanism implemented. Need partial arrival and incremental duplicate admission economics, exact owner/tier/verified input lifecycle, bounded local staging, expiry policy and complete replacement/protection conditions. Future343 explores partial arrival before any native policy. Existing repack can already use verified same-tier duplicate and counts fully dead old pack; no new format needed for the local reference.
