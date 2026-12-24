import assert from "node:assert/strict";
import { it } from "node:test";
import { tryToParsePath } from "next/dist/lib/try-to-parse-path";
import { Children, isValidElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";

import config from "../../next.config";
import { LiveCaptureNotice } from "../components/live/liveCaptureNotice";
import { capturePolicyReloadNotice } from "./liveCapturePolicy.util";

it("grants capture only to the live document and leaves other permissions disabled", async () => {
  const routes = await config.headers!();
  const live = routes.find((route) => route.source === "/live/:liveId");
  assert.equal(live?.headers.find((header) => header.key === "Permissions-Policy")?.value, "camera=(self), microphone=(self), geolocation=(), payment=()");
  const baseline = routes.find((route) => route.source.includes("live/[^/]+"));
  assert.equal(baseline?.headers.find((header) => header.key === "Permissions-Policy")?.value, "camera=(), microphone=(), geolocation=(), payment=()");
  const matcher = new RegExp(tryToParsePath(baseline!.source).regexStr!);
  assert.equal(matcher.test("/live/123"), false);
  assert.equal(matcher.test("/live/123/"), false);
  assert.equal(matcher.test("/live/123/other"), true);
  assert.equal(matcher.test("/settings"), true);
});

it("prompts for a document reload before blocked microphone or camera capture", () => {
  const features: string[] = [];
  const denied = { featurePolicy: { allowsFeature: (feature: string) => { features.push(feature); return false; } } };
  assert.match(capturePolicyReloadNotice(denied, "audio") ?? "", /microphone.*Reload the live page/);
  assert.match(capturePolicyReloadNotice(denied, "video") ?? "", /camera.*Reload the live page/);
  assert.deepEqual(features, ["microphone", "camera"]);
  assert.equal(capturePolicyReloadNotice({ permissionsPolicy: { allowsFeature: () => true } }, "audio"), null);
  assert.equal(capturePolicyReloadNotice({}, "video"), null);
});

it("offers an explicit reload action in the capture error", () => {
  let reloaded = false;
  const notice = LiveCaptureNotice({ message: "Reload the live page", className: "notice", onReload: () => { reloaded = true; } });
  const markup = renderToStaticMarkup(notice);
  assert.match(markup, /role="alert"/);
  assert.match(markup, /Reload live/);
  const button = Children.toArray(notice.props.children).find((child) => isValidElement<{ onClick?: () => void }>(child) && child.type === "button");
  assert.ok(isValidElement<{ onClick: () => void }>(button));
  button.props.onClick();
  assert.equal(reloaded, true);
});
