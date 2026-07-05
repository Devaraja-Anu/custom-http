package request

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type chunkReader struct {
	data            string
	numBytesPerRead int
	pos             int
}

func (cr *chunkReader) Read(p []byte) (n int, err error) {
	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}
	endIndex := cr.pos + cr.numBytesPerRead
	if endIndex > len(cr.data) {
		endIndex = len(cr.data)
	}
	n = copy(p, cr.data[cr.pos:endIndex])
	cr.pos += n

	return n, nil
}

func TestRequestFromReader(t *testing.T) {
	tests := []struct {
		name        string
		request     string
		chunkSize   int
		wantMethod  string
		wantTarget  string
		wantVersion string
		wantErr     bool
	}{
		{
			name:        "Good GET Request",
			request:     "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
			chunkSize:   3,
			wantMethod:  "GET",
			wantTarget:  "/",
			wantVersion: "1.1",
		},
		{
			name:        "Good GET Request with Path",
			request:     "GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
			chunkSize:   1,
			wantMethod:  "GET",
			wantTarget:  "/coffee",
			wantVersion: "1.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &chunkReader{
				data:            tt.request,
				numBytesPerRead: tt.chunkSize,
			}

			r, err := RequestFromReader(reader)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, r)

			assert.Equal(t, tt.wantMethod, r.RequestLine.Method)
			assert.Equal(t, tt.wantTarget, r.RequestLine.RequestTarget)
			assert.Equal(t, tt.wantVersion, r.RequestLine.HttpVersion)
		})
	}
}
