package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/makxtr/rooms/backend/internal/session"
)

const (
	maxBodyBytes = 1 << 20
	cookieName   = "session"
	cookieMaxAge = 30 * 24 * time.Hour
)

type Service interface {
	Create(ctx context.Context, nickname string) (*session.Session, string, error)
	GetByToken(ctx context.Context, token string) (*session.Session, error)
	Rename(ctx context.Context, id, nickname string) (*session.Session, error)
}

type Handler struct {
	service      Service
	log          *slog.Logger
	secureCookie bool
}

func New(service Service, log *slog.Logger, secureCookie bool) *Handler {
	return &Handler{service: service, log: log, secureCookie: secureCookie}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/sessions", h.create)
	mux.HandleFunc("GET /api/sessions/me", h.me)
	mux.HandleFunc("PATCH /api/sessions/me", h.rename)
}

type nicknameRequest struct {
	Nickname string `json:"nickname"`
}

type sessionResponse struct {
	ID        string    `json:"id"`
	Nickname  string    `json:"nickname"`
	CreatedAt time.Time `json:"created_at"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req nicknameRequest
	if !h.readJSON(w, r, &req) {
		return
	}

	sess, token, err := h.service.Create(r.Context(), req.Nickname)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(cookieMaxAge.Seconds()),
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
	})
	h.writeJSON(w, r, http.StatusCreated, toResponse(sess))
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.authenticate(w, r)
	if !ok {
		return
	}

	h.writeJSON(w, r, http.StatusOK, toResponse(sess))
}

func (h *Handler) rename(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.authenticate(w, r)
	if !ok {
		return
	}

	var req nicknameRequest
	if !h.readJSON(w, r, &req) {
		return
	}

	sess, err := h.service.Rename(r.Context(), sess.ID(), req.Nickname)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	h.writeJSON(w, r, http.StatusOK, toResponse(sess))
}

func (h *Handler) authenticate(w http.ResponseWriter, r *http.Request) (*session.Session, bool) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		h.writeServiceError(w, r, session.ErrNotFound)
		return nil, false
	}

	sess, err := h.service.GetByToken(r.Context(), cookie.Value)
	if err != nil {
		h.writeServiceError(w, r, err)
		return nil, false
	}

	return sess, true
}

func errorStatus(err error) (int, string) {
	switch {
	case errors.Is(err, session.ErrInvalidNickname):
		return http.StatusBadRequest, session.ErrInvalidNickname.Error()
	case errors.Is(err, session.ErrNotFound):
		return http.StatusUnauthorized, "not authenticated"
	default:
		return http.StatusInternalServerError, "internal error"
	}
}

func toResponse(s *session.Session) sessionResponse {
	return sessionResponse{
		ID:        s.ID(),
		Nickname:  s.Nickname(),
		CreatedAt: s.CreatedAt(),
	}
}

func (h *Handler) readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		h.writeError(w, r, http.StatusBadRequest, "invalid JSON")
		return false
	}

	return true
}

func (h *Handler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	status, msg := errorStatus(err)
	if status == http.StatusInternalServerError {
		h.log.ErrorContext(r.Context(), "request failed", "err", err)
	}

	h.writeError(w, r, status, msg)
}

func (h *Handler) writeJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		h.log.ErrorContext(r.Context(), "write response", "err", err)
	}
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, status int, msg string) {
	h.writeJSON(w, r, status, errorResponse{Error: msg})
}
