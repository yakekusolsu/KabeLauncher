import React from "react";

// Keep the exported component name for compatibility with existing imports.
export const LeviIcon = ({ width = 48, height = 48, ...props }) => (
  <svg
    width={width}
    height={height}
    viewBox="0 0 48 48"
    role="img"
    aria-label="壁ランチャー"
    focusable="false"
    {...props}
  >
    <path d="M24 3 44 14 24 25 4 14Z" fill="#a7d4bd" />
    <path d="M4 14 24 25 24 45 4 34Z" fill="#467e68" />
    <path d="M24 25 44 14 44 34 24 45Z" fill="#285441" />
    <path d="m4 24 20 11 20-11M14 19v11m20-10v11M24 3v11m-10 6 20-11" fill="none" stroke="#193b2d" strokeWidth="1.5" />
  </svg>
);
