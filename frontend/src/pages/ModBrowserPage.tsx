import React, { useEffect, useRef, useState } from "react";
import { Button, Card } from "@heroui/react";
import { useNavigate } from "react-router-dom";
import { Browser } from "@wailsio/runtime";
import { PageContainer } from "@/components/PageContainer";
import { PageHeader } from "@/components/PageHeader";
import { ROUTES, routeTo } from "@/constants/routes";
import { CancelSearch, DownloadFabricJar, GetCategories, GetDetail, Search } from "bindings/github.com/liteldev/LeviLauncher/internal/app/modbrowserservice";

type Item = { id: string; source: string; name: string; author: string; summary: string; icon: string; downloads: number; categories: string[]; updated: string; versions: string[]; url: string; kind: string; installable: boolean; reason: string };
type File = { id: string; name: string; version: string; gameVersions: string[]; loaders: string[]; dependencies: string[]; installable: boolean; reason: string };
type Detail = { item: Item; description: string; screenshots: string[]; files: File[] };
const messageOf = (e: unknown) => e instanceof Error ? e.message : String(e);
const sorts = [{ id: "popular", label: "人気順" }, { id: "downloads", label: "総ダウンロード数順" }, { id: "updated", label: "更新日順" }, { id: "newest", label: "新着順" }];

export default function ModBrowserPage() {
  const navigate = useNavigate();
  const [source, setSource] = useState<"modrinth" | "curseforge">("modrinth");
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState("popular");
  const [category, setCategory] = useState("");
  const [version, setVersion] = useState("");
  const [loader, setLoader] = useState("");
  const [environment, setEnvironment] = useState("");
  const [page, setPage] = useState(1);
  const [categories, setCategories] = useState<Array<{ id: string; name: string }>>([]);
  const [items, setItems] = useState<Item[]>([]);
  const [total, setTotal] = useState(0);
  const [detail, setDetail] = useState<Detail | null>(null);
  const [detailPage, setDetailPage] = useState(1);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [action, setAction] = useState("");
  const seq = useRef(0);

  useEffect(() => () => { void CancelSearch(); }, []);

  useEffect(() => {
    let live = true;
    setCategories([]);
    void GetCategories(source).then(v => { if (live) setCategories(v || []); }).catch(() => {});
    return () => { live = false; };
  }, [source]);

  useEffect(() => {
    const current = ++seq.current;
    const timer = window.setTimeout(async () => {
      setBusy(true); setError("");
      try {
        const result = await Search({ source, query, sort, category, version, loader, environment, page, pageSize: 20 });
        if (current === seq.current) { setItems(result.items || []); setTotal(result.total || 0); }
      } catch (e) { if (current === seq.current) { setItems([]); setError(messageOf(e)); } }
      finally { if (current === seq.current) setBusy(false); }
    }, query ? 350 : 0);
    return () => { window.clearTimeout(timer); };
  }, [source, query, sort, category, version, loader, environment, page]);

  const openDetail = async (item: Item) => {
    if (source === "curseforge") { navigate(routeTo.curseForgeMod(item.id)); return; }
    setError(""); setAction("詳細を読み込んでいます");
    try { setDetail(await GetDetail(source, item.id) as Detail); setDetailPage(1); }
    catch (e) { setError(messageOf(e)); }
    finally { setAction(""); }
  };
  const analyze = async (file: File) => {
    if (!detail) return;
    setAction("SHA-512 を検証して JAR を準備しています"); setError("");
    try { const jar = await DownloadFabricJar(detail.item.id, file.id, file.name); navigate(`${ROUTES.fabricBridge}?jar=${encodeURIComponent(jar)}`); }
    catch (e) { setError(messageOf(e)); }
    finally { setAction(""); }
  };
  const switchSource = (next: "modrinth" | "curseforge") => { setSource(next); setPage(1); setCategory(""); setLoader(""); setEnvironment(""); setDetail(null); };

  return <PageContainer className="flex flex-col gap-4 p-6 overflow-y-auto">
    <Card><Card.Content className="p-6 flex flex-col gap-4">
      <PageHeader title="Modを探す" description="Modrinth の Java Mod と CurseForge の統合版アドオンを検索します。Java Mod は直接導入できません。" />
      <div className="flex gap-2 flex-wrap"><Button variant={source === "modrinth" ? "primary" : "secondary"} onPress={() => switchSource("modrinth")}>Modrinth</Button><Button variant={source === "curseforge" ? "primary" : "secondary"} onPress={() => switchSource("curseforge")}>CurseForge</Button><Button onPress={() => navigate(ROUTES.modCatalog)}>LeviLamina 用 Mod カタログ</Button></div>
      <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
        <label className="text-sm">キーワード<input aria-label="キーワード" className="w-full rounded-lg p-2 bg-surface-secondary" value={query} onChange={e => { setQuery(e.target.value); setPage(1); }} placeholder="Mod 名を検索" /></label>
        <label className="text-sm">並び順<select className="w-full rounded-lg p-2 bg-surface-secondary" value={sort} onChange={e => { setSort(e.target.value); setPage(1); }}>{sorts.map(s => <option key={s.id} value={s.id}>{s.label}</option>)}</select></label>
        <label className="text-sm">カテゴリ<select className="w-full rounded-lg p-2 bg-surface-secondary" value={category} onChange={e => { setCategory(e.target.value); setPage(1); }}><option value="">すべて</option>{categories.map(c => <option key={c.id} value={c.id}>{c.name}</option>)}</select></label>
        <label className="text-sm">Minecraft バージョン<input aria-label="Minecraft バージョン" className="w-full rounded-lg p-2 bg-surface-secondary" value={version} onChange={e => { setVersion(e.target.value); setPage(1); }} placeholder={source === "curseforge" ? "例: 1.26.60" : "例: 1.21.1"} /></label>
        <label className="text-sm">ローダー<select className="w-full rounded-lg p-2 bg-surface-secondary" value={loader} onChange={e => { setLoader(e.target.value); setPage(1); }}><option value="">すべて</option>{source === "modrinth" ? ["fabric", "forge", "neoforge", "quilt"].map(x => <option key={x} value={x}>{x}</option>) : <option value="bedrock">Bedrock アドオン</option>}</select></label>
        {source === "modrinth" && <label className="text-sm">対応環境<select className="w-full rounded-lg p-2 bg-surface-secondary" value={environment} onChange={e => { setEnvironment(e.target.value); setPage(1); }}><option value="">すべて</option><option value="client_only">クライアント専用</option><option value="client_and_server">クライアントとサーバー</option><option value="server_only">サーバー専用</option></select></label>}
      </div>
      {source === "curseforge" && <div className="text-sm">CurseForge の利用には環境変数 CURSEFORGE_API_KEY が必要です。キーはランチャーの再起動後に反映されます。</div>}
    </Card.Content></Card>
    {error && <div role="alert" className="text-danger">{error.includes("429") ? "API の利用上限に達しました。しばらく待って再試行してください。" : error.includes("401") || error.includes("403") ? "API キーを確認してください。" : error}</div>}
    {action && <div role="status">{action}</div>}
    {!detail ? <>
      <div className="text-sm">{busy ? "検索中…" : `${total.toLocaleString()} 件 / ${page} ページ`}</div>
      {!busy && !error && items.length === 0 && <div role="status">検索結果はありません。</div>}
      <div className="grid grid-cols-1 xl:grid-cols-2 gap-3">{items.map(item => <Card key={`${item.source}-${item.id}`}><Card.Content className="p-4 flex gap-4">
        {item.icon && <img src={item.icon} alt="" className="w-16 h-16 object-cover rounded-xl shrink-0" />}
        <div className="flex-1 min-w-0"><h2 className="font-semibold">{item.name}</h2><div className="text-sm">{item.author} · {item.kind === "java-mod" ? "Java Edition / Bridge 解析対象" : "Bedrock アドオン"}</div><p className="text-sm line-clamp-2">{item.summary}</p><div className="text-xs mt-2">{item.downloads.toLocaleString()} DL · {item.updated?.slice(0,10)} · {(item.categories || []).slice(0,3).join(", ")}</div><div className="text-xs">対応: {(item.versions || []).slice(0,5).join(", ") || "未確認"}</div><div className="text-xs text-warning">{item.reason}</div><div className="flex gap-2 mt-2 flex-wrap"><Button onPress={() => void openDetail(item)}>{item.kind === "java-mod" ? "詳細・Bridge 解析" : "詳細"}</Button>{item.kind !== "java-mod" && (item.installable ? <Button onPress={() => navigate(`${routeTo.curseForgeMod(item.id)}?install=1`)}>導入</Button> : <Button onPress={() => void Browser.OpenURL(item.url)}>公式ページ</Button>)}</div></div>
      </Card.Content></Card>)}</div>
      <div className="flex gap-2 justify-center"><Button isDisabled={page <= 1} onPress={() => setPage(page - 1)}>前へ</Button><span className="p-2">{page} / {Math.max(1, Math.ceil(total / 20))}</span><Button isDisabled={page * 20 >= total} onPress={() => setPage(page + 1)}>次へ</Button></div>
    </> : <Card><Card.Content className="p-6 flex flex-col gap-3">
      <Button onPress={() => setDetail(null)}>一覧へ戻る</Button><h2 className="text-xl font-bold">{detail.item.name}</h2><div>{detail.item.author} · Java Edition / Fabric Bridge 解析対象</div>
      <p>{detail.item.summary}</p><div className="flex gap-2 overflow-x-auto">{(detail.screenshots || []).map((image,i) => <img key={i} src={image} alt={`スクリーンショット ${i+1}`} className="h-36 rounded-lg" />)}</div>
      <details><summary>説明</summary><pre className="whitespace-pre-wrap text-sm max-h-80 overflow-y-auto">{detail.description}</pre></details>
      <Button onPress={() => void Browser.OpenURL(detail.item.url)}>公式ページ</Button>
      <h3 className="font-semibold">バージョン一覧 ({detail.files.length} ファイル)</h3>{detail.files.slice((detailPage-1)*20,detailPage*20).map((file,i) => <div key={`${file.id}-${i}`} className="border rounded-lg p-3 flex flex-col gap-1"><div className="font-medium">{file.version} · {file.name}</div><div className="text-sm">Minecraft: {(file.gameVersions || []).join(", ")} / ローダー: {(file.loaders || []).join(", ")}</div><div className="text-sm">必須依存: {(file.dependencies || []).join(", ") || "なし"}</div><div className="text-xs">{file.reason}</div><Button isDisabled={!file.installable || !!action} onPress={() => void analyze(file)}>JAR を検証して Fabric Bridge で解析</Button></div>)}
      <div className="flex gap-2 justify-center"><Button isDisabled={detailPage<=1} onPress={() => setDetailPage(detailPage-1)}>前へ</Button><span className="p-2">{detailPage} / {Math.max(1,Math.ceil(detail.files.length/20))}</span><Button isDisabled={detailPage*20>=detail.files.length} onPress={() => setDetailPage(detailPage+1)}>次へ</Button></div>
    </Card.Content></Card>}
  </PageContainer>;
}
