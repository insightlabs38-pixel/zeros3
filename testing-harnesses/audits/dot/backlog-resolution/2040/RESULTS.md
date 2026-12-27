# CLR physical masked tile + restoration overlay, tested negative
All 14 fixture/mode subtests pass on six official adjacent CLR assemblies; actual native producer/decoder and copied masked physical tiling, existing stage/publish CAS, complete original and 64 exact 4KiB sampled ranges per tile arm. Last cumulative physical pack totals:

| Family | Native managed | Raw4K | Raw8K | Raw16K | Mask4K | Mask8K | Mask16K |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Newtonsoft | 667112 | 915242 | 784098 | 748894 | 1055137 | 954828 | 901338 |
| System.Text.Json | 430704 | 718790 | 627213 | 609025 | 786931 | 718551 | 684976 |

Masked tiles obtain more raw physical reuse but produce large exact restoration programs (~444KB and405KB in the final releases). Final 8KiB isolated decoded bytes summed over 64 requests: raw860160/761856 vs masked1391924/1201293. Every tested masked geometry costs more physical bytes and returned decoded work than matching raw geometry. Ordinary native managed remains much smaller for cold whole objects; raw tiles offer simpler isolated ranges. No format promotion, no default. Future work should use semantic restoration only if it demonstrably removes the literal overlay penalty without forcing entire native restoration.
