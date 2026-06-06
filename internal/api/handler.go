package api

import (
	"net/http"

	"github.com/xiaocaoooo/pjsk-sticker-api/internal/sticker"
)

type Handler struct{ gen *sticker.Generator }

func NewHandler(gen *sticker.Generator) *Handler { return &Handler{gen: gen} }

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", h.root)
	mux.HandleFunc("/docs", h.docs)
	mux.HandleFunc("/healthz", h.healthz)
	mux.HandleFunc("/pjsk-sticker", h.sticker)
	return mux
}

func (h *Handler) root(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeError(w, http.StatusNotFound, "not_found", "route not found")
		return
	}
	http.Redirect(w, r, "/docs", http.StatusFound)
}

func (h *Handler) docs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("PJSK Sticker API\nGET/POST /pjsk-sticker returns image/png. Parameters: character,index,text,color,position,font_size,stroke_color,stroke_width,rotation_angle."))
}

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (h *Handler) sticker(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	req, err := ParseRequest(r)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	png, err := h.gen.GeneratePNG(req)
	if err != nil {
		writeAPIError(w, notFound(err.Error()))
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(png)
}
