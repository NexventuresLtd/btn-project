import { useEffect, useState } from "react";

interface InstallEvent extends Event {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: "accepted" | "dismissed" }>;
}

// The browser fires `beforeinstallprompt` once, early; keep it so the menu can offer "Install app" whenever it mounts.
let deferred: InstallEvent | null = null;
const listeners = new Set<() => void>();
const notify = () => listeners.forEach((l) => l());

if (typeof window !== "undefined") {
  window.addEventListener("beforeinstallprompt", (e) => {
    e.preventDefault();
    deferred = e as InstallEvent;
    notify();
  });
  window.addEventListener("appinstalled", () => {
    deferred = null;
    notify();
  });
}

const standalone = () =>
  typeof window !== "undefined" &&
  (window.matchMedia("(display-mode: standalone)").matches || (navigator as unknown as { standalone?: boolean }).standalone === true);

const isIos = () => typeof navigator !== "undefined" && /iphone|ipad|ipod/i.test(navigator.userAgent);

/** Install-as-app state: `canPrompt` (Chrome / Edge / Android), `ios` (needs the Share-sheet instructions), `installed` (already running as the app). */
export function useInstallPrompt() {
  const [, tick] = useState(0);
  useEffect(() => {
    const l = () => tick((n) => n + 1);
    listeners.add(l);
    return () => void listeners.delete(l);
  }, []);
  const installed = standalone();
  return {
    installed,
    canPrompt: !installed && deferred !== null,
    ios: !installed && isIos(),
    async install() {
      if (!deferred) return false;
      const ev = deferred;
      await ev.prompt();
      const choice = await ev.userChoice;
      deferred = null;
      notify();
      return choice.outcome === "accepted";
    },
  };
}
