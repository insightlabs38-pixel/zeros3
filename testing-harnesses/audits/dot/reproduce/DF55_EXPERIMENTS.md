# DF55 experiment recovery

Keep the historical MA639/DF51 overlay separate. These workspaces use closed official DF55. Fetch pinned root Go sources with [fetch-df55-test-source.sh](fetch-df55-test-source.sh), verify its checked source SHA, then run under Go 1.27.0. Use one native benchmark at a time; separate training/staging, compile, and timing. Test inputs and all cache files are disposable. If /tmp is tmpfs, label timings as tmpfs or use a fresh workspace directory as TMPDIR and record df -T.

| Unit | Regeneration | Native receipt |
|---|---|---|
| MA648 | Apply MA648/profile.py to pinned zeros3.go. Use that for baseline and A/A; generate stat and names with MA648/df55_variants.py. Place MA648/native_linux_test.go alongside pinned root tests. | Two opposite pin orders, -test.run '^TestMA648ExactDiskCacheReopen$', -test.count=2, GOMAXPROCS=1. Pipe parsed logs to MA648/summarize.py. |
| MA649 dry | Reacquire six official releases with LR297/acquire.sh; move/copy only MA649/corpus.sha256 paths under ma649. Derive direct source with MA649/prepare.py and combined source with MA646/prepare.py, then apply MA646/profile.py to all arms. Add MA646/native_linux_test.go and LR304/lr304_native_density_linux_test.go to baseline, direct and combined. | MA649/run-df55.sh, MA649/summarize.py. |
| MA649 apply | Add ownership_linux_test.go to both stock and combined instrumented MA649 dry trees. | MA649/run-live.sh, copy exact shared seed first, full signed apply and byte checks. |
| MA650 | Generate stock and cursor with MA650/prepare.py; add MA650/native_linux_test.go to both separate root test trees. Preserve the source for both arms and compile once. | MA650/run.sh, MA650/ext4-repeat.sh, MA650/summarize.py. |
| MA651 | Generate stock and filtered with MA651/prepare.py, each with official root tests and MA651/native_linux_test.go. | MA651/run.sh, limited native references, check payload and schedule data; no patch selected by this setup. |
| LR318 | Apply LR318/prepare.py to expose only a private flag. Add LR318/native_linux_test.go to official root tests. | LR318/run.sh; one binary supplies both A/A and feature-ablation. |
| MA652 | If MA650's qualified source was rebuilt from exact patch/guard, feed it to MA652/prepare.py, then apply MA652/bulk.py to that instrumented baseline. Put MA652/native_linux_test.go beside each. | MA652/run.sh, warm tracked-map pressure; not old-directory measurement. |

Scripts in unit folders are archived inputs; their expected paths match the runner names (e.g. ma650/stock, alias uses the stock binary). Copy only the tests/generators a row lists, not all experimental test names into one Go package. Never apply instrumentation to the normal producer-guard build. Reconstruct and qualify selected production patch only using [build-df55-qualified-overlay.sh](build-df55-qualified-overlay.sh).
