package verificationlinks

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Create(r *web.Request) *web.Response {
	if models.CurrentUser(r).HasVerifiedEmail() {
		return auth.RedirectIntendedRoute("dashboard")
	}

	return inertia.Render("auth/VerifyEmail")
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.HasVerifiedEmail() {
		return auth.RedirectIntendedRoute("dashboard")
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Back().With(
		"status",
		"A new verification link has been sent to the email address you provided during registration.",
	)
}
