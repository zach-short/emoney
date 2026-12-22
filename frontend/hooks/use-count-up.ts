"use client";

import { animate, useReducedMotion } from "motion/react";
import { useEffect, useState } from "react";

export const COUNT_UP_MS = 450;
export const COUNT_UP_CAP_MS = 600;
export const TINT_HOLD_MS = 900;
export const TINT_FADE_MS = 300;

export type MoneyDirection = "in" | "out";
export type BalanceTint = { direction: MoneyDirection; phase: "hold" | "fade" };

type Change = {
  identity: string | undefined;
  from: number | null;
  to: number | null;
  n: number;
  counts: boolean;
};

const isMove = (c: Change) => c.from !== null && c.to !== null && c.from !== c.to;

export function useCountUp(
  value: number | null | undefined,
  identity: string | undefined
): { display: number | null; tint: BalanceTint | null } {
  const to = value ?? null;
  const reduceMotion = useReducedMotion();

  const [change, setChange] = useState<Change>({
    identity,
    from: null,
    to,
    n: 0,
    counts: false,
  });
  const [frame, setFrame] = useState<{ n: number; v: number } | null>(null);
  const [finished, setFinished] = useState(-1);
  const [tintEnd, setTintEnd] = useState<{ n: number; phase: "fade" | "done" }>({
    n: -1,
    phase: "done",
  });

  if (change.identity !== identity || change.to !== to) {
    const samePlayer = change.identity === identity;
    const midFlight = change.counts && finished !== change.n;
    const next = {
      identity,
      from: samePlayer ? change.to : null,
      to,
      n: change.n + 1,
      counts: false,
    };
    // RULE 3: a value landing mid-count does not start a new count; it snaps.
    // Reduced motion: `useReducedMotion` reads the setting once at mount in
    // motion 13.4.3, so the live media query is checked too. This branch only
    // runs on a prop change, which is always on the client.
    next.counts =
      isMove(next) &&
      !midFlight &&
      reduceMotion === false &&
      !window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    setChange(next);
  }

  useEffect(() => {
    if (!change.counts) return;
    const { n } = change;
    let live = true;
    const handle: { controls?: ReturnType<typeof animate> } = {};
    const halt = () => {
      live = false;
      handle.controls?.stop();
    };
    const end = () => {
      if (!live) return;
      halt();
      setFinished(n);
    };
    handle.controls = animate(change.from as number, change.to as number, {
      duration: Math.min(COUNT_UP_MS, COUNT_UP_CAP_MS) / 1000,
      ease: "easeOut",
      onUpdate: (v) => live && setFrame({ n, v }),
      onComplete: end,
    });
    const cap = window.setTimeout(end, COUNT_UP_CAP_MS);
    return () => {
      window.clearTimeout(cap);
      halt();
    };
  }, [change]);

  useEffect(() => {
    if (!isMove(change)) return;
    const { n } = change;
    const fade = window.setTimeout(() => setTintEnd({ n, phase: "fade" }), TINT_HOLD_MS);
    const done = window.setTimeout(
      () => setTintEnd({ n, phase: "done" }),
      TINT_HOLD_MS + TINT_FADE_MS
    );
    return () => {
      window.clearTimeout(fade);
      window.clearTimeout(done);
    };
  }, [change]);

  const counting =
    change.counts &&
    finished !== change.n &&
    change.identity === identity &&
    change.to === to;
  const display = !counting
    ? to
    : frame !== null && frame.n === change.n
      ? Math.round(frame.v)
      : change.from;

  const tintPhase: BalanceTint["phase"] | "done" = tintEnd.n === change.n ? tintEnd.phase : "hold";
  const tint =
    isMove(change) && change.identity === identity && tintPhase !== "done"
      ? {
          direction: ((change.to as number) > (change.from as number)
            ? "in"
            : "out") as MoneyDirection,
          phase: tintPhase,
        }
      : null;

  return { display, tint };
}
