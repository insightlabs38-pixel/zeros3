# MA4340: shared backing arrays retain the plain lane's bytes

Native Go isolated post-GC live heap after dropping the plain
result and keeping 1,600 authority rows (1% of 160,000). The
input enumeration is held in both arms, names shared, and the
source type definition is extracted exactly. All row values
and order match normal/race, four rotated pairs each.

| Row shape | Shared allocation retained | Independent authority lane |
|---|---:|---:|
| Owner full 72-byte row | 11,526,144 B | 122,880 B |
| Diagnostic key+size 24-byte row | 3,842,048 B | 40,960 B |

These are marginal heap numbers during the deliberately isolated
tail. They do not mean whole replication holds this exact amount;
the source list, strings and in-flight HTTP stay outside the
difference. Favor exact independent arrays if that partition is
later selected; MA4334 showed modest whole-discovery allocation
benefits and no stable timing improvement.
