# Post-resume combined qualification

Frozen qualification head: `6c7eb12546436a7e0d242c18497b3a0825f8984b`. Published implementation and nine-part patch unchanged.

| Lane | Pass | Skip | Current failures | Gate exit |
| --- | ---: | ---: | ---: | ---: |
| Standard fast | 2,136 | 292 | 0 | 0 |
| Strict retire-all | 2,394 | 282 | 0 | 1 |
| Strict native authority | 113 | 11 | 1 | 1 |

The first authority pass overlapped a fast retry in a shared scratch directory. Its 21 retire-all failures remained in the strict history. Recovery used the same binary and exact inputs, with no concurrent gate. Every affected retire-all test subsequently passed, including the four left incomplete after a cloud reboot. The runner still reports the prior failures and exits 1. No acknowledgement, skip, timeout, or coverage rule was changed.

The native lane's only failed test was `TestAuthorityPersistenceLossModel`: `strace` could not trace its own test children (`PTRACE_TRACEME: Operation not permitted`). This is not a passing authority gate or a power-loss proof. A clean qualification needs a tracing-capable runner and isolated test scratch from the start.

```json
{
  "fast": {
    "git_head": "6c7eb12546436a7e0d242c18497b3a0825f8984b",
    "run_id": "20261218T000826Z-4f375675215f",
    "selected": 2428,
    "reused": 2114,
    "statuses": {
      "pass": 2136,
      "skip": 292
    },
    "test_binary_sha256": "6f2a1c425841e51f27a96f95479765d620cb6b582d4b03850a34596810f393e7",
    "exit": 0,
    "strict": false,
    "flaky": null,
    "unexpected_skips": null,
    "historical_failures": [
      "prior_failures"
    ]
  },
  "retire_all": {
    "git_head": "6c7eb12546436a7e0d242c18497b3a0825f8984b",
    "run_id": "20261218T003549Z-80fe6bf111db",
    "selected": 2676,
    "reused": 2390,
    "statuses": {
      "pass": 2394,
      "skip": 282
    },
    "test_binary_sha256": "6f2a1c425841e51f27a96f95479765d620cb6b582d4b03850a34596810f393e7",
    "exit": 1,
    "strict": true,
    "flaky": null,
    "unexpected_skips": null,
    "historical_failures": [
      "prior_failures"
    ]
  },
  "native": {
    "git_head": "6c7eb12546436a7e0d242c18497b3a0825f8984b",
    "run_id": "20261218T003848Z-d42b53c9678d",
    "selected": 125,
    "reused": 113,
    "statuses": {
      "fail": 1,
      "pass": 113,
      "skip": 11
    },
    "test_binary_sha256": "6f2a1c425841e51f27a96f95479765d620cb6b582d4b03850a34596810f393e7",
    "exit": 1,
    "strict": true,
    "flaky": null,
    "unexpected_skips": null,
    "historical_failures": []
  }
}
```
