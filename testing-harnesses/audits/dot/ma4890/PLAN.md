# MA4890: many small items inside a wide native envelope

Independent negative control: aggregate response above the wide cutoff
only because it contains hundreds of small descriptors. Compare packed
known-length buffered controls with direct envelope streaming and one
32 KiB write coalescer, keeping every item, status and body byte exact.
Guard checks prove which path is taken, and report actual outer Write
calls separately from process allocation, CPU and wall. Below-threshold
response stays buffered in every arm. Include escaped metadata, many
distinct small keys and missing statuses, and retain stock near-limit
and read-side behavior. No production patch or change to negotiation.
