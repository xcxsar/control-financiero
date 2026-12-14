package httpapi

import (
	"net/http"
	"net/netip"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	chimw "control-financiero-backend/internal/adapters/primary/http/middleware"
	"control-financiero-backend/internal/core/domain"
)

// RouterOptions agrupa los handlers y dependencias HTTP para construir el router.
type RouterOptions struct {
	Auth             *AuthHandler
	Finance          *FinanceHandler
	JWT              chimw.JWTValidator
	Revocation       chimw.TokenRevocation
	AllowedOrigins   []string
	TrustedProxies   []netip.Prefix
	TrustedProxyHops int
}

// NewRouter construye el árbol de rutas Chi v5 de la API REST.
func NewRouter(opts RouterOptions) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.ClientIP(opts.TrustedProxies, opts.TrustedProxyHops))
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(corsHandler(opts.AllowedOrigins))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api/v1", func(r chi.Router) {
		// Endpoints públicos de autenticación (sin registro público; alta solo por ADMIN)
		r.Post("/auth/login", opts.Auth.Login)
		r.Post("/auth/refresh", opts.Auth.Refresh)

		// Endpoints protegidos con JWT + validación de revocación y cuenta activa
		r.Group(func(r chi.Router) {
			r.Use(chimw.AuthMiddleware(opts.JWT, opts.Revocation))
			r.Get("/auth/me", opts.Auth.Me)
			r.Post("/auth/logout", opts.Auth.Logout)
			r.Post("/auth/password/change", opts.Auth.ChangePassword)

			if opts.Finance != nil {
				// Rutas exclusivas de MIEMBRO (identidad tomada siempre del JWT, anti-IDOR)
				r.Group(func(r chi.Router) {
					r.Use(chimw.RequireRole(domain.RoleMember))
					r.Get("/me/statement", opts.Finance.MyStatement)
					r.Get("/me/payments", opts.Finance.MyPayments)
				})

				// Rutas exclusivas de ADMIN
				r.Group(func(r chi.Router) {
					r.Use(chimw.RequireRole(domain.RoleAdmin))
					r.Get("/admin/dashboard", opts.Finance.Dashboard)

					r.Get("/members", opts.Finance.ListMembers)
					r.Post("/members", opts.Finance.CreateMember)
					r.Patch("/members/{id}", opts.Finance.UpdateMember)
					r.Get("/members/{id}/statement", opts.Finance.MemberStatement)

					r.Get("/charges", opts.Finance.ListCharges)
					r.Get("/charges/monthly/preview", opts.Finance.PreviewMonthlyCharges)
					r.Post("/charges/monthly", opts.Finance.GenerateMonthlyCharges)
					r.Post("/charges/extraordinary", opts.Finance.CreateExtraordinaryCharges)

					r.Get("/payments", opts.Finance.ListPayments)
					r.Post("/payments", opts.Finance.RegisterPayment)

					r.Get("/expenses", opts.Finance.ListExpenses)
					r.Post("/expenses", opts.Finance.RegisterExpense)

					r.Get("/cash-cuts", opts.Finance.ListCashCuts)
					r.Get("/cash-cuts/calculate", opts.Finance.CalculateCashCut)
					r.Post("/cash-cuts", opts.Finance.SaveCashCut)
				})
			}
		})
	})

	return r
}

func corsHandler(allowedOrigins []string) func(http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	})
}
