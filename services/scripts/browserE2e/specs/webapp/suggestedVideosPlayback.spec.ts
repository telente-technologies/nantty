import { expect, test } from "../../src/test.js";
import { logInThroughLoginPage } from "../../src/helpers/webappAuth.helper.js";

const startClipId = "clip_amaka_haul";

test.describe("suggested video playback", () => {
  test.use({ guardOptions: { allowConsoleErrors: [/status of 404.*(?:not-a-real-clip|\/bff\/realtime)/], allowServerErrors: [] } });

  test("rebinds the visible Reel after feedback and same-count stream replacement", async ({ page }) => {
    let startClip: Record<string, unknown> | undefined;
    let streamRequestCount = 0;
    let startPostRequestCount = 0;
    let replacementIds: string[] = [];

    await page.addInitScript(() => {
      const setInterval = window.setInterval.bind(window);
      const clearInterval = window.clearInterval.bind(window);
      window.setInterval = setInterval;
      window.clearInterval = clearInterval;
      HTMLMediaElement.prototype.play = function () {
        this.dataset.playRequested = "true";
        return Promise.resolve();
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
      const response = await route.fetch();
      startClip = await response.json();
      await route.fulfill({ response, json: startClip });
    });
    await page.route("**/bff/api/v1/clips**", async (route) => {
      const response = await route.fetch();
      const pageData = await response.json() as { data: Record<string, unknown>[]; nextCursor: string | null };
      const choices = pageData.data.filter((clip) => clip.id !== startClipId);
      const selected = streamRequestCount === 0 ? [startClip, choices[0]] : [choices[1]];
      streamRequestCount += 1;
      replacementIds = selected.map((clip) => String(clip?.id));
      await route.fulfill({ response, json: { ...pageData, data: selected, nextCursor: null } });
    });
    await page.route("**/_next/image**", (route) => route.fulfill({ status: 200, contentType: "image/svg+xml", body: "<svg xmlns=\"http://www.w3.org/2000/svg\"/>" }));

    await logInThroughLoginPage(page, "testnantty@yahoo.com", "playback-test-password");
    await page.goto(`/videos/suggested?start=${startClipId}`);
    const startingCard = page.locator(`[data-clip-id="${startClipId}"]`);
    await expect(startingCard).toBeVisible();
    await expect(startingCard.locator("video")).toHaveAttribute("data-play-requested", "true");
    const retainedClipId = replacementIds[1];
    await page.getByRole("button", { name: "More options" }).first().click();
    await page.getByRole("menuitem", { name: "Not interested in this post" }).click();
    await expect(page.locator(`[data-clip-id="${retainedClipId}"]`)).toBeVisible();

    await page.locator(`[data-clip-id="${retainedClipId}"]`).evaluate(async (_card, id) => {
      const fiberKey = Object.keys(_card).find((key) => key.startsWith("__reactFiber$"));
      let fiber = fiberKey
        ? (_card as unknown as Record<string, { return: unknown; memoizedProps?: { client?: { refetchQueries?: (filters: unknown) => Promise<void> } } }>)[fiberKey]
        : undefined;
      while (fiber && typeof fiber.memoizedProps?.client?.refetchQueries !== "function") fiber = fiber.return as typeof fiber;
      const client = fiber?.memoizedProps?.client;
      if (!client?.refetchQueries) throw new Error("Mounted query client was not found");
      await client.refetchQueries({ queryKey: ["suggestedVideos", "start", id], exact: true, type: "active" });
      await client.refetchQueries({ queryKey: ["suggestedVideos", "stream", id], exact: true, type: "active" });
    }, startClipId);
    await expect.poll(() => replacementIds[0] !== startClipId ? replacementIds[0] : "").toBeTruthy();
    await expect.poll(() => streamRequestCount).toBe(2);
    const replacementId = replacementIds[0];
    expect(replacementId).not.toBe(retainedClipId);
    expect(startPostRequestCount).toBe(1);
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
