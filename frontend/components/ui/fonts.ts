import { Josefin_Sans, JetBrains_Mono, Manrope } from "next/font/google";

const josephinBold = Josefin_Sans({
  weight: ["700"],
  subsets: ["latin"],
});
const josephinNormal = Josefin_Sans({
  weight: ["400"],
  subsets: ["latin"],
});
const josephinLight = Josefin_Sans({
  weight: ["100"],
  subsets: ["latin"],
});
const manrope = Manrope({
  subsets: ["latin"],
});
const jetbrainsMono = JetBrains_Mono({
  subsets: ["latin"],
  weight: ["500"],
});

const numeralFace = `${jetbrainsMono.className} tabular-nums`;

export {
  josephinLight,
  josephinNormal,
  josephinBold,
  manrope,
  jetbrainsMono,
  numeralFace,
};
