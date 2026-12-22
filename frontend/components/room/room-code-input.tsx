import { josephinBold, numeralFace } from "../ui/fonts";
import { InputHTMLAttributes } from "react";

interface BaseInputProps extends InputHTMLAttributes<HTMLInputElement> {
  className?: string;
  numeral?: boolean;
}

export const BaseRoomInput = ({
  className = "",
  numeral = false,
  ...props
}: BaseInputProps) => {
  return (
    <input
      {...props}
      className={`${
        numeral ? numeralFace : josephinBold.className
      } border p-4 bg-inherit rounded text-2xl w-64 mt-4 ${className}`}
    />
  );
};
