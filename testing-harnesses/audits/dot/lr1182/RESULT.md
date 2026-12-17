# LR1182: legacy error prevalidation explains client buffer growth

The actual Go 1.27 implementation [prevalidates v1 JSON](https://go.dev/src/encoding/json/v2/arshal.go)
before typed decoding with this option. Disabling only that
[documented error compatibility behavior](https://pkg.go.dev/encoding/json#ReportErrorsWithLegacySemantics)
reversed the allocation result. Thirteen inputs showed acceptance or
typed parity, but error classes changed in five malformed inputs:
a mixed semantic + syntax error reported the earlier semantic error
rather than the control syntax error. Retain old behavior in production.
Data below is native parser-only, 16 KiB feeder, three repeats; two
buffered control medians pooled. No signed HTTP/retry result.

| Refs | Buffered MB | Legacy streaming MB | No prevalidation MB | Buffered / no prevalidation ms |
|---:|---:|---:|---:|---:|
| 128 | 0.029 | 0.016 | 0.016 | 0.052 / 0.039 |
| 3073 | 0.724 | 1.486 | 0.437 | 1.204 / 0.963 |
| 8193 | 2.011 | 3.337 | 1.240 | 3.114 / 2.942 |
| 32768 | 8.991 | 14.323 | 5.935 | 13.755 / 10.525 |

Changing an error mode is not a free implementation substitution.
The localized candidate can be considered for a separately negotiated
path only if the error and retry contract is preserved or intentionally
versioned. No production reader change.
