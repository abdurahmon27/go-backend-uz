package stockrpc

import (
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// HTTPStatus is the public HTTP boundary's interpretation of the internal RPC error.
// TASK.md: finish the temporary-outage and deadline cases. Never classify by text.
func HTTPStatus(err error) int {
	switch status.Code(err) {
	case codes.OK:
		return http.StatusOK
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.NotFound:
		return http.StatusNotFound
	// TODO: Unavailable -> 503, DeadlineExceeded -> 504.
	default:
		return http.StatusInternalServerError
	}
}
