package custom

import (
	"net/http"

	httpsurface "github.com/Wei-Shaw/sub2api/internal/custom/modules/http-surface"
)

// WrapHTTPHandler mounts optional site HTTP presentation policy before routing.
func WrapHTTPHandler(next http.Handler) http.Handler {
	return httpsurface.Wrap(next)
}
