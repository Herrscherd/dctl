package transport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPDoCarriesTheDiscordErrorCodeOfTheBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		writeBody(t, w, `{"message":"Unknown Message","code":10008}`)
	}))
	defer srv.Close()
	rt := NewHTTP("tok", WithBase(srv.URL))
	err := rt.Do(context.Background(), http.MethodDelete, "/x", nil, nil)
	apiErr, ok := errors.AsType[*APIError](err)
	if !ok {
		t.Fatalf("err = %T %v, want *APIError", err, err)
	}
	if apiErr.Status != http.StatusNotFound || apiErr.Code != 10008 {
		t.Fatalf("APIError = status %d code %d, want status 404 code 10008", apiErr.Status, apiErr.Code)
	}
}
