# MA2838: separate index layout from metadata window I/O

After MA2837 found smaller files but slower direct file probes,
counterbalance stock and raw40 with and without the same eight-slot
4 KiB index reader, under uniform and clustered ordinals. Keep payload
I/O and exact SHA checks in the timed path; complete row comparison is
preflight for both. Count index file calls separately. This is a warm
local-file model. It must not be interpreted as measured S3 transport,
signed serving, or a format recommendation.
