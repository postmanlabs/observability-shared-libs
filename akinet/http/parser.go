package http

import (
	"bufio"
	"bytes"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/google/gopacket/reassembly"
	"github.com/google/uuid"
	"github.com/pkg/errors"

	"github.com/akitasoftware/akita-libs/akinet"
	"github.com/akitasoftware/akita-libs/buffer_pool"
)

var (
	// Default maximum HTTP length supported.
	// Can be altered by the CLI as a configuration setting, but doing so after parsing
	// has started will be a race condition.
	MaximumHTTPLength int64 = 1024 * 1024
)

const (
	// Maximum length of a chunk-size line or a trailer line in a chunked body.
	maxChunkLineLength = 4096
)

var (
	bufioReaderPool = sync.Pool{
		New: func() any { return bufio.NewReader(nil) },
	}
)

type parseState int

const (
	// Accumulating bytes until the end of the header block.
	stateHeaders parseState = iota

	// Body framed by Content-Length; bodyRemaining bytes left.
	stateFixedBody

	// Body framed by the end of the connection.
	stateUntilClose

	// Chunked body: reading a chunk-size line.
	stateChunkSize

	// Chunked body: reading chunk data; bodyRemaining bytes left in the chunk.
	stateChunkData

	// Chunked body: reading the CRLF that follows chunk data.
	stateChunkDataCRLF

	// Chunked body: reading trailer lines until an empty line.
	stateChunkTrailer
)

// Parses a single HTTP request or response.
//
// The parser is incremental and runs synchronously in the caller's goroutine.
// It buffers input until the header block is complete, uses Go's HTTP library
// to parse the header block, and then frames the body itself (Content-Length,
// chunked, or until the end of the connection) so that it knows exactly where
// the message ends.
type httpParser struct {
	// Indicates whether this parser is for a request or a response.
	isRequest bool

	// Maximum length of HTTP request or response supported; larger requests or
	// responses may be truncated.
	maxHttpLength int64

	pool   buffer_pool.BufferPool
	bidiID akinet.TCPBidiID
	seq    reassembly.Sequence
	ack    reassembly.Sequence

	// The total number of bytes consumed from the stream being parsed.
	totalBytesConsumed int64

	state parseState

	// Offset in the pending input from which to resume scanning for the end of
	// the header block.
	headerScanPos int

	// Remaining bytes in a Content-Length body or in the current chunk.
	bodyRemaining int64

	// Whether the '\r' of the CRLF after chunk data has been seen.
	sawChunkCR bool

	// Set once the header block has been parsed.
	req  *http.Request
	resp *http.Response

	// Holds the body. Allocated once the header block has been parsed.
	//
	// XXX This is used in a very non-local fashion. Consumers of the body are
	// responsible for resetting the buffer, but there is no way to guarantee
	// that this will happen.
	body buffer_pool.Buffer

	// Set once the buffer pool runs out of space; the rest of the body is
	// framed but not stored.
	bodyTruncated bool
}

var _ akinet.TCPParser = (*httpParser)(nil)

func (p *httpParser) Name() string {
	if p.isRequest {
		return "HTTP/1.x Request Parser"
	}
	return "HTTP/1.x Response Parser"
}

// Advances `input` past the bytes that were consumed. Once a result is
// returned, any bytes left in `input` belong to the next message. Otherwise,
// any bytes left in `input` are an incomplete header block or chunked-body
// line, which must be supplied again, followed by more data, on the next call.
func (p *httpParser) Parse(input *akinet.ParseBuffer, isEnd bool) (result akinet.ParsedNetworkContent, err error) {
	remainingBefore := input.Remaining()

	done, err := p.consume(input)
	if err != nil {
		p.releaseBody()
		input.Advance(input.Remaining())
		return nil, err
	}

	p.totalBytesConsumed += int64(remainingBefore - input.Remaining())
	if done {
		return p.result(), nil
	}

	// If no more input is forthcoming, finish with what we have. This case
	// happens if there's no content-length and we're reading until connection
	// close, or if the body was truncated.
	//
	// Also, if the HTTP request or response is longer than our maximum length,
	// finish anyway. This will leave the input stream in a state where it
	// probably can't find the next header until the accumulated data in the
	// reassembly buffer is all skipped.
	//
	// Count the pending bytes too, so that an endless header block is cut off.
	// They are part of this message, so they are consumed when it is finished.
	if isEnd || p.totalBytesConsumed+int64(input.Remaining()) > p.maxHttpLength {
		p.totalBytesConsumed += int64(input.Remaining())
		input.Advance(input.Remaining())
		if p.state == stateHeaders {
			return nil, io.ErrUnexpectedEOF
		}
		return p.result(), nil
	}

	return nil, nil
}

// Finishes the message with the bytes consumed so far. Bytes left unconsumed by
// the last call to Parse (an incomplete header block or chunked-body line) are
// not part of the result.
func (p *httpParser) Abort() akinet.ParsedNetworkContent {
	if p.state == stateHeaders {
		return nil
	}
	return p.result()
}

// Feeds input to the state machine, advancing input past the bytes consumed.
// Returns done=true once the message is complete, leaving input at the byte
// just past the end of the message. Otherwise, all of input is consumed,
// except for an incomplete header block, which is left in input.
func (p *httpParser) consume(input *akinet.ParseBuffer) (done bool, err error) {
	if p.state == stateHeaders {
		buf := input.Bytes()

		headerEnd := p.findHeaderEnd(buf)
		if headerEnd < 0 {
			return false, nil
		}

		// The end of the header block is always in the latest input, since we
		// would have found it earlier otherwise.
		input.Advance(uint(headerEnd))

		header := buf[:headerEnd]
		if err := p.parseHeader(header); err != nil {
			return false, err
		}
	}

	return p.consumeBody(input)
}

// Scans buf for the empty line that terminates the header block. Returns the
// offset just past the empty line, or -1 if it has not been seen yet.
func (p *httpParser) findHeaderEnd(buf []byte) int {
	// The bytes left unconsumed should be supplied again, but a caller ending
	// the stream may no longer have them, e.g. Parse(empty, true). The header
	// block is incomplete then.
	if p.headerScanPos > len(buf) {
		return -1
	}

	for {
		nl := bytes.IndexByte(buf[p.headerScanPos:], '\n')
		if nl < 0 {
			p.headerScanPos = len(buf)
			return -1
		}
		nl += p.headerScanPos

		// Look at what follows the line terminator: "\n" or "\r\n" is an empty
		// line.
		if nl+1 >= len(buf) {
			p.headerScanPos = nl
			return -1
		}
		switch buf[nl+1] {
		case '\n':
			return nl + 2
		case '\r':
			if nl+2 >= len(buf) {
				p.headerScanPos = nl
				return -1
			}
			if buf[nl+2] == '\n' {
				return nl + 3
			}
		}
		p.headerScanPos = nl + 1
	}
}

// Parses a complete header block and determines how the body is framed.
func (p *httpParser) parseHeader(header []byte) error {
	br := bufioReaderPool.Get().(*bufio.Reader)
	br.Reset(bytes.NewReader(header))
	defer func() {
		br.Reset(nil)
		bufioReaderPool.Put(br)
	}()

	var body io.ReadCloser
	var contentLength int64
	var transferEncoding []string
	if p.isRequest {
		req, err := http.ReadRequest(br)
		if err != nil {
			return err
		}
		p.req = req
		body, contentLength, transferEncoding = req.Body, req.ContentLength, req.TransferEncoding
		req.Body = http.NoBody
	} else {
		// XXX BUG Because a nil http.Request is provided to ReadResponse, the http
		// library assumes a GET request. If this is actually a response to a HEAD
		// request and the Content-Length header is present, the parser will treat
		// the bytes after the end of the response as a response body.
		resp, err := http.ReadResponse(br, nil)
		if err != nil {
			return err
		}
		p.resp = resp
		body, contentLength, transferEncoding = resp.Body, resp.ContentLength, resp.TransferEncoding
		resp.Body = http.NoBody
	}

	p.body = p.pool.NewBuffer()

	// Let Go's HTTP library decide whether there is a body (e.g. 204 and 304
	// responses have none), and how it is framed.
	switch {
	case body == nil || body == http.NoBody:
		p.state = stateFixedBody
		p.bodyRemaining = 0
	case len(transferEncoding) > 0:
		// Go only accepts "chunked"; others are rejected by ReadRequest and
		// ReadResponse.
		p.state = stateChunkSize
	case contentLength >= 0:
		p.state = stateFixedBody
		p.bodyRemaining = contentLength
	default:
		p.state = stateUntilClose
	}
	return nil
}

// Consumes body bytes from input, advancing input past the bytes consumed.
func (p *httpParser) consumeBody(input *akinet.ParseBuffer) (done bool, err error) {
	for {
		switch p.state {
		case stateFixedBody:
			return p.consumeBodyBytes(input)

		case stateUntilClose:
			err := p.writeBody(input.Bytes())
			if err != nil {
				return false, err
			}
			input.Advance(input.Remaining())
			return false, nil

		case stateChunkSize, stateChunkTrailer:
			line, ok, err := p.readLine(input)
			if err != nil {
				return false, err
			}
			if !ok {
				return false, nil
			}

			if p.state == stateChunkTrailer {
				// Trailers are ignored. An empty line ends the message.
				if line == "" {
					return true, nil
				}
				continue
			}

			if i := strings.IndexByte(line, ';'); i >= 0 {
				// Ignore chunk extensions.
				line = line[:i]
			}
			line = strings.TrimRight(line, " \t")
			size, err := strconv.ParseUint(line, 16, 64)
			if err != nil || size > math.MaxInt64 {
				return false, errors.Errorf("malformed chunk size %q", line)
			}
			if size == 0 {
				p.state = stateChunkTrailer
			} else {
				p.state = stateChunkData
				p.bodyRemaining = int64(size)
			}

		case stateChunkData:
			if input.Remaining() == 0 {
				return false, nil
			}
			chunkDone, err := p.consumeBodyBytes(input)
			if err != nil {
				return false, err
			}
			if chunkDone {
				p.state = stateChunkDataCRLF
				p.sawChunkCR = false
			}

		case stateChunkDataCRLF:
			buf := input.Bytes()
			if len(buf) == 0 {
				return false, nil
			}
			b := buf[0]
			input.Advance(1)
			switch {
			case b == '\r' && !p.sawChunkCR:
				p.sawChunkCR = true
			case b == '\n':
				p.state = stateChunkSize
			default:
				return false, errors.New("malformed chunked encoding: missing CRLF after chunk data")
			}

		default:
			return false, errors.Errorf("unexpected HTTP parser state %d", p.state)
		}
	}
}

// Consumes up to bodyRemaining bytes of body from input, advancing input past
// them. Returns true once bodyRemaining reaches zero.
func (p *httpParser) consumeBodyBytes(input *akinet.ParseBuffer) (bool, error) {
	buf := input.Bytes()
	take := min64(p.bodyRemaining, int64(len(buf)))
	if err := p.writeBody(buf[:take]); err != nil {
		return false, err
	}

	// ParseBuffer is never larger than MaxInt32 so len(buf) is also less than MaxInt32.
	// Therefore min64() returned less than MaxInt32 and narrowing is OK
	// codeql[go/incorrect-integer-conversion]
	input.Advance(uint(take))
	p.bodyRemaining -= take
	return p.bodyRemaining == 0, nil
}

// Reads a line from input and advances input past it. Returns ok=false if the
// line is incomplete, in which case input is left unconsumed. The returned line
// excludes the line terminator.
func (p *httpParser) readLine(input *akinet.ParseBuffer) (line string, ok bool, err error) {
	buf := input.Bytes()
	nl := bytes.IndexByte(buf, '\n')
	if nl > maxChunkLineLength || (nl < 0 && len(buf) > maxChunkLineLength) {
		return "", false, errors.New("malformed chunked encoding: line too long")
	}
	if nl < 0 {
		return "", false, nil
	}

	line = string(bytes.TrimSuffix(buf[:nl], []byte{'\r'}))

	input.Advance(uint(nl + 1))
	return line, true, nil
}

func (p *httpParser) writeBody(data []byte) error {
	if p.bodyTruncated || len(data) == 0 {
		return nil
	}
	if _, err := p.body.Write(data); errors.Is(err, buffer_pool.ErrEmptyPool) {
		// Keep framing the rest of the body, but let the next level handle a body
		// that was truncated.
		p.bodyTruncated = true
		return nil
	} else {
		return err
	}
}

func (p *httpParser) releaseBody() {
	if p.body != nil {
		p.body.Release()
		p.body = nil
	}
}

func (p *httpParser) result() akinet.ParsedNetworkContent {
	// Because HTTP requires the request to finish before sending a response, TCP
	// ack number on the first segment of the HTTP request is equal to the TCP seq
	// number on the first segment of the corresponding HTTP response. Hence we
	// use it to differntiate differnt pairs of HTTP request and response on the
	// same TCP stream.
	if p.isRequest {
		return akinet.FromStdRequest(uuid.UUID(p.bidiID), int(p.ack), p.req, p.body)
	}
	return akinet.FromStdResponse(uuid.UUID(p.bidiID), int(p.seq), p.resp, p.body)
}

func newHTTPParser(isRequest bool, bidiID akinet.TCPBidiID, seq, ack reassembly.Sequence, pool buffer_pool.BufferPool) *httpParser {
	return &httpParser{
		isRequest:     isRequest,
		maxHttpLength: MaximumHTTPLength,
		pool:          pool,
		bidiID:        bidiID,
		seq:           seq,
		ack:           ack,
		state:         stateHeaders,
	}
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
