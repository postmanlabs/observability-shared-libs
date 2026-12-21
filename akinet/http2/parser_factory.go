package http2

import (
	"bytes"

	"github.com/akitasoftware/akita-libs/akinet"
	"github.com/google/gopacket/reassembly"
)

// This parser only recognizes HTTP/2 connection prefaces.
//
// The "client connection preface" is used with known HTTP/2
// servers, or after the negotiation with the 'Upgrade: h2c`
// header is completed.
func NewHTTP2PrefaceParserFactory() akinet.TCPParserFactory {
	return &http2PrefaceParserFactory{}
}

type http2PrefaceParserFactory struct {
}

func (http2PrefaceParserFactory) Name() string {
	return "HTTP/2 Connection Preface Parser Factory"
}

// 24 octets: "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"
var connectionPreface []byte = []byte{
	0x50, 0x52, 0x49, 0x20, 0x2a, 0x20, 0x48, 0x54,
	0x54, 0x50, 0x2f, 0x32, 0x2e, 0x30, 0x0d, 0x0a,
	0x0d, 0x0a, 0x53, 0x4d, 0x0d, 0x0a, 0x0d, 0x0a,
}

func (http2PrefaceParserFactory) Accepts(input *akinet.ParseBuffer) (decision akinet.AcceptDecision, discardFront uint) {
	buf := input.Bytes()
	if len(buf) < len(connectionPreface) {
		return akinet.NeedMoreData, 0
	}

	if start := bytes.Index(buf, connectionPreface); start >= 0 {
		return akinet.Accept, uint(start)
	}

	// If there is a partial match at the end of the stream, then we should
	// leave those bytes alone. Unfortunately, bytes.Index does not return
	// partial match locations, so here is a hack to avoid just returning
	// (NeedMoreData, 23) all the time. We'll just look for the first byte.
	nMinus1Suffix := len(buf) - len(connectionPreface) + 1
	if possible := bytes.IndexByte(buf[nMinus1Suffix:], connectionPreface[0]); possible >= 0 {
		return akinet.NeedMoreData, uint(nMinus1Suffix + possible)
	}
	return akinet.NeedMoreData, uint(len(buf))
}

// Once we've found a HTTP/2 connection preface, the rest of the connection
// can be assumed to be HTTP/2 (or, I suppose, an error.)  There is no way
// to downgrade, so we can throw away all subsequent data.
type http2Sink struct {
	firstInput bool
}

func (http2PrefaceParserFactory) CreateParser(id akinet.TCPBidiID, seq, ack reassembly.Sequence) akinet.TCPParser {
	return &http2Sink{
		firstInput: true,
	}
}

func (*http2Sink) Name() string {
	return "HTTP/2 sink"
}

func (s *http2Sink) Parse(input *akinet.ParseBuffer, isEnd bool) (result akinet.ParsedNetworkContent, err error) {
	input.Advance(input.Remaining())

	// Return one event at the start of the stream, so we can count it.
	if s.firstInput {
		s.firstInput = false
		return akinet.HTTP2ConnectionPreface{}, nil
	}

	// The interface documentation says we must return a non-nil result or an
	// error when isEnd is true. I am violating that by returning nil, but the
	// code in stream.go can handle that, I believe.
	return nil, nil
}

func (s *http2Sink) Abort() akinet.ParsedNetworkContent {
	// The connection preface was seen when this parser was created, so count it
	// even if no input was ever supplied.
	if s.firstInput {
		s.firstInput = false
		return akinet.HTTP2ConnectionPreface{}
	}

	// As in Parse, there is no result once the preface has been reported.
	return nil
}
