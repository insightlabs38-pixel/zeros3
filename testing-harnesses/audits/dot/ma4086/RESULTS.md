# MA4086: reuse two owned scratch windows in the model writer

Four exact groups each ordinary and race: pinned real OLMo BF16,
wide four-byte values, width-one tail, and tiny width-eight.
Source offsets/lengths, input and plane output digests, base XOR,
partial external reads and EOF matched across all arms.

| Direct writer input | Anchor source | Stock median allocated | Both buffers reused | Paired elapsed wins |
|---|---|---:|---:|---:|
| 512 KiB real BF16 payload | None | 1,048,624 B | 524,336 B | 5/5 |
| 512 KiB real BF16 payload | In-memory base | 2,097,520 B | 1,573,232 B | 3/5 |
| 5 MiB + 68 B generated payload | None | 10,486,928 B | 525,296 B | 4/5 |
| 5 MiB + 68 B generated payload | In-memory base | 20,975,904 B | 11,014,272 B | 5/5 |

This is a direct stream test, not peak heap, signed lifecycle,
or durable disk savings. Raw/out reuse each saves about half of
the combined allocation reduction on the wide cases. Favor the
two independent request-local windows; MA4114 will force an actual
native base relation and qualify signed reads after base retirement.
Keep current model range and plane-width proposals separate.
