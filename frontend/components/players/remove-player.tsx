import { useState } from "react";
import { Player } from "@/types/schema";
import { KickPlayerPayload } from "@/types/payloads";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "../ui/dialog";
import { Button } from "../ui/button";
import { CiCircleRemove } from "react-icons/ci";

type Disposition = KickPlayerPayload["disposition"];

const copyFor = (name: string, isSelf: boolean) => ({
  title: isSelf ? "Remove yourself?" : `Remove ${name}?`,
  body: isSelf
    ? "You'll be dropped from the game and won't be able to join back in. Someone else has to take the bank first."
    : `${name} will be dropped from the game and won't be able to join back in.`,
  dispositionHeading: isSelf
    ? "What happens to your properties?"
    : `What happens to ${name}'s properties?`,
  bank: "Return them to the Bank",
  auction: "Auction them off to the table",
  freeze: isSelf ? "Leave them with you" : `Leave them with ${name}`,
  successorHeading: "Hand the Bank to",
  noSuccessors: "There's no one else here to take the Bank.",
  confirm: isSelf ? "Remove myself" : `Remove ${name}`,
});

const OptionRow = ({
  label,
  selected,
  onSelect,
  swatch,
}: {
  label: string;
  selected: boolean;
  onSelect: () => void;
  swatch?: string;
}) => (
  <button
    type="button"
    onClick={onSelect}
    aria-pressed={selected}
    className={`flex w-full items-center gap-x-3 rounded-md border px-3 py-3 text-left text-base transition-colors
      focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white
      ${
        selected
          ? "border-white bg-white text-black shadow-raised"
          : "border-white/25 hover:bg-white/5"
      }`}
  >
    {swatch && (
      <span
        aria-hidden
        style={{ backgroundColor: swatch }}
        className={`h-4 w-4 shrink-0 rounded-full border ${
          selected ? "border-black" : "border-white/40"
        }`}
      />
    )}
    <span>{label}</span>
  </button>
);

const RemovePlayer = ({
  player,
  currentPlayer,
  allPlayers,
  onKickPlayer,
}: {
  player: Player;
  currentPlayer: Player;
  allPlayers: Player[];
  onKickPlayer: (
    targetPlayerId: string,
    disposition: Disposition,
    successorPlayerId?: string,
  ) => void;
}) => {
  const [open, setOpen] = useState(false);
  const [disposition, setDisposition] = useState<Disposition>("BANK");
  const [successorId, setSuccessorId] = useState<string | null>(null);

  const isSelf = currentPlayer?.id === player?.id;
  const copy = copyFor(player?.name, isSelf);

  const needsSuccessor = player?.isBanker === true;
  const successors = allPlayers.filter(
    (p) => p?.id !== player?.id && p?.isActive !== false,
  );

  const handleOpenChange = (next: boolean) => {
    if (next) {
      setDisposition("BANK");
      setSuccessorId(null);
    }
    setOpen(next);
  };

  const confirm = () => {
    if (needsSuccessor && !successorId) return;
    onKickPlayer(
      player?.id,
      disposition,
      needsSuccessor && successorId ? successorId : undefined,
    );
    setOpen(false);
  };

  return (
    <>
      <button
        type="button"
        onClick={() => handleOpenChange(true)}
        className={`flex items-center justify-between w-full mt-2 rounded-md px-1 transition-colors hover:bg-black/5 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-black`}
      >
        <span>Remove player</span>
        <CiCircleRemove />
      </button>

      <Dialog open={open} onOpenChange={handleOpenChange}>
        <DialogContent
          className={`sm:max-w-[425px] max-h-[85vh] overflow-y-auto`}
        >
          <DialogHeader>
            <DialogTitle>{copy.title}</DialogTitle>
          </DialogHeader>

          <DialogDescription className={`text-sm text-neutral-300`}>
            {copy.body}
          </DialogDescription>

          <div className={`flex flex-col gap-y-2`}>
            <p className={`text-sm text-neutral-300`}>
              {copy.dispositionHeading}
            </p>
            <OptionRow
              label={copy.bank}
              selected={disposition === "BANK"}
              onSelect={() => setDisposition("BANK")}
            />
            <OptionRow
              label={copy.auction}
              selected={disposition === "AUCTION"}
              onSelect={() => setDisposition("AUCTION")}
            />
            <OptionRow
              label={copy.freeze}
              selected={disposition === "FREEZE"}
              onSelect={() => setDisposition("FREEZE")}
            />
          </div>

          {needsSuccessor && (
            <div className={`flex flex-col gap-y-2`}>
              <p className={`text-sm text-neutral-300`}>
                {copy.successorHeading}
              </p>
              {successors.length === 0 ? (
                <p className={`text-sm text-neutral-300`}>
                  {copy.noSuccessors}
                </p>
              ) : (
                successors.map((s) => (
                  <OptionRow
                    key={s?.id}
                    label={s?.name}
                    swatch={s?.color}
                    selected={successorId === s?.id}
                    onSelect={() => setSuccessorId(s?.id)}
                  />
                ))
              )}
            </div>
          )}

          <Button
            variant="destructive"
            onClick={confirm}
            disabled={needsSuccessor && !successorId}
          >
            {copy.confirm}
          </Button>
        </DialogContent>
      </Dialog>
    </>
  );
};

export default RemovePlayer;
