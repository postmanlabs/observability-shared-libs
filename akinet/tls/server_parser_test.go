package tls

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"testing"
	"time"

	"github.com/akitasoftware/akita-libs/akid"
	"github.com/akitasoftware/akita-libs/akinet"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testBidiID = akinet.TCPBidiID(uuid.MustParse("3744e3d7-2c08-4cd2-9ee9-2306dfba6727"))

var testDNSNames = []string{"example.com", "www.example.com"}

func u16(n int) []byte {
	return []byte{byte(n >> 8), byte(n)}
}

func u24(n int) []byte {
	return []byte{byte(n >> 16), byte(n >> 8), byte(n)}
}

func concat(parts ...[]byte) []byte {
	var result []byte
	for _, p := range parts {
		result = append(result, p...)
	}
	return result
}

// Wraps a handshake message body in a handshake header and a TLS record
// header.
func handshakeRecord(msgType byte, body []byte) []byte {
	msg := concat([]byte{msgType}, u24(len(body)), body)
	return concat([]byte{0x16, 0x03, 0x03}, u16(len(msg)), msg)
}

func extension(id tlsExtensionID, data []byte) []byte {
	return concat(u16(int(id)), u16(len(data)), data)
}

func supportedVersionsExtension(version uint16) []byte {
	return extension(supportedVersionsTLSExtensionID, u16(int(version)))
}

func alpnExtension(protocol string) []byte {
	protocolList := concat([]byte{byte(len(protocol))}, []byte(protocol))
	return extension(alpnTLSExtensionID, concat(u16(len(protocolList)), protocolList))
}

// Builds a TLS record containing a Server Hello handshake message with the
// given extensions.
func serverHelloRecord(extensions ...[]byte) []byte {
	random := make([]byte, serverRandomLength_bytes)
	for i := range random {
		random[i] = byte(i)
	}
	sessionID := make([]byte, 32)
	for i := range sessionID {
		sessionID[i] = byte(0xa0 + i)
	}
	exts := concat(extensions...)

	body := concat(
		[]byte{0x03, 0x03}, // Server version (TLS 1.2)
		random,
		[]byte{byte(len(sessionID))}, sessionID,
		[]byte{0x13, 0x01}, // Cipher suite (TLS_AES_128_GCM_SHA256)
		[]byte{0x00},       // Compression method (none)
		u16(len(exts)), exts,
	)
	return handshakeRecord(0x02, body)
}

// Builds a TLS record containing a Certificate handshake message with the given
// DER-encoded certificates.
func certificateRecord(certs ...[]byte) []byte {
	var certList []byte
	for _, cert := range certs {
		certList = concat(certList, u24(len(cert)), cert)
	}
	return handshakeRecord(0x0b, concat(u24(len(certList)), certList))
}

func makeTestCertificate(t *testing.T) []byte {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: testDNSNames[0]},
		DNSNames:     testDNSNames,
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	require.NoError(t, err)
	return der
}

func tls13ServerHello() []byte {
	return serverHelloRecord(
		supportedVersionsExtension(0x0304),
		alpnExtension("h2"),
	)
}

func tls12ServerHello(t *testing.T) []byte {
	return concat(
		serverHelloRecord(alpnExtension("http/1.1")),
		certificateRecord(makeTestCertificate(t)),
	)
}

func strPtr(s string) *string {
	return &s
}

func TestServerHelloParser_FullMessage(t *testing.T) {
	connectionID := akid.NewConnectionID(uuid.UUID(testBidiID))
	trailing := []byte{0x14, 0x03, 0x03, 0x00, 0x01, 0x01}

	testCases := []struct {
		name     string
		input    []byte
		expected akinet.TLSServerHello
	}{
		{
			name:  "TLS 1.3 with ALPN",
			input: tls13ServerHello(),
			expected: akinet.TLSServerHello{
				ConnectionID:     connectionID,
				Version:          akinet.TLS_v1_3,
				SelectedProtocol: strPtr("h2"),
			},
		},
		{
			name:  "TLS 1.3 without ALPN",
			input: serverHelloRecord(supportedVersionsExtension(0x0304)),
			expected: akinet.TLSServerHello{
				ConnectionID: connectionID,
				Version:      akinet.TLS_v1_3,
			},
		},
		{
			name:  "TLS 1.2 with certificate",
			input: tls12ServerHello(t),
			expected: akinet.TLSServerHello{
				ConnectionID:     connectionID,
				Version:          akinet.TLS_v1_2,
				SelectedProtocol: strPtr("http/1.1"),
				DNSNames:         testDNSNames,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			for _, isEnd := range []bool{false, true} {
				// The caller may have consumed earlier messages from the same buffer,
				// so the input does not necessarily start at position 0.
				for _, leading := range [][]byte{nil, {0x01, 0x02, 0x03}} {
					parser := newTLSServerHelloParser(testBidiID)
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

func TestServerHelloParser_IncompleteMessage(t *testing.T) {
	testCases := []struct {
		name  string
		input []byte
	}{
		{name: "TLS 1.3", input: tls13ServerHello()},
		{name: "TLS 1.2", input: tls12ServerHello(t)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Every proper prefix of the handshake is incomplete. With more data
			// forthcoming, the parser waits for it and leaves the input for the next
			// call. At the end of the flow, it is an error.
			for prefixLen := 0; prefixLen < len(tc.input); prefixLen++ {
				prefix := tc.input[:prefixLen]

				parser := newTLSServerHelloParser(testBidiID)
				input := akinet.NewParseBuffer(prefix)
				result, err := parser.Parse(&input, false)
				require.NoError(t, err, "prefix length %d", prefixLen)
				require.Nil(t, result, "prefix length %d", prefixLen)
				require.Equal(t, prefix, input.Bytes(), "prefix length %d should not be consumed", prefixLen)

				// Aborting instead of supplying more data is an error too.
				result = parser.Abort()
				require.Nil(t, result, "prefix length %d", prefixLen)

				parser = newTLSServerHelloParser(testBidiID)
				input = akinet.NewParseBuffer(prefix)
				result, err = parser.Parse(&input, true)
				require.Error(t, err, "prefix length %d", prefixLen)
				require.Nil(t, result, "prefix length %d", prefixLen)
				require.Zero(t, input.Remaining(), "prefix length %d", prefixLen)
			}
		})

		t.Run(tc.name+" in chunks", func(t *testing.T) {
			// Feed the handshake a few bytes at a time, as the caller would: bytes
			// left unconsumed are supplied again, followed by the new data.
			for _, chunkSize := range []int{1, 3, 7, 100} {
				parser := newTLSServerHelloParser(testBidiID)
				var pending []byte
				var result akinet.ParsedNetworkContent

				for start := 0; start < len(tc.input) && result == nil; start += chunkSize {
					end := start + chunkSize
					if end > len(tc.input) {
						end = len(tc.input)
					}
					pending = concat(pending, tc.input[start:end])

					input := akinet.NewParseBuffer(pending)
					var err error
					result, err = parser.Parse(&input, false)
					require.NoError(t, err, "chunk size %d, offset %d", chunkSize, start)
					pending = input.Bytes()
				}

				require.NotNil(t, result, "chunk size %d", chunkSize)
				assert.Empty(t, pending, "chunk size %d", chunkSize)
			}
		})
	}
}

func TestServerHelloParser_MalformedMessage(t *testing.T) {
	serverHello12 := serverHelloRecord(alpnExtension("h2"))

	// A Server Hello record too short to hold the handshake header, server
	// version, and server random.
	shortServerHello := handshakeRecord(0x02, []byte{0x03, 0x03, 0x00})

	// A Server Hello whose session ID length runs past the end of the input.
	badSessionID := serverHelloRecord()
	badSessionID[tlsRecordHeaderLength_bytes+handshakeHeaderLength_bytes+serverVersionLength_bytes+serverRandomLength_bytes] = 0xff

	// A Server Hello whose extensions length claims the bytes of what follows the
	// record, which are laid out as a valid extension. The parser must not read
	// past the end of the record and accept it.
	followingBytes := extension(0x0bad, []byte{0x00})
	supportedVersions := supportedVersionsExtension(0x0304)
	badExtensionsLength := serverHelloRecord(supportedVersions)
	copy(
		badExtensionsLength[len(badExtensionsLength)-len(supportedVersions)-2:],
		u16(len(supportedVersions)+len(followingBytes)),
	)

	testCases := []struct {
		name  string
		input []byte
	}{
		{
			name:  "Server Hello too short",
			input: shortServerHello,
		},
		{
			name:  "session ID too long",
			input: badSessionID,
		},
		{
			name:  "extensions length runs past the end of the record",
			input: concat(badExtensionsLength, followingBytes),
		},
		{
			name: "TLS 1.2 followed by a non-handshake record",
			input: concat(
				serverHello12,
				[]byte{0x17, 0x03, 0x03}, u16(4), []byte{0xde, 0xad, 0xbe, 0xef},
			),
		},
		{
			name: "TLS 1.2 followed by a handshake record with the wrong version",
			input: concat(
				serverHello12,
				[]byte{0x16, 0x03, 0x01}, u16(4), []byte{0x0b, 0x00, 0x00, 0x00},
			),
		},
		{
			name:  "TLS 1.2 followed by an empty handshake record",
			input: concat(serverHello12, []byte{0x16, 0x03, 0x03}, u16(0)),
		},
		{
			name: "TLS 1.2 followed by a non-certificate handshake message",
			// Server Hello Done
			input: concat(serverHello12, handshakeRecord(0x0e, nil)),
		},
		{
			name:  "TLS 1.2 with an invalid certificate",
			input: concat(serverHello12, certificateRecord([]byte("not a certificate"))),
		},
		{
			name: "TLS 1.2 with a truncated certificate list",
			input: concat(
				serverHello12,
				handshakeRecord(0x0b, concat(u24(100), u24(90), []byte{0x30, 0x82})),
			),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			for _, isEnd := range []bool{false, true} {
				parser := newTLSServerHelloParser(testBidiID)
				input := akinet.NewParseBuffer(tc.input)

				result, err := parser.Parse(&input, isEnd)
				assert.Error(t, err, "isEnd=%v", isEnd)
				assert.Nil(t, result, "isEnd=%v", isEnd)

				// On error, all of input is consumed.
				assert.Zero(t, input.Remaining(), "isEnd=%v", isEnd)
			}
		})
	}
}
