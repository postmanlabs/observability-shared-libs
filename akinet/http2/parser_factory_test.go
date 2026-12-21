package http2

import (
	"testing"

	"github.com/akitasoftware/akita-libs/akinet"
)

// TODO: the nice "segment" utility from http/1 tests is not exported,
// so we have more manual splitting in place here.

func TestHTTP2Preface(t *testing.T) {
	testCases := []struct {
		Name             string
		VerbatimInput    [][]byte
		expectedDecision akinet.AcceptDecision
		expectedDF       int64
	}{
		{
			"whole at start",
			[][]byte{connectionPreface},
			akinet.Accept,
			0,
		},
		{
			"split in two",
			[][]byte{connectionPreface[0:8], connectionPreface[8:]},
			akinet.Accept,
			0,
		},
		{
			"junk before preface",
			[][]byte{[]byte("abcdef"), connectionPreface[0:8], connectionPreface[8:]},
			akinet.Accept,
			6,
		},
		{
			"junk before preface 2",
			[][]byte{[]byte("abcdefP"), connectionPreface[1:8], connectionPreface[8:]},
			akinet.Accept,
			6,
		},
		{
			// The "P" in "HTTP/1.1" could start a preface, so it is kept.
			"http/1.1 code",
			[][]byte{[]byte("GET /bulk/this/out/some/so/its/long HTTP/1.1\r\n")},
			akinet.NeedMoreData,
			39,
		},
		{
			"junk only",
			[][]byte{[]byte("abcdefghijklmnopqrstuvwxyz0123")},
			akinet.NeedMoreData,
			30,
		},
		{
			"short junk",
			[][]byte{[]byte("abcdef")},
			akinet.NeedMoreData,
			0,
		},
	}

	fact := NewHTTP2PrefaceParserFactory()

	for _, tc := range testCases {
		var decision akinet.AcceptDecision
		var input []byte
		var totalLen int64
		for _, b := range tc.VerbatimInput {
			totalLen += int64(len(b))
			input = append(input, b...)

			buf := akinet.NewParseBuffer(input)
			d, df := fact.Accepts(&buf)
			decision = d
			input = input[df:]
		}

		discardFront := totalLen - int64(len(input))
		if tc.expectedDecision != decision {
			t.Errorf("[%s] expected decision %s, got %s", tc.Name, tc.expectedDecision, decision)
		}
		if tc.expectedDF != discardFront {
			t.Errorf("[%s] expected discard front %d, got %d", tc.Name, tc.expectedDF, discardFront)
		}
	}
}

// The sink reports the connection preface once, whether it is given input or
// aborted first.
func TestHTTP2SinkAbort(t *testing.T) {
	f := NewHTTP2PrefaceParserFactory()

	p := f.CreateParser(akinet.TCPBidiID{}, 0, 0)
	if result := p.Abort(); result == nil || result != (akinet.HTTP2ConnectionPreface{}) {
		t.Errorf("first Abort = %v, want connection preface", result)
	}
	if result := p.Abort(); result != nil {
		t.Errorf("second Abort = %v, want (nil, nil)", result)
	}

	p = f.CreateParser(akinet.TCPBidiID{}, 0, 0)
	input := akinet.NewParseBuffer([]byte("frames"))
	if result, err := p.Parse(&input, false); err != nil || result != (akinet.HTTP2ConnectionPreface{}) {
		t.Errorf("Parse = (%v, %v), want connection preface", result, err)
	}
	if result := p.Abort(); result != nil {
		t.Errorf("Abort after Parse = %v, want nil", result)
	}
}
