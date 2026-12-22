package tls

import (
	"testing"

	"github.com/akitasoftware/akita-libs/akid"
	"github.com/akitasoftware/akita-libs/akinet"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sniEntry(entryType sniType, name string) []byte {
	return concat([]byte{byte(entryType)}, u16(len(name)), []byte(name))
}

// Builds an SNI extension. Per RFC 6066, its data is a list of server names,
// prefixed by the list's length in bytes.
func sniExtensionWithEntries(entries ...[]byte) []byte {
	entryList := concat(entries...)
	return extension(serverNameTLSExtensionID, concat(u16(len(entryList)), entryList))
}

func sniExtension(hostname string) []byte {
	return sniExtensionWithEntries(sniEntry(dnsHostnameSNIType, hostname))
}

func clientALPNExtension(protocols ...string) []byte {
	var protocolList []byte
	for _, p := range protocols {
		protocolList = concat(protocolList, []byte{byte(len(p))}, []byte(p))
	}
	return extension(alpnTLSExtensionID, concat(u16(len(protocolList)), protocolList))
}

// Builds a TLS record containing a Client Hello handshake message with the
// given extensions.
func clientHelloRecord(extensions ...[]byte) []byte {
	exts := concat(extensions...)
	return clientHelloRecordWithTail(concat(u16(len(exts)), exts))
}

// Builds a TLS record containing a Client Hello handshake message, with tail
// in place of the extensions block.
func clientHelloRecordWithTail(tail []byte) []byte {
	random := make([]byte, clientRandomLength_bytes)
	for i := range random {
		random[i] = byte(i)
	}
	sessionID := make([]byte, 32)
	for i := range sessionID {
		sessionID[i] = byte(0xa0 + i)
	}
	cipherSuites := []byte{0x13, 0x01, 0x13, 0x02, 0xc0, 0x2f}

	body := concat(
		[]byte{0x03, 0x03}, // Client version (TLS 1.2)
		random,
		[]byte{byte(len(sessionID))}, sessionID,
		u16(len(cipherSuites)), cipherSuites,
		[]byte{0x01, 0x00}, // Compression methods (none)
		tail,
	)
	return handshakeRecord(0x01, body)
}

func fullClientHello() []byte {
	return clientHelloRecord(
		sniExtension("example.com"),
		supportedVersionsExtension(0x0304),
		clientALPNExtension("h2", "http/1.1"),
	)
}

func TestClientHelloParser_FullMessage(t *testing.T) {
	connectionID := akid.NewConnectionID(uuid.UUID(testBidiID))
	trailing := []byte{0x14, 0x03, 0x03, 0x00, 0x01, 0x01}

	testCases := []struct {
		name     string
		input    []byte
		expected akinet.TLSClientHello
	}{
		{
			name:  "SNI and ALPN",
			input: fullClientHello(),
			expected: akinet.TLSClientHello{
				ConnectionID:       connectionID,
				Hostname:           strPtr("example.com"),
				SupportedProtocols: []string{"h2", "http/1.1"},
			},
		},
		{
			name:  "no extensions of interest",
			input: clientHelloRecord(supportedVersionsExtension(0x0304)),
			expected: akinet.TLSClientHello{
				ConnectionID:       connectionID,
				SupportedProtocols: []string{},
			},
		},
		{
			name:  "no extensions",
			input: clientHelloRecord(),
			expected: akinet.TLSClientHello{
				ConnectionID:       connectionID,
				SupportedProtocols: []string{},
			},
		},
		{
			name: "unknown and empty extensions are skipped",
			input: clientHelloRecord(
				extension(0xff01, []byte{0x00}),
				extension(0x0015, nil),
				sniExtension("example.com"),
				extension(0x0015, make([]byte, 20)),
			),
			expected: akinet.TLSClientHello{
				ConnectionID:       connectionID,
				Hostname:           strPtr("example.com"),
				SupportedProtocols: []string{},
			},
		},
		{
			name:  "SNI with only a non-DNS entry",
			input: clientHelloRecord(sniExtensionWithEntries(sniEntry(0x01, "not a hostname"))),
			expected: akinet.TLSClientHello{
				ConnectionID:       connectionID,
				SupportedProtocols: []string{},
			},
		},
		{
			name:  "empty SNI extension",
			input: clientHelloRecord(extension(serverNameTLSExtensionID, nil)),
			expected: akinet.TLSClientHello{
				ConnectionID:       connectionID,
				SupportedProtocols: []string{},
			},
		},
		{
			name: "SNI with a truncated hostname",
			input: clientHelloRecord(extension(serverNameTLSExtensionID,
				concat(u16(6), []byte{byte(dnsHostnameSNIType)}, u16(20), []byte("exa")),
			)),
			expected: akinet.TLSClientHello{
				ConnectionID:       connectionID,
				SupportedProtocols: []string{},
			},
		},
		{
			name:  "single ALPN protocol",
			input: clientHelloRecord(clientALPNExtension("http/1.1")),
			expected: akinet.TLSClientHello{
				ConnectionID:       connectionID,
				SupportedProtocols: []string{"http/1.1"},
			},
		},
		{
			name:  "empty ALPN list",
			input: clientHelloRecord(clientALPNExtension()),
			expected: akinet.TLSClientHello{
				ConnectionID:       connectionID,
				SupportedProtocols: []string{},
			},
		},
		{
			name: "ALPN with a truncated protocol",
			// The protocols before the truncated one are kept.
			input: clientHelloRecord(extension(alpnTLSExtensionID,
				concat(u16(6), []byte{2}, []byte("h2"), []byte{10}, []byte("ht")),
			)),
			expected: akinet.TLSClientHello{
				ConnectionID:       connectionID,
				SupportedProtocols: []string{"h2"},
			},
		},
		{
			name: "ALPN list longer than the extension",
			input: clientHelloRecord(extension(alpnTLSExtensionID,
				concat(u16(50), []byte{2}, []byte("h2")),
			)),
			expected: akinet.TLSClientHello{
				ConnectionID:       connectionID,
				SupportedProtocols: []string{},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			for _, isEnd := range []bool{false, true} {
				// The caller may have consumed earlier messages from the same buffer,
				// so the input does not necessarily start at position 0.
				for _, leading := range [][]byte{nil, {0x01, 0x02, 0x03}} {
					parser := newTLSClientHelloParser(testBidiID)
					input := akinet.NewParseBuffer(concat(leading, tc.input, trailing))
					require.NoError(t, input.Advance(uint(len(leading))))

					result, err := parser.Parse(&input, isEnd)
					require.NoError(t, err, "isEnd=%v, leading=%d", isEnd, len(leading))
					assert.Equal(t, tc.expected, result, "isEnd=%v, leading=%d", isEnd, len(leading))

					// Bytes after the handshake are not consumed.
					assert.Equal(t, trailing, input.Bytes(), "isEnd=%v, leading=%d", isEnd, len(leading))
				}
			}
		})
	}
}

func TestClientHelloParser_IncompleteMessage(t *testing.T) {
	msg := fullClientHello()

	// Every proper prefix of the handshake is incomplete. With more data
	// forthcoming, the parser waits for it and leaves the input for the next
	// call. At the end of the flow, it is an error.
	for prefixLen := 0; prefixLen < len(msg); prefixLen++ {
		prefix := msg[:prefixLen]

		parser := newTLSClientHelloParser(testBidiID)
		input := akinet.NewParseBuffer(prefix)
		result, err := parser.Parse(&input, false)
		require.NoError(t, err, "prefix length %d", prefixLen)
		require.Nil(t, result, "prefix length %d", prefixLen)
		require.Equal(t, prefix, input.Bytes(), "prefix length %d should not be consumed", prefixLen)

		// Aborting instead of supplying more data is an error too.
		result = parser.Abort()
		require.Nil(t, result, "prefix length %d", prefixLen)

		parser = newTLSClientHelloParser(testBidiID)
		input = akinet.NewParseBuffer(prefix)
		result, err = parser.Parse(&input, true)
		require.Error(t, err, "prefix length %d", prefixLen)
		require.Nil(t, result, "prefix length %d", prefixLen)
		require.Zero(t, input.Remaining(), "prefix length %d", prefixLen)
	}

	// Feed the handshake a few bytes at a time, as the caller would: bytes left
	// unconsumed are supplied again, followed by the new data.
	for _, chunkSize := range []int{1, 3, 7, 100} {
		parser := newTLSClientHelloParser(testBidiID)
		var pending []byte
		var result akinet.ParsedNetworkContent

		for start := 0; start < len(msg) && result == nil; start += chunkSize {
			end := start + chunkSize
			if end > len(msg) {
				end = len(msg)
			}
			pending = concat(pending, msg[start:end])

			input := akinet.NewParseBuffer(pending)
			var err error
			result, err = parser.Parse(&input, false)
			require.NoError(t, err, "chunk size %d, offset %d", chunkSize, start)
			pending = input.Bytes()
		}

		require.NotNil(t, result, "chunk size %d", chunkSize)
		assert.Empty(t, pending, "chunk size %d", chunkSize)
	}
}

func TestClientHelloParser_MalformedMessage(t *testing.T) {
	// Offset of the session ID length within a Client Hello record.
	sessionIDPos := tlsRecordHeaderLength_bytes + handshakeHeaderLength_bytes + clientVersionLength_bytes + clientRandomLength_bytes

	badSessionID := clientHelloRecord(sniExtension("example.com"))
	badSessionID[sessionIDPos] = 0xff

	// The cipher suites follow the 32-byte session ID.
	cipherSuitesPos := sessionIDPos + 1 + 32
	badCipherSuitesLen := clientHelloRecord(sniExtension("example.com"))
	badCipherSuitesLen[cipherSuitesPos] = 0xff

	// The compression methods follow the 6 bytes of cipher suites.
	compressionPos := cipherSuitesPos + 2 + 6
	badCompressionLen := clientHelloRecord(sniExtension("example.com"))
	badCompressionLen[compressionPos] = 0xff

	// The extensions length is the two bytes after the compression methods.
	extensionsLenPos := compressionPos + 2
	badExtensionsLen := clientHelloRecord(sniExtension("example.com"))
	badExtensionsLen[extensionsLenPos] = 0xff

	sni := sniExtension("example.com")

	testCases := []struct {
		name  string
		input []byte
	}{
		{
			name:  "Client Hello too short",
			input: handshakeRecord(0x01, []byte{0x03, 0x03, 0x00}),
		},
		{
			name:  "session ID too long",
			input: badSessionID,
		},
		{
			name:  "empty Client Hello",
			input: handshakeRecord(0x01, nil),
		},
		{
			name:  "cipher suites too long",
			input: badCipherSuitesLen,
		},
		{
			name:  "compression methods too long",
			input: badCompressionLen,
		},
		{
			name:  "missing extensions",
			input: clientHelloRecordWithTail(nil),
		},
		{
			name:  "truncated extensions length",
			input: clientHelloRecordWithTail([]byte{0x00}),
		},
		{
			name:  "extensions too long",
			input: badExtensionsLen,
		},
		{
			name:  "truncated extension",
			input: clientHelloRecord(sni[:6]),
		},
		{
			name:  "stray byte after the last extension",
			input: clientHelloRecordWithTail(concat(u16(len(sni)+1), sni, []byte{0x00})),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			for _, isEnd := range []bool{false, true} {
				// Trailing bytes make sure that the parser doesn't read past the end
				// of the record.
				parser := newTLSClientHelloParser(testBidiID)
				input := akinet.NewParseBuffer(concat(tc.input, make([]byte, 300)))

				result, err := parser.Parse(&input, isEnd)
				assert.Error(t, err, "isEnd=%v", isEnd)
				assert.Nil(t, result, "isEnd=%v", isEnd)

				// On error, all of input is consumed.
				assert.Zero(t, input.Remaining(), "isEnd=%v", isEnd)
			}
		})
	}
}
