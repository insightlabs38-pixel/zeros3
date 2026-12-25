# 444: native span first-touch threshold holdout

Unit433 first-touch direct read candidate c5ad39c58672f0c0dcd09d716a3f8913b4b9a583 remains held, not accepted. Unit444 exact holdout tests 3 other gzip sources, native archive and materialized, 96 reads per arm per size, 3 rotated repetitions. Cold unaligned 1024/2048/4095/4096-byte allocation median consistently declines; archive 1024 530432→425216B and 4096 1415296→1056072B; materialized 1024 298736→193520B and 4096 967232→727656B. Materialized cold1024/2048 CPU .721→.379/.690→.330ms; archive cold1024 1.785→1.884ms. Materialized tail1024 .410→.545ms and 8192 .765→1.106ms, with time-sensitive admission/hits changing; archive cold8192 3.946→4.660ms and allocations 2530024→2544160B. 1023 control shows substantial timing noise despite nearly identical alloc; all results exact. Prior reduction does not establish general performance advantage. Revisit deterministically controlled admission rent and replicated tail/hot arms; no new default.

Reproduce against the exact provisional 433 patch archived as ZeroS3_Dot_Independent_433_DF151.zip (Library id [private Library locator omitted]) and owner DF151 41fabe8c60e7769a411d3dde0321347790e42840; included stock comparison helper.

Publication note: private Library identifiers omitted; original remains separately preserved.
