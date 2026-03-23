package middleware

import (
	"net/http"
	"slices"
	"strings"

	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
	jwtparse "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwtprovider"
)

func AuthMiddleware(tp tokenProvider, l logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				l.Infof("auth failed: missing authorization header, method=%s path=%s", r.Method, r.URL.Path)
				utils.RespondWithError(
					w,
					http.StatusUnauthorized,
					utils.ErrCodeUnauthorized,
					"missing authorization header",
				)
				return
			}

			const bearerPrefix = "Bearer "
			if !strings.HasPrefix(authHeader, bearerPrefix) {
				l.Infof("auth failed: invalid authorization header, method=%s path=%s", r.Method, r.URL.Path)
				utils.RespondWithError(
					w,
					http.StatusUnauthorized,
					utils.ErrCodeUnauthorized,
					"invalid authorization header",
				)
				return
			}

			token := strings.TrimSpace(strings.TrimPrefix(authHeader, bearerPrefix))
			if token == "" {
				l.Infof("auth failed: empty bearer token, method=%s path=%s", r.Method, r.URL.Path)
				utils.RespondWithError(
					w,
					http.StatusUnauthorized,
					utils.ErrCodeUnauthorized,
					"empty bearer token",
				)
				return
			}

			principal, err := tp.Parse(r.Context(), token)
			if err != nil {
				l.Infof("auth failed: invalid token, method=%s path=%s err=%v", r.Method, r.URL.Path, err)
				utils.RespondWithError(
					w,
					http.StatusUnauthorized,
					utils.ErrCodeUnauthorized,
					"invalid token",
				)
				return
			}
			l.Infof(
				"auth success: user_id=%s role=%s method=%s path=%s",
				principal.UserID,
				principal.Role,
				r.Method,
				r.URL.Path,
			)

			ctx := jwtparse.WithPrincipal(r.Context(), principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireAnyRole(l logger, roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := jwtparse.PrincipalFromContext(r.Context())
			if !ok {
				l.Infof("authorization failed: no principal in context, method=%s path=%s", r.Method, r.URL.Path)
				utils.RespondWithError(
					w,
					http.StatusUnauthorized,
					utils.ErrCodeUnauthorized,
					"unauthorized",
				)
				return
			}

			if slices.Contains(roles, principal.Role) {
				next.ServeHTTP(w, r)
				return
			}

			l.Infof(
				"authorization failed: user_id=%s role=%s allowed_roles=%v method=%s path=%s",
				principal.UserID,
				principal.Role,
				roles,
				r.Method,
				r.URL.Path,
			)

			utils.RespondWithError(
				w,
				http.StatusForbidden,
				utils.ErrCodeForbidden,
				"forbidden",
			)
		})
	}
}
