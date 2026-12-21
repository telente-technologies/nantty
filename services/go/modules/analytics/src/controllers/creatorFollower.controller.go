package controllers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/store"
	"nantty/modules/analytics/src/types"
	"nantty/platform/httpserver"
)

func (c AnalyticsController) RecordFollowerManifest(w http.ResponseWriter, r *http.Request) {
	var input types.CreatorFollowerManifest
	// Complete manifests can exceed the default 1 MiB JSON limit.
	r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		httpserver.WriteErrorResponse(w, r, c.Logger, httpserver.NewApiError(http.StatusBadRequest, "INVALID_FOLLOWER_MANIFEST", "Invalid or oversized manifest."))
		return
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		httpserver.WriteErrorResponse(w, r, c.Logger, httpserver.NewApiError(http.StatusBadRequest, "INVALID_FOLLOWER_MANIFEST", "Unexpected trailing data."))
		return
	}
	inserted, err := c.Service.RecordFollowerManifest(r.Context(), input)
	c.followerWriteResult(w, r, inserted, err)
}
func (c AnalyticsController) RecordFollowerFraud(w http.ResponseWriter, r *http.Request) {
	var input types.CreatorFollowerFraudEvidence
	if err := httpserver.DecodeJsonBodyRejectingUnknownFields(w, r, &input); err != nil {
		httpserver.WriteErrorResponse(w, r, c.Logger, err)
		return
	}
	inserted, err := c.Service.RecordFollowerFraud(r.Context(), input)
	c.followerWriteResult(w, r, inserted, err)
}
func (c AnalyticsController) followerWriteResult(w http.ResponseWriter, r *http.Request, inserted bool, err error) {
	if errors.Is(err, store.ErrEvidenceConflict) {
		err = httpserver.NewApiError(http.StatusConflict, "FOLLOWER_EVIDENCE_CONFLICT", "Evidence ID, revision or relationship binding conflicts.")
	}
	if err != nil {
		httpserver.WriteErrorResponse(w, r, c.Logger, err)
		return
	}
	httpserver.WriteJsonResponse(w, http.StatusAccepted, map[string]bool{"inserted": inserted})
}
func (c AnalyticsController) FollowerAggregate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("creatorId"))
	if err != nil {
		httpserver.WriteErrorResponse(w, r, c.Logger, httpserver.NewApiError(http.StatusBadRequest, "INVALID_CREATOR", "Invalid creator ID."))
		return
	}
	result, err := c.Service.FollowerAggregate(r.Context(), id)
	if err != nil {
		httpserver.WriteErrorResponse(w, r, c.Logger, err)
		return
	}
	httpserver.WriteJsonResponse(w, http.StatusOK, result)
}
