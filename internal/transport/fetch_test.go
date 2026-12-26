package transport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchSendsNoTokenToCDN(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("png"))
	}))
	defer srv.Close()

	asset, err := NewHTTP("secret-token").Fetch(context.Background(), srv.URL+"/banners/1/x.png")
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "" {
		t.Errorf("authorization sent to CDN: %q", gotAuth)
	}
	if string(asset.Data) != "png" || asset.ContentType != "image/png" {
		t.Errorf("asset = %+v", asset)
	}
}

func TestFetchReturnsAPIErrorOnStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("missing"))
	}))
	defer srv.Close()

	_, err := NewHTTP("tok").Fetch(context.Background(), srv.URL)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusNotFound {
		t.Fatalf("err = %v, want APIError 404", err)
	}
}

func TestFetchRefusesOversizedAsset(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", maxAssetBytes+1)))
	}))
	defer srv.Close()

	_, err := NewHTTP("tok").Fetch(context.Background(), srv.URL)
	if !errors.Is(err, ErrAssetTooLarge) {
		t.Fatalf("err = %v, want ErrAssetTooLarge", err)
	}
}
