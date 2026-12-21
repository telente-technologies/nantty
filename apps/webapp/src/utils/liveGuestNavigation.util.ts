const exitMessage = "Leave this live? You will lose your stage seat and your camera and microphone will stop.";

interface TraversalEvent extends Event {
  readonly navigationType: string;
}

export function installLiveGuestNavigationGuard(browser: Window): () => void {
  const liveUrl = browser.location.href;
  const liveState: unknown = browser.history.state;
  let approved = false;
  let traversalApproved = false;
  let approvalTimer: ReturnType<typeof setTimeout> | undefined;
  const approveUnload = () => {
    approved = true;
    clearTimeout(approvalTimer);
    approvalTimer = setTimeout(() => { approved = false; }, 0);
  };
  const ask = () => browser.confirm(exitMessage);
  const click = (event: MouseEvent) => {
    if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    const target = event.target;
    const anchor = target instanceof Element ? target.closest("a[href]") : null;
    if (!(anchor instanceof HTMLAnchorElement) || anchor.hasAttribute("download") || (anchor.target && anchor.target !== "_self")) return;
    const destination = new URL(anchor.href, liveUrl);
    const current = new URL(liveUrl);
    if (destination.origin === current.origin && destination.pathname === current.pathname && destination.search === current.search) return;
    if (!ask()) {
      event.preventDefault();
      event.stopImmediatePropagation();
      return;
    }
    approveUnload();
  };
  const navigate = (event: Event) => {
    const traversal = event as TraversalEvent;
    if (traversal.navigationType !== "traverse" || !event.cancelable) return;
    traversalApproved = ask();
    if (!traversalApproved) event.preventDefault();
    else approveUnload();
  };
  const popstate = (event: PopStateEvent) => {
    if (traversalApproved) {
      traversalApproved = false;
      return;
    }
    const destination = new URL(browser.location.href);
    const current = new URL(liveUrl);
    if (destination.origin === current.origin && destination.pathname === current.pathname && destination.search === current.search) return;
    if (ask()) {
      approveUnload();
      return;
    }
    event.stopImmediatePropagation();
    browser.history.pushState(liveState, "", liveUrl);
  };
  const unload = (event: BeforeUnloadEvent) => {
    if (approved) return;
    event.preventDefault();
    event.returnValue = "";
  };
  const navigation = (browser as Window & { navigation?: EventTarget }).navigation;
  browser.document.addEventListener("click", click, true);
  navigation?.addEventListener("navigate", navigate);
  browser.addEventListener("popstate", popstate, true);
  browser.addEventListener("beforeunload", unload);
  return () => {
    clearTimeout(approvalTimer);
    browser.document.removeEventListener("click", click, true);
    navigation?.removeEventListener("navigate", navigate);
    browser.removeEventListener("popstate", popstate, true);
    browser.removeEventListener("beforeunload", unload);
  };
}
