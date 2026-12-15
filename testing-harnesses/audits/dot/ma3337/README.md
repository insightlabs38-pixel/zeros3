# MA3337: Preserve the earliest payable loose cohort through the idle gate

The clean patch changes deadline selection and handoff only.
It preserves every packing/retirement condition, journal ordering,
and the ordinary periodic idle recheck. The reported earliest
loose deadline is merged with the temporary-file deadline in
the new quiet snapshot. Existing segment wake checks stay intact.

The real nine-file fixture exercised the actual quiet predicate,
packed and dropped exactly the eight paid older files, and
served identical bytes. Eight focused groups passed normal/race,
including authenticated records, deferrals, concurrent I/O,
the hot-copy rule and the existing segment idle gate.

Owner `cb73ae26516bdb211defa9fbf6a6aaee7f7b907b`.
[Forward](sealed-df103-loose-prefix-idle-deadline.patch) and
[inverse](reverse-df103-loose-prefix-idle-deadline.patch) are exact,
with both Linux build checks. Do not stack producer stamps.

[Normal](raw/focus.log) · [Race](raw/race.log) · [Builds](raw/build-artifacts.txt)

Stamped engine: `8d4ddb9b1b9f5415ed97b46981e8fd6ca427284d`.
