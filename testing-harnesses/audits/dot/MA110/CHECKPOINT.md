# MA110 exactness and profile checkpoint

- 12 CLR artifacts: 27,039 unique accepted body entries (counted per assembly), 179,434 token operands, 1,801 handlers and 534 typed catches. 18,499 bodies carry four or fewer operands, including 817 with none. Seven authentic release assets have independent digests in LR63.
- Table, token batching, bounded handler storage reservation and mask controls match whole body/failure digests on each fixture, 69,632 generated opcode/prefix cases, 1,008 EH cases and 262,144 table/row/class combinations. Matched baseline has 138 full native wire cells.
- Pinned baseline profile actual Newtonsoft 13.0.4 inverse: IL walker 3.54% cumulative CPU/5.03% sampled allocation, table slot collector 12.60% CPU. Good reason not to oversell IL CPU and to audit the next contiguous table region.
- Next: make actual sliced/full comparisons after builds finish, choose at most the measured wins, then native full ordered hash and root/race/build checks where needed.
