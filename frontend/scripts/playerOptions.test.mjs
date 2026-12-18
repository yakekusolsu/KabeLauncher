import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";
import test from "node:test";
import ts from "typescript";

function loadUtility(path) {
  const source = readFileSync(new URL(path, import.meta.url), "utf8");
  const output = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  }).outputText;
  const exports = {};
  runInNewContext(output, { exports, require: (name) => { throw new Error(`unexpected dependency: ${name}`); } });
  return exports;
}

const m = loadUtility("../src/utils/playerOptions.ts");
const plain = (v) => JSON.parse(JSON.stringify(v));
const original = [
  { key: "gfx_vsync", value: "1" },
  { key: "mp_username", value: "Steve" },
];

test("only changed and added options are written", () => {
  assert.deepEqual(plain(m.changedOptions(original, { gfx_vsync: "0", mp_username: "Steve" })), { gfx_vsync: "0" });
  assert.deepEqual(plain(m.changedOptions(original, {}, [{ key: " new_key ", value: "x" }])), { new_key: "x" });
  assert.deepEqual(plain(m.changedOptions(original, {}, [{ key: "gfx_vsync", value: "1" }])), {});
});

test("invalid keys and values are left out", () => {
  assert.equal(m.isValidOptionKey("a:b"), false);
  assert.equal(m.isValidOptionKey(""), false);
  assert.equal(m.isValidOptionValue("a\nb"), false);
  assert.deepEqual(plain(m.changedOptions(original, { gfx_vsync: "a\nb" }, [{ key: "a:b", value: "1" }])), {});
});

test("filter matches keys and values", () => {
  assert.deepEqual(plain(m.filterOptions(original, "STEVE")), [original[1]]);
  assert.equal(m.filterOptions(original, " ").length, 2);
});

const java = loadUtility("../src/utils/javaStyleOptions.ts");

test("Java field of view presets stage only supported existing options", () => {
  assert.deepEqual(plain(java.JAVA_STYLE_FOV_PRESETS.map((preset) => preset.degrees)), [70, 90]);
  const options = [{ key: "gfx_field_of_view", value: "60" }];
  assert.deepEqual(plain(java.javaStyleFovChange(options, 70)), { gfx_field_of_view: "70" });
  assert.deepEqual(plain(java.javaStyleFovChange(options, 90)), { gfx_field_of_view: "90" });
  assert.deepEqual(plain(java.javaStyleFovChange(options, 999)), {});
  assert.deepEqual(plain(java.javaStyleFovChange([], 70)), {});
  assert.equal(options[0].value, "60");
});
