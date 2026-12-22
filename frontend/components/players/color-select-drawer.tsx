"use client";

import {
  Drawer,
  DrawerClose,
  DrawerContent,
  DrawerDescription,
  DrawerHeader,
  DrawerTitle,
  DrawerTrigger,
} from "@/components/ui/drawer";
import { useState } from "react";

const colors = [
  { hex: "#93c5fd" },
  { hex: "#60a5fa" },
  { hex: "#3b82f6" },
  { hex: "#2563eb" },
  { hex: "#1d4ed8" },

  { hex: "#6ee7b7" },
  { hex: "#2dd4bf" },
  { hex: "#4ade80" },
  { hex: "#22c55e" },
  { hex: "#16a34a" },

  { hex: "#fde047" },
  { hex: "#fbbf24" },
  { hex: "#eab308" },
  { hex: "#f59e0b" },
  { hex: "#fb923c" },

  { hex: "#f87171" },
  { hex: "#ef4444" },
  { hex: "#f43f5e" },
  { hex: "#ec4899" },
  { hex: "#b91c1c" },

  { hex: "#c084fc" },
  { hex: "#a78bfa" },
  { hex: "#8b5cf6" },
  { hex: "#d946ef" },
  { hex: "#6d28d9" },

  { hex: "#d97706" },
  { hex: "#bb764c" },
  { hex: "#a05a2c" },
  { hex: "#b45309" },
  { hex: "#92400e" },

  { hex: "#6b7280" },
  { hex: "#4b5563" },
  { hex: "#374151" },
  { hex: "#1f2937" },
  { hex: "#111827" },
];

interface ColorSelectProps {
  onColorSelect: (color: string) => void;
}

export function ColorSelect({ onColorSelect }: ColorSelectProps) {
  const [selectedColor, setSelectedColor] = useState<{
    hex: string;
  } | null>(null);

  return (
    <Drawer>
      <DrawerTrigger asChild>
        <button
          className={`w-64 p-4 border rounded text-2xl text-start mt-4 `}
          style={{ backgroundColor: selectedColor?.hex || "#000" }}
        >
          {!selectedColor ? (
            <div className={`text-slate-400`}>Select Color</div>
          ) : (
            <div className={`h-8`}></div>
          )}
        </button>
      </DrawerTrigger>
      <DrawerContent
        className={`max-h-[80vh] overflow-y-auto px-2 pb-4`}
      >
        <DrawerHeader>
          <DrawerTitle className={`sr-only`}>Select Color</DrawerTitle>
          <DrawerDescription className={`sr-only`}>
            Choose a color for this player.
          </DrawerDescription>
        </DrawerHeader>
        <div className="grid grid-cols-5 sm:grid-cols-10 gap-2">
          {colors.map((color, index) => (
            <DrawerClose
              className="p-1 rounded border aspect-square w-full transition hover:scale-105 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white"
              style={{ backgroundColor: color.hex }}
              key={index}
              aria-label={`Choose colour ${color.hex}`}
              title={color.hex}
              onClick={() => {
                setSelectedColor(color);
                onColorSelect(color.hex);
              }}
            />
          ))}
        </div>
      </DrawerContent>
    </Drawer>
  );
}
