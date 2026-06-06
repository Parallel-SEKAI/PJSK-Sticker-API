package api

import (
	"bytes"
	"encoding/json"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xiaocaoooo/pjsk-sticker-api/internal/assets"
	"github.com/xiaocaoooo/pjsk-sticker-api/internal/sticker"
)

func TestParseRequestGETAndPOSTDefaults(t *testing.T) {
	t.Run("GET miku index 1 hello", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/pjsk-sticker?character=miku&index=1&text=hello", nil)
		got, err := ParseRequest(r)
		if err != nil {
			t.Fatalf("ParseRequest returned error: %v", err)
		}
		assertParsedMikuHello(t, got)
	})

	t.Run("POST JSON miku index 1 hello", func(t *testing.T) {
		body := strings.NewReader(`{"character":"miku","index":1,"text":"hello"}`)
		r := httptest.NewRequest(http.MethodPost, "/pjsk-sticker", body)
		r.Header.Set("Content-Type", "application/json")
		got, err := ParseRequest(r)
		if err != nil {
			t.Fatalf("ParseRequest returned error: %v", err)
		}
		assertParsedMikuHello(t, got)
	})
}

func TestParseRequestInvalidInputs(t *testing.T) {
	invalidGET := []string{
		"/pjsk-sticker?character=miku&index=abc&text=hello",
		"/pjsk-sticker?character=miku&index=1.5&text=hello",
		"/pjsk-sticker?character=miku&index=1&text=hello&color=not-a-color",
		"/pjsk-sticker?character=miku&index=1&text=hello&color=256,0,0",
		"/pjsk-sticker?character=miku&index=1&text=hello&position=sideways",
		"/pjsk-sticker?character=miku&index=1&text=hello&position=1,2,3",
		"/pjsk-sticker?character=miku&index=1&text=hello&font_size=0",
		"/pjsk-sticker?character=miku&index=1&text=hello&font_size=257",
		"/pjsk-sticker?character=miku&index=1&text=hello&stroke_width=-1",
		"/pjsk-sticker?character=miku&index=1&text=hello&stroke_width=65",
		"/pjsk-sticker?character=unknown&index=1&text=hello",
		"/pjsk-sticker?character=miku&index=999999&text=hello",
	}
	for _, rawURL := range invalidGET {
		t.Run("GET "+rawURL, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, rawURL, nil)
			if _, err := ParseRequest(r); err == nil {
				t.Fatal("ParseRequest returned nil error")
			}
		})
	}

	invalidPOST := []string{
		`{"character":"miku","index":"bad","text":"hello"}`,
		`{"character":"miku","index":1.5,"text":"hello"}`,
		`{"character":"miku","index":1,"text":"hello","color":"bad"}`,
		`{"character":"miku","index":1,"text":"hello","color":[256,0,0]}`,
		`{"character":"miku","index":1,"text":"hello","stroke_color":[0,-1,0]}`,
		`{"character":"miku","index":1,"text":"hello","position":"bad"}`,
		`{"character":"miku","index":1,"text":"hello","position":[1,2,3]}`,
		`{"character":"miku","index":1,"text":"hello","font_size":0}`,
		`{"character":"miku","index":1,"text":"hello","font_size":257}`,
		`{"character":"miku","index":1,"text":"hello","stroke_width":-1}`,
		`{"character":"miku","index":1,"text":"hello","stroke_width":65}`,
		`{"character":"unknown","index":1,"text":"hello"}`,
		`{"character":"miku","index":999999,"text":"hello"}`,
		`{bad json`,
	}
	for _, body := range invalidPOST {
		t.Run("POST "+body, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/pjsk-sticker", strings.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
			if _, err := ParseRequest(r); err == nil {
				t.Fatal("ParseRequest returned nil error")
			}
		})
	}
}

func TestRoutesHTTPStickerPNGAndJSONErrors(t *testing.T) {
	server := httptest.NewServer(testHandler(t))
	defer server.Close()

	t.Run("healthz returns JSON", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/healthz")
		if err != nil {
			t.Fatalf("GET /healthz failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		var body map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("healthz body is not JSON: %v", err)
		}
		if body["status"] != "ok" {
			t.Fatalf("status body = %q, want ok", body["status"])
		}
	})

	t.Run("GET sticker returns PNG", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/pjsk-sticker?character=miku&index=1&text=hello")
		assertPNGResponse(t, resp, err)
	})

	t.Run("POST sticker returns PNG", func(t *testing.T) {
		payload := bytes.NewBufferString(`{"character":"miku","index":1,"text":"hello"}`)
		resp, err := http.Post(server.URL+"/pjsk-sticker", "application/json", payload)
		assertPNGResponse(t, resp, err)
	})

	t.Run("errors are JSON", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/pjsk-sticker?character=unknown&index=1&text=hello")
		if err != nil {
			t.Fatalf("GET invalid sticker failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode < 400 {
			t.Fatalf("status = %d, want 4xx/5xx", resp.StatusCode)
		}
		if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Fatalf("Content-Type = %q, want application/json", ct)
		}
		var body map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("error body is not JSON: %v", err)
		}
		if body["error"] == nil {
			t.Fatalf("error JSON = %#v, want error object", body)
		}
	})

	t.Run("invalid parameter statuses", func(t *testing.T) {
		cases := []struct {
			name   string
			path   string
			status int
			want   string
		}{
			{name: "fractional index", path: "/pjsk-sticker?character=miku&index=1.5&text=hello", status: http.StatusBadRequest, want: "index must be an integer"},
			{name: "bad position", path: "/pjsk-sticker?character=miku&index=1&text=hello&position=bad", status: http.StatusBadRequest, want: "position must be two integers"},
			{name: "bad color", path: "/pjsk-sticker?character=miku&index=1&text=hello&color=256,0,0", status: http.StatusBadRequest, want: "0 to 255"},
			{name: "unknown character", path: "/pjsk-sticker?character=unknown&index=1&text=hello", status: http.StatusNotFound, want: "unknown character"},
			{name: "sticker index out of range", path: "/pjsk-sticker?character=miku&index=999999&text=hello", status: http.StatusNotFound, want: "out of range"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				resp, err := http.Get(server.URL + tc.path)
				if err != nil {
					t.Fatalf("GET invalid sticker failed: %v", err)
				}
				defer resp.Body.Close()
				assertJSONError(t, resp, tc.status, tc.want)
			})
		}
	})
}

func assertJSONError(t *testing.T, resp *http.Response, wantStatus int, wantMessagePart string) {
	t.Helper()
	if resp.StatusCode != wantStatus {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d, want %d; body=%s", resp.StatusCode, wantStatus, b)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("error body is not JSON: %v", err)
	}
	if !strings.Contains(body.Error.Message, wantMessagePart) {
		t.Fatalf("error message = %q, want to contain %q", body.Error.Message, wantMessagePart)
	}
}

func assertParsedMikuHello(t *testing.T, got sticker.Request) {
	t.Helper()
	if got.Character != "miku" || got.Index != 1 || got.Text != "hello" {
		t.Fatalf("parsed request = %+v, want character=miku index=1 text=hello", got)
	}
	if got.Position.X == 0 && got.Position.Y == 0 {
		t.Fatalf("Position = %v, want default position", got.Position)
	}
	if got.FontSize <= 0 || got.StrokeWidth <= 0 {
		t.Fatalf("numeric defaults not applied: %+v", got)
	}
}

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	store, err := assets.Load(filepath.Join("..", "..", "assets"))
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if store.Stickers["miku"][1] == nil {
		t.Fatal("test requires real miku index=1 asset")
	}
	return NewHandler(sticker.NewGenerator(store)).Routes()
}

func assertPNGResponse(t *testing.T, resp *http.Response, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d, want 200; body=%s", resp.StatusCode, b)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "image/png") {
		t.Fatalf("Content-Type = %q, want image/png", ct)
	}
	img, err := png.Decode(resp.Body)
	if err != nil {
		t.Fatalf("response is not decodable PNG: %v", err)
	}
	if b := img.Bounds(); b.Dx() <= 0 || b.Dy() <= 0 {
		t.Fatalf("PNG size = %dx%d, want non-zero", b.Dx(), b.Dy())
	}
}
