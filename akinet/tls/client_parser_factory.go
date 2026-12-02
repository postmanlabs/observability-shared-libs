package tls

import (
	"github.com/akitasoftware/akita-libs/akinet"
	"github.com/google/gopacket/reassembly"
)

// Returns a parser factory for the client half of a TLS connection.
func NewTLSClientParserFactory() akinet.TCPParserFactory {
	return &tlsClientParserFactory{}
}

type tlsClientParserFactory struct{}

func (*tlsClientParserFactory) Name() string {
	return "TLS 1.2/1.3 Client Parser Factory"
}

func (factory *tlsClientParserFactory) Accepts(input *akinet.ParseBuffer, isEnd bool) (decision akinet.AcceptDecision, discardFront uint) {
	decision, discardFront = factory.accepts(input.Bytes())

	if decision == akinet.NeedMoreData && isEnd {
		decision = akinet.Reject
		discardFront = input.Remaining()
	}

	return decision, discardFront
}

var clientHelloHandshakeBytes = []byte{
	// Record header (5 bytes)
	0x16,       // handshake record
	0x03, 0x01, // protocol version 3.1 (TLS 1.0)
	0x00, 0x00, // handshake payload size (ignored)

	// Handshake header (4 bytes)
	0x01,             // Client Hello
	0x00, 0x00, 0x00, // Client Hello payload size (ignored)

	// Client Version (2 bytes)
	0x03, 0x03, // protocol version 3.3 (TLS 1.2)
}

var clientHelloHandshakeMask = []byte{
	// Record header (5 bytes)
	0xff,       // handshake record
	0xff, 0xff, // protocol version
	0x00, 0x00, // handshake payload size (ignored)

	// Handshake header (4 bytes)
	0xff,             // Client Hello
	0x00, 0x00, 0x00, // Client Hello payload size (ignored)

	// Client Version (2 bytes)
	0xff, 0xff, // protocol version
}

func (*tlsClientParserFactory) accepts(input []byte) (decision akinet.AcceptDecision, discardFront uint) {
	if len(input) < minTLSClientHelloLength_bytes {
		return akinet.NeedMoreData, 0
	}

	// Accept if we match a "Client Hello" handshake message. Reject if we fail to
	// match.
	for idx, expectedByte := range clientHelloHandshakeBytes {
		if input[idx]&clientHelloHandshakeMask[idx] != expectedByte {
			return akinet.Reject, uint(len(input))
		}
	}

	return akinet.Accept, 0
}

func (factory *tlsClientParserFactory) CreateParser(id akinet.TCPBidiID, seq, ack reassembly.Sequence) akinet.TCPParser {
	return newTLSClientHelloParser(id)
}
