#pragma once
#include "ll/api/Versions.h"
#include "ll/api/event/render/UIRenderEvent.h"
#include "mc/client/gui/TextMeasureData.h"
#include "mc/client/gui/CaretMeasureData.h"
#include "mc/deps/input/RectangleArea.h"
#include <string>

// Shared, version-pinned client bridge used by every generated HUD Mod.
// All methods call APIs present in LeviLamina 26.60.14's client SDK.
namespace kabe::bridge::api {
struct Style { int x, y, scale; std::string color; bool enabled; };

inline bool supportedGame() {
    auto const v = ll::getGameVersion();
    return v.major == 26 && v.minor == 60 && v.patch == 5;
}

inline bool supportedLoader() {
    auto const v = ll::getLoaderVersion();
    return ll::isClient() && v.major == 26 && v.minor == 60 && v.patch == 14;
}

inline void drawText(ll::event::BeforeUIRenderEvent& event, Style const& style, std::string text) {
    auto& context = event.uiRenderContext();
    unsigned rgb = static_cast<unsigned>(std::stoul(style.color.substr(1), nullptr, 16));
    mce::Color color((rgb >> 16) & 255, (rgb >> 8) & 255, rgb & 255);
    RectangleArea area{float(style.x), float(style.x + 360), float(style.y), float(style.y + 20 * style.scale)};
    TextMeasureData measure{float(style.scale), 0.0f, true, false, false, ui::TextAlignment::Left};
    CaretMeasureData caret{0, false};
    context.drawDebugText(area, std::move(text), color, 1.0f, ui::TextAlignment::Left, measure, caret);
}
}
