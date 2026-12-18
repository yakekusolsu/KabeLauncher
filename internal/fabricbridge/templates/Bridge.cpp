#include "Generated.h"
#include "ll/api/Versions.h"
#include "ll/api/event/EventBus.h"
#include "ll/api/event/input/KeyInputEvent.h"
#include "ll/api/event/input/MouseInputEvent.h"
#include "ll/api/event/render/UIRenderEvent.h"
#include "ll/api/mod/NativeMod.h"
#include "ll/api/mod/RegisterHelper.h"
#include "ll/api/service/TargetedBedrock.h"
#include "mc/client/game/ClientInstance.h"
#include "mc/client/player/LocalPlayer.h"
#include "mc/client/gui/TextMeasureData.h"
#include "mc/client/gui/CaretMeasureData.h"
#include "mc/deps/input/RectangleArea.h"
#include <nlohmann/json.hpp>
#include <array>
#include <atomic>
#include <chrono>
#include <cmath>
#include <fstream>
#include <sstream>

namespace kabe::bridge {
using Clock = std::chrono::steady_clock;
struct Style { int x, y, scale; std::string color; bool enabled; };
class Bridge {
  ll::mod::NativeMod* mod_{};
  std::array<Style, kFeatureCount> styles_{};
  std::array<std::atomic<bool>, 4> keys_{};
  std::atomic<int> clicks_{0};
  int cps_{0}, fps_{0}, frames_{0};
  Clock::time_point sample_ = Clock::now();
  std::shared_ptr<ll::event::Listener<ll::event::BeforeUIRenderEvent>> render_;
  std::shared_ptr<ll::event::Listener<ll::event::KeyInputEvent>> key_;
  std::shared_ptr<ll::event::Listener<ll::event::MouseInputEvent>> mouse_;

  static mce::Color color(std::string const& hex) {
    unsigned v = static_cast<unsigned>(std::stoul(hex.substr(1), nullptr, 16));
    return mce::Color((v >> 16) & 255, (v >> 8) & 255, v & 255);
  }
  void draw(ll::event::BeforeUIRenderEvent& ev, Style const& s, std::string value) {
    auto& ui = ev.uiRenderContext();
    // These POD layouts and drawDebugText are present in the pinned client SDK.
    RectangleArea rect{float(s.x), float(s.x + 360), float(s.y), float(s.y + 20 * s.scale)};
    TextMeasureData measure{float(s.scale), 0.0f, true, false, false, ui::TextAlignment::Left};
    CaretMeasureData caret{0, false};
    ui.drawDebugText(rect, std::move(value), color(s.color), 1.0f, ui::TextAlignment::Left, measure, caret);
  }
  void onRender(ll::event::BeforeUIRenderEvent& ev) {
    auto client = ll::service::getClientInstance();
    if (!client || !client->getLocalPlayer()) return;
    auto now = Clock::now();
    frames_++;
    if (now - sample_ >= std::chrono::seconds(1)) {
      fps_ = frames_; frames_ = 0; cps_ = clicks_.exchange(0); sample_ = now;
    }
    for (size_t i = 0; i < kFeatureCount; i++) {
      auto const& s = styles_[i]; if (!s.enabled) continue;
      std::string text;
      switch (kFeatures[i].kind) {
      case Kind::Coordinates: {
        auto const& p = client->getLocalPlayer()->getPosition();
        text = "XYZ " + std::to_string(int(std::floor(p.x))) + " " + std::to_string(int(std::floor(p.y))) + " " + std::to_string(int(std::floor(p.z)));
        break;
      }
      case Kind::FPS: text = "FPS " + std::to_string(fps_); break;
      case Kind::Keystrokes:
        text = std::string(keys_[0] ? "[W]" : " W ") + " " + (keys_[1] ? "[A]" : " A ") + " " + (keys_[2] ? "[S]" : " S ") + " " + (keys_[3] ? "[D]" : " D ");
        break;
      case Kind::CPS: text = "CPS " + std::to_string(cps_); break;
      }
      draw(ev, s, std::move(text));
    }
  }
public:
  static Bridge& instance() { static Bridge b; return b; }
  bool load() {
    mod_ = ll::mod::NativeMod::current().get();
    auto const v = ll::getGameVersion();
    if (v.major != 26 || v.minor != 60 || v.patch != 5) {
      mod_->getLogger().error("Kabe Fabric Bridge supports Minecraft 1.26.60.5 only; found {}", v.to_string());
      return false;
    }
    auto file = mod_->getConfigDir() / "bridge.json";
    std::ifstream in(file); if (!in) { mod_->getLogger().error("Bridge config is missing: {}", file.string()); return false; }
    try {
      auto j = nlohmann::json::parse(in);
      if (j.at("sourceId").get<std::string>() != kSourceID) return false;
      for (size_t i = 0; i < kFeatureCount; i++) {
        auto const& f = j.at("features").at(i);
        if (f.at("kind").get<std::string>() != kFeatures[i].name) return false;
        auto x=f.at("x").get<int>(), y=f.at("y").get<int>(), scale=f.at("scale").get<int>();
        auto c=f.at("color").get<std::string>();
        if (x<0 || x>4096 || y<0 || y>4096 || scale<1 || scale>4 || c.size()!=7 || c[0]!='#') return false;
        styles_[i]={x,y,scale,c,f.value("enabled",true)};
      }
    } catch (std::exception const& e) { mod_->getLogger().error("Invalid bridge config: {}", e.what()); return false; }
    mod_->getLogger().info("Kabe Fabric Bridge loaded for {}", kSourceID);
    return true;
  }
  bool enable() {
    auto& bus = ll::event::EventBus::getInstance();
    render_=bus.emplaceListener<ll::event::BeforeUIRenderEvent>([this](auto& e){onRender(e);});
    key_=bus.emplaceListener<ll::event::KeyInputEvent>([this](auto& e){
      int code=e.keyCode(); const int codes[]={87,65,83,68};
      for (int i=0;i<4;i++) if (code==codes[i]) keys_[i]=e.isDown();
    });
    mouse_=bus.emplaceListener<ll::event::MouseInputEvent>([this](auto& e){
      if (e.actionButtonId()==1 && e.buttonData()!=0) clicks_++;
    });
    return render_ && key_ && mouse_;
  }
  bool disable() {
    auto& bus = ll::event::EventBus::getInstance();
    if(render_) bus.removeListener(render_); if(key_) bus.removeListener(key_); if(mouse_) bus.removeListener(mouse_);
    render_.reset();key_.reset();mouse_.reset();return true;
  }
};
}
LL_REGISTER_MOD(kabe::bridge::Bridge, kabe::bridge::Bridge::instance());
