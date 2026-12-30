package controllers

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/store"
	"nantty/modules/analytics/src/types"
	"nantty/platform/httpserver"
)

func (c AnalyticsController) RecordViewerVerification(w http.ResponseWriter, r *http.Request) {
	c.recordEvidence(w, r, "viewer_verification")
}
func (c AnalyticsController) RecordFraudClearance(w http.ResponseWriter, r *http.Request) {
	c.recordEvidence(w, r, "fraud_clearance")
}
func (c AnalyticsController) recordEvidence(w http.ResponseWriter, r *http.Request, kind string) {
	var e types.CreatorEvidence
	if err := httpserver.DecodeJsonBodyRejectingUnknownFields(w, r, &e); err != nil {
		httpserver.WriteErrorResponse(w, r, c.Logger, err)
		return
	}
	inserted, err := c.Service.RecordCreatorEvidence(r.Context(), kind, e)
	if errors.Is(err, store.ErrEvidenceConflict) {
		err = httpserver.NewApiError(http.StatusConflict, "EVIDENCE_CONFLICT", "Evidence ID or revision was reused with different data.")
	}
	if err != nil {
		httpserver.WriteErrorResponse(w, r, c.Logger, err)
		return
	}
	httpserver.WriteJsonResponse(w, http.StatusAccepted, map[string]bool{"inserted": inserted})
}
func (c AnalyticsController) CreatorImpressionAggregate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("creatorId"))
	if err != nil {
		httpserver.WriteErrorResponse(w, r, c.Logger, httpserver.NewApiError(http.StatusBadRequest, "INVALID_CREATOR", "Invalid creator ID."))
		return
	}
	result, err := c.Service.CreatorImpressionAggregate(r.Context(), id)
	if err != nil {
		httpserver.WriteErrorResponse(w, r, c.Logger, err)
		return
	}
	httpserver.WriteJsonResponse(w, http.StatusOK, result)
}
