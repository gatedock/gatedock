package gateway

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"

	"github.com/gatedock/gatedock/internal/audit"
	"github.com/gatedock/gatedock/internal/store"
)

func forwardedOutcome(status int) string {
	if status >= 500 {
		return store.OutcomeError
	}
	return store.OutcomeAllow
}

func upstreamFailure(err error) (int, string) {
	if isTimeout(err) {
		return http.StatusGatewayTimeout, store.ErrorUpstreamTimeout
	}
	return http.StatusBadGateway, store.ErrorUpstreamUnreachable
}

func isTimeout(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, os.ErrDeadlineExceeded) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

func filledAppNote(note string, status int, statusLine string) string {
	return audit.FillFailureNote(note, status, statusLine)
}

func appIDFromAppsPath(path string) string {
	path = strings.TrimPrefix(path, "/")
	if !strings.HasPrefix(path, "apps/") {
		return ""
	}
	rest := strings.TrimPrefix(path, "apps/")
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		return rest[:i]
	}
	return rest
}
