# Kabe Java UI

壁ランチャー向けの Windows Bedrock クライアント用 LeviLamina ネイティブ Mod です。

## 変更内容

- ホットバーに 1〜9 の番号を表示し、選択枠を独自のピクセル枠に変更します。
- サバイバルインベントリの 2×2 クラフト欄を右上に配置します。
- アイテム移動、装備、クラフト、体力、経験値の処理はゲーム標準のものを使用します。

UI は Mod に同梱するリソースパックの JSON UI と画像で実装しています。ビヘイビアーパックやサーバーへの導入は不要です。番号は固定表示で、キー設定の変更には追従しません。タッチ・ゲームパッド向けの最適化は対象外です。

## ビルド

Windows x64、Visual Studio の C++ ビルド環境、LLVM/clang-cl 22、xmake 3.0.9、Python 3 を用意します。SDK は LeviLamina クライアント 26.60.14 に固定しています。対応ゲームは Minecraft 1.26.60.5 GDK x64 のみです。詳細は [Windows 実機検証ガイド](WINDOWS_VERIFICATION.md) を参照してください。

Windows 2022 CI の clang-cl と MSVC 14.44 では、LeviLamina 26.60.14 のコマンド処理と `BedrockSpawner` が不完全型を削除するエラーになります。同梱のローカル xmake レシピは、ダウンロードした SDK ソースに必要なヘッダーを先に読み込ませてからビルドします。ゲーム本体やインストール済みの LeviLamina は変更しません。

```powershell
cd native/kabe-java-ui
xmake f -p windows -a x64 -m release
xmake build
python tools/package.py --dll dist/KabeJavaUI.dll --mcmod dist/KabeJavaUI.mcmod
```

生成した .mcmod を壁ランチャーからインポートし、対応する LeviLamina クライアントで起動します。パッケージには DLL、manifest.json、resource_packs/KabeJavaUI が含まれます。Mod を無効化して再起動すると UI 変更も無効になります。

## 表示設定

パッケージ生成時に `--config settings.example.json` を指定すると、JSON で表示を変更できます。省略時は従来の Java 風設定になります。

| 設定 | 値 |
| --- | --- |
| `show_hotbar_numbers` | `true` / `false` |
| `selection_style` | `classic` / `vanilla` |
| `inventory_layout` | `java` / `bedrock` |

```powershell
python tools/package.py --config settings.example.json --dll <DLLのパス> --mcmod dist/KabeJavaUI.mcmod
```

壁ランチャーでは、導入済みの KabeJavaUI をインスタンス設定の「管理」から変更できます。Minecraft を終了してから HUD 設定を適用してください。変更前のファイルは Mod フォルダー内の `config/kabe-hud-backups/` に保存されます。ゲーム内での切り替えは未対応です。

CLI で設定を変更する場合は .mcmod を再生成してインポートし直してください。未知の設定や不正な値はエラーになります。

## 開発と検証

```sh
python tools/package.py --preview /tmp/kabe-java-ui-pack
python -m unittest discover -s tests -v
```

プレビュー出力は UI アセットの確認用です。自動テストは JSON、番号、PNG ヘッダー、パッケージ構造を検証します。Windows での DLL ビルドとゲーム内表示の検証は別途必要です。

実機では以下を確認してください。

1. LeviLamina のログに KabeJavaUI の読み込みが出ること。
2. サバイバルで 9 枠の番号と選択枠が重ならずに表示されること。
3. インベントリの装備・オフハンド・2×2 クラフト操作ができること。
4. レシピブック、UI スケール、画面解像度を変えて表示を確認すること。
5. 他の UI リソースパックや Realm 接続時に競合がないこと。

Bedrock の UI 定義はバージョンによって変わります。更新後は hud.hotbar_grid_frame、hud.hotbar_slot_selected_image、crafting.crafting_panel_2x2 の存在と構造を確認してください。インベントリの完全な Java 版再現やキー入力の再割り当ては未実装です。

## 参考

- https://github.com/LiteLDev/levilamina-mod-template
- https://github.com/Mojang/bedrock-samples
- https://levimc.org/LeviLamina/api_reference/mod/
- https://wiki.bedrock.dev/json-ui/json-ui-intro
