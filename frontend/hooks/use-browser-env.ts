import { useCallback, useSyncExternalStore } from "react";

const noopSubscribe = () => () => {};

const serverFalse = () => false;

export function useMediaQuery(query: string) {
  const subscribe = useCallback(
    (onChange: () => void) => {
      if (typeof window === "undefined" || !window.matchMedia) {
        return () => {};
      }
      const mql = window.matchMedia(query);
      mql.addEventListener("change", onChange);
      return () => mql.removeEventListener("change", onChange);
    },
    [query],
  );

  const getSnapshot = useCallback(() => {
    if (typeof window === "undefined" || !window.matchMedia) return false;
    return window.matchMedia(query).matches;
  }, [query]);

  return useSyncExternalStore(subscribe, getSnapshot, serverFalse);
}

export function useIsStandalone() {
  return useMediaQuery("(display-mode: standalone)");
}

interface WindowWithMSStream extends Window {
  MSStream?: unknown;
}

const getIsIOS = () => {
  if (typeof window === "undefined") return false;
  return (
    /iPad|iPhone|iPod/.test(navigator.userAgent) &&
    !(window as WindowWithMSStream).MSStream
  );
};

export function useIsIOS() {
  return useSyncExternalStore(noopSubscribe, getIsIOS, serverFalse);
}
