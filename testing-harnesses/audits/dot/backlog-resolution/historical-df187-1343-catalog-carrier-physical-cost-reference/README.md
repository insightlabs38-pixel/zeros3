# Follow-up 1339: actual native complete catalog-member cost reference
Exact DF187. This independently prices a hypothetical base-relative file catalog carrier with original native spool geometry, rather than just compressing isolated file lines. The target native archive remains unchanged; actual base and increment are independently verified, source deep and exact complete scoped state, actual current/history rows. Reconstruct target file-line stream by exact record translation and validate every line, then append the entire untouched successor catalog suffix. Complete original native catalog byte stream verified exactly. Recompress suffix with existing 4 MiB native spool and gzip, put the reference wire in a separate hypothetical member. Charge each member 512-byte TAR header, 512-byte padding and 72-byte directory row, leaving other original file costs fixed.

| Updates | Actual native archive | Full original compressed catalog | Reference+suffix compressed | Old member costs | New member costs | Modeled archive |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 41 | 1,764,352 | 684,551 | 247,491 | 685,640 | 248,976 | 1,327,688 |
| 410 | 1,930,240 | 716,736 | 281,829 | 717,384 | 283,792 | 1,496,648 |
| 1,638 | 2,734,592 | 843,325 | 406,156 | 844,944 | 407,696 | 2,297,344 |

Modeled complete archive reduction ~24.75%, 22.46%, 15.99%, respectively, no excluded native metadata or data costs. Actual emitted archives are the original baseline sizes, not these modeled totals; final feature/header/catalog directory offsets and index padding need new-format implementation. Reference encode/decode 52–109/41–94 ms single observations. This evidence warrants serious compatible native design work, but no default or new archive format yet. Require explicit version/feature negotiation, portable Python reader, base identity and absence handling, complete native archive verification, multi-base/chain budget and cold restore comparison before adoption.


Exact original historical artifact sha256: dacba62072e77f18996ed12058f48d484e419af473b2e953b52a5fcaf126dcdc. Independent study or checkpoint; not a cumulative patch.
