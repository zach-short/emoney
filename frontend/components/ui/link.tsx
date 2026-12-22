import NextLink, {LinkProps} from "next/link"

import { AnchorHTMLAttributes } from "react";

type ButtonLinkProps = LinkProps &
  AnchorHTMLAttributes<HTMLAnchorElement> & {
    className?: string;
    children?: React.ReactNode;
    tone?: Tone;
  };

export type Tone = "identity" | "plain";

export const toneClasses = (tone: Tone) =>
  tone === "identity" ? "font border-yellow-200" : "border-border";

const Link = ({
  className = "",
  children,
  tone = "identity",
  ...props
}: ButtonLinkProps) => {
  return (
    <NextLink
      {...props}
      className={`border ${toneClasses(tone)} rounded-lg px-4 py-5 w-64 text-2xl font-semibold ${className}`}
    >
      {children}
    </NextLink>
  );
};

export default Link;
