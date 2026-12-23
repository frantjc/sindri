package httputil

import (
	"encoding/json"
	"net/http"

	specs "github.com/opencontainers/distribution-spec/specs-go/v1"
)

// Error codes from the OCI distribution spec. See
// https://github.com/opencontainers/distribution-spec/blob/main/spec.md#error-codes.
const (
	CodeBlobUnknown     = "BLOB_UNKNOWN"
	CodeDigestInvalid   = "DIGEST_INVALID"
	CodeManifestUnknown = "MANIFEST_UNKNOWN"
	CodeNameUnknown     = "NAME_UNKNOWN"
	CodeUnauthorized    = "UNAUTHORIZED"
	CodeDenied          = "DENIED"
	CodeUnsupported     = "UNSUPPORTED"
	CodeTooManyRequests = "TOOMANYREQUESTS"
	// CodeUnknown isn't in the spec, which has no code for a server error,
	// but is what the reference implementation, distribution/distribution,
	// uses for one.
	CodeUnknown = "UNKNOWN"
)

// Error replies to the request with err as an OCI distribution spec error
// response, with the HTTP status code that err maps to (see HTTPStatusCode).
// notFound is the error code for a 404, which depends on what wasn't found;
// if empty, NAME_UNKNOWN.
func Error(w http.ResponseWriter, err error, notFound string) {
	statusCode := HTTPStatusCode(err)
	WriteError(w, statusCode, errorCode(statusCode, notFound), err.Error())
}

// WriteError replies to the request with an OCI distribution spec error
// response with the code and message.
func WriteError(w http.ResponseWriter, statusCode int, code, message string) {
	h := w.Header()
	h.Del("Content-Length")
	h.Set("Content-Type", "application/json")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(&specs.ErrorResponse{
		Errors: []specs.ErrorInfo{{Code: code, Message: message}},
	})
}

func errorCode(statusCode int, notFound string) string {
	switch statusCode {
	case http.StatusNotFound:
		if notFound != "" {
			return notFound
		}
		return CodeNameUnknown
	case http.StatusUnauthorized:
		return CodeUnauthorized
	case http.StatusForbidden:
		return CodeDenied
	case http.StatusMethodNotAllowed, http.StatusNotImplemented:
		return CodeUnsupported
	case http.StatusTooManyRequests:
		return CodeTooManyRequests
	}
	return CodeUnknown
}
