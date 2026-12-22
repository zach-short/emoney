export type PanelMove = "forward" | "back" | null;

const FORWARD =
  "motion-safe:animate-in motion-safe:fade-in-0 motion-safe:slide-in-from-right-4 motion-safe:duration-panel motion-safe:ease-out";
const BACK =
  "motion-safe:animate-in motion-safe:fade-in-0 motion-safe:slide-in-from-left-4 motion-safe:duration-panel motion-safe:ease-out";

export const panelEnter = (move: PanelMove): string =>
  move === "forward" ? FORWARD : move === "back" ? BACK : "";
