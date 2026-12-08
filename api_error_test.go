package dctl

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type replyWith func(*http.Request) (*http.Response, error)

func (f replyWith) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDeletingAnUnknownMessageExposesItsDiscordCode(t *testing.T) {
	client := New("token", "c1", WithHTTPClient(&http.Client{Transport: replyWith(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusNotFound, Status: http.StatusText(http.StatusNotFound), Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"message":"Unknown Message","code":10008}`)), Request: r}, nil
	})}))
	err := client.Messages().Delete(context.Background(), "c1", "m1")
	apiErr, ok := errors.AsType[*APIError](err)
	if !ok {
		t.Fatalf("err = %T %v, want *APIError", err, err)
	}
	if apiErr.Status != http.StatusNotFound || apiErr.Code != 10008 {
		t.Fatalf("APIError = status %d code %d, want status 404 code 10008", apiErr.Status, apiErr.Code)
	}
}
