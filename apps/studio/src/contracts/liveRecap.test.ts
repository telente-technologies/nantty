import assert from "node:assert/strict";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, it } from "node:test";

import { LiveEarningsPanel } from "@/components/live/liveEarningsPanel";

describe("live recap", () => {
  const earnings = { coins: 25, creatorCoins: 20, donationCount: 2, donorCount: 1, topDonors: [{ userId: "fan", username: "ada", name: "Ada", avatarUrl: null, coins: 25 }] };
  it("shows loading rather than live metrics while the ended recap loads", () => {
    const html = renderToStaticMarkup(createElement(LiveEarningsPanel, { earnings, viewers: 0, peakViewers: 7, ended: true, loading: true }));
    assert.match(html, /Loading analytics/);
    assert.doesNotMatch(html, /Watching now/);
    const unavailable = renderToStaticMarkup(createElement(LiveEarningsPanel, { earnings, viewers: 0, peakViewers: 7, ended: true }));
    assert.doesNotMatch(unavailable, /Watching now|Coins donated|Your coin share/);
  });
  it("groups recorded metrics and makes unavailable growth explicit", () => {
    const analytics = { liveId: "live", uniqueViewers: 8, peakViewers: 7, comments: 4, uniqueCommenters: 2, stageGuests: 1, productsAdded: 3, newFollowers: null, startedAt: null, endedAt: null, durationSeconds: 60, totalWatchSeconds: 240, averageWatchSeconds: 30 };
    const html = renderToStaticMarkup(createElement(LiveEarningsPanel, { earnings, viewers: 0, peakViewers: 7, ended: true, analytics }));
    for (const label of ["Audience", "Engagement", "Revenue", "Growth", "People who commented", "Stage guests", "Donors", "Unavailable"]) assert.match(html, new RegExp(label));
  });
  it("shows watch time and ranks top donors by coins", () => {
    const analytics = { liveId: "live", uniqueViewers: 8, peakViewers: 7, comments: 4, uniqueCommenters: 2, stageGuests: 1, productsAdded: 3, newFollowers: 2, startedAt: null, endedAt: null, durationSeconds: 60, totalWatchSeconds: 240, averageWatchSeconds: 30 };
    const html = renderToStaticMarkup(createElement(LiveEarningsPanel, { earnings, viewers: 0, peakViewers: 7, ended: true, analytics }));
    assert.match(html, /Watch time/);
    assert.match(html, /4m 0s/);
    assert.match(html, /Average watch time/);
    assert.match(html, /Top donors/);
    assert.match(html, /Ada/);
    const empty = renderToStaticMarkup(createElement(LiveEarningsPanel, { earnings: { ...earnings, topDonors: [] }, viewers: 0, peakViewers: 7, ended: true, analytics }));
    assert.match(empty, /No coin donations during this live/);
  });
});
