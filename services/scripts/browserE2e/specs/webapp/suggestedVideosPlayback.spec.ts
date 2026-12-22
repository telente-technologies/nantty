import { expect, test } from "../../src/test.js";
import { logInThroughLoginPage } from "../../src/helpers/webappAuth.helper.js";

const startClipId = "clip_amaka_haul";
const playbackClips = [startClipId, "clip_playback_retained", "clip_playback_replacement", "clip_playback_reconnected"].map((id) => ({
  id,
  kind: "clip",
  author: { id: "playback-author", name: "Playback Author", username: "playbackauthor", avatarUrl: null, verified: false, isCreator: false },
  createdAt: "2026-12-15T12:00:00.000Z",
  text: "A deterministic Reel playback fixture",
  media: [{ id: `media-${id}`, type: "video", url: `https://media.example/${id}.mp4`, posterUrl: null, width: 720, height: 1280, durationSeconds: 10, status: "ready" }],
  likes: 0,
  comments: 0,
  reposts: 0,
  shares: 0,
  views: 0,
  liked: false,
  bookmarked: false,
  isFollowingAuthor: false,
  friendsLiked: null,
  products: [],
  replyPolicy: "everyone",
  viewerCanReply: true,
  replyRestriction: null,
  durationSeconds: 10,
}));
const startingClip = playbackClips[0]!;
const retainedClip = playbackClips[1]!;
const replacementClip = playbackClips[2]!;
const reconnectedClip = playbackClips[3]!;

test.describe("suggested video playback", () => {
  test.use({ guardOptions: { allowConsoleErrors: [/status of 404.*(?:not-a-real-clip|\/bff\/realtime)/], allowServerErrors: [] } });

  test("rebinds the visible Reel after feedback and same-count stream replacement", async ({ page }) => {
    let streamRequestCount = 0;
    let startPostRequestCount = 0;
    let feedbackSubmitted = false;
    let reconnected = false;
    let replacementIds: string[] = [];

    await page.addInitScript(() => {
      const state = window as Window & { rejectStalePlays?: () => void; resumePlays?: () => void };
      const pending: Array<(reason: DOMException) => void> = [];
      let deferPlayback = true;
      state.resumePlays = () => { deferPlayback = false; };
      state.rejectStalePlays = () => {
        for (const reject of pending.splice(0)) reject(new DOMException("Playback denied", "NotAllowedError"));
      };
      HTMLMediaElement.prototype.play = function () {
        this.dataset.playRequested = "true";
        return deferPlayback ? new Promise<void>((_resolve, reject) => pending.push(reject)) : Promise.resolve();
      };
      HTMLMediaElement.prototype.pause = function () {
        this.dataset.playRequested = "false";
      };
    });
    await page.route((url) => !["localhost", "127.0.0.1"].includes(new URL(url).hostname), (route) =>
      route.fulfill({ status: 200, contentType: route.request().url().endsWith(".mp4") ? "video/mp4" : "image/jpeg", body: "" }),
    );
    await page.route("**/bff/api/v1/notifications/activity", (route) => route.fulfill({ status: 204 }));
    await page.route(`**/bff/api/v1/posts/${startClipId}`, async (route) => {
      startPostRequestCount += 1;
      await route.fulfill({ status: 200, json: startingClip });
    });
    await page.route("**/bff/api/v1/clips**", async (route) => {
      streamRequestCount += 1;
      const selected = reconnected ? [reconnectedClip] : feedbackSubmitted ? [replacementClip] : [startingClip, retainedClip];
      replacementIds = selected.map((clip) => clip.id);
      await route.fulfill({ status: 200, json: { data: selected, nextCursor: null } });
    });
    await page.route("**/bff/api/v1/feeds/feedback", async (route) => {
      expect(route.request().postDataJSON()).toEqual({ postId: startClipId, kind: "notInterested" });
      feedbackSubmitted = true;
      await route.fulfill({ status: 204 });
    });
    await page.route("**/_next/image**", (route) => route.fulfill({ status: 200, contentType: "image/svg+xml", body: "<svg xmlns=\"http://www.w3.org/2000/svg\"/>" }));

    const now = Date.now();
    await page.clock.setFixedTime(now);
    await logInThroughLoginPage(page, "testnantty@yahoo.com", "mock-password");
    const initialStream = page.waitForResponse((response) => response.url().includes("/bff/api/v1/clips"));
    await page.goto(`/videos/suggested?start=${startClipId}`);
    const startingCard = page.locator(`[data-clip-id="${startClipId}"]`);
    await expect(startingCard).toBeVisible();
    await expect(startingCard.locator("video")).toHaveAttribute("data-play-requested", "true");
    await page.evaluate(() => (window as Window & { resumePlays?: () => void }).resumePlays?.());
    await page.getByRole("button", { name: "Unmute videos" }).click();
    await page.evaluate(() => (window as Window & { rejectStalePlays?: () => void }).rejectStalePlays?.());
    await expect(startingCard.getByRole("button", { name: "Play clip" })).toHaveCount(0);
    await initialStream;
    const retainedClipId = retainedClip.id;
    await page.locator(`[data-clip-id="${retainedClipId}"]`).waitFor({ state: "attached" });
    await page.getByRole("button", { name: "More options" }).first().click();
    await page.getByRole("menuitem", { name: "Not interested in this post" }).click();
    await expect(startingCard).toHaveCount(0);
    await expect(page.locator(`[data-clip-id="${retainedClipId}"]`)).toBeVisible();
    await expect(page.locator(`[data-clip-id="${retainedClipId}"] video`)).toHaveAttribute("data-play-requested", "true");

    const requestsBeforeReconnect = streamRequestCount;
    reconnected = true;
    await page.clock.setFixedTime(now + 61_000);
    await page.evaluate(() => {
      window.dispatchEvent(new Event("offline"));
      window.dispatchEvent(new Event("online"));
    });
    await expect.poll(() => streamRequestCount).toBeGreaterThan(requestsBeforeReconnect);
    await expect.poll(() => replacementIds[0]).toBe(reconnectedClip.id);
    const replacementId = replacementIds[0];
    expect(replacementId).not.toBe(retainedClipId);
    expect(startPostRequestCount).toBe(1);
    await expect(startingCard).toHaveCount(0);
    await expect(page.locator(`[data-clip-id="${replacementId}"]`)).toBeVisible();
    await expect(page.locator(`[data-clip-id="${replacementId}"] video`)).toHaveAttribute("data-play-requested", "true");
  });

  test("keeps an unavailable starting Reel on its unavailable screen", async ({ page }) => {
    await page.route("**/_next/image**", (route) => route.fulfill({ status: 200, contentType: "image/svg+xml", body: "<svg xmlns=\"http://www.w3.org/2000/svg\"/>" }));
    await page.goto("/videos/suggested?start=not-a-real-clip");
    await expect(page.getByRole("heading", { name: "This video isn't available" })).toBeVisible();
    await expect(page.locator("[data-clip-id]")).toHaveCount(0);
  });
});
