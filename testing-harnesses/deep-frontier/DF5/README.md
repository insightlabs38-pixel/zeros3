# DF5 exact dependency discovery and scoped repair

The authority graph explains two different repair problems. A failed
physical digest can be recovered directly when the peer holds its bytes.
A missing representation input can also make the dependency walker
unable to enumerate the current graph. Conservative reachability then
reports the manifest's old CDC chunks, which can all be repaired while
the authoritative body remains unreadable. A repair report has to keep
these outcomes distinct.

The [preregistration](PREREGISTRATION.md) establishes the incumbent and
comparison. The [frozen confirmation protocol](CONFIRMATION.md) and its
archive manifest identify the fresh inputs and destructive operations on
disposable test stores.

## Discovery and preservation

The opt-in repair mode discovers ownership from verified live manifests,
including retained history and snapshots, plus currently committed
authority records. It memoizes each authority digest for the operation.
Declared source representations are checked through the same native
format handlers the store already uses. A missing representation input
can still provide an exact logical recovery candidate when its outer
authority record and manifest identity are intact. There is no new
persisted authority or locator index.

For a structural fault, the repair retrieves the peer's signed descriptor
at the locally verified name in the configured bucket. The expected name,
size and whole SHA-256 must match. A matching representation can recover
a missing physical input as the production dependency walker reaches it.
The request digest comes from the current local metadata and the peer
must supply its exact preimage. The read path checks authenticated bytes,
native publication verifies them again, and full closure and logical
proof precede reporting preservation. The original generation then
remains authoritative.

When exact physical inputs are unavailable, the same verified live
identity can be materialized from local CDC bytes or from one bounded
signed object stream with an ETag precondition. Per-chunk hashes, exact
total length, whole SHA-256 and EOF precede authority replacement.
Publication reuses the existing staging and generation transaction.
The existing generic digest path remains useful for cleanly discoverable
inputs. The structural-first variant handles the ambiguous root before
using a fallback CDC list for digest transfer.

## Native scaling and graph counterexample

The [metadata scale receipts](results/scale-development.log) compare
the operation-local graph with independently enumerating each root's
full closure, reversing the order. At 8,192 genuine on-disk aliases and
four underlying authority identities it took 126 ms wall and 137–138 ms
CPU, versus 305–306 ms wall and 328–329 ms CPU. Cumulative allocations
were 36.5 MB versus 124.2 MB. Read calls fell from 57,368 to 8,206 and
read characters from 24.5 MB to 15.5 MB. The store allocated 22,622,208 B.
These are warm native metadata measurements. Every trial checked exact
membership multiplicity, and the graph read four authority records and
three edges despite examining 8,196 roots.

In a real two-base delta, repairing a snapshot-only basis from the
matching signed name preserved the dependent's two edges and generation.
The second damaged basis had lost all its own retained names. The target
could still replay because its program skipped the missing part of that
base. Its complete dependency closure nevertheless failed verification.
The scoped design checks previously damaged inputs across the declared
closure before accepting a successful replay. It recovered the exact
target by materializing it as a pin, preserved the other snapshot, and
verified after later snapshot expiry, compaction and restart.

## Independent measurements

All three compiler variants ran on libarchive with relocated packs and
expired basis snapshots. For each mode and peer, the missing-root and
corrupt-basis tests compared three orders on two verified independent
downloads. Both scoped orders passed all 48 eligible libarchive arms.
The incumbent failed reopened logical verification in 12 of its 24 arms.
Those failures were the missing-root cases.

Numbers below are median peer payload and process writes across the two
libarchive runs for a missing compiled root and a matching compiler peer.
The two scoped paths preserved generation 1 and returned exact bytes.

| Native mode | Digest-first payload (B) | Structural-first payload (B) | Digest-first writes (B) | Structural-first writes (B) |
| --- | ---: | ---: | ---: | ---: |
| Bit patch | 5,463,933 | 14,440 | 5,707,776 | 16,384 |
| Distance-corrected | 5,546,623 | 97,130 | 5,791,744 | 98,304 |
| Relative | 5,546,359 | 96,866 | 5,797,888 | 102,400 |

Matching-peers tests measured substantial proof CPU for DEFLATE. The
structural-first distance-corrected arm took about 500 ms process CPU,
versus 529 ms for the successful digest-first arm. The incumbent's roughly
132 ms left the body unreadable. Exact CDC peers required the actual
5,449,493 B target body and a new pin generation when they lacked the
compiled inputs. For those cases placement and source proof determine
the trade-off. The raw files retain allocation, process I/O, individual
wall and CPU observations, recovered physical digests, and final form.

Both pinned libexpat archives exceeded the existing 8 MiB compiler
bound. The bounded compiler refused all three modes in both runs.

The independently registered libyaml pair completed all three variants,
with an 85,055 B target. Both scoped orders again passed all 48 eligible
arms. The incumbent left the body unreadable in 12 of 24 arms. With a
matching peer and a missing root, structural-first repair used 253 B for
bit patch and 2,561 B for each DEFLATE variant. The successful digest-first
controls used 85,308 B and 87,616 B respectively. Structural-first wrote
one 4 KiB allocation unit in those cases. The proof and transfer advantage
therefore also held for smaller native closures.

## Scope and qualification

The native mode is callable as `zeros3 repair -authority-bucket BUCKET`
with the existing explicit store and trusted peer arguments. It acquires
the exclusive store lock. Existing generic repair retains its shared-lock
route. This mode scopes name-based recovery to the same bucket and a
currently matching peer object. A locally pinned historical or snapshot
root is eligible when that source can prove the required identity.
A renamed, superseded or absent peer object yields an explicit refusal.
A corrupted outer authority record that cannot establish a generation,
or unreadable canonical namespace metadata, also falls outside generic
rebinding. The current named authority-recovery facilities remain the
explicit operator path for separately established identity. There is no
network search over peer histories or unverified alternative buckets.

Operation-local discovery has a combined 250,000 root and authority-node
budget. Scoped network work has a time bound, 512 requests and a 256 MiB
component and object payload cap. One scoped object is limited to 64 MiB.
These apply to the new scoped path. Raw digest transport has its existing
worker and protocol limits. Scope refusal, residual digests, actual
component recovery, local or streamed rebuild and clean store verification
are available independently in the result.

The focused race run passed, including DF4 serving cache invalidation.
Live signed transfer refused wrong, short and trailing bodies and a
redirect. A shared serving lock refused the new offline operation. Process
cuts before authority write and after publication reopened at generations
1 and 2 respectively, and two retries in each case converged on exact
generation 2. The single-file build passed. The new mode uses the existing
format, pin transaction and signed GET paths.
