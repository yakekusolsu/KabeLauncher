#include "ll/api/mod/NativeMod.h"
#include "ll/api/mod/RegisterHelper.h"
#include <filesystem>

namespace kabe::java_ui {

class JavaUI {
public:
    static JavaUI& instance() {
        static JavaUI mod;
        return mod;
    }

    bool load() {
        auto& mod = *ll::mod::NativeMod::current();
        const auto manifest = mod.getResourceDir() / "KabeJavaUI" / "manifest.json";
        std::error_code error;
        if (!std::filesystem::is_regular_file(manifest, error)) {
            mod.getLogger().error("KabeJavaUI resource pack is missing: {}", manifest.string());
            return false;
        }
        mod.getLogger().info("KabeJavaUI client resources found.");
        return true;
    }

    bool enable() { return true; }
    bool disable() { return true; }
};

} // namespace kabe::java_ui

LL_REGISTER_MOD(kabe::java_ui::JavaUI, kabe::java_ui::JavaUI::instance());
