export function createLivePresence(actions: {
  readonly join: (liveId: string) => Promise<unknown>;
  readonly leaveStage: (liveId: string) => Promise<unknown>;
  readonly leaveLive: (liveId: string) => Promise<unknown>;
}) {
  const entries = new Map<string, { count: number; queue: Promise<void> }>();
  return {
    acquire(key: string, liveId: string) {
      const entry = entries.get(key) ?? { count: 0, queue: Promise.resolve() };
      entries.set(key, entry);
      entry.count += 1;
      if (entry.count === 1) entry.queue = entry.queue.then(() => actions.join(liveId)).then(() => undefined).catch(() => undefined);
      let released = false;
      return (guest: boolean) => {
        if (released) return;
        released = true;
        entry.count -= 1;
        entry.queue = entry.queue.then(async () => {
          if (entry.count) return;
          if (guest) await actions.leaveStage(liveId).catch(() => undefined);
          await actions.leaveLive(liveId).catch(() => undefined);
          if (!entry.count) entries.delete(key);
        });
      };
    },
  };
}
