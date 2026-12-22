"use client";

import { Offer, Player } from "@/types/schema";
import { Popover, PopoverContent, PopoverTrigger } from "../ui/popover";
import { numeralFace } from "../ui/fonts";
import { formatMoney } from "@/lib/utils/money";

const Row = ({ label, value }: { label: string; value: string }) => (
  <div className={`flex items-center justify-between gap-6`}>
    <span>{label}</span>
    <span className={numeralFace}>{value}</span>
  </div>
);

const PlayerGlance = ({
  player,
  currentPlayer,
  offers,
  children,
}: {
  player: Player;
  currentPlayer: Player;
  offers: Offer[];
  children: React.ReactNode;
}) => {
  const isSelf = currentPlayer?.id === player?.id;
  const pending = offers.filter((o) => o.status === "PENDING");
  const offerCount = isSelf
    ? pending.filter((o) => o.toPlayerId === currentPlayer?.id).length
    : pending.filter(
        (o) =>
          (o.fromPlayerId === currentPlayer?.id &&
            o.toPlayerId === player?.id) ||
          (o.fromPlayerId === player?.id && o.toPlayerId === currentPlayer?.id),
      ).length;

  return (
    <Popover>
      <PopoverTrigger asChild>{children}</PopoverTrigger>
      <PopoverContent className={`w-64 text-base`}>
        <div className={`flex flex-col gap-2`}>
          <div className={`flex items-center justify-between gap-6`}>
            <span className={`font-semibold`}>{player?.name}</span>
            {player?.isBanker && (
              <span
                className={`rounded-full border border-border px-2 py-[2px] text-xs font-semibold`}
              >
                Banker
              </span>
            )}
          </div>
          <Row label="Balance" value={formatMoney(player?.balance)} />
          <Row
            label="Properties"
            value={String(player?.properties?.length || 0)}
          />
          <Row
            label={isSelf ? "Offers waiting on you" : "Offers between you"}
            value={String(offerCount)}
          />
        </div>
      </PopoverContent>
    </Popover>
  );
};

export default PlayerGlance;
