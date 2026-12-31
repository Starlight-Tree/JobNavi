# JobNavi（星庭ジョブ）

[![CI](https://github.com/Starlight-Tree/JobNavi/actions/workflows/ci.yml/badge.svg)](https://github.com/Starlight-Tree/JobNavi/actions/workflows/ci.yml)

[English](README.md) | 日本語

月面・軌道都市・惑星ザーハードの植物園とガーデンの求人を探せる、架空の求人サイト「JobNavi」です（Go、Next.js、Postgres 17、Docker Compose）。運営の「星庭ワークス」、地名、通貨「ルミ」、データはすべて架空です。

| 求人検索（条件ごとの件数つき） | 求人の詳細（画像つき） |
|---|---|
| <a href="docs/images/search.png"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/search-dark.png"><img alt="求人検索。条件のチップ（選択肢ごとの件数つき）と、サムネ・タグ・給与のある求人カード" src="docs/images/search.png"></picture></a> | <a href="docs/images/detail.png"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/detail-dark.png"><img alt="求人の詳細。ヒーロー画像、ギャラリー、募集の条件" src="docs/images/detail.png"></picture></a> |

## 特徴

- **求人検索:** 条件（雇用形態・エリア・乗り場・職種）は URL に持ちます。選択肢ごとに件数を出し、選んだ条件はチップで外せます。キーワードの検索は、言葉の順位（BM25）と意味の近さを合わせて並べることもできます（任意。[docs/development.md](docs/development.md)）。
- **3 問の診断:** `/diagnosis` はログイン不要です。答えに合う求人を最大 6 件、どの条件が合ったかと一緒に出します。
- **関連する求人とおすすめ:** 求職者が見た求人と、条件の一致から順位をつけます（[docs/recommendation.md](docs/recommendation.md)）。
- **求職者と園の別々のログイン:** 求職者は Google（Better Auth）、園はパスワード（argon2）です。権限は API が毎回 SQL の条件で確かめ、他の園の求人は 404 です。
- **園による画像の管理:** ドラッグ＆ドロップで追加・並べ替え・ヒーロー指定・削除ができます。API がファイルを検証し、位置情報を除いて再エンコードします（[docs/image-storage.md](docs/image-storage.md)）。
- **画像の置き場を差し替えられる:** 本体はストレージ（開発はフォルダー。Cloudflare R2 などの S3 互換にも置けます）、求人との対応は DB に置きます。食い違いは `reconcile` で報告できます。
- **番号付き SQL のマイグレーション:** 適用済みのファイルは sha256 で書き換えを検出します。

## 開発方針

**AI 駆動開発です。AI への規則、設計の記録、テストで進め方を縛っています。**

- **AI への規則:** [CLAUDE.md](CLAUDE.md) に、承認が要る操作（コミット・プッシュ・実 API など）を書き、`.claude/hooks/` のフックが危ないコマンドを止めます。
- **設計の記録:** 求人検索の画面の調査（[docs/ux-research.md](docs/ux-research.md)）と、API を Python から Go に置き換えた記録（[docs/go-migration.md](docs/go-migration.md)）。
- **検証:** 使い捨ての Postgres 17 での Go のテスト（スキップが 1 件でもあれば CI が落ちます）、画面のテスト・ビルド・型検査。

## クイックスタート

Docker が要ります。初めての環境（空の DB）では、`migrate`、`seed`、`seed-images` を 1 回ずつ実行します（`up` では起動しません）。

```bash
docker compose up -d db
docker compose run --rm migrate       # マイグレーション
docker compose run --rm seed          # ダミーの求人とアカウント
docker compose run --rm seed-images   # ダミーの画像
docker compose up -d --build
```

<http://localhost:3210> を開きます（API の死活確認: <http://localhost:8210/health>）。ダミーの園のアカウントはローカル専用で、`hoshiniwa-garden@example.com`、パスワード `star-garden-demo`、<http://localhost:3210/garden/login> から入ります。求職者は Google でログインします。自分の OAuth クライアントの登録が要り、この手順（3210 番）で使うときは、戻り先に 3210 番の URL も登録します（[docs/development.md](docs/development.md) の「Google でのログイン」。3200 番だけの登録では、ログインできない見込みです）。

開発は、開発コンテナ（`.devcontainer/`。VS Code の「Reopen in Container」）で行います。中で `scripts/dev.sh` を実行すると、同じ画面が <http://localhost:3200> で動きます。

Google でのログイン、テスト、`BETTER_AUTH_SECRET` を決めたら変えない決まりは、[docs/development.md](docs/development.md) にあります。

## 仕組み

```mermaid
flowchart LR
    G["園が画像を<br/>アップロード"] --> A["Go の API<br/>形式・容量・<br/>寸法を検証"]
    A --> E["位置情報を<br/>除いて<br/>再エンコード"]
    E --> S[("ストレージ<br/>フォルダー / R2")]
    E --> D[("Postgres<br/>どの求人の<br/>画像か")]
    S --> P["公開 URL<br/>（ブラウザーが<br/>取得）"]
```

アップロードした画像は、必ず API を通ります（ストレージへ直接は送りません）。API は JPEG・PNG・WebP だけを受け付け、EXIF と位置情報を除いて再エンコードし、本体をストレージに、求人との対応を DB に置きます。詳しくは [docs/image-storage.md](docs/image-storage.md)。

## アーキテクチャ

```mermaid
flowchart LR
    B[ブラウザー] --> F["Next.js<br/>frontend（:3210）"]
    F -->|"サーバー側から呼ぶ"| A["Go の API<br/>backend（:8210）"]
    A --> DB[("Postgres 17")]
    A -->|画像の保存| S[("ストレージ<br/>フォルダー / Cloudflare R2")]
    B -->|画像の取得| S
```

Docker Compose で、DB・API・画面を動かします。本番環境はありません。ブラウザーは API を直接呼ばず、画面のサーバー側が呼びます。そのとき、ログイン中の求職者の短命の JWT を付け、API が検証します。画像は、公開 URL からブラウザーが取得します。

## ドキュメント

文書は日本語です。

### まず読む

| 文書 | 内容 |
|---|---|
| [docs/development.md](docs/development.md) | 構成と版、起動、テスト、ダミーデータ、マイグレーション、CI |

### 企画・要件

| 文書 | 内容 |
|---|---|
| [docs/ux-research.md](docs/ux-research.md) | 求人検索の画面の調査と採用した案 |

### 設計

| 文書 | 内容 |
|---|---|
| [docs/image-storage.md](docs/image-storage.md) | 画像の仕組み、設定、マイグレーション、バックアップと復旧、R2 |
| [docs/recommendation.md](docs/recommendation.md) | 関連する求人・おすすめの順位のつけ方と限界 |
| [docs/access-separation.md](docs/access-separation.md) | 権限と資格情報のプロジェクトごとの分離 |
| [CLAUDE.md](CLAUDE.md) | AI コーディングエージェント向けの規則（各フォルダーにもあります） |

### 検証・記録

| 文書 | 内容 |
|---|---|
| [docs/go-migration.md](docs/go-migration.md) | API を Python から Go に置き換えた範囲と、同じであることの確かめ方 |
| [docs/image-gen-resources.md](docs/image-gen-resources.md) | 画像生成ジョブ（試作）の設定と確認の記録 |

## このリポジトリについて

ポートフォリオとして公開している個人開発で、2 種類の利用者（求人を探す人と園）の認証・権限の分離、画像の安全な受け入れと保存、既存の DB を壊さないマイグレーションといった課題を試すために作りました。秘密情報は含みません（`.env` は Git の管理外で、`.env.example` だけを置いています）。パターンによる秘密の検査は、完全な保証ではありません。

## ライセンス

[MIT](LICENSE)
