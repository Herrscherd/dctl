package dctl

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Herrscherd/dctl/internal/transport"
)

const cdnBase = "https://cdn.discordapp.com"

// ErrNoBanner is returned by [Self.BannerImage] when the bot has no banner.
var ErrNoBanner = errors.New("dctl: bot has no banner")

// UnsupportedImageError is returned, before any request, for an image whose
// media type Discord does not accept as an avatar or a banner. Type is the
// rejected media type.
type UnsupportedImageError struct {
	Type string
}

func (e *UnsupportedImageError) Error() string {
	return fmt.Sprintf("dctl: image type %q is not accepted; use png, jpeg, gif or webp", e.Type)
}

// Image is the bytes of a picture and its media type. It is the value of an
// avatar or banner change, and the value [Self.BannerImage] returns.
type Image = transport.Asset

// ImageChange sets the avatar and/or the banner of the bot. A nil field is left
// untouched. A non-nil field with empty Data clears the picture.
type ImageChange struct {
	Avatar *Image
	Banner *Image
}

// SetImages changes the avatar and banner of the bot account. The media types
// are checked before any request. A change with no field set sends nothing.
func (s *Self) SetImages(ctx context.Context, change ImageChange) error {
	body := make(map[string]any)
	if change.Avatar != nil {
		if err := putImage(body, "avatar", *change.Avatar); err != nil {
			return err
		}
	}
	if change.Banner != nil {
		if err := putImage(body, "banner", *change.Banner); err != nil {
			return err
		}
	}
	if len(body) == 0 {
		return nil
	}
	return s.rt.Do(ctx, http.MethodPatch, "/users/@me", body, nil)
}

// BannerImage downloads the bot's banner from the Discord CDN. It returns
// [ErrNoBanner] when the bot has none. The bot token is never sent to the CDN.
func (s *Self) BannerImage(ctx context.Context) (Image, error) {
	user, err := s.Get(ctx)
	if err != nil {
		return Image{}, err
	}
	if user.Banner == "" {
		return Image{}, ErrNoBanner
	}
	asset, err := s.rt.Fetch(ctx, bannerURL(user.ID, user.Banner))
	if err != nil {
		return Image{}, err
	}
	return asset, nil
}

func putImage(body map[string]any, field string, img Image) error {
	if len(img.Data) == 0 {
		body[field] = nil
		return nil
	}
	if !acceptedImageType(img.ContentType) {
		return &UnsupportedImageError{Type: img.ContentType}
	}
	body[field] = "data:" + img.ContentType + ";base64," + base64.StdEncoding.EncodeToString(img.Data)
	return nil
}

func acceptedImageType(contentType string) bool {
	switch contentType {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		return true
	default:
		return false
	}
}

func bannerURL(userID, hash string) string {
	extension := "png"
	if strings.HasPrefix(hash, "a_") {
		extension = "gif"
	}
	return cdnBase + "/banners/" + seg(userID) + "/" + seg(hash) + "." + extension
}
