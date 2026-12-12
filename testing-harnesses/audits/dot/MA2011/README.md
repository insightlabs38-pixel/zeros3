# MA2011: combined remote read-index patches, DF79 only

Combines MA1998 exact constant-time recency, MA2007 verified
header reuse and MA2009 compact parsed projection with a single
producer source stamp. No wire or pack format change. Do not
stack these separately stamped DF79 patches or apply this file
blindly to a newer branch.

Twelve focused and eleven race tests passed, including raw and
blocked signed range reads, cited native dictionaries, restart
and ordinary bundle retention. Both Linux builds passed and the
original producer sums stayed exact. Engine Git blob: `669704156ca508e68a10241f6dab58936b051e99`.
[MA2010](../MA2010/) measures the clean projection's phase-only
memory and allocation improvement. Requalification on integrated
DF80/DF81 is separate.
