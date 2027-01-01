package main

func cutF3285338(q []float64, e []byte, most float64) float64 {
	var a [8]float64
	for {
		s0, s1, s2, s3, s4, s5, s6, s7 := a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7]
		for n := 0; n < 8 && len(q) >= 8 && len(e) >= 32; n += 8 {
			p, r := (*[8]float64)(q), (*[32]byte)(e)
			d0, d1, d2, d3 := p[0]-vecLoad32(r[0:4]), p[1]-vecLoad32(r[4:8]), p[2]-vecLoad32(r[8:12]), p[3]-vecLoad32(r[12:16])
			s0, s1, s2, s3 = s0+float64(d0*d0), s1+float64(d1*d1), s2+float64(d2*d2), s3+float64(d3*d3)
			d0, d1, d2, d3 = p[4]-vecLoad32(r[16:20]), p[5]-vecLoad32(r[20:24]), p[6]-vecLoad32(r[24:28]), p[7]-vecLoad32(r[28:32])
			s4, s5, s6, s7 = s4+float64(d0*d0), s5+float64(d1*d1), s6+float64(d2*d2), s7+float64(d3*d3)
			q, e = q[8:], e[32:]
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
		d := x - vecLoad32(e[4*i:])
		a[i] += float64(d * d)
	}
	return vecSum(&a)
}

func cutF32165338(q []float64, e []byte, most float64) float64 {
	var a [8]float64
	for {
		s0, s1, s2, s3, s4, s5, s6, s7 := a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7]
		for n := 0; n < 16 && len(q) >= 8 && len(e) >= 32; n += 8 {
			p, r := (*[8]float64)(q), (*[32]byte)(e)
			d0, d1, d2, d3 := p[0]-vecLoad32(r[0:4]), p[1]-vecLoad32(r[4:8]), p[2]-vecLoad32(r[8:12]), p[3]-vecLoad32(r[12:16])
			s0, s1, s2, s3 = s0+float64(d0*d0), s1+float64(d1*d1), s2+float64(d2*d2), s3+float64(d3*d3)
			d0, d1, d2, d3 = p[4]-vecLoad32(r[16:20]), p[5]-vecLoad32(r[20:24]), p[6]-vecLoad32(r[24:28]), p[7]-vecLoad32(r[28:32])
			s4, s5, s6, s7 = s4+float64(d0*d0), s5+float64(d1*d1), s6+float64(d2*d2), s7+float64(d3*d3)
			q, e = q[8:], e[32:]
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
		d := x - vecLoad32(e[4*i:])
		a[i] += float64(d * d)
	}
	return vecSum(&a)
}

func cutF32645338(q []float64, e []byte, most float64) float64 {
	var a [8]float64
	for {
		s0, s1, s2, s3, s4, s5, s6, s7 := a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7]
		for n := 0; n < 64 && len(q) >= 8 && len(e) >= 32; n += 8 {
			p, r := (*[8]float64)(q), (*[32]byte)(e)
			d0, d1, d2, d3 := p[0]-vecLoad32(r[0:4]), p[1]-vecLoad32(r[4:8]), p[2]-vecLoad32(r[8:12]), p[3]-vecLoad32(r[12:16])
			s0, s1, s2, s3 = s0+float64(d0*d0), s1+float64(d1*d1), s2+float64(d2*d2), s3+float64(d3*d3)
			d0, d1, d2, d3 = p[4]-vecLoad32(r[16:20]), p[5]-vecLoad32(r[20:24]), p[6]-vecLoad32(r[24:28]), p[7]-vecLoad32(r[28:32])
			s4, s5, s6, s7 = s4+float64(d0*d0), s5+float64(d1*d1), s6+float64(d2*d2), s7+float64(d3*d3)
			q, e = q[8:], e[32:]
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
		d := x - vecLoad32(e[4*i:])
		a[i] += float64(d * d)
	}
	return vecSum(&a)
}

func cutF321285338(q []float64, e []byte, most float64) float64 {
	var a [8]float64
	for {
		s0, s1, s2, s3, s4, s5, s6, s7 := a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7]
		for n := 0; n < 128 && len(q) >= 8 && len(e) >= 32; n += 8 {
			p, r := (*[8]float64)(q), (*[32]byte)(e)
			d0, d1, d2, d3 := p[0]-vecLoad32(r[0:4]), p[1]-vecLoad32(r[4:8]), p[2]-vecLoad32(r[8:12]), p[3]-vecLoad32(r[12:16])
			s0, s1, s2, s3 = s0+float64(d0*d0), s1+float64(d1*d1), s2+float64(d2*d2), s3+float64(d3*d3)
			d0, d1, d2, d3 = p[4]-vecLoad32(r[16:20]), p[5]-vecLoad32(r[20:24]), p[6]-vecLoad32(r[24:28]), p[7]-vecLoad32(r[28:32])
			s4, s5, s6, s7 = s4+float64(d0*d0), s5+float64(d1*d1), s6+float64(d2*d2), s7+float64(d3*d3)
			q, e = q[8:], e[32:]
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
		d := x - vecLoad32(e[4*i:])
		a[i] += float64(d * d)
	}
	return vecSum(&a)
}

func cutU885338(q []float64, e []byte, most float64) float64 {
	var a [8]float64
	t := &vecU8Floats
	for {
		s0, s1, s2, s3, s4, s5, s6, s7 := a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7]
		for n := 0; n < 8 && len(q) >= 8 && len(e) >= 8; n += 8 {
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

func cutU8165338(q []float64, e []byte, most float64) float64 {
	var a [8]float64
	t := &vecU8Floats
	for {
		s0, s1, s2, s3, s4, s5, s6, s7 := a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7]
		for n := 0; n < 16 && len(q) >= 8 && len(e) >= 8; n += 8 {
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

func cutU8645338(q []float64, e []byte, most float64) float64 {
	var a [8]float64
	t := &vecU8Floats
	for {
		s0, s1, s2, s3, s4, s5, s6, s7 := a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7]
		for n := 0; n < 64 && len(q) >= 8 && len(e) >= 8; n += 8 {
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

func cutU81285338(q []float64, e []byte, most float64) float64 {
	var a [8]float64
	t := &vecU8Floats
	for {
		s0, s1, s2, s3, s4, s5, s6, s7 := a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7]
		for n := 0; n < 128 && len(q) >= 8 && len(e) >= 8; n += 8 {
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

func cutInt85338(q []int32, e []byte, most int64) (sum int64) {
	for len(q) >= 8 && len(e) >= 8 {
		var s0, s1, s2, s3 int32
		for n := 0; n < 8; n += 8 {
			p, r := (*[8]int32)(q[n:]), (*[8]byte)(e[n:])
			d0, d1, d2, d3 := p[0]-int32(r[0]), p[1]-int32(r[1]), p[2]-int32(r[2]), p[3]-int32(r[3])
			s0, s1, s2, s3 = s0+d0*d0, s1+d1*d1, s2+d2*d2, s3+d3*d3
			d0, d1, d2, d3 = p[4]-int32(r[4]), p[5]-int32(r[5]), p[6]-int32(r[6]), p[7]-int32(r[7])
			s0, s1, s2, s3 = s0+d0*d0, s1+d1*d1, s2+d2*d2, s3+d3*d3
		}
		if sum += int64(s0 + s1 + s2 + s3); sum > most {
			return sum
		}
		q, e = q[8:], e[8:]
	}
	for i, x := range q {
		d := x - int32(e[i])
		sum += int64(d * d)
	}
	return sum
}

func cutInt165338(q []int32, e []byte, most int64) (sum int64) {
	for len(q) >= 16 && len(e) >= 16 {
		var s0, s1, s2, s3 int32
		for n := 0; n < 16; n += 8 {
			p, r := (*[8]int32)(q[n:]), (*[8]byte)(e[n:])
			d0, d1, d2, d3 := p[0]-int32(r[0]), p[1]-int32(r[1]), p[2]-int32(r[2]), p[3]-int32(r[3])
			s0, s1, s2, s3 = s0+d0*d0, s1+d1*d1, s2+d2*d2, s3+d3*d3
			d0, d1, d2, d3 = p[4]-int32(r[4]), p[5]-int32(r[5]), p[6]-int32(r[6]), p[7]-int32(r[7])
			s0, s1, s2, s3 = s0+d0*d0, s1+d1*d1, s2+d2*d2, s3+d3*d3
		}
		if sum += int64(s0 + s1 + s2 + s3); sum > most {
			return sum
		}
		q, e = q[16:], e[16:]
	}
	for i, x := range q {
		d := x - int32(e[i])
		sum += int64(d * d)
	}
	return sum
}

func cutInt645338(q []int32, e []byte, most int64) (sum int64) {
	for len(q) >= 64 && len(e) >= 64 {
		var s0, s1, s2, s3 int32
		for n := 0; n < 64; n += 8 {
			p, r := (*[8]int32)(q[n:]), (*[8]byte)(e[n:])
			d0, d1, d2, d3 := p[0]-int32(r[0]), p[1]-int32(r[1]), p[2]-int32(r[2]), p[3]-int32(r[3])
			s0, s1, s2, s3 = s0+d0*d0, s1+d1*d1, s2+d2*d2, s3+d3*d3
			d0, d1, d2, d3 = p[4]-int32(r[4]), p[5]-int32(r[5]), p[6]-int32(r[6]), p[7]-int32(r[7])
			s0, s1, s2, s3 = s0+d0*d0, s1+d1*d1, s2+d2*d2, s3+d3*d3
		}
		if sum += int64(s0 + s1 + s2 + s3); sum > most {
			return sum
		}
		q, e = q[64:], e[64:]
	}
	for i, x := range q {
		d := x - int32(e[i])
		sum += int64(d * d)
	}
	return sum
}

func cutInt1285338(q []int32, e []byte, most int64) (sum int64) {
	for len(q) >= 128 && len(e) >= 128 {
		var s0, s1, s2, s3 int32
		for n := 0; n < 128; n += 8 {
			p, r := (*[8]int32)(q[n:]), (*[8]byte)(e[n:])
			d0, d1, d2, d3 := p[0]-int32(r[0]), p[1]-int32(r[1]), p[2]-int32(r[2]), p[3]-int32(r[3])
			s0, s1, s2, s3 = s0+d0*d0, s1+d1*d1, s2+d2*d2, s3+d3*d3
			d0, d1, d2, d3 = p[4]-int32(r[4]), p[5]-int32(r[5]), p[6]-int32(r[6]), p[7]-int32(r[7])
			s0, s1, s2, s3 = s0+d0*d0, s1+d1*d1, s2+d2*d2, s3+d3*d3
		}
		if sum += int64(s0 + s1 + s2 + s3); sum > most {
			return sum
		}
		q, e = q[128:], e[128:]
	}
	for i, x := range q {
		d := x - int32(e[i])
		sum += int64(d * d)
	}
	return sum
}
