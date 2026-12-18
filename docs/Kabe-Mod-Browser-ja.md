# 壁ランチャー: Modを探す

## 対応範囲

サイドバーの「Modを探す」から Modrinth と CurseForge を切り替えます。キーワード、並び順、カテゴリ、Minecraft バージョン、ローダーを指定できます。Modrinth では対応環境も指定できます。初期表示は人気順です。1 ページ 20 件で前後に移動できます。

| 配布元 | 表示する内容 | ランチャー内の操作 |
| --- | --- | --- |
| Modrinth | Java Edition の Mod | 詳細とバージョンを表示。Fabric JAR の SHA-512 を検証して Fabric Bridge の**静的解析**へ渡せます。Java Mod の直接導入はできません。 |
| CurseForge | Minecraft Bedrock のゲーム ID 78022 に属するアドオン | `.mcaddon`、`.mcpack`、`.mcworld` のみ。配布許可、利用可能状態、ゲームバージョン、導入先を確認してから既存の導入処理へ進みます。 |
| LeviMC カタログ | LeviLamina 用ネイティブ Mod | 「LeviLamina 用 Mod カタログ」から既存の導入・更新・無効化・削除機能を使用します。 |

Fabric、Forge、NeoForge の Java Mod は LeviLamina Mod として表示も導入もしません。Fabric Bridge は対応機能の一部を新たな Mod として生成するもので、元の Java コードは実行しません。対応版は Bridge 画面で確認してください。

## CurseForge API キー

CurseForge の公式コンソールで取得したキーを、ランチャーを起動する**前**に Windows のユーザー環境変数 `CURSEFORGE_API_KEY` に設定します。PowerShell の一時的な例:

```powershell
$env:CURSEFORGE_API_KEY = Read-Host 'CurseForge API key'
./LeviLauncher.exe
```

キーは現行ソース、実行ファイル、ログに含めません。未設定でも Modrinth と LeviMC カタログは利用できます。環境変数を変更したらランチャーを再起動してください。旧版に含まれていたキーは現行ソースから削除しました。旧キーは Git 履歴や過去の配布物に残るため、管理者は失効・再発行してください。

## 検索と導入

1. 「Modを探す」で配布元を選び、条件を指定します。Modrinth はキー不要です。CurseForge はキー未設定、429、認証失敗、通信失敗を画面に表示します。
2. カードで名前、作者、概要、ダウンロード数、カテゴリ、更新日、対応バージョンを確認し、詳細を開きます。公式ページへのリンクもあります。
3. CurseForge のファイルでは導入先インスタンスを選びます。ファイル、対応バージョン、必須依存 Mod ID と導入計画を確認してチェックを入れます。パッケージ対応インスタンスでは依存先の ID・バージョンも計画に表示します。UWP などの直接インポートでは必須依存 Mod があるファイルを停止します。依存関係を解決できない場合、バージョンが一致しない場合、配布禁止の場合も停止します。
4. パッケージ導入は既存のトランザクションと依存解決を使用します。ハッシュが提供される場合は、キャッシュから読み込んだ ZIP と新規ダウンロードした ZIP の両方で照合します。直接インポートのダウンロードも公開前にハッシュとサイズを照合し、進捗を表示します。失敗時は未完了のファイルを公開しません。
5. 更新、無効化、削除は既存の「Mod」「コンテンツ」「インストール済みパッケージ」画面を使います。ゲーム起動中は変更せず、ゲームを終了してから操作してください。

Fabric Bridge へ渡す場合は Modrinth の詳細から Fabric JAR を選びます。SHA-512 を確認してから解析画面へ移動します。依存 Mod は解析結果に表示しますが自動変換・自動実行しません。

## 確認方法

Windows x64 でランチャーを起動し、「Modを探す」で Modrinth の初期人気一覧、検索、並び替え、ページ移動、Fabric Bridge への引き渡しを確認します。CurseForge は自分の API キーを設定した上で統合版アドオンを検索し、配布許可とゲームバージョンが明確なもののみテスト用インスタンスへ導入します。導入前にインスタンスのバックアップを作り、ゲーム内でアドオンの読み込みを確認し、無効化と削除も確認します。

API キーなしで CurseForge の実 API、統合版ゲーム内での動作、CurseForge の全カテゴリと全バージョン表記は確認できません。Modrinth の Java Mod は Minecraft Bedrock では動作しません。Fabric Bridge が移植できるのは宣言または手動選択された HUD 機能の一部だけです。

公式仕様: [Modrinth API](https://docs.modrinth.com/api/)、[CurseForge API](https://docs.curseforge.com/rest-api/)。リポジトリの GPL-3.0 ライセンスと既存の第三者表記を維持します。
