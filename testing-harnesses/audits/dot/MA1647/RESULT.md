# MA1647: split exact scan fallback from entry-list sizing

DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`.
Two experiments after [MA1643](../MA1643/RESULT.md): use the
existing repeated-bit set to restrict which full digests enter the
exact fallback map, and separately size the entry list from the
first 128 validated records. SHA, record order, first repeated
digest behavior and all file bytes are unchanged.

| Valid segment | Stock allocated B | Exact map filter | Entry sizing | Both |
|---|---:|---:|---:|---:|
| Dense, 8,193 records | 2,712,984 | 2,075,456 | 1,787,288 | 1,149,496 |
| Variable, 706 records | 168,536 | 129,880 | 111,192 | 72,536 |
| Wide after narrow, 640 records | 168,536 | 129,880 | 520,792 | 482,400 |

Seven interleaved runs per arm, exact scanner output and 12
signed reopen controls. The sizing estimate failed the wide-tail
control: capacity jumped 1,024 -> 8,192. Do not ship it.
Filter-only lower allocation repeated across shapes with the same
entry capacity. Isolated CPU was mixed, including a slower variable
case, so qualify its actual reopen effect before promoting.
