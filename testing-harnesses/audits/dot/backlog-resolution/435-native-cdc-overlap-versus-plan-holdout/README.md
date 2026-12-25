# 435: native cdc overlap versus plan holdout

Exact owner DF151 source blob 41fabe8c60e7769a411d3dde0321347790e42840.

F19-I011 actual 10 complete genuine historical and unrelated artifact pairs, exact native current manifest CDC rows, bottom-k native 128-feature sketch and native optimize/physical placement/reopen/full proof. Related Go CDC .274/.111 and sketch .992/.852; actual native planned savings1.144/1.380MB. Related ELF rg/zstd and DLL zero CDC coverage despite actual planner savings254/225/114KB, sketch .078/.266/.156. DEX related coverage .018/.052, sketch .148/.219, native planned gain1.257/1.500MB, actual total physical declines4.391→3.650MB and4.432→3.908MB. Unrelated controls zero planned savings, sketch0/.008/0. Whole-store physical grows on Go/ELF/DLL and unrelated controls including plan-cache/metadata; do not claim planned gains as realized storage. Exact overlap alone rejects valuable related pairs; 0.05 sketch threshold separates these actual 10 pairs, but native sketch costs 6.5–218ms, no universal admission default. Initial helper-only build failure retained. Next price actual component versus advisory cache storage and cross-family holdout.

Reproduce using exact owner engine, Go1.27, GOMAXPROCS=2 and ZEROS3_BACKLOG_251_ROOT fixture root.
