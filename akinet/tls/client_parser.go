package tls

import (
	"github.com/akitasoftware/akita-libs/akid"
	"github.com/akitasoftware/akita-libs/akinet"
	"github.com/google/uuid"
	"github.com/pkg/errors"
)

func newTLSClientHelloParser(bidiID akinet.TCPBidiID) *tlsClientHelloParser {
	return &tlsClientHelloParser{
		connectionID: akid.NewConnectionID(uuid.UUID(bidiID)),
	}
}

type tlsClientHelloParser struct {
	connectionID akid.ConnectionID
}

var _ akinet.TCPParser = (*tlsClientHelloParser)(nil)

func (*tlsClientHelloParser) Name() string {
	return "TLS 1.2/1.3 Client-Hello Parser"
}

func (parser *tlsClientHelloParser) Parse(input *akinet.ParseBuffer, isEnd bool) (result akinet.ParsedNetworkContent, err error) {
	// Use a copy of the input buffer so that if it fails to parse, it can be thrown away and restarted on next try.
	tmpBuf := akinet.NewParseBuffer(input.Bytes())

	result, err = parser.parse(&tmpBuf)
	// It's an error if we're at the end and we don't yet have a result.
	if isEnd && result == nil && err == nil {
		// We never got the full TLS record. This is an error.
		err = errors.New("incomplete TLS record for Client Hello")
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

// The parser keeps no state between calls to Parse, so the Client Hello is
// incomplete if it has not been returned yet.
func (*tlsClientHelloParser) Abort() akinet.ParsedNetworkContent {
	// We never got the full TLS record
	return nil
}

func (parser *tlsClientHelloParser) parse(input *akinet.ParseBuffer) (result akinet.ParsedNetworkContent, err error) {
	// Wait until we have at least the TLS record header.
	if input.Remaining() < tlsRecordHeaderLength_bytes {
		return nil, nil
	}

	// The last two bytes of the record header give the total length of the
	// handshake message that appears after the record header.
	input.Advance(tlsRecordHeaderLength_bytes - 2)

	// Wait until we have the full handshake record.
	// Isolate the handshake record, so that the Client Hello is not read past
	// the end of the record.
	record, err := readEnvelope16(input)
	if err != nil {
		return nil, nil
	}

	// Seek past some headers.
	if err := record.Advance(handshakeHeaderLength_bytes + clientVersionLength_bytes + clientRandomLength_bytes); err != nil {
		return nil, errors.New("malformed TLS handshake")
	}

	// Now at the session ID, which is a variable-length vector. Seek past this.
	// The first byte indicates the vector's length in bytes.
	if _, err := readVector8(record); err != nil {
		return nil, err
	}

	// Now at the cipher suites. Seek past this. The first two bytes gives the
	// length of this header in bytes.
	if _, err := readEnvelope16(record); err != nil {
		return nil, err
	}

	// Now at the compression methods. Seek past this. The first byte gives the
	// length of this header in bytes.
	if _, err := readVector8(record); err != nil {
		return nil, err
	}

	// Now at the extensions. The first two bytes gives the length of the
	// extensions in bytes.
	extensionsBuf, err := readEnvelope16(record)
	if err != nil {
		return nil, errors.New("malformed TLS message")
	}

	dnsHostname := (*string)(nil)
	protocols := []string{}

	for extensionsBuf.Remaining() > 0 {
		extensionEnvelope, extensionType, err := readExtension(extensionsBuf)
		if err != nil {
			return nil, err
		}

		switch extensionType {
		case serverNameTLSExtensionID:
			serverName, err := parser.parseServerNameExtension(extensionEnvelope)
			if err == nil {
				dnsHostname = &serverName
			}

		case alpnTLSExtensionID:
			protocols = parser.parseALPNExtension(extensionEnvelope)
		}
	}

	hello := akinet.TLSClientHello{
		ConnectionID:       parser.connectionID,
		Hostname:           dnsHostname,
		SupportedProtocols: protocols,
	}

	return hello, nil
}

// Extracts the DNS hostname from a buffer containing a TLS SNI extension.
func (*tlsClientHelloParser) parseServerNameExtension(input *akinet.ParseBuffer) (hostname string, err error) {
	// The SNI extension is a list of server names, each of a different type.
	// Currently, the only supported type is DNS (type 0x00) according to RFC
	// 6066.
	for input.Remaining() > 0 {
		// First two bytes gives the length of the list entry. Isolate the entry.
		entry, err := readEnvelope16(input)
		if err != nil {
			return "", err
		}

		// First byte in the entry is the entry type.
		entryType, err := checkedReadByte(entry)
		if err != nil {
			return "", err
		}

		switch sniType(entryType) {
		case dnsHostnameSNIType:
			// The next two bytes gives the length of the hostname in bytes.
			hostname, err := readEnvelope16(entry)
			if err != nil {
				return "", errors.New("malformed SNI extension entry")
			}
			return string(hostname.Bytes()), nil
		}
	}

	return "", errors.New("no DNS hostname found in SNI extension")
}

// Extracts the list of protocols from a buffer containing a TLS ALPN extension.
func (*tlsClientHelloParser) parseALPNExtension(input *akinet.ParseBuffer) []string {
	result := []string{}

	// The ALPN extension is a list of strings indicating the protocols supported
	// by the client. Isolate this list. The first two bytes gives the length of
	// the list in bytes.
	list, err := readEnvelope16(input)
	if err != nil {
		return result
	}

	for {
		// The first byte of each list element gives the length of the string in
		// bytes.
		protocol, err := readVector8(list)
		if err != nil {
			// Out of elements.
			return result
		}

		result = append(result, string(protocol))
	}
}
