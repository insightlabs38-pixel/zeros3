# Reuse frame scratch after a negative streaming-only result
MA3616 emitted identical frame bytes but allocation and
heap-at-write barely moved while it allocated a fresh
payload and entries per frame. Separate output-byte reuse
from JSON row-slice reuse, with a synchronous consumer
contract and caps on retained scratch. Measure the original
accumulate arm twice, fresh streaming, output reuse and
full reuse. Validate output/frame-boundary/hash/error
order with the stock writer. Do not change Apply yet.
