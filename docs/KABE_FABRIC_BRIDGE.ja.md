# Kabe Fabric Bridge（試験版）

## 対応範囲

壁ランチャーは Fabric JAR を静的に読み、`fabric.mod.json`、Mod ID、名前、バージョン、ライセンス、Minecraft / Loader の依存指定、依存 Mod、entrypoints、Mixin、リソース、クラス内の一部 API 参照を表示します。JAR のクラスは実行しません。

| 状態 | 意味 |
| --- | --- |
| 自動移植対応 | `kabe.bridge.json` の宣言済み HUD を定型 C++ へ生成できる |
| 一部移植対応 | 宣言済みまたはユーザー選択の HUD は生成できるが、依存 Mod や Mixin は移植しない |
| 手動移植が必要 | JAR の解析だけでは機能を決められない。HUD を手動選択する |
| 非対応 | ライセンスが不明・対象外、または対応範囲外 |
| 判定不能 | アーカイブまたはメタデータを安全に解析できない |

実装した HUD は座標、FPS、W/A/S/D キー状態、左クリック CPS です。位置、文字サイズ、色、表示の有無を `config/bridge.json` で設定できます。生成した C++ は LeviLamina 26.60.14 クライアントの `BeforeUIRenderEvent`、`KeyInputEvent`、`MouseInputEvent`、`getClientInstance`、`drawDebugText` を使用します。設定ファイルの読み込み、ライフサイクル、ログ、ゲームバージョンチェックも実装しています。

共通の `BridgeAPI.h` に対応バージョン判定と HUD 描画をまとめ、生成 Mod にソースと GPLv3 の `COPYING` を同梱します。FPS は UI 描画イベントの回数から計算する暫定値です。シーンによって実フレームレートと異なる可能性があります。

**対応ゲーム:** Windows x64 GDK 版 Minecraft **1.26.60.5** と LeviLamina **26.60.14** の組合せに限定します。UWP、他のゲームバージョン、Android、サーバー版では導入を止めます。描画が HUD の上に重なるか、入力コードが期待通りかは Windows 実機の確認が必要です。現時点でゲーム内動作を保証しません。

生成 Mod の `manifest.json` は `platform: client` を指定します。DLL の `load()` でもゲーム版と LeviLamina クライアント版を確認し、一致しなければ読み込みを停止してログに理由を残します。

### 未対応

- Java bytecode、Fabric API、Mixin の自動変換や実行
- Java のレンダリング、独自アイテム、ブロック、ネットワーク、GUI、ワールド処理
- 依存 Mod の自動導入と充足確認
- 元 Mod のテクスチャ・翻訳の変換（解析結果には表示）
- JAR 内の入れ子 JAR、jar-in-jar の再帰解析
- 宣言なし JAR からの HUD 機能の自動推定
- 未知のライセンス、複数ライセンス式の自動判定

## 宣言形式

JAR 直下に以下の `kabe.bridge.json` を置きます。宣言は Mod 作者や利用者が内容を確認して追加します。`modId` は `fabric.mod.json` の ID と一致させます。

```json
{
  "schema": 1,
  "modId": "samplehud",
  "features": [
    {"kind": "coordinates", "x": 8, "y": 8, "scale": 1, "color": "#FFFFFF"},
    {"kind": "fps", "x": 8, "y": 30, "scale": 1, "color": "#00FF00"}
  ]
}
```

`kind` は `coordinates`、`fps`、`keystrokes`、`cps` から選びます。`x`、`y` は 0～4096、`scale` は 1～4、`color` は `#RRGGBB` です。同じ機能を二度宣言できません。ライセンスは現在 MIT、Apache-2.0、BSD-2-Clause、BSD-3-Clause、CC0-1.0、GPL-3.0-only、GPL-3.0-or-later の単一 SPDX 識別子に限定します。元の Java クラスとアセットは生成 Mod に含めず、元 JAR の LICENSE があれば `SOURCE_LICENSE.txt` として保持します。生成コードは本リポジトリの GPLv3 に従います。第三者 Mod を配布する前に各 Mod の権利条件を確認してください。

## 導入手順

1. LLVM 22 の `clang-cl`、xmake 3.0.9、Visual Studio 2022 C++ Build Tools と Windows SDK を導入し、`clang-cl` と `xmake` を PATH に通します。
2. 壁ランチャーで Minecraft 1.26.60.5 の GDK インスタンスと LeviLamina 26.60.14 クライアントを用意します。
3. サイドバーの **Fabric Bridge** を開き、JAR を選ぶかドラッグ＆ドロップします。解析結果の未対応項目、依存 Mod、ライセンスを確認します。
4. 宣言がない場合は、新しく生成する HUD を手動選択します。**変換プレビュー**で機能と導入先を確認します。
5. **Windows x64 DLL をビルド**を押します。成功後、ビルドログと `.mcmod` のパスを確認します。
6. 内容と導入先の確認チェックを入れ、**導入**を押します。すでに同名 Mod がある場合は **既存の Bridge を更新**を選びます。更新は設定と無効化状態を保持し、元の設定を `bridge.json.bak` に複製します。導入失敗時は既存 Mod にロールバックします。
7. Minecraft を再起動し、シングルプレイで確認します。

`.mcmod` を手動導入する場合は、インスタンスの Mod 管理画面から読み込みます。Minecraft のゲームフォルダーへ直接 JAR をコピーしないでください。

## 設定・無効化・アンインストール

導入先の `mods/KabeBridge_<Mod ID>/config/bridge.json` で各機能の `x`、`y`、`scale`、`color`、`enabled` を変更し、ゲームを再起動します。Mod 管理画面の設定編集機能も利用できます。設定を初期化するには `bridge.json.bak` を別名で保管した上で、生成元の `.mcmod` 内の `config/bridge.json` を復元します。無効化は Bridge 画面の **無効化**、または Mod 管理画面で行います。削除は Bridge 画面の **削除**か Mod 管理画面から行います。元の Fabric JAR は削除されません。

## Windows 実機での確認

1. Minecraft 1.26.60.5 GDK と LeviLamina 26.60.14 のクライアントが起動することを先に確認します。
2. テスト用 `samplehud.jar` を生成し、Bridge 画面で解析します。4 機能と `自動移植対応` が表示されることを確認します。
3. 変換・ビルド・導入後、シングルプレイのワールドで座標値が移動に追従し、FPS が更新されることを確認します。
4. W/A/S/D を押して表示が変わり、左クリックを繰り返して CPS が変わることを確認します。
5. `bridge.json` の色、位置、サイズ、`enabled` を変更して再起動し、反映を確認します。
6. Mod を無効化して再起動し、表示が消えることを確認します。再有効化と更新で設定が維持されることを確認します。
7. 1.26.60.5 以外のテストインスタンスでは導入・起動が停止し、エラーが出ることを確認します。**実際のゲームデータで検証する場合は元のセーブをバックアップしてください。**

CI は JAR 解析、Go テスト、生成ソースの Windows x64 DLL ビルド、`.mcmod` 作成を行います。CI には Minecraft のゲーム画面がないため、ゲーム内動作は検証できません。

## 開発者向け

```powershell
python testdata/fabricbridge/build_sample.py samplehud.jar
go run ./cmd/kabe-fabric-bridge analyze samplehud.jar
go run ./cmd/kabe-fabric-bridge generate samplehud.jar generated/KabeBridge
cd generated/KabeBridge
xmake f -p windows -a x64 -m release -y
xmake -y
cd ../..
go run ./cmd/kabe-fabric-bridge package generated/KabeBridge
```

サンプル JAR は独自の Fabric メタデータと Java クラス、HUD 宣言を含む静的解析用フィクスチャです。Java クラスは Bridge の描画機能として実行しません。
