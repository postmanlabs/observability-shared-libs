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

func (f testFactory) Accepts(*ParseBuffer) (AcceptDecision, uint) {
	return f.decision, f.discardFront
}

func (f testFactory) CreateParser(_ TCPBidiID, _, _ reassembly.Sequence) TCPParser {
	return nil
}

func TestTCPParserFactorySelector(t *testing.T) {
	testInput := []byte("hello I'm test input")
	testInputLen := uint(len(testInput))

	acceptor := testFactory{Accept, 6}

	testCases := []struct {
		name                 string
		facts                []TCPParserFactory
		expectedFactory      TCPParserFactory
		expectedDiscardFront uint
	}{
		{
			name:                 "no factories",
			facts:                []TCPParserFactory{},
			expectedFactory:      nil,
			expectedDiscardFront: testInputLen,
		},
		{
			name: "Accept",
			facts: []TCPParserFactory{
				acceptor,
				testFactory{NeedMoreData, 1},
				testFactory{NeedMoreData, testInputLen},
			},
			expectedFactory:      acceptor,
			expectedDiscardFront: 6,
		},
		{
			name: "Accept after NeedMoreData",
			facts: []TCPParserFactory{
				testFactory{NeedMoreData, 1},
				acceptor,
			},
			expectedFactory:      acceptor,
			expectedDiscardFront: 6,
		},
		{
			name: "single partial discard",
			facts: []TCPParserFactory{
				testFactory{NeedMoreData, testInputLen},
				testFactory{NeedMoreData, 1},
				testFactory{NeedMoreData, testInputLen},
			},
			expectedFactory:      nil,
			expectedDiscardFront: 1,
		},
		{
			name: "multiple NeedMoreData take min discard",
			facts: []TCPParserFactory{
				testFactory{NeedMoreData, testInputLen},
				testFactory{NeedMoreData, 10},
				testFactory{NeedMoreData, 1},
				testFactory{NeedMoreData, testInputLen},
			},
			expectedFactory:      nil,
			expectedDiscardFront: 1,
		},
		{
			name: "all discard everything",
			facts: []TCPParserFactory{
				testFactory{NeedMoreData, testInputLen},
				testFactory{NeedMoreData, testInputLen},
				testFactory{NeedMoreData, testInputLen},
			},
			expectedFactory:      nil,
			expectedDiscardFront: testInputLen,
		},
		{
			name: "nothing discarded",
			facts: []TCPParserFactory{
				testFactory{NeedMoreData, testInputLen},
				testFactory{NeedMoreData, 0},
			},
			expectedFactory:      nil,
			expectedDiscardFront: 0,
		},
	}

	for _, c := range testCases {
		s := TCPParserFactorySelector(c.facts)
		input := NewParseBuffer(testInput)
		f := s.Select(&input)
		if c.expectedFactory != f {
			t.Errorf("[%s] expected factory %v, got %v", c.name, c.expectedFactory, f)
		}
		if df := input.Pos(); c.expectedDiscardFront != df {
			t.Errorf("[%s] expected discard front %d, got %d", c.name, c.expectedDiscardFront, df)
		}
	}
}
