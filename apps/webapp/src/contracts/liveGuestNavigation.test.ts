import assert from "node:assert/strict";
import { test } from "node:test";

import { installLiveGuestNavigationGuard } from "../utils/liveGuestNavigation.util";

function fixture(accept: boolean) {
  const browser = new EventTarget();
  const navigation = new EventTarget();
  const document = new EventTarget();
  const location = { href: "https://web.example/live/one" };
  const state = { __NA: true, tree: ["live", "one"] };
  const restored: unknown[][] = [];
  let prompts = 0;
  Object.assign(browser, {
    document, navigation, location,
    history: { state, pushState: (...args: unknown[]) => { restored.push(args); location.href = String(args[2]); } },
    confirm: () => { prompts += 1; return accept; },
  });
  const cleanup = installLiveGuestNavigationGuard(browser as unknown as Window);
  return { browser, document, navigation, location, state, restored, cleanup, prompts: () => prompts };
}

test("cancelled browser Back is stopped before page cleanup can remove a guest seat", () => {
  const page = fixture(false);
  let removed = false;
  page.browser.addEventListener("popstate", () => { removed = true; });
  page.location.href = "https://web.example/user/host";
  page.browser.dispatchEvent(new Event("popstate"));
  assert.equal(removed, false);
  assert.equal(page.location.href, "https://web.example/live/one");
  assert.deepEqual(page.restored, [[page.state, "", "https://web.example/live/one"]]);
  page.cleanup();
});

test("confirmed browser Back proceeds without restoring the live URL", () => {
  const page = fixture(true);
  let removed = false;
  page.browser.addEventListener("popstate", () => { removed = true; });
  page.location.href = "https://web.example/product/one";
  page.browser.dispatchEvent(new Event("popstate"));
  assert.equal(removed, true);
  assert.equal(page.restored.length, 0);
  page.cleanup();
});

test("cancelled Navigation API traversal never commits; confirmed traversal prompts once", () => {
  for (const accept of [false, true]) {
    const page = fixture(accept);
    const event = new Event("navigate", { cancelable: true });
    Object.assign(event, { navigationType: "traverse" });
    page.navigation.dispatchEvent(event);
    assert.equal(event.defaultPrevented, !accept);
    if (accept) {
      page.location.href = "https://web.example/";
      page.browser.dispatchEvent(new Event("popstate"));
    }
    assert.equal(page.prompts(), 1);
    page.cleanup();
  }
});

test("refresh and tab close prompt while on stage and listeners are removed on cleanup", () => {
  const page = fixture(false);
  const refresh = new Event("beforeunload", { cancelable: true });
  Object.defineProperty(refresh, "returnValue", { value: "", writable: true });
  page.browser.dispatchEvent(refresh);
  assert.equal(refresh.defaultPrevented, true);
  page.cleanup();
  const after = new Event("beforeunload", { cancelable: true });
  page.browser.dispatchEvent(after);
  assert.equal(after.defaultPrevented, false);
});

test("host and product links keep the guest on stage when navigation is cancelled", () => {
  const originals = ["Element", "HTMLAnchorElement"].map((key) => [key, Object.getOwnPropertyDescriptor(globalThis, key)] as const);
  class Anchor {
    target = "";
    constructor(readonly href: string) {}
    closest() { return this; }
    hasAttribute() { return false; }
  }
  Object.defineProperty(globalThis, "Element", { value: Anchor, configurable: true });
  Object.defineProperty(globalThis, "HTMLAnchorElement", { value: Anchor, configurable: true });
  try {
    for (const destination of ["/user/host", "/product/one"]) {
      for (const accept of [false, true]) {
        const page = fixture(accept);
        let navigated = false;
        page.document.addEventListener("click", () => { navigated = true; });
        const event = new Event("click", { cancelable: true });
        Object.defineProperty(event, "target", { value: new Anchor(`https://web.example${destination}`) });
        Object.assign(event, { button: 0 });
        page.document.dispatchEvent(event);
        assert.equal(event.defaultPrevented, !accept);
        assert.equal(navigated, accept);
        page.cleanup();
      }
    }
  } finally {
    for (const [key, descriptor] of originals) {
      if (descriptor) Object.defineProperty(globalThis, key, descriptor);
      else Reflect.deleteProperty(globalThis, key);
    }
  }
});
