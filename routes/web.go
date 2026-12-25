package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/verificationlinks"
	"app/handlers/verifiedemails"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create)
		route.Post("/register", registrations.Store)

		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)

		route.Get("/forgot-password", passwordresetlinks.Create)
		route.Post("/forgot-password", passwordresetlinks.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-reset-links"))

		route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
		route.Post("/reset-password", passwordresets.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)

		route.Get("/email/verify", verificationlinks.Create).Name("verification.notice")
		route.Post("/email/verification-notification", verificationlinks.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-links"))
		route.Get("/email/verify/{id}/{hash}", verifiedemails.Store).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verified-emails"))

		route.Middleware(auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
			route.Get("/dashboard", dashboard.Show).Name("dashboard")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
