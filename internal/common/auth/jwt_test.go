package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/logs"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
)

func TestHttpMiddleware(t *testing.T) {
	const secret = "secret"
	user := User{UUID: "1", Email: "a@example.com", Role: "attendee", DisplayName: "A"}

	j, err := NewJWT(secret)
	if err != nil {
		t.Fatal(err)
	}
	validToken, err := j.Sign(user)
	if err != nil {
		t.Fatal(err)
	}

	sign := func(method jwt.SigningMethod, key interface{}, c jwt.MapClaims) string {
		token, err := jwt.NewWithClaims(method, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	future := time.Now().Add(time.Hour).Unix()

	testCases := map[string]struct {
		path          string
		authorization string
		expected      int
	}{
		"valid":           {"/private", "Bearer " + validToken, http.StatusOK},
		"missing":         {"/private", "", http.StatusUnauthorized},
		"malformed":       {"/private", "Bearer foo", http.StatusUnauthorized},
		"expired":         {"/private", "Bearer " + sign(jwt.SigningMethodHS256, []byte(secret), jwt.MapClaims{"exp": time.Now().Add(-time.Minute).Unix()}), http.StatusUnauthorized},
		"no expiry":       {"/private", "Bearer " + sign(jwt.SigningMethodHS256, []byte(secret), jwt.MapClaims{}), http.StatusUnauthorized},
		"other secret":    {"/private", "Bearer " + sign(jwt.SigningMethodHS256, []byte("other"), jwt.MapClaims{"exp": future}), http.StatusUnauthorized},
		"none algorithm":  {"/private", "Bearer " + sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, jwt.MapClaims{"exp": future}), http.StatusUnauthorized},
		"public path":     {"/public", "", http.StatusOK},
		"public path sub": {"/public/private", "", http.StatusUnauthorized},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			handler := HttpMiddleware{JWT: j, PublicPaths: []string{"/public"}}.Middleware(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if tc.path == "/public" {
						return
					}
					if got, err := UserFromCtx(r.Context()); err != nil || got != user {
						t.Errorf("unexpected user %+v, err: %v", got, err)
					}
				}),
			)

			r := httptest.NewRequest(http.MethodGet, tc.path, nil)
			r.Header.Set("Authorization", tc.authorization)
			w := httptest.NewRecorder()
			logs.NewStructuredLogger(logrus.StandardLogger())(handler).ServeHTTP(w, r)

			if w.Code != tc.expected {
				t.Errorf("expected status %d, got %d", tc.expected, w.Code)
			}
		})
	}
}

func TestNewJWT_empty_secret(t *testing.T) {
	if _, err := NewJWT(""); err == nil {
		t.Error("expected error for an empty secret")
	}
}
