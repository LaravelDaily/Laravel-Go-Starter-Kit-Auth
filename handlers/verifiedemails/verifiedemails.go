package verifiedemails

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}
