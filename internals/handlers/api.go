package handlers

import "net/http"

// Temporary placeholder API file so Go compiles successfully.
// We will replace this with real API endpoints soon.

func DummyAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(`{"status":"ok"}`))
}
