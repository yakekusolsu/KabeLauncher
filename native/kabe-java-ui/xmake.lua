add_rules("mode.debug", "mode.release")
add_repositories("kabe-repo " .. path.join(os.scriptdir(), "xmake-repo"))
add_repositories("levimc-repo https://github.com/LiteLDev/xmake-repo.git")
-- Build against the client SDK for the only game line validated by the
-- packaged JSON UI fixtures. Update this together with compatibility.go.
add_requires("levilamina 26.60.14", {configs = {target_type = "client"}})
add_requires("levibuildscript")

if not has_config("vs_runtime") then
    set_runtimes("MD")
end

target("KabeJavaUI")
    add_rules("@levibuildscript/linkrule")
    set_kind("shared")
    set_targetdir("dist")
    set_languages("c++20")
    add_packages("levilamina")
    add_files("src/*.cpp")
    if is_plat("windows") then
        set_toolchains("clang-cl")
        add_defines("NOMINMAX", "UNICODE", "_HAS_CXX23=1")
        add_cxflags("/EHa", "/utf-8", {tools = {"clang_cl"}})
    end
target_end()
