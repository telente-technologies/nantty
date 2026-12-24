import { logInThroughLoginPage } from "../../src/helpers/webappAuth.helper.js";
import { expect, test } from "../../src/test.js";

test.skip(process.env["E2E_MOCK"] !== "1", "Requires the mock webapp");
test.use({ guardOptions: { allowConsoleErrors: [/status of 400 .*\/bff\/api\/v1\/chat\/settings$/, /status of 422 .*\/bff\/api\/v1\/chat\/keys\/devices\/[0-9a-f]+$/], allowServerErrors: [] } });

test.beforeEach(async ({ page }) => {
  await page.route("**/bff/api/v1/notifications/activity", (route) => route.fulfill({ status: 204 }));
  await page.route("**/bff/realtime", (route) => route.fulfill({ status: 200, json: {} }));
  await page.route("**/_next/image?**", async (route) => {
    const source = new URL(route.request().url()).searchParams.get("url") ?? "";
    if (source.startsWith("https://images.unsplash.com/")) {
      await route.fulfill({ contentType: "image/svg+xml", body: '<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>' });
    } else {
      await route.continue();
    }
  });
  await logInThroughLoginPage(page, "nantty@example.test");
  await page.goto("/chats/settings");
});

for (const setting of [
  { group: "Who can send you message requests", field: "messageRequestsFrom", choice: "People I follow" },
  { group: "Who can comment on your posts and reels", field: "commentAudience", choice: "People I follow" },
] as const) {
  test(`${setting.field} is saved and survives reload`, async ({ page }) => {
    const group = page.getByRole("group", { name: setting.group });
    const original = group.getByRole("radio", { name: /^Everyone/ });
    if (!(await original.isChecked())) {
      await original.click();
      await expect(original).toBeChecked();
      await expect(original).toBeEnabled();
    }
    const response = page.waitForResponse((result) => result.url().includes("/api/v1/chat/settings") && result.request().method() === "PATCH");
    await group.getByRole("radio", { name: new RegExp(`^${setting.choice}`) }).click();
    expect((await response).ok()).toBe(true);
    await page.reload();
    await expect(group.getByRole("radio", { name: new RegExp(`^${setting.choice}`) })).toBeChecked();
  });

  test(`${setting.field} reconciles a failed update`, async ({ page }) => {
    const group = page.getByRole("group", { name: setting.group });
    const original = group.getByRole("radio", { name: /^Everyone/ });
    if (!(await original.isChecked())) await original.click();
    await expect(original).toBeChecked();
    await expect(original).toBeEnabled();
    await page.route("**/bff/api/v1/chat/settings", async (route) => {
      if (route.request().method() === "PATCH") {
        await route.fulfill({ status: 400, contentType: "application/json", body: JSON.stringify({ message: "Setting was not saved." }) });
      } else {
        await route.continue();
      }
    });
    await group.getByRole("radio", { name: new RegExp(`^${setting.choice}`) }).click();
    await expect(page.getByText("Couldn’t confirm", { exact: false })).toBeVisible();
    await expect(original).toBeChecked();
  });
}
