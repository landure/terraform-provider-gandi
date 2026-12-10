package gandi

import (
	"errors"
	"net/http"

	"github.com/go-gandi/go-gandi/types"
)

func isNotFound(err error) bool {
	var reqErr *types.RequestError
	if errors.As(err, &reqErr) {
		return reqErr.StatusCode == http.StatusNotFound || reqErr.StatusCode == http.StatusGone
	}
	return false
}
