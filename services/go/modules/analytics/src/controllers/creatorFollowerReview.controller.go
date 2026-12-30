package controllers

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/store"
	"nantty/modules/analytics/src/types"
	"nantty/platform/httpserver"
	"nantty/platform/jwtauth"
)

func (c AnalyticsController) ReviewCreatorFollower(w http.ResponseWriter, r *http.Request) {
	principal, ok := jwtauth.PrincipalFromContext(r.Context())
	if !ok || principal.UserId == "" {
		httpserver.WriteJsonResponse(w, http.StatusUnauthorized, httpserver.ErrUnauthorized)
		return
	}
	creator, err := uuid.Parse(r.PathValue("creatorId"))
	if err != nil {
		httpserver.WriteErrorResponse(w, r, c.Logger, httpserver.NewApiError(http.StatusBadRequest, "INVALID_CREATOR", "Invalid creator ID."))
		return
	}
	var input types.CreatorFollowerReview
	if err := httpserver.DecodeJsonBodyRejectingUnknownFields(w, r, &input); err != nil {
		httpserver.WriteErrorResponse(w, r, c.Logger, err)
		return
	}
	result, err := c.Service.ReviewCreatorFollower(r.Context(), creator, principal.UserId, input)
	if errors.Is(err, store.ErrEvidenceConflict) {
		err = httpserver.NewApiError(http.StatusConflict, "FOLLOWER_REVIEW_CONFLICT", "Review conflicts with evidence or the current manifest.")
	}
	if err != nil {
		httpserver.WriteErrorResponse(w, r, c.Logger, err)
		return
	}
	httpserver.WriteJsonResponse(w, http.StatusOK, result)
}
