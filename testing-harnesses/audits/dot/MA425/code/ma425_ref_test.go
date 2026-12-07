package main

import "encoding/binary"

func ma425Old(program []byte, size, baseSize int, load func(int, int) ([]byte, error)) ([]byte, error) {
	if len(program) == 0 || size < 1 || size > bitPatchFrameSize || baseSize < 0 || baseSize > bitPatchMaxObject {
		return nil, errBitPatch
	}
	if program[0] == 0 && len(program) == size+1 {
		return program[1:], nil
	}
	if program[0] != 1 && program[0] != 2 {
		return nil, errBitPatch
	}
	relative := program[0] == 2
	var previousSourceEnd, previousOutputEnd int64
	out := make([]byte, 0, size)
	program = program[1:]
	for operations := 0; len(out) < size; operations++ {
		if operations >= bitPatchFrameSize/4 {
			return nil, errBitPatch
		}
		val, n := binary.Uvarint(program)
		if n <= 0 || val>>1 == 0 || val>>1 > uint64(size-len(out)) {
			return nil, errBitPatch
		}
		length := int(val >> 1)
		program = program[n:]
		if val&1 == 0 {
			if length > len(program) {
				return nil, errBitPatch
			}
			out = append(out, program[:length]...)
			program = program[length:]
			continue
		}
		var bit int64
		if relative {
			var delta int64
			delta, n = binary.Varint(program)
			if delta < -int64(bitPatchMaxObject+bitPatchFrameSize)*8 || delta > int64(bitPatchMaxObject)*8 {
				return nil, errBitPatch
			}
			bit = previousSourceEnd + int64(len(out))*8 - previousOutputEnd*8 + delta
		} else {
			var absolute uint64
			absolute, n = binary.Uvarint(program)
			if absolute > uint64(baseSize)*8 {
				return nil, errBitPatch
			}
			bit = int64(absolute)
		}
		if n <= 0 || bit < 0 || bit > int64(baseSize)*8 || int64(length)*8 > int64(baseSize)*8-bit || load == nil {
			return nil, errBitPatch
		}
		program = program[n:]
		previousSourceEnd, previousOutputEnd = bit+int64(length)*8, int64(len(out)+length)
		shift := uint(bit % 8)
		extra := int((shift + 7) / 8)
		source, err := load(int(bit/8), length+extra)
		if err != nil {
			return nil, err
		}
		if len(source) != length+extra {
			return nil, errBitPatch
		}
		if shift == 0 {
			out = append(out, source...)
			continue
		}
		for i := range length {
			out = append(out, source[i]>>shift|source[i+1]<<(8-shift))
		}
	}
	if len(program) != 0 {
		return nil, errBitPatch
	}
	return out, nil
}
