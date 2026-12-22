package ir_hash

import (
	"bytes"
	"math"
	"testing"

	"github.com/OneOfOne/xxhash"
)

// Computes the expected hash directly: xxhash64 of a type tag followed by the
// encoded value.
func referenceHash(tag string, value []byte) []byte {
	hf := xxhash.New64()
	hf.Write([]byte(tag))
	hf.Write(value)
	return hf.Sum(nil)
}

func TestHashIntegers(t *testing.T) {
	testCases := []struct {
		Name     string
		Got      []byte
		Expected string
	}{
		{"int64 zero", Hash_Int64(0, nil), "0"},
		{"int64 negative", Hash_Int64(-42, nil), "-42"},
		{"int64 max", Hash_Int64(math.MaxInt64, nil), "9223372036854775807"},
		{"int64 min", Hash_Int64(math.MinInt64, nil), "-9223372036854775808"},
		{"uint64 max", Hash_Uint64(math.MaxUint64, nil), "18446744073709551615"},
		{"int32 max", Hash_Int32(math.MaxInt32, nil), "2147483647"},
		{"int32 min", Hash_Int32(math.MinInt32, nil), "-2147483648"},
		{"uint32 max", Hash_Uint32(math.MaxUint32, nil), "4294967295"},
	}

	for _, tc := range testCases {
		expected := referenceHash("i", []byte(tc.Expected))
		if !bytes.Equal(tc.Got, expected) {
			t.Errorf("%s: got %x, expected %x", tc.Name, tc.Got, expected)
		}
	}
}

func TestHashIntegersAgreeAcrossWidths(t *testing.T) {
	expected := Hash_Int64(12345, nil)
	for name, got := range map[string][]byte{
		"uint64": Hash_Uint64(12345, nil),
		"int32":  Hash_Int32(12345, nil),
		"uint32": Hash_Uint32(12345, nil),
	} {
		if !bytes.Equal(got, expected) {
			t.Errorf("%s: got %x, expected %x", name, got, expected)
		}
	}
}

func TestIntHashes(t *testing.T) {
	for i := range intHashes {
		if expected := Hash_Int64(int64(i), nil); !bytes.Equal(intHashes[i], expected) {
			t.Errorf("intHashes[%d] = %x, expected %x", i, intHashes[i], expected)
		}
	}
}

func TestHashUnicode(t *testing.T) {
	for _, s := range []string{"", "hello", "héllo, 世界"} {
		expected := referenceHash("u", []byte(s))
		if got := Hash_Unicode(s, nil); !bytes.Equal(got, expected) {
			t.Errorf("%q: got %x, expected %x", s, got, expected)
		}
	}
}

func TestHashBool(t *testing.T) {
	if got, expected := Hash_Bool(true, nil), referenceHash("b", []byte("1")); !bytes.Equal(got, expected) {
		t.Errorf("true: got %x, expected %x", got, expected)
	}
	if got, expected := Hash_Bool(false, nil), referenceHash("b", []byte("0")); !bytes.Equal(got, expected) {
		t.Errorf("false: got %x, expected %x", got, expected)
	}
}

func TestHashBytes(t *testing.T) {
	for _, b := range [][]byte{nil, {}, {0x00, 0xff, 0x10}} {
		expected := referenceHash("r", b)
		if got := Hash_Bytes(b, nil); !bytes.Equal(got, expected) {
			t.Errorf("%x: got %x, expected %x", b, got, expected)
		}
	}
}

// The type tag should keep equal encodings of different types from colliding.
func TestHashTypeTagsDistinguishTypes(t *testing.T) {
	hashes := map[string][]byte{
		"unicode": Hash_Unicode("1", nil),
		"bytes":   Hash_Bytes([]byte("1"), nil),
		"int":     Hash_Int64(1, nil),
		"bool":    Hash_Bool(true, nil),
		"float":   Hash_Float64(1, nil),
	}
	for n1, h1 := range hashes {
		for n2, h2 := range hashes {
			if n1 < n2 && bytes.Equal(h1, h2) {
				t.Errorf("%s and %s hashes collide: %x", n1, n2, h1)
			}
		}
	}
}

func TestHashBufferReuse(t *testing.T) {
	expected := Hash_Unicode("hello", nil)
	if len(expected) != 8 {
		t.Fatalf("expected 8-byte hash, got %d bytes", len(expected))
	}

	// Existing contents of buf are discarded, and its storage is reused when
	// there is enough capacity.
	buf := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	got := Hash_Unicode("hello", buf)
	if !bytes.Equal(got, expected) {
		t.Errorf("got %x, expected %x", got, expected)
	}
	if &got[0] != &buf[0] {
		t.Errorf("result does not reuse buf storage")
	}

	// A buf without enough capacity still produces the right result.
	small := make([]byte, 0, 2)
	if got := Hash_Unicode("hello", small); !bytes.Equal(got, expected) {
		t.Errorf("small buf: got %x, expected %x", got, expected)
	}
}

func makeKeyValuePair(key string, value int64) KeyValuePair {
	var p KeyValuePair
	copy(p.KeyHash[:], Hash_Unicode(key, nil))
	copy(p.ValueHash[:], Hash_Int64(value, nil))
	return p
}

func TestHashKeyValues(t *testing.T) {
	a := makeKeyValuePair("a", 1)
	b := makeKeyValuePair("b", 2)
	c := makeKeyValuePair("c", 3)

	// Compute the expected hash from pairs in key hash order.
	sorted := []KeyValuePair{a, b, c}
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if bytes.Compare(sorted[j].KeyHash[:], sorted[i].KeyHash[:]) < 0 {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	var encoded []byte
	for _, p := range sorted {
		encoded = append(encoded, p.KeyHash[:]...)
		encoded = append(encoded, p.ValueHash[:]...)
	}
	expected := referenceHash("d", encoded)

	for _, pairs := range [][]KeyValuePair{
		{a, b, c},
		{c, b, a},
		{b, a, c},
	} {
		if got := Hash_KeyValues(pairs, nil); !bytes.Equal(got, expected) {
			t.Errorf("got %x, expected %x", got, expected)
		}
		// The input is sorted in place.
		for i := range pairs {
			if pairs[i] != sorted[i] {
				t.Errorf("pairs not sorted by key hash: %x", pairs)
				break
			}
		}
	}
}

func TestHashKeyValuesDistinguishesValues(t *testing.T) {
	h1 := Hash_KeyValues([]KeyValuePair{makeKeyValuePair("a", 1)}, nil)
	h2 := Hash_KeyValues([]KeyValuePair{makeKeyValuePair("a", 2)}, nil)
	if bytes.Equal(h1, h2) {
		t.Errorf("maps with different values hash the same: %x", h1)
	}
}

func TestHashKeyValuesEmpty(t *testing.T) {
	expected := referenceHash("d", nil)
	for _, pairs := range [][]KeyValuePair{nil, {}} {
		if got := Hash_KeyValues(pairs, nil); !bytes.Equal(got, expected) {
			t.Errorf("got %x, expected %x", got, expected)
		}
	}
}

func TestFloatNormalize(t *testing.T) {
	testCases := []struct {
		F        float64
		Expected string
	}{
		{0, "+0:"},
		{math.Copysign(0, -1), "+0:"},
		{1, "+0:1"},
		{-1, "-0:1"},
		{2, "+1:1"},
		{0.5, "+-1:1"},
		{0.75, "+0:011"},
		{3, "+2:011"},
		{-1.5, "-1:011"},
		{0.1, "+-3:01100110011001100110011001100110011001100110011001101"},
	}

	for _, tc := range testCases {
		var dst [72]byte
		got, err := floatNormalize(dst[:0], tc.F)
		if err != nil {
			t.Errorf("%v: unexpected error: %v", tc.F, err)
			continue
		}
		if string(got) != tc.Expected {
			t.Errorf("%v: got %q, expected %q", tc.F, got, tc.Expected)
		}
	}
}

func TestFloatNormalizeExtremes(t *testing.T) {
	for _, f := range []float64{
		math.MaxFloat64,
		-math.MaxFloat64,
		math.SmallestNonzeroFloat64,
		math.MaxFloat32,
		1.1e-100,
	} {
		var dst [72]byte
		if _, err := floatNormalize(dst[:0], f); err != nil {
			t.Errorf("%v: unexpected error: %v", f, err)
		}
	}
}

func TestHashFloat64(t *testing.T) {
	testCases := []struct {
		Name     string
		F        float64
		Expected string
	}{
		{"positive infinity", math.Inf(1), "Infinity"},
		{"negative infinity", math.Inf(-1), "-Infinity"},
		{"NaN", math.NaN(), "NaN"},
		{"zero", 0, "+0:"},
		{"negative zero", math.Copysign(0, -1), "+0:"},
		{"one", 1, "+0:1"},
		{"negative", -1.5, "-1:011"},
	}

	for _, tc := range testCases {
		expected := referenceHash("f", []byte(tc.Expected))
		if got := Hash_Float64(tc.F, nil); !bytes.Equal(got, expected) {
			t.Errorf("%s: got %x, expected %x", tc.Name, got, expected)
		}
	}
}

func TestHashFloat32(t *testing.T) {
	for _, f := range []float32{0, 1, -1.5, 3.25, 0.1, float32(math.Inf(1)), float32(math.NaN())} {
		expected := Hash_Float64(float64(f), nil)
		if got := Hash_Float32(f, nil); !bytes.Equal(got, expected) {
			t.Errorf("%v: got %x, expected %x", f, got, expected)
		}
	}
}

func BenchmarkHashBasicTypes(b *testing.B) {
	pairs := []KeyValuePair{
		makeKeyValuePair("c", 3),
		makeKeyValuePair("a", 1),
		makeKeyValuePair("b", 2),
	}
	raw := []byte{0x00, 0xff, 0x10, 0x20}
	var buf [8]byte

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Hash_Int64(-42, buf[:])
		Hash_Uint64(42, buf[:])
		Hash_Int32(-42, buf[:])
		Hash_Uint32(42, buf[:])
		Hash_Unicode("hello, world", buf[:])
		Hash_Bool(true, buf[:])
		Hash_Bytes(raw, buf[:])
		Hash_KeyValues(pairs, buf[:])
		Hash_Float32(3.25, buf[:])
		Hash_Float64(-1.1e-100, buf[:])
	}
}
