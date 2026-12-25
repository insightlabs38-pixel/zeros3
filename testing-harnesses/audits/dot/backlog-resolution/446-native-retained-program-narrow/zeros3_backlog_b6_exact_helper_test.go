package main

func b6Policy(p OptimizePolicy) OptimizePolicy {
	if p.Order == "" {
		p.Order = "oldest"
	}
	p.AllowDelta = true
	if p.Profile == "" {
		p.Profile = "archive"
	}
	return p
}
