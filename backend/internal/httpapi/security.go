package httpapi

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"adtrafficmonitor/internal/app"
	"adtrafficmonitor/internal/secpolicy"
)

func (h *Handler) optionalSessionUser(r *http.Request) *app.User {
	cookie, err := r.Cookie(app.SessionCookie)
	if err != nil {
		return nil
	}
	user, _, err := h.svc.UserFromSession(r.Context(), cookie.Value)
	if err != nil {
		return nil
	}
	return &user
}

func (h *Handler) submitSupportTicket(w http.ResponseWriter, r *http.Request) {
	var body app.SupportTicketInput
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	caller := h.optionalSessionUser(r)
	ticket, err := h.svc.SubmitSupportTicket(r.Context(), caller, body, clientIP(r, h.cfg.TrustedProxy), r.UserAgent())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": ticket})
}

func (h *Handler) customerSupportTickets(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListCustomerSupportTickets(r.Context(), currentUser(r).ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) campaignSecurityEvents(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	deniedOnly := strings.EqualFold(r.URL.Query().Get("denied_only"), "true")
	items, err := h.svc.CampaignSecurityEvents(r.Context(), currentUser(r).ID, id, deniedOnly, pageFrom(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) campaignSecurityRules(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if _, err := h.svc.GetCampaign(r.Context(), currentUser(r).ID, id); err != nil {
		writeErr(w, err)
		return
	}
	items, err := h.svc.ListSecurityRules(r.Context(), &id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) createCampaignSecurityRule(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if _, err := h.svc.GetCampaign(r.Context(), currentUser(r).ID, id); err != nil {
		writeErr(w, err)
		return
	}
	input, err := securityRuleFrom(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	input.CampaignID = &id
	saved, err := h.svc.SaveSecurityRule(r.Context(), currentUser(r).ID, nil, input)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": saved})
}

func (h *Handler) updateCampaignSecurityRule(w http.ResponseWriter, r *http.Request) {
	campID, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if _, err := h.svc.GetCampaign(r.Context(), currentUser(r).ID, campID); err != nil {
		writeErr(w, err)
		return
	}
	ruleID, err := uuid.Parse(chi.URLParam(r, "ruleId"))
	if err != nil {
		writeErr(w, &app.Error{Status: 422, Code: "invalid_id", Message: "Invalid rule id"})
		return
	}
	// Ensure rule belongs to this campaign before updating.
	existing, err := h.svc.ListSecurityRules(r.Context(), &campID)
	if err != nil {
		writeErr(w, err)
		return
	}
	owned := false
	for _, item := range existing {
		if item.ID == ruleID && item.CampaignID != nil && *item.CampaignID == campID {
			owned = true
			break
		}
	}
	if !owned {
		writeErr(w, &app.Error{Status: 404, Code: "not_found", Message: "Campaign security rule not found"})
		return
	}
	input, err := securityRuleFrom(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	input.CampaignID = &campID
	saved, err := h.svc.SaveSecurityRule(r.Context(), currentUser(r).ID, &ruleID, input)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, saved)
}

func (h *Handler) deleteCampaignSecurityRule(w http.ResponseWriter, r *http.Request) {
	campID, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if _, err := h.svc.GetCampaign(r.Context(), currentUser(r).ID, campID); err != nil {
		writeErr(w, err)
		return
	}
	ruleID, err := uuid.Parse(chi.URLParam(r, "ruleId"))
	if err != nil {
		writeErr(w, &app.Error{Status: 422, Code: "invalid_id", Message: "Invalid rule id"})
		return
	}
	uid := currentUser(r).ID
	if err := h.svc.DeleteSecurityRule(r.Context(), uid, ruleID, &uid); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]bool{"deleted": true})
}

func (h *Handler) adminSecurityRules(w http.ResponseWriter, r *http.Request) {
	var campPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("campaign_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			writeErr(w, &app.Error{Status: 422, Code: "invalid_id", Message: "Invalid campaign id"})
			return
		}
		campPtr = &parsed
	}
	items, err := h.svc.ListSecurityRules(r.Context(), campPtr)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) createAdminSecurityRule(w http.ResponseWriter, r *http.Request) {
	input, err := securityRuleFrom(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	saved, err := h.svc.SaveSecurityRule(r.Context(), currentUser(r).ID, nil, input)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": saved})
}

func (h *Handler) updateAdminSecurityRule(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	input, err := securityRuleFrom(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	saved, err := h.svc.SaveSecurityRule(r.Context(), currentUser(r).ID, &id, input)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, saved)
}

func (h *Handler) deleteAdminSecurityRule(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.DeleteSecurityRule(r.Context(), currentUser(r).ID, id, nil); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]bool{"deleted": true})
}

func (h *Handler) listUARules(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListSuspiciousUARules(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) createUARule(w http.ResponseWriter, r *http.Request) {
	input, err := uaRuleFrom(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	saved, err := h.svc.SaveSuspiciousUARule(r.Context(), currentUser(r).ID, nil, input)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": saved})
}

func (h *Handler) updateUARule(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	input, err := uaRuleFrom(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	saved, err := h.svc.SaveSuspiciousUARule(r.Context(), currentUser(r).ID, &id, input)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, saved)
}

func (h *Handler) deleteUARule(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.svc.DeleteSuspiciousUARule(r.Context(), currentUser(r).ID, id); err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, map[string]bool{"deleted": true})
}

func (h *Handler) adminSecurityEvents(w http.ResponseWriter, r *http.Request) {
	var campPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("campaign_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			writeErr(w, &app.Error{Status: 422, Code: "invalid_id", Message: "Invalid campaign id"})
			return
		}
		campPtr = &parsed
	}
	deniedOnly := strings.EqualFold(r.URL.Query().Get("denied_only"), "true")
	items, err := h.svc.SecurityEvents(r.Context(), campPtr, deniedOnly, pageFrom(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, items)
}

func (h *Handler) adminSupportTickets(w http.ResponseWriter, r *http.Request) {
	items, total, err := h.svc.AdminListSupportTickets(r.Context(), pageFrom(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items, "total": total})
}

func (h *Handler) adminUpdateSupportTicket(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var body struct {
		Status     string `json:"status"`
		AdminNotes string `json:"admin_notes"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, err)
		return
	}
	updated, err := h.svc.AdminUpdateSupportTicket(r.Context(), currentUser(r).ID, id, body.Status, body.AdminNotes)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeData(w, updated)
}

func securityRuleFrom(r *http.Request) (app.SecurityRuleRecord, error) {
	var body struct {
		CampaignID    *string                  `json:"campaign_id"`
		Name          string                   `json:"name"`
		Description   string                   `json:"description"`
		Action        string                   `json:"action"`
		LogicOperator string                   `json:"logic_operator"`
		Conditions    secpolicy.ConditionGroup `json:"conditions"`
		Priority      int                      `json:"priority"`
		Enabled       bool                     `json:"enabled"`
		DenialReason  string                   `json:"denial_reason"`
	}
	if err := decode(r, &body); err != nil {
		return app.SecurityRuleRecord{}, err
	}
	var campID *uuid.UUID
	if body.CampaignID != nil && strings.TrimSpace(*body.CampaignID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*body.CampaignID))
		if err != nil {
			return app.SecurityRuleRecord{}, &app.Error{Status: 422, Code: "invalid_id", Message: "Invalid campaign_id"}
		}
		campID = &parsed
	}
	return app.SecurityRuleRecord{
		CampaignID:    campID,
		Name:          body.Name,
		Description:   body.Description,
		Action:        body.Action,
		LogicOperator: body.LogicOperator,
		Conditions:    body.Conditions,
		Priority:      body.Priority,
		Enabled:       body.Enabled,
		DenialReason:  body.DenialReason,
	}, nil
}

func uaRuleFrom(r *http.Request) (app.SuspiciousUARuleRecord, error) {
	var body struct {
		Name          string `json:"name"`
		Pattern       string `json:"pattern"`
		MatchType     string `json:"match_type"`
		CaseSensitive bool   `json:"case_sensitive"`
		Enabled       bool   `json:"enabled"`
		Description   string `json:"description"`
	}
	if err := decode(r, &body); err != nil {
		return app.SuspiciousUARuleRecord{}, err
	}
	return app.SuspiciousUARuleRecord{
		Name:          body.Name,
		Pattern:       body.Pattern,
		MatchType:     body.MatchType,
		CaseSensitive: body.CaseSensitive,
		Enabled:       body.Enabled,
		Description:   body.Description,
	}, nil
}
