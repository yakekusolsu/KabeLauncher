import React, { useEffect, useRef, useState } from "react";
import { Button, Card, Checkbox } from "@heroui/react";
import { Dialogs, Events } from "@wailsio/runtime";
import { FiUploadCloud } from "react-icons/fi";
import { PageContainer } from "@/components/PageContainer";
import { PageHeader } from "@/components/PageHeader";
import { FileDropOverlay } from "@/components/FileDropOverlay";
import { useSearchParams } from "react-router-dom";
import { useFileDrag } from "@/hooks/useFileDrag";
import { useCurrentVersion } from "@/utils/CurrentVersionContext";
import { normalizeDroppedFiles } from "@/utils/fs";
import { InspectJar, PreviewJar, Build, Install, Disable, Delete, CheckTarget } from "bindings/github.com/liteldev/LeviLauncher/internal/app/fabricbridgeservice";

type Feature = { kind: string; x: number; y: number; scale: number; color: string };
const choices = ["coordinates", "fps", "keystrokes", "cps"];
const labels: Record<string, string> = { coordinates: "座標 HUD", fps: "FPS 表示", keystrokes: "Keystrokes", cps: "CPS 表示" };
const errorText = (error: unknown) => error instanceof Error ? error.message : String(error);

export default function FabricBridgePage() {
  const [params] = useSearchParams();
  const { currentVersionName } = useCurrentVersion();
  const area = useRef<HTMLDivElement | null>(null);
  const dragging = useFileDrag(area as React.RefObject<HTMLElement>);
  const [jar, setJar] = useState("");
  const [report, setReport] = useState<any>(null);
  const [plan, setPlan] = useState<any>(null);
  const [build, setBuild] = useState<any>(null);
  const [manual, setManual] = useState<string[]>([]);
  const [reviewed, setReviewed] = useState(false);
  const [target, setTarget] = useState<any>(null);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const supported = !!target?.supported;

  useEffect(() => {
    if (!currentVersionName) { setTarget(null); return; }
    void CheckTarget(currentVersionName).then(setTarget).catch(error => setMessage(errorText(error)));
  }, [currentVersionName]);

  const inspect = async (path: string) => {
    if (!path.toLowerCase().endsWith(".jar")) { setMessage("Fabric JAR を選択してください"); return; }
    setBusy(true); setJar(path); setReport(null); setPlan(null); setBuild(null); setReviewed(false); setManual([]); setMessage("");
    try { setReport(await InspectJar(path)); }
    catch (error) { setMessage(errorText(error)); }
    finally { setBusy(false); }
  };
  const inspectRef = useRef(inspect);
  inspectRef.current = inspect;
  useEffect(() => { const staged = params.get("jar"); if (staged) void inspectRef.current(staged); }, [params]);
  useEffect(() => Events.On("files-dropped", event => {
    const files = normalizeDroppedFiles((event.data as { files?: string[] })?.files);
    const jarPath = files.find(file => file.toLowerCase().endsWith(".jar"));
    if (jarPath) void inspectRef.current(jarPath);
  }), []);
  const pick = async () => {
    const selected = await Dialogs.OpenFile({ Title: "Fabric JAR を選択", Filters: [{ DisplayName: "Fabric JAR", Pattern: "*.jar" }] });
    if (typeof selected === "string" && selected) await inspect(selected);
  };
  const chosenFeatures = (): Feature[] => manual.map((kind, i) => ({ kind, x: 8, y: 8 + 22 * i, scale: 1, color: "#FFFFFF" }));
  const preview = async () => {
    setBusy(true); setMessage(""); setPlan(null); setBuild(null);
    try { setPlan(await PreviewJar(jar, report?.declaration ? [] : chosenFeatures())); }
    catch (error) { setMessage(errorText(error)); }
    finally { setBusy(false); }
  };
  const buildMod = async () => {
    if (!plan) return;
    setBusy(true); setMessage("");
    try { const result = await Build(jar, plan.sha256, report?.declaration ? [] : chosenFeatures()); setBuild(result); if (result.error) setMessage(result.error); }
    catch (error) { setMessage(errorText(error)); }
    finally { setBusy(false); }
  };
  const install = async (overwrite: boolean) => {
    if (!build?.id || !currentVersionName || !supported || !reviewed) return;
    setBusy(true); setMessage("");
    try { await Install(currentVersionName, build.id, overwrite); setMessage("導入しました。ゲームの再起動後に確認してください"); }
    catch (error) { setMessage(errorText(error)); }
    finally { setBusy(false); }
  };
  const manage = async (action: "disable" | "delete") => {
    if (!build?.modName || !currentVersionName) return;
    setBusy(true);
    try { if (action === "disable") await Disable(currentVersionName, build.modName); else await Delete(currentVersionName, build.modName); setMessage(action === "disable" ? "無効化しました" : "削除しました"); }
    catch (error) { setMessage(errorText(error)); }
    finally { setBusy(false); }
  };

  return <PageContainer ref={area} id="fabric-bridge-drop-zone" {...({ "data-file-drop-target": true } as any)} className="relative flex flex-col gap-4 p-6 overflow-y-auto">
    <FileDropOverlay isDragActive={dragging} text="Fabric JAR をここにドロップ" />
    <Card><Card.Content className="p-6 flex flex-col gap-4">
      <PageHeader title="Kabe Fabric Bridge" description="Fabric Mod を静的解析し、明示された HUD 機能を Bedrock クライアント向けに生成します。Java コードは実行しません。" />
      <div>導入先: {currentVersionName || "インスタンス未選択"} / Minecraft {target?.gameVersion || "不明"} ({target?.packageType || "不明"}) / LeviLamina {target?.leviLaminaVersion || "未確認"}</div>
      {!supported && <div role="alert" className="text-warning">導入対応: Minecraft 1.26.60.5 GDK / LeviLamina 26.60.14 / Windows x64。{target?.reason || "対応インスタンスを選択してください"}</div>}
      <Button onPress={() => void pick()} isDisabled={busy}><FiUploadCloud /> JAR を選択</Button>
      {jar && <div className="break-all text-sm">{jar}</div>}
    </Card.Content></Card>
    {report && <Card><Card.Content className="p-6 flex flex-col gap-3">
      <h2 className="text-lg font-semibold">解析結果: {report.status}</h2>
      <div>{report.manifest?.name || report.manifest?.id} / {report.manifest?.version} / ライセンス: {(report.license || []).join(", ") || "不明"}</div>
      <div>Fabric 対応: Minecraft {report.minecraft || "不明"} / Loader {report.fabricLoader || "不明"}</div>
      <div>クラス: {report.classes} / クライアント専用: {report.clientOnly ? "はい" : "不明"}</div>
      <div>依存 Mod: {(report.dependencies || []).join(", ") || "なし"}</div>
      <div>entrypoints: {(report.entrypoints || []).join(", ") || "なし"} / Mixin: {(report.mixins || []).join(", ") || "なし"}</div>
      {(report.reasons || []).map((reason: string, i: number) => <div key={i}>{reason}</div>)}
      {(report.unsupported || []).map((item: string, i: number) => <div key={i} className="text-warning">未対応: {item}</div>)}
      <details><summary>参照 API・リソース</summary><pre className="text-xs whitespace-pre-wrap">{(report.apiReferences || []).join("\n")}\n{(report.assets || []).join("\n")}</pre></details>
      {report.declaration ? <div>宣言済み機能: {(report.features || []).map((f: Feature) => labels[f.kind] || f.kind).join(", ")}</div> : <div className="flex flex-col gap-2">
        <div>機能を静的に判定できません。新規に作る HUD を手動で選択してください。</div>
        {choices.map(kind => <Checkbox key={kind} isSelected={manual.includes(kind)} onChange={checked => { setPlan(null); setManual(checked ? [...manual, kind] : manual.filter(x => x !== kind)); }}><Checkbox.Control><Checkbox.Indicator /></Checkbox.Control><Checkbox.Content>{labels[kind]}</Checkbox.Content></Checkbox>)}
      </div>}
      <Button onPress={() => void preview()} isDisabled={busy || (!report.declaration && manual.length === 0) || !report.license?.length}>変換プレビュー</Button>
    </Card.Content></Card>}
    {plan && <Card><Card.Content className="p-6 flex flex-col gap-3">
      <h2 className="text-lg font-semibold">変換プレビュー</h2><pre className="whitespace-pre-wrap">{plan.preview}</pre>
      <div>導入予定: {currentVersionName || "インスタンス未選択"}/mods/{plan.modName}</div>
      <div>コード生成: Kabe Bridge API の UI 描画・入力・設定・起動時バージョン確認を利用。元 JAR のクラス、Mixin、テクスチャは含めません。</div>
      <Button onPress={() => void buildMod()} isDisabled={busy}>Windows x64 DLL をビルド</Button>
    </Card.Content></Card>}
    {build && <Card><Card.Content className="p-6 flex flex-col gap-3">
      <h2 className="text-lg font-semibold">ビルド結果</h2><div>{build.error || "DLL と .mcmod を生成しました"}</div>
      <div className="break-all text-xs">{build.packagePath || build.sourceDir}</div>
      <details><summary>ビルドログ</summary><pre className="max-h-80 overflow-auto text-xs whitespace-pre-wrap">{build.log}</pre></details>
      {!build.error && <><div>導入先: {currentVersionName}/mods/{build.modName}</div>
        <Checkbox isSelected={reviewed} onChange={setReviewed}><Checkbox.Control><Checkbox.Indicator /></Checkbox.Control><Checkbox.Content>生成内容と導入先を確認しました</Checkbox.Content></Checkbox>
        <div className="flex gap-2 flex-wrap"><Button onPress={() => void install(false)} isDisabled={busy || !reviewed || !supported}>導入</Button><Button onPress={() => void install(true)} isDisabled={busy || !reviewed || !supported}>既存の Bridge を更新</Button><Button onPress={() => void manage("disable")} isDisabled={busy}>無効化</Button><Button onPress={() => void manage("delete")} isDisabled={busy}>削除</Button></div>
      </>}
    </Card.Content></Card>}
    {message && <div role="status" className="text-sm">{message}</div>}
  </PageContainer>;
}
