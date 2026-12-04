# MA13 reproduction

Run from this directory with Bash and Python 3. The clone needs both pinned source commits in its object database. Use the exact Go 1.27.0 linux/amd64 binary; the direct benchmark uses one native caller and GOMAXPROCS=4. Use separate fresh scratch destinations, a quiet host, and an ordinary local filesystem. Never apply these archives to the root of audit/dot.

    bash code/run.sh /path/to/repo /path/to/go /tmp/ma13-ab
    bash code/followup.sh /path/to/go /tmp/ma13-ab
    bash code/integration.sh /path/to/repo /path/to/go /tmp/ma13-original
    bash code/selected.sh /path/to/repo /path/to/go /tmp/ma13-df32

- run.sh rebuilds the five initial diffs from pinned Q1, applies them independently and together, verifies four custom tests per variant, and runs five alternating matched trials per variant. followup.sh compares revised short-only cursor and all-pinned-cache branches to the original Q1 baseline, again with five pairs.
- integration.sh compares the pinned baseline and the initial five-way stack on the same selected tests. selected.sh applies the proposed diffs to DF32's documented test pin, re-runs the same checks, and exercises tiny scratch signed DELETE/list/cache cases under the race detector. These are affected tests, not claims about full-suite, all-architectures or power-loss certification.
- Local signed LIST cases go through the complete in-process engine without HTTP transport. Direct multi-delete times are against absent keys (including explicit non-current version IDs) and include XML and real in-memory planning/commit dispatch. The stock FB04 test uses existing roots and checks journal syncs separately. Cache comparisons invoke the exact opt-in insertion method with synthetic revisions and reader pins; they are not GET latency or warm-read throughput.
