export function oneEach(): (key: string, call: () => Promise<unknown>) => Promise<void> {
  const running = new Set<string>();
  return async (key, call) => {
    if (running.has(key)) return;
    running.add(key);
    try {
      await call();
    } finally {
      running.delete(key);
    }
  };
}
