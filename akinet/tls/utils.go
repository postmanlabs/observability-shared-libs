package tls

import (
	"encoding/binary"

	"github.com/akitasoftware/akita-libs/akinet"
)

func uncheckedReadByte(buf *akinet.ParseBuffer) byte {
	b := buf.Bytes()[0]
	buf.Advance(1)
	return b
}

func checkedReadByte(buf *akinet.ParseBuffer) (byte, error) {
	if buf.Remaining() < 1 {
		return 0, akinet.ErrParseBufferUnderflow
	}
	return uncheckedReadByte(buf), nil
}

func uncheckedReadUint16(buf *akinet.ParseBuffer) uint16 {
	n := binary.BigEndian.Uint16(buf.Bytes()[:2])
	buf.Advance(2)
	return n
}

func checkedReadUint16(buf *akinet.ParseBuffer) (uint16, error) {
	if buf.Remaining() < 2 {
		return 0, akinet.ErrParseBufferUnderflow
	}
	return uncheckedReadUint16(buf), nil
}

func uncheckedReadUint24(buf *akinet.ParseBuffer) uint32 {
	b := buf.Bytes()
	buf.Advance(3)
	return uint32(b[0])<<16 | uint32(b[1])<<8 | uint32(b[2])
}

func checkedReadUint24(buf *akinet.ParseBuffer) (uint32, error) {
	if buf.Remaining() < 3 {
		return 0, akinet.ErrParseBufferUnderflow
	}
	return uncheckedReadUint24(buf), nil
}

func uncheckedReadBytes(buf *akinet.ParseBuffer, count uint) []byte {
	bytes := buf.Bytes()[:count]
	buf.Advance(count)
	return bytes
}

func checkedReadBytes(buf *akinet.ParseBuffer, count uint) ([]byte, error) {
	if buf.Remaining() < count {
		return nil, akinet.ErrParseBufferUnderflow
	}
	return uncheckedReadBytes(buf, count), nil
}

// Reads a vector whose length is given by a one-byte prefix, and advances buf
// past it.
func readVector8(buf *akinet.ParseBuffer) ([]byte, error) {
	vectorLen, err := checkedReadByte(buf)
	if err != nil {
		return nil, err
	}
	return checkedReadBytes(buf, uint(vectorLen))
}

func readEnvelope16(buf *akinet.ParseBuffer) (*akinet.ParseBuffer, error) {
	envelopeLen, err := checkedReadUint16(buf)
	if err != nil {
		return nil, err
	}

	envelopeBytes, err := checkedReadBytes(buf, uint(envelopeLen))
	if err != nil {
		return nil, err
	}

	envelope := akinet.NewParseBuffer(envelopeBytes)
	return &envelope, nil
}

func readEnvelope24(buf *akinet.ParseBuffer) (*akinet.ParseBuffer, error) {
	envelopeLen, err := checkedReadUint24(buf)
	if err != nil {
		return nil, err
	}

	envelopeBytes, err := checkedReadBytes(buf, uint(envelopeLen))
	if err != nil {
		return nil, err
	}

	envelope := akinet.NewParseBuffer(envelopeBytes)
	return &envelope, nil
}

func readExtension(buf *akinet.ParseBuffer) (*akinet.ParseBuffer, tlsExtensionID, error) {
	var extensionType tlsExtensionID
	{
		val, err := checkedReadUint16(buf)
		if err != nil {
			// Out of extensions.
			return nil, 0, err
		}
		extensionType = tlsExtensionID(val)
	}

	envelope, err := readEnvelope16(buf)
	return envelope, extensionType, err
}
