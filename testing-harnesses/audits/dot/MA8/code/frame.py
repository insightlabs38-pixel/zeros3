from pathlib import Path
p=Path("zeros3.go")
s=p.read_text()
assert s.count("groupBuffer")==4
s=s.replace("groupBuffer","frameBuffer").replace("j.group != nil && cap(j.frameBuffer)","cap(j.frameBuffer)")
a="""		if cap(frames) <= 256<<10 {
			j.frameBuffer = frames[:0]
		}
	}
	if n, err := j.writeFrames(frames); err != nil {"""
b="""	}
	// The write consumes this scratch synchronously while j.mu is held.
	retain := 64 << 10
	if j.group != nil {
		retain = 256 << 10
	}
	if cap(frames) <= retain && cap(frames) >= cap(j.frameBuffer) {
		j.frameBuffer = frames[:0]
	}
	if n, err := j.writeFrames(frames); err != nil {"""
assert s.count(a)==1
p.write_text(s.replace(a,b))
