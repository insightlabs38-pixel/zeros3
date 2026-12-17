# MA4692 complete: actual repack + offload on live ext4 roots

The exact DF121/122 engine consolidated 32 live 6 KiB packs with existing
internal repack options. Six/one surviving local packs had 32 DF122
carry proofs. The real remote endpoint verified every body; reopen
and deep verification matched. All recorded metrics match normal/race.

| Root pattern | Local retained KiB, direct / six / one | Remote bytes of unit holding the sample survivor, direct / six / one |
| --- | --- | --- |
| One shared root | 384 / 72 / 12 | 204,616 / 199,904 / 198,864 |
| 32 distinct roots | 384 / 72 / 12 | 6,292 / 37,352 / 198,864 |

This is a real immutable remote unit geometry, not a measurement of
remote collection after expiry. The distinct-root case amplifies the
bytes attached to one surviving object by roughly 5.94× or 31.61×.
Local savings do not justify an unconditional coalescing policy.
[MA4702](../ma4702/PLAN.md) runs the full deletion, history prune, and
signed collection lifecycle for the same fixture.
