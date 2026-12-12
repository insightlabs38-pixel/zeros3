# MA2263: Avoiding the second native reader open did not establish a win
Use improved bottom-k streaming in all arms. Two otherwise identical stock
arms, a dedicated manifest reader without its generic reader-pool/mutex,
and a dedicated reader with known full sequential intent before the first
request. No change to canonical, authoritative or fallback representation
selection or the independent content hash proof. The general ReaderAt
keeps all original semantics.

Eight curl and four nginx rotations, all 48 real builds produced identical
catalogs/runs and current restores. The sequential hint cut actual served
reader opens 8 to 4 in each lane. All modes had the same underlying source
calls (94 curl/31 nginx) and source bytes. Example paired whole CPU:

| Comparison | curl | nginx |
|--|--:|--:|
| Stock B versus identical stock A | 0.989× | 1.033× |
| Dedicated-only versus stock A | 0.959× | 0.999× |
| Full scan hint versus stock A | 0.941× | 0.976× |
| Full scan hint versus stock B | 1.029× | 1.022× |

Source timing also disagreed by stock label, and allocated bytes were
essentially unchanged for the full hint. The exact repeated open is real,
but the lost construction work is not a persuasive whole-stage CPU gain.
Keep both controls and select neither change.
