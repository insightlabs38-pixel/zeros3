# MA953: smaller native check when resources are tight

Built the same pinned DF64 engine with only the targeted Git parser proof, then with every existing root test staged. All three complete parser receipts (native pack digest, resolved object identity and compressed range endpoints) matched byte for byte.

| Staging | Test Go files | Linked executable | Build wall | Maximum reported child RSS |
|---|---:|---:|---:|---:|
| Minimal | 1 | 14.46 MB | 21.9 s | 1.02 GiB |
| Full staging | 314 | 58.91 MB | 52.2 s | 2.29 GiB |

This is one observed pair on the same cloud computer; compiler caches were not forcibly flushed. Both executables ran only the selected proof, not the full test suite. Use minimal staging for isolated parser experiments, retain production-like affected/race/producer qualification before suggesting patches. Input pins, timing wrapper, binary SHA-256s and atomic per-arm receipts are included.