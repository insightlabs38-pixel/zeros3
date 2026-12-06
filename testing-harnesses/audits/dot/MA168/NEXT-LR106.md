# LR106 next: native durability flushes versus append/cursor overhead

Measure existing root, multipart and mixed write lanes at several caller
counts. Instrument real journal sync and acknowledgement watermark work,
without changing when the record becomes durable. Add separate controlled
delays for each flush stage and document the distinction from hardware.
Review recent primary group-commit research and model only plausible batch
opportunities. No default writer, format, or durability change.
