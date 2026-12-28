package server

import (
	"net/http"
	"os"
	"strings"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/auth"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/logs"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/cors"
	"github.com/sirupsen/logrus"
)

// RunHTTPServer requires a valid token for all paths except publicPaths.
func RunHTTPServer(createHandler func(router chi.Router) http.Handler, publicPaths ...string) {
	apiRouter := chi.NewRouter()
	setMiddlewares(apiRouter, publicPaths)

	rootRouter := chi.NewRouter()
	// we are mounting all APIs under /api path
	rootRouter.Mount("/api", createHandler(apiRouter))

	logrus.Info("Starting HTTP server")

	http.ListenAndServe(":"+os.Getenv("PORT"), rootRouter)
}

func setMiddlewares(router *chi.Mux, publicPaths []string) {
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(logs.NewStructuredLogger(logrus.StandardLogger()))
	router.Use(middleware.Recoverer)

	addCorsMiddleware(router)
	addAuthMiddleware(router, publicPaths)

	router.Use(
		middleware.SetHeader("X-Content-Type-Options", "nosniff"),
		middleware.SetHeader("X-Frame-Options", "deny"),
	)
	router.Use(middleware.NoCache)
}

func addAuthMiddleware(router *chi.Mux, publicPaths []string) {
	jwt, err := auth.NewJWT(os.Getenv("JWT_SECRET"))
	if err != nil {
		logrus.WithError(err).Fatal("Unable to create auth middleware, is JWT_SECRET env set?")
	}

	router.Use(auth.HttpMiddleware{JWT: jwt, PublicPaths: publicPaths}.Middleware)
}

func addCorsMiddleware(router *chi.Mux) {
	allowedOrigins := strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ";")
	if len(allowedOrigins) == 0 {
		return
	}

	corsMiddleware := cors.New(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	})
	router.Use(corsMiddleware.Handler)
}
