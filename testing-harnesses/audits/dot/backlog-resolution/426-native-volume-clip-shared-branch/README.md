# 426: Native committed volume clip, shared-loop candidate (held)

Unit426: Independent DF151 clip of committed unaligned volume reads. Native dense256KiB/256 4KiB reads12.02→.797ms and68.59→.212MB allocated; sparse10.9→.537ms and68.55→.141MB. Actual 2 persisted generations plus DF148 six and DF149 three unchanged tests, producer identity, normal/race and zero-fuzz replay pass. However aligned direct holdout medians CPU95.38→106.37ms at4KiB,112.98→120.71ms at64KiB,3.67→3.07ms at256KiB, seven rotated samples; mixed cache and host noise. Do not accept this implementation: separate the clip-specific loop from the aligned loop, retaining shared verified scatter, for independent candidate434. 121 qualified/81 published.

Exact owner DF151 blob 41fabe8c60e7769a411d3dde0321347790e42840. Preserve candidate, measurements, full qualification and aligned holdout, without adopting it.
