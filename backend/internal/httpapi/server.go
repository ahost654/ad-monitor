package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"adtrafficmonitor/internal/app"
	"adtrafficmonitor/internal/config"
	"adtrafficmonitor/internal/netpolicy"
)

// Handler serves the versioned API.
type Handler struct {
	svc            *app.Service
	cfg            config.Config
	log            *slog.Logger
	trustedProxies []netip.Prefix
}

// New builds the HTTP router.
func New(svc *app.Service, cfg config.Config, log *slog.Logger) http.Handler {
	h := &Handler{
		svc:            svc,
		cfg:            cfg,
		log:            log,
		trustedProxies: netpolicy.ParseTrustedProxies(cfg.TrustedProxyCIDRs),
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(h.securityHeaders)
	r.Use(h.cors)
	r.Get("/health/live", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "live"})
	})
	r.Get("/health/ready", h.ready)
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/settings/public", h.publicSettings)
		r.Get("/plans", h.publicPlans)
		r.Post("/contact", h.contact)
		r.Post("/support/tickets", h.submitSupportTicket)
		r.Post("/auth/register", h.register)
		r.Post("/auth/login", h.login)
		r.Post("/auth/verify-email", h.verifyEmail)
		r.Post("/auth/resend-verification", h.resendVerification)
		r.Post("/auth/forgot-password", h.forgot)
		r.Post("/auth/reset-password", h.reset)
		r.Post("/integrations/events", h.ingest)
		r.Group(func(r chi.Router) {
			r.Use(h.authenticated)
			r.Post("/auth/logout", h.logout)
			r.Post("/auth/refresh", h.refresh)
			r.Get("/auth/me", h.me)
			r.Post("/auth/totp/setup", h.totpSetup)
			r.Post("/auth/totp/confirm", h.totpConfirm)
			r.Post("/auth/totp/disable", h.totpDisable)
			r.Post("/auth/change-password", h.changePassword)
			r.Group(func(r chi.Router) {
				r.Use(h.maintenanceGate)
				r.Use(h.requireCustomerTOTP)
				r.Get("/dashboard", h.dashboard)
				r.Get("/announcements", h.announcements)
				r.Get("/campaigns", h.listCampaigns)
				r.Post("/campaigns", h.createCampaign)
				r.Get("/campaigns/{id}", h.getCampaign)
				r.Patch("/campaigns/{id}", h.updateCampaign)
				r.Delete("/campaigns/{id}", h.deleteCampaign)
				r.Post("/campaigns/{id}/pause", h.pauseCampaign)
				r.Post("/campaigns/{id}/resume", h.resumeCampaign)
				r.Get("/campaigns/{id}/stats", h.campaignStats)
				r.Get("/campaigns/{id}/integration", h.integration)
				r.Post("/campaigns/{id}/rotate-credentials", h.rotate)
				r.Get("/campaigns/{id}/security-events", h.campaignSecurityEvents)
				r.Get("/campaigns/{id}/security-rules", h.campaignSecurityRules)
				r.Post("/campaigns/{id}/security-rules", h.createCampaignSecurityRule)
				r.Patch("/campaigns/{id}/security-rules/{ruleId}", h.updateCampaignSecurityRule)
				r.Delete("/campaigns/{id}/security-rules/{ruleId}", h.deleteCampaignSecurityRule)
				r.Get("/support/tickets", h.customerSupportTickets)
				r.Get("/subscriptions/current", h.currentSub)
				r.Get("/subscriptions/history", h.subHistory)
				r.Post("/subscriptions/checkout", h.checkout)
				r.Get("/payments", h.payments)
				r.Get("/payments/{id}", h.payment)
				r.Get("/payments/{id}/status", h.payment)
				r.Route("/admin", func(r chi.Router) {
					r.Use(h.requireAdmin)
					r.Get("/overview", h.adminOverview)
					r.Get("/users", h.adminUsers)
					r.Get("/users/{id}", h.adminUser)
					r.Post("/users/{id}/suspend", h.suspendUser)
					r.Post("/users/{id}/reactivate", h.reactivateUser)
					r.Post("/users/{id}/revoke-sessions", h.revokeSessions)
					r.Post("/users/{id}/grant-subscription", h.grant)
					r.Post("/users/{id}/extend-subscription", h.extend)
					r.Get("/users/{id}/campaigns", h.userCampaigns)
					r.Get("/users/{id}/payments", h.userPayments)
					r.Get("/users/{id}/subscription", h.userSubscription)
					r.Get("/campaigns", h.adminCampaigns)
					r.Get("/campaigns/{id}/stats", h.adminCampaignStats)
					r.Post("/campaigns/{id}/suspend", h.adminSuspendCampaign)
					r.Post("/campaigns/{id}/reactivate", h.adminReactivateCampaign)
					r.Delete("/campaigns/{id}", h.adminDeleteCampaign)
					r.Get("/plans", h.adminPlans)
					r.Post("/plans", h.createPlan)
					r.Patch("/plans/{id}", h.updatePlan)
					r.Post("/plans/{id}/enable", h.enablePlan)
					r.Post("/plans/{id}/disable", h.disablePlan)
					r.Get("/payments", h.adminPayments)
					r.Get("/payments/export", h.exportPayments)
					r.Get("/payments/{id}", h.adminPayment)
					r.Post("/payments/{id}/reconcile", h.reconcile)
					r.Post("/payments/{id}/simulate", h.simulate)
					r.Get("/wallets", h.wallets)
					r.Post("/wallets/addresses", h.importWallets)
					r.Get("/abuse/blocklist", h.blocklist)
					r.Get("/abuse/allowlist", h.allowlist)
					r.Get("/abuse/proxylist", h.proxylist)
					r.Get("/abuse/imports", h.abuseImports)
					r.Post("/abuse/import", h.importAbuse)
					r.Delete("/abuse/{list}/{id}", h.deleteAbuse)
					r.Get("/security/rules", h.adminSecurityRules)
					r.Post("/security/rules", h.createAdminSecurityRule)
					r.Patch("/security/rules/{id}", h.updateAdminSecurityRule)
					r.Delete("/security/rules/{id}", h.deleteAdminSecurityRule)
					r.Get("/security/ua-rules", h.listUARules)
					r.Post("/security/ua-rules", h.createUARule)
					r.Patch("/security/ua-rules/{id}", h.updateUARule)
					r.Delete("/security/ua-rules/{id}", h.deleteUARule)
					r.Get("/security/events", h.adminSecurityEvents)
					r.Get("/support/tickets", h.adminSupportTickets)
					r.Patch("/support/tickets/{id}", h.adminUpdateSupportTicket)
					r.Get("/settings", h.adminSettings)
					r.Put("/settings", h.updateSettings)
					r.Get("/announcements", h.adminAnnouncements)
					r.Post("/announcements", h.saveAnnouncement)
					r.Patch("/announcements/{id}", h.patchAnnouncement)
					r.Get("/audit", h.audit)
					r.Get("/health", h.adminHealth)
					r.Get("/jobs", h.adminHealth)
				})
			})
		})
	})
	return r
}

func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Ready(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (h *Handler) publicSettings(w http.ResponseWriter, r *http.Request) {
	writeData(w, h.svc.PublicSettings(r.Context()))
}

func (h *Handler) publicPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := h.svc.ListPlans(r.Context(), false)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, plans)
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	user, err := h.svc.Register(r.Context(), body.Email, body.Password, body.Name, clientIP(r, h.cfg.TrustedProxy))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": user})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	session, err := h.svc.Login(r.Context(), body.Email, body.Password, body.Code, r.UserAgent(), clientIP(r, h.cfg.TrustedProxy))
	if err != nil {
		writeErr(w, err)
		return
	}
	h.setSession(w, session)
	writeData(w, session.User)
}

func (h *Handler) verifyEmail(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token string `json:"token"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.VerifyEmail(r.Context(), body.Token); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]bool{"verified": true})
}

func (h *Handler) forgot(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.ForgotPassword(r.Context(), body.Email); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]string{"status": "accepted"})
}

func (h *Handler) reset(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.ResetPassword(r.Context(), body.Token, body.Password); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]bool{"reset": true})
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie(app.SessionCookie)
	if cookie != nil {
		_ = h.svc.Logout(r.Context(), cookie.Value)
	}
	h.clearSession(w)
	writeData(w, map[string]bool{"logged_out": true})
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(app.SessionCookie); err == nil {
		_ = h.svc.RefreshSession(r.Context(), cookie.Value)
	}
	writeData(w, currentUser(r))
}

func (h *Handler) resendVerification(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.ResendVerification(r.Context(), body.Email, clientIP(r, h.cfg.TrustedProxy)); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]string{"status": "accepted"})
}

func (h *Handler) contact(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Subject string `json:"subject"`
		Message string `json:"message"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.SubmitContact(r.Context(), body.Name, body.Email, body.Subject, body.Message, clientIP(r, h.cfg.TrustedProxy)); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]string{"status": "sent"})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	writeData(w, currentUser(r))
}

func (h *Handler) totpSetup(w http.ResponseWriter, r *http.Request) {
	secret, url, err := h.svc.BeginTOTP(r.Context(), currentUser(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]string{"secret": secret, "otpauth_url": url})
}

func (h *Handler) totpConfirm(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	codes, err := h.svc.ConfirmTOTP(r.Context(), currentUser(r), body.Code)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]any{"recovery_codes": codes})
}

func (h *Handler) totpDisable(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.DisableTOTP(r.Context(), currentUser(r), body.Password, body.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]bool{"disabled": true})
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Current string `json:"current_password"`
		Next    string `json:"new_password"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.ChangePassword(r.Context(), currentUser(r).ID, body.Current, body.Next); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]bool{"changed": true})
}

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.CustomerOverview(r.Context(), currentUser(r).ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, data)
}

func (h *Handler) announcements(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListAnnouncements(r.Context(), false)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) listCampaigns(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListCampaigns(r.Context(), currentUser(r).ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) createCampaign(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Website     string `json:"website_url"`
		Destination string `json:"destination_url"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	campaign, secret, err := h.svc.CreateCampaign(r.Context(), currentUser(r).ID, body.Website, body.Destination)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": campaign, "integration_secret": secret})
}

func (h *Handler) getCampaign(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	item, err := h.svc.GetCampaign(r.Context(), currentUser(r).ID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, item)
}

func (h *Handler) updateCampaign(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var body struct {
		Website     string `json:"website_url"`
		Destination string `json:"destination_url"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	item, err := h.svc.UpdateCampaign(r.Context(), currentUser(r).ID, id, body.Website, body.Destination)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, item)
}

func (h *Handler) deleteCampaign(w http.ResponseWriter, r *http.Request) {
	h.setStatus(w, r, "deleted")
}

func (h *Handler) pauseCampaign(w http.ResponseWriter, r *http.Request) {
	h.setStatus(w, r, "paused")
}

func (h *Handler) resumeCampaign(w http.ResponseWriter, r *http.Request) {
	h.setStatus(w, r, "active")
}

func (h *Handler) setStatus(w http.ResponseWriter, r *http.Request, status string) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.SetCampaignStatus(r.Context(), currentUser(r).ID, id, status); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]string{"status": status})
}

func (h *Handler) campaignStats(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	from, to := dateRange(r)
	data, err := h.svc.CampaignStats(r.Context(), currentUser(r).ID, id, from, to)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, data)
}

func (h *Handler) integration(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	data, err := h.svc.IntegrationInstructions(r.Context(), currentUser(r).ID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, data)
}

func (h *Handler) rotate(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	secret, err := h.svc.RotateCredential(r.Context(), currentUser(r).ID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]string{"secret": secret})
}

func (h *Handler) currentSub(w http.ResponseWriter, r *http.Request) {
	sub, err := h.svc.CurrentSubscription(r.Context(), currentUser(r).ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, sub)
}

func (h *Handler) subHistory(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.SubscriptionHistory(r.Context(), currentUser(r).ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) checkout(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PlanID string `json:"plan_id"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	id, err := uuid.Parse(body.PlanID)
	if err != nil {
		writeErr(w, &app.Error{Status: 422, Code: "invalid_plan", Message: "Choose a plan"})
		return
	}
	invoice, err := h.svc.Checkout(r.Context(), currentUser(r).ID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": invoice})
}

func (h *Handler) payments(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListInvoices(r.Context(), currentUser(r).ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) payment(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	item, err := h.svc.GetInvoice(r.Context(), currentUser(r).ID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, item)
}

func (h *Handler) ingest(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeErr(w, err)
		return
	}
	decision, err := h.svc.IngestEvent(r.Context(), r.Header.Get("X-ATM-Key"), r.Header.Get("X-ATM-Timestamp"), r.Header.Get("X-ATM-Signature"), body, clientIP(r, h.cfg.TrustedProxy))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, decision)
}

func (h *Handler) adminOverview(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.AdminOverview(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, data)
}

func (h *Handler) adminUsers(w http.ResponseWriter, r *http.Request) {
	users, total, err := h.svc.SearchUsers(r.Context(), pageFrom(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": users, "total": total})
}

func (h *Handler) adminUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	user, err := h.svc.GetUser(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, user)
}

func (h *Handler) suspendUser(w http.ResponseWriter, r *http.Request) {
	h.userStatus(w, r, "suspended")
}

func (h *Handler) reactivateUser(w http.ResponseWriter, r *http.Request) {
	h.userStatus(w, r, "active")
}

func (h *Handler) userStatus(w http.ResponseWriter, r *http.Request, status string) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.SetUserStatus(r.Context(), currentUser(r).ID, id, status); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]string{"status": status})
}

func (h *Handler) revokeSessions(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.RevokeSessions(r.Context(), currentUser(r).ID, id); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]bool{"revoked": true})
}

func (h *Handler) grant(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var body struct {
		PlanID string `json:"plan_id"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	planID, err := uuid.Parse(body.PlanID)
	if err != nil {
		writeErr(w, &app.Error{Status: 422, Code: "invalid_plan", Message: "Choose a plan"})
		return
	}
	if err := h.svc.GrantSubscription(r.Context(), currentUser(r).ID, id, planID); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]bool{"granted": true})
}

func (h *Handler) extend(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var body struct {
		Days int `json:"days"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.ExtendSubscription(r.Context(), currentUser(r).ID, id, body.Days); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]bool{"extended": true})
}

func (h *Handler) userCampaigns(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	items, err := h.svc.ListCampaigns(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) userPayments(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	items, err := h.svc.ListInvoices(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) userSubscription(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	sub, err := h.svc.CurrentSubscription(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, sub)
}

func (h *Handler) adminCampaigns(w http.ResponseWriter, r *http.Request) {
	items, total, err := h.svc.AdminCampaigns(r.Context(), pageFrom(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items, "total": total})
}

func (h *Handler) adminCampaignStats(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	from, to := dateRange(r)
	data, err := h.svc.AdminCampaignStats(r.Context(), id, from, to)
	if err != nil {
		// Administrators can read any campaign. Fall back to the internal stats helper via the owner's lookup.
		writeErr(w, err)
		return
	}
	writeData(w, data)
}

func (h *Handler) adminSuspendCampaign(w http.ResponseWriter, r *http.Request) {
	h.adminCampaignStatus(w, r, "suspended")
}

func (h *Handler) adminReactivateCampaign(w http.ResponseWriter, r *http.Request) {
	h.adminCampaignStatus(w, r, "active")
}

func (h *Handler) adminDeleteCampaign(w http.ResponseWriter, r *http.Request) {
	h.adminCampaignStatus(w, r, "deleted")
}

func (h *Handler) adminCampaignStatus(w http.ResponseWriter, r *http.Request, status string) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.AdminSetCampaign(r.Context(), currentUser(r).ID, id, status); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]string{"status": status})
}

func (h *Handler) adminPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := h.svc.ListPlans(r.Context(), true)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, plans)
}

func (h *Handler) createPlan(w http.ResponseWriter, r *http.Request) {
	input, err := planInput(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	plan, err := h.svc.SavePlan(r.Context(), currentUser(r).ID, nil, input)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": plan})
}

func (h *Handler) updatePlan(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	input, err := planInput(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	plan, err := h.svc.SavePlan(r.Context(), currentUser(r).ID, &id, input)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, plan)
}

func (h *Handler) enablePlan(w http.ResponseWriter, r *http.Request) {
	h.planEnabled(w, r, true)
}

func (h *Handler) disablePlan(w http.ResponseWriter, r *http.Request) {
	h.planEnabled(w, r, false)
}

func (h *Handler) planEnabled(w http.ResponseWriter, r *http.Request, enabled bool) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.SetPlanEnabled(r.Context(), currentUser(r).ID, id, enabled); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]bool{"enabled": enabled})
}

func (h *Handler) adminPayments(w http.ResponseWriter, r *http.Request) {
	items, total, err := h.svc.AdminInvoices(r.Context(), pageFrom(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items, "total": total})
}

func (h *Handler) exportPayments(w http.ResponseWriter, r *http.Request) {
	raw, err := h.svc.ExportInvoices(r.Context(), pageFrom(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=payments.csv")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (h *Handler) adminPayment(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	item, err := h.svc.AdminGetInvoice(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, item)
}

func (h *Handler) reconcile(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var body struct {
		TransactionID string `json:"transaction_id"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	txID, err := uuid.Parse(body.TransactionID)
	if err != nil {
		writeErr(w, &app.Error{Status: 422, Code: "invalid_transaction", Message: "Choose a stored transaction"})
		return
	}
	item, err := h.svc.ReconcileInvoice(r.Context(), currentUser(r).ID, id, txID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, item)
}

func (h *Handler) simulate(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var body struct {
		Outcome string `json:"outcome"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	item, err := h.svc.SimulatePayment(r.Context(), currentUser(r).ID, id, body.Outcome)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, item)
}

func (h *Handler) wallets(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.WalletAddresses(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	counts := h.svc.WalletCounts(r.Context())
	writeData(w, map[string]any{
		"addresses":     items,
		"counts":        counts,
		"sweep_enabled": false,
		"provider":      h.cfg.WalletProvider,
	})
}

func (h *Handler) importWallets(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Addresses []string `json:"addresses"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	count, err := h.svc.ImportAddresses(r.Context(), currentUser(r).ID, body.Addresses)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]int{"inserted": count})
}

func (h *Handler) blocklist(w http.ResponseWriter, r *http.Request) {
	h.ipList(w, r, "block")
}

func (h *Handler) allowlist(w http.ResponseWriter, r *http.Request) {
	h.ipList(w, r, "allow")
}

func (h *Handler) proxylist(w http.ResponseWriter, r *http.Request) {
	h.ipList(w, r, "proxy")
}

func (h *Handler) ipList(w http.ResponseWriter, r *http.Request, list string) {
	items, err := h.svc.IPList(r.Context(), list)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) abuseImports(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.IPImportHistory(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) importAbuse(w http.ResponseWriter, r *http.Request) {
	var body struct {
		List string `json:"list"`
		Text string `json:"text"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	result, err := h.svc.ImportIPList(r.Context(), currentUser(r).ID, body.List, body.Text)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, result)
}

func (h *Handler) deleteAbuse(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, &app.Error{Status: 422, Code: "invalid_id", Message: "Invalid id"})
		return
	}
	if err := h.svc.DeleteIP(r.Context(), currentUser(r).ID, id, chi.URLParam(r, "list")); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]bool{"deleted": true})
}

func (h *Handler) adminSettings(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.Settings(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, data)
}

func (h *Handler) updateSettings(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.UpdateSettings(r.Context(), currentUser(r).ID, body); err != nil {
		writeErr(w, err)
		return
	}
	h.adminSettings(w, r)
}

func (h *Handler) adminAnnouncements(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListAnnouncements(r.Context(), true)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) saveAnnouncement(w http.ResponseWriter, r *http.Request) {
	item, err := announcementFrom(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	saved, err := h.svc.SaveAnnouncement(r.Context(), currentUser(r).ID, nil, item.Title, item.Body, item.Audience, item.Published)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": saved})
}

func (h *Handler) patchAnnouncement(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	item, err := announcementFrom(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	saved, err := h.svc.SaveAnnouncement(r.Context(), currentUser(r).ID, &id, item.Title, item.Body, item.Audience, item.Published)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, saved)
}

func (h *Handler) audit(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.AuditLog(r.Context(), pageFrom(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) adminHealth(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.SystemHealth(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, data)
}

func (h *Handler) authenticated(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(app.SessionCookie)
		if err != nil {
			writeErr(w, &app.Error{Status: 401, Code: "unauthenticated", Message: "Sign in to continue"})
			return
		}
		user, csrfHash, err := h.svc.UserFromSession(r.Context(), cookie.Value)
		if err != nil {
			writeErr(w, err)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			header := r.Header.Get("X-CSRF-Token")
			if err := app.CheckCSRF(header, csrfHash); err != nil {
				writeErr(w, err)
				return
			}
		}
		next.ServeHTTP(w, r.WithContext(contextWithUser(r.Context(), user)))
	})
}

func (h *Handler) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := currentUser(r)
		if user.Role != "administrator" {
			writeErr(w, &app.Error{Status: 403, Code: "forbidden", Message: "Administrator access is required"})
			return
		}
		if h.cfg.Production() && !user.TOTPEnabled {
			writeErr(w, &app.Error{Status: 403, Code: "totp_enrollment_required", Message: "Enable two-factor authentication before using administrator tools"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) requireCustomerTOTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) maintenanceGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h.svc.Maintenance(r.Context()) && currentUser(r).Role != "administrator" && !strings.HasPrefix(r.URL.Path, "/api/v1/auth/") {
			writeErr(w, &app.Error{Status: 503, Code: "maintenance", Message: "The service is temporarily unavailable"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) setSession(w http.ResponseWriter, session app.Session) {
	secure := h.cfg.CookieSecure
	http.SetCookie(w, &http.Cookie{Name: app.SessionCookie, Value: session.Token, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: 7 * 24 * 3600})
	http.SetCookie(w, &http.Cookie{Name: app.CSRFCookie, Value: session.CSRF, Path: "/", HttpOnly: false, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: 7 * 24 * 3600})
}

func (h *Handler) clearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: app.SessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	http.SetCookie(w, &http.Cookie{Name: app.CSRFCookie, Value: "", Path: "/", MaxAge: -1})
}

func (h *Handler) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) cors(next http.Handler) http.Handler {
	allowed := map[string]struct{}{}
	for _, origin := range h.cfg.CORSOrigins {
		allowed[origin] = struct{}{}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if _, ok := allowed[origin]; ok {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token, X-ATM-Key, X-ATM-Timestamp, X-ATM-Signature")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func decode(r *http.Request, dest any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dest); err != nil {
		return &app.Error{Status: 400, Code: "invalid_json", Message: "The request body is invalid"}
	}
	return nil
}

func writeData(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, map[string]any{"data": data})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeErr(w http.ResponseWriter, err error) {
	var appErr *app.Error
	if errors.As(err, &appErr) {
		writeJSON(w, appErr.Status, map[string]any{"error": map[string]string{"code": appErr.Code, "message": appErr.Message}})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]any{"error": map[string]string{"code": "internal", "message": "Something went wrong"}})
}

func parseID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return uuid.Nil, &app.Error{Status: 422, Code: "invalid_id", Message: "Invalid id"}
	}
	return id, nil
}

func pageFrom(r *http.Request) app.Page {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	return app.Page{Query: r.URL.Query().Get("q"), Status: r.URL.Query().Get("status"), Limit: limit, Offset: offset}
}

func dateRange(r *http.Request) (time.Time, time.Time) {
	from, _ := time.Parse("2006-01-02", r.URL.Query().Get("from"))
	to, _ := time.Parse("2006-01-02", r.URL.Query().Get("to"))
	return from, to
}

func planInput(r *http.Request) (app.PlanInput, error) {
	var body struct {
		DisplayName   string `json:"display_name"`
		Duration      string `json:"duration"`
		CampaignLimit *int32 `json:"campaign_limit"`
		Price         string `json:"price"`
		Enabled       bool   `json:"enabled"`
		DisplayOrder  int    `json:"display_order"`
	}
	if err := decode(r, &body); err != nil {
		return app.PlanInput{}, err
	}
	return app.PlanInput{DisplayName: body.DisplayName, Duration: body.Duration, CampaignLimit: body.CampaignLimit, Price: body.Price, Enabled: body.Enabled, DisplayOrder: body.DisplayOrder}, nil
}

func announcementFrom(r *http.Request) (app.Announcement, error) {
	var body app.Announcement
	if err := decode(r, &body); err != nil {
		return app.Announcement{}, err
	}
	return body, nil
}

func clientIP(r *http.Request, trusted bool, trustedProxies ...[]netip.Prefix) string {
	var proxies []netip.Prefix
	if len(trustedProxies) > 0 {
		proxies = trustedProxies[0]
	}
	return netpolicy.ResolveClientIP(r.RemoteAddr, r.Header, trusted, proxies)
}
