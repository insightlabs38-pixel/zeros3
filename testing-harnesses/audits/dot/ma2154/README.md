# MA2154: Write the seal index, CRC and trailer into one allocation

The old writer grows the descriptor payload, copies it into the seal frame and grows the frame to fit the trailer. Keep independent arms for reserving trailer space only, reserving both buffers, and writing directly into a correctly sized final buffer. The test derives 469 real entries from the sealed zstd-source group and checks exact bytes against the stored suffix; the shorter independent slices preserve their own exact stock CRC/trailer.

| Entries | Final seal bytes | Direct one-buffer allocation | CPU | Wall |
| ---: | ---: | ---: | ---: | ---: |
| 1 | 62 | 0.276× | 0.444× | 0.418× |
| 32 | 1,233 | 0.172× | 0.320× | 0.278× |
| 128 | 4,882 | 0.189× | 0.289× | 0.304× |
| 469 | 17,840 | 0.146× | 0.231× | 0.285× |

Medians of seven native pairs, all combined arm allocation/CPU/wall faster/lower. This is only the seal-frame staging loop. It does not change the checksum, journal frame format, write ordering, or prove cold/on-disk throughput. Preserve experiment and validate real rollover and closure before selecting.
