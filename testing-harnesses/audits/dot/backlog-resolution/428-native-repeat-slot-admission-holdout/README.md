# 428: native repeat slot admission holdout

Exact owner DF151 source blob 41fabe8c60e7769a411d3dde0321347790e42840.

Exact >=75% repeat-admission prepass and bounded128-digest reuse, five actual families (independent Go/ELF/DEX holdouts plus CLDR/ELF), real/mixed/periodic packed and initial, exact deep/reopen. Periodic Go holdout and CLDR admitted, packed allocation274→116KB and339→116KB but median times4.73→4.96ms and11.76→16.38ms; ELF admitted1081→503KB with6.58→6.89ms; DEX had 960 repeats but failed threshold; mixed and genuine controls fall back, wall noisy. No adoption. Avoid additional admission scan unless exact metadata can be reused without a per-call toll.

Reproduce using exact owner engine, Go1.27, GOMAXPROCS=2 and ZEROS3_BACKLOG_251_ROOT fixture root.
