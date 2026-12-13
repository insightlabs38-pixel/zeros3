# MA2512: exact first-owner hints for directory bulk upload

The selected missing chunk already reveals the earliest owner while forming
the ordered upload candidates. Carry that bounded uint16 index alongside each
candidate for windows of at least 32 jobs. Consecutive transfer batches retain
candidate order. Begin the ordinary owner search there, not at job zero. This
preserves owner ordering, avoids an extra digest map, and still retries later
owners if the first file changed. No change to chunk validation, failure or
publish behavior. Two pinned release source trees and a first-owner
mutation fixture directly exercise the signed engine. The A/A/B arm switch
exists for experimentation, not in a clean candidate.

Result: the two 560-file lanes restored every file, with identical native
upload data and accounting across 18 arms. First-owner mutation fallback
and overlapping-window behavior passed race checks. The candidate staged
uploads at ~43.4 ms on both fixtures versus 44.9–48.3 and 45.0–45.7 ms for
the two stock medians. The ~3–4% difference versus the faster stock arm
does not justify selecting this change at present. Preserve the harness
for a deeper/wider namespace or profiles showing ownership search hot.
