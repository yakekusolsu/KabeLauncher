import React from "react";
import KabeLogo from "../assets/images/appicon.png";

// Keep the exported component name for compatibility with existing imports.
export const LeviIcon = ({ width = 48, height = 48, ...props }) => (
  <img
    src={KabeLogo}
    width={width}
    height={height}
    alt="壁ランチャー"
    {...props}
  />
);
