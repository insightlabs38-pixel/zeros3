package main

func stockU85350(q []float64, e []byte, most float64) float64 {
	var a [8]float64
	t := &vecU8Floats
	for {
		s0, s1, s2, s3, s4, s5, s6, s7 := a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7]
		for n := 0; n < vecLook && len(q) >= 8 && len(e) >= 8; n += 8 {
			p, r := (*[8]float64)(q), (*[8]byte)(e)
			d0, d1, d2, d3 := p[0]-t[r[0]], p[1]-t[r[1]], p[2]-t[r[2]], p[3]-t[r[3]]
			s0, s1, s2, s3 = s0+float64(d0*d0), s1+float64(d1*d1), s2+float64(d2*d2), s3+float64(d3*d3)
			d0, d1, d2, d3 = p[4]-t[r[4]], p[5]-t[r[5]], p[6]-t[r[6]], p[7]-t[r[7]]
			s4, s5, s6, s7 = s4+float64(d0*d0), s5+float64(d1*d1), s6+float64(d2*d2), s7+float64(d3*d3)
			q, e = q[8:], e[8:]
		}
		a = [8]float64{s0, s1, s2, s3, s4, s5, s6, s7}
		if len(q) < 8 {
			break
		}
		if d := vecSum(&a); d > most {
			return d
		}
	}
	for i, x := range q {
		d := x - t[e[i]]
		a[i] += float64(d * d)
	}
	return vecSum(&a)
}
