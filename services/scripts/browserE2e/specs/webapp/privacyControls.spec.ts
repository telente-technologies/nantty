import { createPublicPost } from "../../src/data/commerce.data.js";
import { logInThroughLoginPage } from "../../src/helpers/webappAuth.helper.js";
import { registerUser, uniqueSuffix, type UserActor } from "../../src/smokeBridge.js";
import { expect, test } from "../../src/test.js";

let author: UserActor;
let visitor: UserActor;
let postId: string;

test.beforeAll(async () => {
  author = await registerUser("privacyauthor");
  visitor = await registerUser("privacyvisitor");
  postId = await createPublicPost(author, `Privacy controls ${uniqueSuffix()}`);
});

test("reply settings restrict another viewer while preserving the author's controls", async ({ page }) => {
  await logInThroughLoginPage(page, author.email);
  await page.goto(`/post/${postId}`);
  await page.getByRole("button", { name: "Change", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Who can reply?" });
  await dialog.getByRole("radio", { name: /^Off/ }).click();
  await expect(dialog).toBeHidden();
  await expect(page.getByText("Who can reply:")).toContainText("Off");
  await page.context().clearCookies();
  await logInThroughLoginPage(page, visitor.email);
  await page.goto(`/post/${postId}`);
  await expect(page.getByRole("note", { name: "Who can reply?" })).toBeVisible();
  await expect(page.getByRole("button", { name: /Post your reply/ })).toHaveCount(0);
});

test("username controls expose follow, lists, mute and confirmed block", async ({ page }) => {
  await logInThroughLoginPage(page, visitor.email);
  await page.goto(`/post/${postId}`);
  await page.getByRole("button", { name: "More options" }).first().click();
  await page.getByRole("menuitem", { name: `@${author.username}` }).click();
  const dialog = page.getByRole("dialog", { name: `@${author.username}` });
  await dialog.getByRole("button", { name: "Follow", exact: true }).click();
  await expect(dialog.getByRole("button", { name: "Unfollow", exact: true })).toBeVisible();
  await dialog.getByRole("button", { name: "Unfollow", exact: true }).click();
  await expect(dialog.getByRole("button", { name: "Follow", exact: true })).toBeVisible();
  const lists = dialog.getByRole("region", { name: "Lists" });
  const listName = `Privacy ${uniqueSuffix()}`;
  await lists.getByLabel("New list name").fill(listName);
  await lists.getByRole("button", { name: "Create list" }).click();
  await lists.getByRole("button", { name: `Add to ${listName}` }).click();
  await lists.getByRole("button", { name: `Remove from ${listName}` }).click();
  await expect(lists.getByRole("button", { name: `Add to ${listName}` })).toBeVisible();
  await dialog.getByRole("button", { name: /^Mute/ }).click();
  await dialog.getByRole("button", { name: /^Unmute/ }).click();
  await expect(dialog.getByRole("button", { name: /^Mute/ })).toBeVisible();
  await dialog.getByRole("button", { name: "Block account" }).click();
  const confirm = page.getByRole("dialog", { name: "Block this account?" });
  await expect(confirm).toBeVisible();
  await confirm.getByRole("button", { name: "Cancel" }).click();
  await expect(confirm).toBeHidden();
  await dialog.getByRole("button", { name: "Block account" }).click();
  await confirm.getByRole("button", { name: "Block", exact: true }).click();
  await expect(dialog).toBeHidden();
});
