# 420: native span first touch reference

Exact owner DF151 source blob 41fabe8c60e7769a411d3dde0321347790e42840.

DF134 first-touch reference avoids filling complete cache block for a direct first unaligned request using current verified direct read. Actual archive and materialized real gzip, 96 requests per lane, cold unaligned 4KiB archive median17.69→11.92ms and allocation1.504→1.106MB; materialized .599→.450ms and .861→.461MB. 64B cold worsens despite small allocation win; hot controls noisy with different hit counts. Exact output all lanes; initial inherited compile error preserved. Do not change policy broadly; separate candidate433 restricts to >=1024B.

Reproduce using exact owner engine, Go1.27, GOMAXPROCS=2 and ZEROS3_BACKLOG_251_ROOT fixture root.
