package ir_hash

import (
	"bytes"
	"errors"
	"math"
	"slices"
	"strconv"

	"github.com/OneOfOne/xxhash"
)

// All Hash_* functions (and the generated Hash* functions) write their result
// into buf[:0], reusing its storage when it has enough capacity, and return
// it. The result is only valid until buf is reused; pass nil to get a freshly
// allocated result.

// Precomputed hashes of small integer values, used for keys of elements
// within structs.
var intHashes [20][]byte = [20][]byte{}

var errNormalizeFloat = errors.New("could not normalize float")

func init() {
	for i := range intHashes {
		intHashes[i] = Hash_Int64(int64(i), nil)
	}
}

func Hash_Int64(i int64, buf []byte) []byte {
	hf := xxhash.New64()
	var digits [24]byte
	digits[0] = byte('i')
	hf.Write(strconv.AppendInt(digits[:1], i, 10))
	return hf.Sum(buf[:0])
}

func Hash_Uint64(i uint64, buf []byte) []byte {
	hf := xxhash.New64()
	var digits [24]byte
	digits[0] = byte('i')
	hf.Write(strconv.AppendUint(digits[:1], i, 10))
	return hf.Sum(buf[:0])
}

func Hash_Int32(i int32, buf []byte) []byte {
	hf := xxhash.New64()
	var digits [24]byte
	digits[0] = byte('i')
	hf.Write(strconv.AppendInt(digits[:1], int64(i), 10))
	return hf.Sum(buf[:0])
}

func Hash_Uint32(i uint32, buf []byte) []byte {
	hf := xxhash.New64()
	var digits [24]byte
	digits[0] = byte('i')
	hf.Write(strconv.AppendUint(digits[:1], uint64(i), 10))
	return hf.Sum(buf[:0])
}

// Values up to this length are hashed with a single Write of the type tag
// and value, copied into a stack buffer; longer values fall back to two
// Writes rather than allocating.
const singleWriteMaxLen = 63

func Hash_Unicode(s string, buf []byte) []byte {
	hf := xxhash.New64()
	if len(s) <= singleWriteMaxLen {
		var tmp [singleWriteMaxLen + 1]byte
		tmp[0] = byte('u')
		hf.Write(append(tmp[:1], s...))
	} else {
		hf.Write([]byte(`u`))
		hf.Write([]byte(s))
	}
	return hf.Sum(buf[:0])
}

func Hash_Bool(b bool, buf []byte) []byte {
	hf := xxhash.New64()
	if b {
		hf.Write([]byte(`b1`))
	} else {
		hf.Write([]byte(`b0`))
	}
	return hf.Sum(buf[:0])
}

func Hash_Bytes(b []byte, buf []byte) []byte {
	hf := xxhash.New64()
	if len(b) <= singleWriteMaxLen {
		var tmp [singleWriteMaxLen + 1]byte
		tmp[0] = byte('r')
		hf.Write(append(tmp[:1], b...))
	} else {
		hf.Write([]byte(`r`))
		hf.Write(b)
	}
	return hf.Sum(buf[:0])
}

// Hashes of a map entry. These are arrays rather than slices so that they do
// not alias the buf they were computed in.
type KeyValuePair struct {
	KeyHash   [8]byte
	ValueHash [8]byte
}

func Hash_KeyValues(pairs []KeyValuePair, buf []byte) []byte {
	hf := xxhash.New64()
	hf.Write([]byte(`d`))
	slices.SortFunc(pairs, func(x, y KeyValuePair) int {
		return bytes.Compare(x.KeyHash[:], y.KeyHash[:])
	})
	var kv [16]byte
	for _, p := range pairs {
		copy(kv[:8], p.KeyHash[:])
		copy(kv[8:], p.ValueHash[:])
		hf.Write(kv[:])
	}
	return hf.Sum(buf[:0])
}

func Hash_Float32(v float32, buf []byte) []byte {
	return Hash_Float64(float64(v), buf)
}

func Hash_Float64(f float64, buf []byte) []byte {
	hf := xxhash.New64()
	switch {
	case math.IsInf(f, 1):
		hf.Write([]byte("fInfinity"))
	case math.IsInf(f, -1):
		hf.Write([]byte("f-Infinity"))
	case math.IsNaN(f):
		hf.Write([]byte("fNaN"))
	default:
		// Big enough for the normalized form of any float64: sign, exponent,
		// colon and up to 53 mantissa digits.
		var tmp [72]byte
		tmp[0] = byte('f')
		normalizedFloat, _ := floatNormalize(tmp[:1], f)
		hf.Write(normalizedFloat)
	}
	return hf.Sum(buf[:0])
}

// This function copied directly from normalization.go in objecthash-proto
// and modified to avoid string concatenations and to append to dst.
//
// # Copyright 2017 The ObjectHash-Proto Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
func floatNormalize(dst []byte, originalFloat float64) ([]byte, error) {
	// Special case 0
	// Note that if we allowed f to end up > .5 or == 0, we'd get the same thing.
	if originalFloat == 0 {
		return append(dst, "+0:"...), nil
	}

	start := len(dst)
	s := dst

	// Sign
	f := originalFloat
	if f < 0 {
		s = append(s, '-')
		f = -f
	} else {
		s = append(s, '+')
	}
	// Exponent
	e := 0
	for f > 1 {
		f /= 2
		e++
	}
	for f <= .5 {
		f *= 2
		e--
	}
	s = append(strconv.AppendInt(s, int64(e), 10), byte(':'))
	// Mantissa
	if f > 1 || f <= .5 {
		return nil, errNormalizeFloat
	}
	for f != 0 {
		if f >= 1 {
			s = append(s, '1')
			f--
		} else {
			s = append(s, '0')
		}
		if f >= 1 {
			return nil, errNormalizeFloat
		}
		if len(s)-start >= 1000 {
			return nil, errNormalizeFloat
		}
		f *= 2
	}
	return s, nil
}
