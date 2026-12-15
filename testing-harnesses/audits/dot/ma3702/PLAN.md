# MA3702: qualify the no-singleton prefetch roster

MA3676 shows that collecting the existing cache-eligible
ordinals before touching payload avoids a redundant read
and buffer when only one LZRC frame is available. It does
not eliminate the verified read used later for execution.
Keep the existing cap of eight, order, cache checks and
multi-frame decoder. Test real verified frame sets including
one already decoded, real published authority bodies through
signed ranges and whole reads, normal/race, producer stamp
and both Linux targets.
