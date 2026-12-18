-- Based on LiteLDev/xmake-repo's LeviLamina recipe. The 26.60.14 client
-- source needs complete command types before ExecuteCommandEvent.cpp is built
-- with the Windows 2022 runner's clang-cl and MSVC headers. Patch only the
-- downloaded SDK source; no upstream files or installed game files change.
package("levilamina")
    add_urls("https://github.com/LiteLDev/LeviLamina.git")
    add_versionfiles("versions/versions.txt")
    add_defines("ENTT_PACKED_PAGE=128", "ENTT_SPARSE_PAGE=4096", "ENTT_NO_MIXIN")
    add_configs("target_type", {default = "server", values = {"server", "client"}})

    on_load(function(package)
        for _, dep in ipairs({
            "entt v4.0.0", "expected-lite v0.8.0", "fmt 11.2.0",
            "gsl v4.2.0", "glm 1.0.1", "leveldb 1.23",
            "magic_enum v0.9.7", "nlohmann_json v3.12.0",
            "rapidjson 2025.02.05", "type_safe v0.2.4",
            "pcg_cpp v1.0.0", "pfr 2.1.1", "symbolprovider v1.3.0",
            "parallel-hashmap v2.0.0", "concurrentqueue v1.0.4",
            "stb 2025.03.14"
        }) do
            package:add("deps", dep)
        end
        if package:config("target_type") == "client" then
            package:add("deps", "bedrockdata v26.60.5-client.22")
            package:add("defines", "LL_PLAT_C")
        else
            package:add("deps", "bedrockdata v26.60.6-server.21")
            package:add("defines", "LL_PLAT_S")
        end
    end)

    on_install(function(package)
        local source = "src/common/common/ll/api/event/command/ExecuteCommandEvent.cpp"
        assert(os.isfile(source), "LeviLamina 26.60.14 source layout changed")
        local original = io.readfile(source)
        assert(original:find('#include "ll/api/event/command/ExecuteCommandEvent.h"', 1, true),
               "LeviLamina command event source changed")
        local includes = table.concat({
            '#include "mc/server/commands/Command.h"',
            '#include "mc/server/commands/CommandOutputSender.h"',
            '#include "mc/server/commands/CommandRegistry.h"',
            '#include "mc/server/commands/DeferredCommandBase.h"',
            ''
        }, "\n")
        io.writefile(source, includes .. original)
        local spawner = "src/common/common/mc/world/level/BedrockSpawner.h"
        assert(os.isfile(spawner), "LeviLamina BedrockSpawner header layout changed")
        local spawner_header = io.readfile(spawner)
        assert(spawner_header:find("virtual ~BedrockSpawner()", 1, true),
               "LeviLamina BedrockSpawner destructor changed")
        local spawner_includes = table.concat({
            '#include "mc/world/actor/ActorSpawnRuleGroup.h"',
            '#include "mc/world/actor/SpawnGroupData.h"',
            '#include "mc/world/actor/registry/SpawnGroupRegistry.h"',
            '#include "mc/world/level/chunk/EntityType.h"',
            '#include "mc/world/level/chunk/EntityTypeCache.h"',
            ''
        }, "\n")
        io.writefile(spawner, spawner_includes .. spawner_header)
        if package:config("target_type") == "client" then
            import("package.tools.xmake").install(package, {"--target_type=client"})
        else
            import("package.tools.xmake").install(package)
        end
    end)
