package tls

import (
	"crypto/x509"

	"github.com/akitasoftware/akita-libs/akid"
	"github.com/akitasoftware/akita-libs/akinet"
	"github.com/google/uuid"
	"github.com/pkg/errors"
)

func newTLSServerHelloParser(bidiID akinet.TCPBidiID) *tlsServerHelloParser {
	return &tlsServerHelloParser{
		connectionID: akid.NewConnectionID(uuid.UUID(bidiID)),
	}
}

type tlsServerHelloParser struct {
	connectionID akid.ConnectionID
}

var _ akinet.TCPParser = (*tlsServerHelloParser)(nil)

func (*tlsServerHelloParser) Name() string {
	return "TLS 1.2/1.3 Server-Hello Parser"
}

func (parser *tlsServerHelloParser) Parse(input *akinet.ParseBuffer, isEnd bool) (result akinet.ParsedNetworkContent, err error) {
	// Use a copy of the input buffer so that if it fails to parse, it can be thrown away and restarted on next try.
	tmpBuf := akinet.NewParseBuffer(input.Bytes())

	result, err = parser.parse(&tmpBuf)
	// It's an error if we're at the end and we don't yet have a result.
	if isEnd && result == nil && err == nil {
		// We never got the full TLS record. This is an error.
		err = errors.New("incomplete TLS record for Server Hello")
	}

	if err != nil {
		input.Advance(input.Remaining())
		return nil, err
	}

	if result == nil {
		return nil, nil
	}

	input.Advance(tmpBuf.Pos())
	return result, nil
}

// The parser keeps no state between calls to Parse, so the Server Hello is
// incomplete if it has not been returned yet.
func (*tlsServerHelloParser) Abort() akinet.ParsedNetworkContent {
	// We never got the full TLS record
	return nil
}

func (parser *tlsServerHelloParser) parse(input *akinet.ParseBuffer) (result akinet.ParsedNetworkContent, err error) {
	// Wait until we have at least the TLS record header.
	if input.Remaining() < tlsRecordHeaderLength_bytes {
		return nil, nil
	}

	// The last two bytes of the record header give the total length of the
	// handshake message that appears after the record header.
	input.Advance(tlsRecordHeaderLength_bytes - 2)

	// Wait until we have the full handshake record.
	// Isolate the handshake record, so that the Server Hello is not read past
	// the end of the record. This keeps `input` at the record boundary, even if
	// a length inside the Server Hello claims more bytes than the record holds.
	record, err := readEnvelope16(input)
	if err != nil {
		return nil, nil
	}

	if record.Remaining() < handshakeHeaderLength_bytes+serverVersionLength_bytes+serverRandomLength_bytes+1 {
		return nil, errors.New("malformed TLS handshake")
	}

	// Seek past some headers.
	record.Advance(handshakeHeaderLength_bytes + serverVersionLength_bytes + serverRandomLength_bytes)

	// Now at the session ID, which is a variable-length vector. Seek past this.
	if _, err := readVector8(record); err != nil {
		return nil, err
	}

	// Seek past more headers.
	if err := record.Advance(serverCiphersuiteLength_bytes + serverCompressionMethodLength_bytes); err != nil {
		return nil, err
	}

	// The first two bytes gives the length of the extensions in bytes.
	extensionsBuf, err := readEnvelope16(record)
	if err != nil {
		return nil, err
	}

	selectedVersion := akinet.TLS_v1_2
	selectedProtocol := (*string)(nil)
	dnsNames := ([]string)(nil)

	for extensionsBuf.Remaining() > 0 {
		extensionEnvelope, extensionType, err := readExtension(extensionsBuf)
		if err != nil {
			return nil, err
		}

		switch extensionType {
		case supportedVersionsTLSExtensionID:
			version, err := parser.parseSupportedVersionsExtension(extensionEnvelope)
			if err == nil {
				selectedVersion = version
			}

		case alpnTLSExtensionID:
			protocol, err := parser.parseALPNExtension(extensionEnvelope)
			if err == nil {
				selectedProtocol = &protocol
			}
		}
	}

	if selectedVersion == akinet.TLS_v1_2 {
		// We have TLS 1.2. There should be a second TLS record with a handshake
		// message containing the server's certificate. Get the certificate's CN and
		// SANs.

		// Wait until we have at least the header for the second TLS record.
		if input.Remaining() < tlsRecordHeaderLength_bytes {
			return nil, nil
		}

		// Expect the first three bytes to be as follows:
		//   0x16 - handshake record
		//   0x0303 - protocol version 3.3 (TLS 1.2)
		for idx, expectedByte := range []byte{0x16, 0x03, 0x03} {
			if input.Bytes()[idx] != expectedByte {
				return nil, errors.New("expected a TLS message containing the server's certificate, but found a malformed TLS record")
			}
		}
		input.Advance(3)

		handshakeMsgBuf, err := readEnvelope16(input)
		if err != nil {
			return nil, nil
		}

		// The first byte of the handshake message gives its type. Expect a
		// certificate handshake message (type 0x0b).
		messageType, err := checkedReadByte(handshakeMsgBuf)
		if err != nil {
			return nil, errors.New("expected a TLS certificate handshake message, but found a malformed handshake message")
		}
		if messageType != 0x0b {
			return nil, errors.Errorf("expected a TLS certificate handshake message (type 13) containing the server's certificate, but found a type %d handshake message", messageType)
		}

		// The next three bytes gives the length of the certificate message. Isolate
		// the certificate message in the reader.
		certMsg, err := readEnvelope24(handshakeMsgBuf)
		if err != nil {
			return nil, errors.New("expected a TLS message containing the server's certificate, but found a malformed certificate handshake message")
		}

		// The next three bytes gives the length of the certificate data that
		// follows. Isolate the certificate data in the reader.
		certList, err := readEnvelope24(certMsg)
		if err != nil {
			return nil, errors.New("expected a TLS message containing the server's certificate, but found a malformed certificate list")
		}

		// The first certificate is the one that was issued to the server, so we
		// only need to look at that.
		cert, err := readCertificate(certList)
		if err != nil {
			return nil, err
		}

		dnsNames = cert.DNSNames
	}

	hello := akinet.TLSServerHello{
		ConnectionID:     parser.connectionID,
		Version:          selectedVersion,
		SelectedProtocol: selectedProtocol,
		DNSNames:         dnsNames,
	}

	return hello, nil
}

// Extracts the server-selected TLS version from a buffer containing a TLS
// Supported Versions extension.
func (*tlsServerHelloParser) parseSupportedVersionsExtension(input *akinet.ParseBuffer) (selectedVersion akinet.TLSVersion, err error) {
	selected, err := checkedReadUint16(input)
	if err != nil {
		return "", errors.New("malformed Supported Versions extension")
	}

	if result, exists := tlsVersionMap[selected]; exists {
		return result, nil
	}

	return "", errors.Errorf("unknown TLS version selected: %d", selected)
}

// Extracts the server-selected application-layer protocol from a buffer
// containing a TLS ALPN extension.
func (*tlsServerHelloParser) parseALPNExtension(input *akinet.ParseBuffer) (string, error) {
	// The first two bytes give the length of the rest of the ALPN extension.
	// Isolate the rest of the extension in the reader.
	extEnvelope, err := readEnvelope16(input)
	if err != nil {
		return "", errors.New("malformed ALPN extension")
	}

	// The selected protocol is a vector with a one-byte length prefix.
	alpn, err := readVector8(extEnvelope)
	if err != nil {
		return "", errors.New("malformed ALPN extension")
	}
	return string(alpn), nil
}

func readCertificate(buf *akinet.ParseBuffer) (*x509.Certificate, error) {
	envelope, err := readEnvelope24(buf)
	if err != nil {
		return nil, errors.New("expected a TLS message containing the server's certificate, but found a malformed certificate handshake message")
	}

	var cert *x509.Certificate
	cert, err = x509.ParseCertificate(envelope.Bytes())
	if err != nil {
		return nil, errors.Wrap(err, "error parsing server certificate")
	}

	return cert, nil
}
