package akinet

import (
	"testing"

	"github.com/google/gopacket/reassembly"
)

type testFactory struct {
	decision     AcceptDecision
	discardFront uint
}

func (testFactory) Name() string {
	return "testFactory"
}

func (f testFactory) Accepts(*ParseBuffer, bool) (AcceptDecision, uint) {
	return f.decision, f.discardFront
}

func (f testFactory) CreateParser(_ TCPBidiID, _, _ reassembly.Sequence) TCPParser {
	return nil
}

func TestTCPParserFactorySelector(t *testing.T) {
	testInput := []byte("hello I'm test input")
	testInputLen := uint(len(testInput))

	testCases := []struct {
		name                 string
		facts                []TCPParserFactory
		expectedDecision     AcceptDecision
		expectedDiscardFront uint
	}{
		{
			name:                 "no factories",
			facts:                []TCPParserFactory{},
			expectedDecision:     Reject,
			expectedDiscardFront: testInputLen,
		},
		{
			name: "Accept",
			facts: []TCPParserFactory{
				testFactory{Accept, 6},
				testFactory{NeedMoreData, 1},
				testFactory{Reject, testInputLen},
			},
			expectedDecision:     Accept,
			expectedDiscardFront: 6,
		},
		{
			name: "single NeedMoreData",
			facts: []TCPParserFactory{
				testFactory{Reject, testInputLen},
				testFactory{NeedMoreData, 1},
				testFactory{Reject, testInputLen},
			},
			expectedDecision:     NeedMoreData,
			expectedDiscardFront: 1,
		},
		{
			name: "multiple NeedMoreData take min discard",
			facts: []TCPParserFactory{
				testFactory{Reject, testInputLen},
				testFactory{NeedMoreData, 10},
				testFactory{NeedMoreData, 1},
				testFactory{Reject, testInputLen},
			},
			expectedDecision:     NeedMoreData,
			expectedDiscardFront: 1,
		},
		{
			name: "reject return len of input",
			facts: []TCPParserFactory{
				testFactory{Reject, 0},
				testFactory{Reject, 0},
				testFactory{Reject, 0},
			},
			expectedDecision:     Reject,
			expectedDiscardFront: testInputLen,
		},
	}

	for _, c := range testCases {
		s := TCPParserFactorySelector(c.facts)
		input := NewParseBuffer(testInput)
		_, d := s.Select(&input, true)
		if c.expectedDecision != d {
			t.Errorf("[%s] expected decision %d, got %d", c.name, c.expectedDecision, d)
		}
		if df := input.Pos(); c.expectedDiscardFront != df {
			t.Errorf("[%s] expected discard front %d, got %d", c.name, c.expectedDiscardFront, df)
		}
	}
}
