package httpapi

import (
	"log"
	"net/http"
)

// writeInternalError logs the real error server-side and writes a
// generic 500 response. context identifies which handler/operation
// failed, e.g. "search-profiles: list".
//
// Every handler's catch-all 500 path must go through this, never a
// bare http.Error(w, "internal error", http.StatusInternalServerError)
// — that silently discards err with zero trace anywhere, server logs
// included. That gap is exactly what made a real live bug (the DB
// connection pooler issue fixed in the same PR as this file) invisible
// even with full Render log access: there was nothing to see because
// nothing was ever written down. The response body deliberately still
// never includes err's text — only log output does — so a client never
// sees internal state it shouldn't.
func writeInternalError(w http.ResponseWriter, context string, err error) {
	log.Printf("%s: %v", context, err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
