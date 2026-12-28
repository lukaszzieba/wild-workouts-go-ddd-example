package main

import (
	"errors"
	"net"
	"net/http"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/auth"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/server/httperr"
	"github.com/go-chi/render"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type HttpServer struct {
	db  db
	jwt auth.JWT
}

func (h HttpServer) Login(w http.ResponseWriter, r *http.Request) {
	login := Login{}
	if err := render.Decode(r, &login); err != nil {
		httperr.BadRequest("invalid-request", err, w, r)
		return
	}

	user, err := h.db.queries().GetUserByEmail(r.Context(), login.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		httperr.Unauthorised("invalid-credentials", err, w, r)
		return
	}
	if err != nil {
		httperr.InternalError("cannot-get-user", err, w, r)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(login.Password)); err != nil {
		httperr.Unauthorised("invalid-credentials", err, w, r)
		return
	}

	token, err := h.jwt.Sign(auth.User{
		UUID:        user.ID,
		Email:       user.Email,
		Role:        user.Role,
		DisplayName: user.DisplayName,
	})
	if err != nil {
		httperr.InternalError("cannot-sign-token", err, w, r)
		return
	}

	render.Respond(w, r, Token{Token: token})
}

func (h HttpServer) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromCtx(r.Context())
	if err != nil {
		httperr.Unauthorised("no-user-found", err, w, r)
		return
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		err = h.db.UpdateLastIP(r.Context(), authUser.UUID, host)
		if err != nil {
			httperr.InternalError("internal-server-error", err, w, r)
			return
		}
	}

	user, err := h.db.GetUser(r.Context(), authUser.UUID)
	if err != nil {
		httperr.InternalError("cannot-get-user", err, w, r)
		return
	}

	userResponse := User{
		DisplayName: authUser.DisplayName,
		Balance:     int(user.Balance),
		Role:        authUser.Role,
	}

	render.Respond(w, r, userResponse)
}
