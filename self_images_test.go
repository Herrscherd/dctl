package dctl

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"testing"

	"github.com/Herrscherd/dctl/internal/transport"
)

func TestSetImagesSendsOnlyProvidedField(t *testing.T) {
	s := transport.NewStub()
	avatar := Image{Data: []byte("png"), ContentType: "image/png"}
	if err := self(s).SetImages(context.Background(), ImageChange{Avatar: &avatar}); err != nil {
		t.Fatal(err)
	}
	c := s.Last()
	if c.Method != http.MethodPatch || c.Path != "/users/@me" {
		t.Fatalf("call = %s %s", c.Method, c.Path)
	}
	want := map[string]any{"avatar": "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("png"))}
	if !sameJSON(t, c.Body, want) {
		t.Errorf("body = %+v, want only avatar", c.Body)
	}
}

func TestSetImagesEmptyImageClears(t *testing.T) {
	s := transport.NewStub()
	banner := Image{}
	if err := self(s).SetImages(context.Background(), ImageChange{Banner: &banner}); err != nil {
		t.Fatal(err)
	}
	if !sameJSON(t, s.Last().Body, map[string]any{"banner": nil}) {
		t.Errorf("body = %+v, want banner null", s.Last().Body)
	}
}

func TestSetImagesNoFieldSendsNothing(t *testing.T) {
	s := transport.NewStub()
	if err := self(s).SetImages(context.Background(), ImageChange{}); err != nil {
		t.Fatal(err)
	}
	if n := len(s.Calls()); n != 0 {
		t.Errorf("calls = %d, want none", n)
	}
}

func TestSetImagesRefusesUnsupportedTypeBeforeAnyCall(t *testing.T) {
	s := transport.NewStub()
	avatar := Image{Data: []byte("svg"), ContentType: "image/svg+xml"}
	err := self(s).SetImages(context.Background(), ImageChange{Avatar: &avatar})
	var typed *UnsupportedImageError
	if !errors.As(err, &typed) || typed.Type != "image/svg+xml" {
		t.Fatalf("err = %v, want UnsupportedImageError for image/svg+xml", err)
	}
	if n := len(s.Calls()); n != 0 {
		t.Errorf("calls = %d, want none", n)
	}
}

func TestSetImagesAcceptsEachDiscordType(t *testing.T) {
	for _, contentType := range []string{"image/png", "image/jpeg", "image/gif", "image/webp"} {
		s := transport.NewStub()
		img := Image{Data: []byte("x"), ContentType: contentType}
		if err := self(s).SetImages(context.Background(), ImageChange{Banner: &img}); err != nil {
			t.Errorf("%s: %v", contentType, err)
		}
	}
}

func TestSetImagesTransportErrorReturned(t *testing.T) {
	boom := errors.New("boom")
	s := transport.NewStub().Fail(boom)
	img := Image{Data: []byte("x"), ContentType: "image/png"}
	if err := self(s).SetImages(context.Background(), ImageChange{Avatar: &img}); !errors.Is(err, boom) {
		t.Errorf("err = %v, want transport error", err)
	}
}

func TestBannerImageFetchesFromCDN(t *testing.T) {
	s := transport.NewStub().Reply(`{"id":"b1","banner":"abc"}`).ReplyAsset([]byte("bytes"), "image/png")
	img, err := self(s).BannerImage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(img.Data) != "bytes" || img.ContentType != "image/png" {
		t.Errorf("image = %+v", img)
	}
	if c := s.Last(); c.Method != http.MethodGet || c.Path != "https://cdn.discordapp.com/banners/b1/abc.png" {
		t.Errorf("fetch = %s %s", c.Method, c.Path)
	}
}

func TestBannerImageAnimatedHashIsGIF(t *testing.T) {
	s := transport.NewStub().Reply(`{"id":"b1","banner":"a_abc"}`).ReplyAsset([]byte("g"), "image/gif")
	if _, err := self(s).BannerImage(context.Background()); err != nil {
		t.Fatal(err)
	}
	if path := s.Last().Path; path != "https://cdn.discordapp.com/banners/b1/a_abc.gif" {
		t.Errorf("path = %s", path)
	}
}

func TestBannerImageNoBanner(t *testing.T) {
	s := transport.NewStub().Reply(`{"id":"b1","banner":null}`)
	_, err := self(s).BannerImage(context.Background())
	if !errors.Is(err, ErrNoBanner) {
		t.Fatalf("err = %v, want ErrNoBanner", err)
	}
	if n := len(s.Calls()); n != 1 {
		t.Errorf("calls = %d, want only the account read", n)
	}
}

func TestBannerImageTransportErrorReturned(t *testing.T) {
	boom := errors.New("boom")
	s := transport.NewStub().Fail(boom)
	if _, err := self(s).BannerImage(context.Background()); !errors.Is(err, boom) {
		t.Errorf("err = %v, want transport error", err)
	}
}
