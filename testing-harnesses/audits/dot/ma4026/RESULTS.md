# MA4026: actual type-8 roots, substantial verified-record overreads

All three real-slice wrappers produced actual kind-8 roots when
using the explicit MinRepGroup=1 control. Default admission
does not try a singleton model group; its policy was not changed.
Whole and 4 KiB signed bytes agreed with CDC after reopen and
deep verification, normal and race.

| Family | Requested range bytes | Kind-8 codec source bytes | Amplification |
|---|---:|---:|---:|
| Qwen | 49,152 | 1,833,193 | 37.3x |
| SmolLM2 | 49,152 | 1,583,172 | 32.2x |
| OLMo | 49,152 | 1,979,875 | 40.3x |

Stored source bytes are verified packed-record accounting on
direct ranges, not device reads. The observer is on the kind-8
path, not the ordinary CDC control, so CDC's zero observer count
is not zero I/O. The original physical fixtures landed under
compiler TMPDIR on tmpfs: model had one more apparent 4 KiB block
than CDC in each fixture. Do not treat that as ext4 capacity
evidence. MA4056 checks real ext4 stores, then MA4058 varies the
existing serialized plane span without a codec or format change.
