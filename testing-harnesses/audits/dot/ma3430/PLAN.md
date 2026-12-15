# MA3430: qualify the owned first roster with multi-segment state
Trial MA3423 measured a small but stable full-reopen memory win. Apply
only the first nonempty owned roster transfer, with normal growth for
later segments. Validate independently generated real two-segment
frames, a duplicate unit in a separate valid segment, and a zero-unit
segment. Keep exact map/order/duplicate/error handling, signed reads,
live shared reader tests, recovery, producer stamp and both builds.
