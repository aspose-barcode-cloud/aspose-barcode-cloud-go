package barcode

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestIsBinaryContentType checks which response content types decode hands
// back as raw bytes: everything except JSON, XML and text documents.
func TestIsBinaryContentType(t *testing.T) {
	binaryTypes := []string{
		"image/png",
		"Image/PNG",
		"image/svg+xml",
		"application/zip",
		"application/x-tar",
		"application/gzip",
		"application/x-gzip",
		"application/x-gtar",
		"application/octet-stream",
		"binary/octet-stream",
		`application/zip; name="barcodes.zip"`,
		"application/zip; name=bar codes.zip",
		"",
		" ",
		"not a media type",
	}
	for _, contentType := range binaryTypes {
		require.Truef(t, isBinaryContentType(contentType), "%q should be binary", contentType)
	}

	documentTypes := []string{
		"application/json",
		"application/json; charset=utf-8",
		"application/problem+json",
		"application/xml",
		"application/problem+xml",
		"text/xml",
		"text/html; charset=utf-8",
		"text/plain",
	}
	for _, contentType := range documentTypes {
		require.Falsef(t, isBinaryContentType(contentType), "%q should not be binary", contentType)
	}
}

// TestDecodeBinaryResponse checks that decode returns the body of a binary
// response and rejects a JSON document in its place.
func TestDecodeBinaryResponse(t *testing.T) {
	client := NewAPIClient(NewConfiguration())
	body := []byte{0x89, 'P', 'N', 'G'}

	var data []byte
	require.NoError(t, client.decode(&data, body, "application/octet-stream"))
	require.Equal(t, body, data)

	data = nil
	err := client.decode(&data, []byte(`{"error":{"message":"Bad Gateway"}}`), "application/json")
	require.EqualError(t, err, `unexpected content type "application/json" for a binary response`)
	require.Nil(t, data)
}
