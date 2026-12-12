# MA2415: scheduled writer wait for bounded flat upload pages

After MA2412 identifies what to measure, compare stock full sort, exact K+1 selection after lock release, and bounded collection under the shared lock. Each listing uses the actual Store method and a 65,536-upload roster; a second scheduled stream swaps only a fixed in-memory metadata pointer for an unrelated bucket under that same lock. It does not time an actual S3 request, fsync or a full uploader. Ordered result keys and the exact marker must agree across all arms.

Use absolute departures rather than sleeping after previous work, two listing rates and three interleaved repetitions. Report lock-acquisition wait, scheduling lag, scheduled-to-acquire delay and scheduled list completion separately. This avoids hiding queueing the way an in-handler median can. Do not select under-lock heap collection on a memory win alone. Pending.
