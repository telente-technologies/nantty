package decideadforslot

import (
	"context"
	"fmt"

	"nantty/modules/ads/src/services"
	"nantty/modules/ads/src/types"
)

func (handler Handler) buildClaims(ctx context.Context, slot *slotContext, winner types.CandidateAd, outcome services.AuctionOutcome, pctrPpm int64, impressionId string, newReach bool) (services.AdTokenClaims, error) {
	rule := services.QualificationRuleForSlot(slot.command.Slot.Kind, winner.VideoDurationSeconds)
	claims := services.AdTokenClaims{
		ImpressionId: impressionId, AdId: winner.AdId, AdGroupId: winner.AdGroupId, CampaignId: winner.CampaignId, AccountId: winner.AccountId,
		UserId: slot.command.UserId, SessionId: slot.command.SessionId, Placement: slot.placement, SlotKind: slot.command.Slot.Kind,
		ContentId: slot.command.Slot.ContentId, Country: slot.command.Viewer.Country, Region: slot.command.Viewer.Region,
		Currency: winner.Currency, Timezone: winner.Timezone, Basis: outcome.Basis, PriceMicros: outcome.ClearingMicros, PctrPpm: pctrPpm,
		QualifyWatchMs: rule.WatchMs, QualifyVisiblePct: rule.VisiblePercent, NewReachToday: newReach, MultiplierBps: services.DefaultOriginalMultiplier,
	}
	if slot.command.Viewer.PersonalizedAds {
		claims.AgeBand, claims.Gender = slot.command.Viewer.AgeBand, slot.command.Viewer.Gender
	}
	eligible, err := handler.sharesRevenueWithCreator(ctx, slot)
	if err != nil {
		return services.AdTokenClaims{}, err
	}
	if eligible {
		claims.CreatorUserId, claims.AiGenerated = slot.signal.CreatorUserId, slot.signal.AiGenerated
		rows, share, err := handler.Container.Policies.VerifiedCreatorMonetizationPolicy(ctx)
		if err != nil {
			return services.AdTokenClaims{}, fmt.Errorf("load creator monetization policy: %w", err)
		}
		claims.CreatorShareBps, claims.MultiplierBps = services.ResolveCreatorShareWithDefault(rows, slot.signal.AiGenerated, slot.now, share)
	}
	return claims, nil
}

func (handler Handler) sharesRevenueWithCreator(ctx context.Context, slot *slotContext) (bool, error) {
	if slot.signal == nil || !slot.signal.MonetizationEligible || slot.signal.CreatorUserId == "" || slot.signal.CreatorUserId == slot.command.UserId {
		return false, nil
	}
	if !services.IsContentAdjacentSlot(slot.command.Slot.Kind) && slot.command.Slot.Kind != services.SlotFeedCommentThread {
		return false, nil
	}
	source := services.CreatorStandingSource{Database: handler.Container.Database, Schema: handler.Container.Settings.CreatorsSchema}
	paid, err := source.IsApproved(ctx, slot.signal.CreatorUserId)
	if err != nil {
		handler.Container.Logger.WarnContext(ctx, "creator standing lookup failed; declining ad", "error", err)
		return false, err
	}
	if !paid {
		return false, nil
	}
	holds := services.CreatorMonetisationHolds{Client: handler.Container.Client, Now: handler.Container.Now}
	paused, err := holds.PausedCreators(ctx, []string{slot.signal.CreatorUserId})
	if err != nil {
		handler.Container.Logger.WarnContext(ctx, "creator monetisation hold lookup failed; declining ad", "error", err)
		return false, err
	}
	return !paused[slot.signal.CreatorUserId], nil
}
