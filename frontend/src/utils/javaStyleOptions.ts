import type { GameOption } from "./playerOptions";

/** Field of view is stored in degrees in Bedrock's options.txt. */
export const JAVA_STYLE_FOV_PRESETS = [
  { id: "normal", degrees: 70 },
  { id: "wide", degrees: 90 },
] as const;

/** Only stage settings that exist in this player's options file. */
export function javaStyleFovChange(
  options: GameOption[],
  degrees: number,
): Record<string, string> {
  if (!JAVA_STYLE_FOV_PRESETS.some((preset) => preset.degrees === degrees)) return {};
  if (!options.some((option) => option.key === "gfx_field_of_view")) return {};
  return { gfx_field_of_view: String(degrees) };
}
