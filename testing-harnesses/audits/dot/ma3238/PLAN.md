# MA3238: Real loose-part reclamation with shared survivors

MA3231's full maintenance test preserved shared objects and younger
parts; the default 70 KiB inputs could live in packed storage, so
it made no reclaimed-byte claim. Pre-stage exact content chunks as
ordinary loose CAS, then use actual UploadPart to reference them.
Expire one real grouped J2 set and run maintenance. Check every
exclusive old digest is gone while distinct shared digests remain
byte-identical through both the ordinary object and a younger
same-key multipart session. Measure allocated blocks of the affected
fixture part paths, not physical drive trim or total store size.
