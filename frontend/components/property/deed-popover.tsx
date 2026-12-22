"use client";

import { Property } from "@/types/schema";
import { Popover, PopoverContent, PopoverTrigger } from "../ui/popover";
import PropertyCard from "./cards/card";

// One deed, and the deed is the whole surface -- PAPER, not glass (Zach's
// call, chat 2026-09-23; PLAN.md BD-15). D4 glasses "popover and menu
// surfaces" but exempts the title deed by name, and the content here *is* the
// deed, so `PopoverContent`'s glass skin -- background, blur, border, padding
// -- is stripped off. That keeps the count at four glass surfaces rather than
// introducing a fifth.
//
// The `overlay` elevation is deliberately LEFT on the popover surface rather
// than moved onto the deed. With no padding and no border the surface's border
// box is exactly the deed's box -- measured identical at [343,300,256,371] --
// so one shadow lands in the right place. Putting it on both drew the step
// twice and read darker than an `overlay`: `shadow-none` here does NOT cancel
// `shadow-overlay`, because `cn()`'s `twMerge` does not recognise a custom
// `boxShadow` key as a shadow utility and keeps both classes.
const DeedPopover = ({
  property,
  children,
}: {
  property: Property;
  children: React.ReactNode;
}) => (
  <Popover>
    <PopoverTrigger asChild>{children}</PopoverTrigger>
    <PopoverContent
      className={`w-auto border-0 bg-transparent p-0 backdrop-blur-none`}
    >
      <PropertyCard property={property} className={``} />
    </PopoverContent>
  </Popover>
);

const DeedListPopover = ({
  properties,
  children,
}: {
  properties?: Property[];
  children: React.ReactNode;
}) => (
  <Popover>
    <PopoverTrigger asChild>{children}</PopoverTrigger>
    <PopoverContent
      className={`max-h-[var(--radix-popover-content-available-height)] w-[37rem] overflow-y-auto`}
    >
      {properties && properties.length > 0 ? (
        <div className={`flex flex-wrap justify-center gap-4`}>
          {properties.map((property: Property) => (
            <PropertyCard key={property.id} property={property} />
          ))}
        </div>
      ) : (
        <p className={`text-center font-semibold`}>No Properties Found</p>
      )}
    </PopoverContent>
  </Popover>
);

export { DeedPopover, DeedListPopover };
