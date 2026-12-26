package transport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Fetch downloads an absolute URL, such as a Discord CDN asset. The request
// carries no Authorization header, so the bot token never leaves the API host.
// A non-2xx status returns a [*APIError], and a body over the size bound
// returns [ErrAssetTooLarge] instead of a truncated file.
func (h *HTTP) Fetch(ctx context.Context, rawURL string) (Asset, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, http.NoBody)
	if err != nil {
		return Asset{}, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := h.client.Do(req)
	if err != nil {
		return Asset{}, scrubURLError(http.MethodGet, err)
	}
	data, readErr := io.ReadAll(io.LimitReader(resp.Body, maxAssetBytes+1))
	closeErr := resp.Body.Close()
	if closeErr != nil {
		h.logger.Warn("asset body failed to close", "status", resp.StatusCode, "error", closeErr)
	}
	if readErr != nil {
		return Asset{}, fmt.Errorf("reading asset: %w", errors.Join(readErr, closeErr))
	}
	if !isSuccess(resp.StatusCode) {
		return Asset{}, newAPIError(resp.StatusCode, data)
	}
	if len(data) > maxAssetBytes {
		return Asset{}, ErrAssetTooLarge
	}
	return Asset{Data: data, ContentType: resp.Header.Get("Content-Type")}, nil
}
