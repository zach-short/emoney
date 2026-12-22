"use client";

import { useEffect, useState } from "react";
import { TINT_FADE_MS, TINT_HOLD_MS } from "./use-count-up";

export type DeedRoll = "up" | "down" | null;
export type DeedAck = "hold" | "fade" | null;

type Holding = {
  identity: string | undefined;
  key: string;
  n: number;
  roll: DeedRoll;
  received: boolean;
};

const idsOf = (key: string) => (key === "" ? [] : key.split(","));

export function useDeedChange(
  properties: { id: string }[] | undefined,
  identity: string | undefined
): { n: number; roll: DeedRoll; ack: DeedAck } {
  const key = (properties ?? [])
    .map((p) => p.id)
    .sort()
    .join(",");

  const [holding, setHolding] = useState<Holding>({
    identity,
    key,
    n: 0,
    roll: null,
    received: false,
  });
  const [ackEnd, setAckEnd] = useState<{ n: number; phase: "fade" | "done" }>({
    n: -1,
    phase: "done",
  });

  if (holding.identity !== identity || holding.key !== key) {
    const samePlayer = holding.identity === identity;
    const before = idsOf(holding.key);
    const after = idsOf(key);
    setHolding({
      identity,
      key,
      n: holding.n + 1,
      roll: !samePlayer
        ? null
        : after.length > before.length
          ? "up"
          : after.length < before.length
            ? "down"
            : null,
      received: samePlayer && after.some((id) => !before.includes(id)),
    });
  }

  useEffect(() => {
    if (!holding.received) return;
    const { n } = holding;
    const fade = window.setTimeout(() => setAckEnd({ n, phase: "fade" }), TINT_HOLD_MS);
    const done = window.setTimeout(
      () => setAckEnd({ n, phase: "done" }),
      TINT_HOLD_MS + TINT_FADE_MS
    );
    return () => {
      window.clearTimeout(fade);
      window.clearTimeout(done);
    };
  }, [holding]);

  const phase = ackEnd.n === holding.n ? ackEnd.phase : "hold";
  const ack: DeedAck =
    holding.received && holding.identity === identity && phase !== "done" ? phase : null;

  return { n: holding.n, roll: holding.roll, ack };
}
