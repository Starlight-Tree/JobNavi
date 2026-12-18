# 画像生成ジョブの台帳（試作）

Vertex AI で画像を生成する Cloud Run Job について、**何が・どこに・どの設定でデプロイされ、何が成功したか**の記録。
このジョブは、docunavi のヒーロー画像のために作った試作で、星庭ジョブのアプリ本体（`backend/` `frontend/`）からは使っていない。星庭ジョブで画像生成を使うときの土台として残してある。

- 最終更新: 2026-12-19（ジョブを `imagen-app-2026` から `genai-shared-2026` へ移した記録〔3.5〕と、それに合わせた 1 節・2 節・7 節の値）。その前の更新は 2026-11-20（親トークンの Secret の版と実 R2 での確認の報告（3.3）、保存先のバケットを `docunavi-hero` に分離した報告（3.4）、同日のホストの回答（検証の詳細、Secret の版の状態）とユーザーの決定（3.2 手順 4、3.4）を反映。Job の環境変数 `R2_BUCKET` を変更した報告はある。2026-11-20 の報告に、画像生成の実行は含まれない（実行は 3.2 の 2026-11-02 まで。分離後の新バケットでの通し実行は未実施）。2 節で 2026-11-20 の報告に基づくのは、`R2_BUCKET` の値、2 つの Secret の行、出力先、generation の行だけ。ほかの行は 2026-11-02 の報告のままで、generation 13 では読み直していない）
- 各行の「状態」に、確認の根拠を書く。**確認できていないことは「未確認」と書く**（推測で埋めない）。
- 秘密情報（キー・トークン・DB の接続文字列）、資料の本文、機密を含むプロンプトは書かない。プロジェクト ID やリソース名は秘密ではないので書く。

状態の凡例:

| 状態 | 意味 |
|---|---|
| 報告 | 運用者がコンソールまたは `gcloud` で見て報告した内容。**生の出力はこのリポジトリに無い**（取得したら `docs/image-gen-evidence/` へ。8 節） |
| ソースで確認 | このリポジトリのコミットを読んだ。**デプロイ済みの設定とは別物**（4 節） |
| 未確認 | まだ誰も見ていない |

## 1. 区別すること（混ぜない）

| 軸 | 値 | 備考 |
|---|---|---|
| コードの管理先 | このリポジトリの `jobs/image-gen/` | 成功した実行のイメージの元のコードがここにあるかは**未確認**（2 節・4 節） |
| ジョブの配置先（プロジェクト） | `genai-shared-2026`（2026-12-19 から。それまでは `imagen-app-2026`。3.5） | AI の共有のプロジェクト（表示名 Gemini Paid）。docunavi の本番（`docunavi-app`）とは別のプロジェクトのままで、費用の超過が本番の停止に波及しないようにしている |
| ジョブの配置リージョン | `asia-northeast1` | Cloud Run Job と Artifact Registry の場所 |
| Vertex AI の location | `global` | モデルを呼ぶ場所。配置リージョンとは別の概念 |
| デプロイ済みの設定 | 2 節・3 節 | 実際に動いたもの |
| ソースの設定 | 4 節 | **デプロイ済みとは限らない** |

## 2. デプロイ済みの設定

| 項目 | 値 | 状態 |
|---|---|---|
| ジョブ名 | `image-generation-job` | 報告 |
| 正確なモデル ID（2026-10-29 の成功した実行） | `gemini-3.1-flash-lite-image` | 報告。イメージ内の `/app/main.py` での確認は**未** |
| 呼び出し方式 | **未確認**（`generate_content` か別か） | |
| イメージ（成功した実行） | `asia-northeast1-docker.pkg.dev/imagen-app-2026/image-repo/imagen-fast-job@sha256:ae0fbf302a87d2c8bbdf2df0524a394cc7302db8282cba7b35e308988f64eeac` | 報告。ダイジェストで固定。**`latest` などのタグは、成功版の識別に使わない**。このイメージは `genai-shared-2026` へ写していない（`imagen-app-2026` は 2026-12-19 に削除した。7 節） |
| 対応するソースコミット | **未確認** | 4 節 |
| イメージ（現在） | `asia-northeast1-docker.pkg.dev/genai-shared-2026/image-repo/docunavi-hero-job@sha256:db1e9cd35528902a02c155c4db3af719306beace40fe432e96486acbbc20ed51`（成功した実行の `imagen-fast-job` とは別のイメージ名。2026-12-19 に、`imagen-app-2026` の同じダイジェストのイメージを写した。3.5） | 報告（2026-11-02。移した先は 2026-12-19 の `gcloud run jobs describe` と `gcloud artifacts docker images list`）。成功した実行のイメージと同じかは**未確認** |
| 実行サービスアカウント（現在） | `hero-image-job@genai-shared-2026.iam.gserviceaccount.com`（2026-12-19 に作り直した。元は `hero-image-job@imagen-app-2026`）。プロジェクトの役割は `roles/aiplatform.user` だけ。ほかに、Secret `r2-docunavi-hero-write-temp` の `roles/secretmanager.secretAccessor`（`editor` なし、利用者が管理するキーなし） | 報告（2026-12-19。`gcloud projects get-iam-policy`・`gcloud secrets get-iam-policy`・`gcloud iam service-accounts keys list --managed-by=user`）。生の出力は未受領 |
| 実行サービスアカウント（成功した実行の時点。復旧用） | 既定の Compute Engine サービスアカウント。`roles/aiplatform.user` と `roles/editor` を持つ（権限は変えていない） | 報告 |
| タスク数・再試行（成功した実行） | `taskCount: 2`、`maxRetries: 1` | 報告 |
| タスク数・再試行（現在） | `taskCount: 5`、`maxRetries: 0`、並列数は未設定（既定） | 報告（2026-11-02。2026-12-19 に、移した先のジョブでも同じ値〔タイムアウトは 300 秒〕を `describe` で見た）。変更の日時と操作は未確認 |
| 環境変数・Secret（現在） | 名前: `GOOGLE_CLOUD_PROJECT`、`GOOGLE_CLOUD_LOCATION`、`R2_BUCKET`、`R2_ACCOUNT_ID`、`R2_TEMP_CREDENTIALS`。うち `R2_TEMP_CREDENTIALS` は Secret `r2-docunavi-hero-write-temp`（版 `latest`）への参照。`PLAN_JSON` と `PLAN_SHA256` はジョブの定義に無く、実行時に `--update-env-vars` で渡す。`R2_BUCKET` の値は `docunavi-hero`（2026-11-20 に `hoshiniwa-images` から変更。3.4）。2026-12-19 に移した先のジョブ（generation 1）も、名前の一覧と Secret の参照は同じで、`GOOGLE_CLOUD_PROJECT` は `genai-shared-2026`、`GOOGLE_CLOUD_LOCATION` は `global`、`R2_BUCKET` は `docunavi-hero`（3.5） | 報告（秘密の値は出していない。`R2_BUCKET` の値だけ 2026-11-20 の報告で、名前の一覧と Secret 参照は 2026-11-02 の報告のまま。3.4。移した先は 2026-12-19 の `describe`） |
| Secret Manager（移した先。`genai-shared-2026`） | 2026-12-19 に 3 つを作り直し、元の有効な版を写した。`r2-docunavi-hero-parent` は版 1（元の版 6）だけ enabled。`r2-docunavi-hero-read-temp` は版 1（元の版 2）だけ enabled。`r2-docunavi-hero-write-temp` は、版 1（元の版 4。期限切れ）が destroyed、版 2（3.5 の実行の前に足した TTL 20 分の一時キー）が enabled で `latest`。Secret の IAM は、write-temp の `secretAccessor` が `hero-image-job@genai-shared-2026` だけで、parent・read-temp は空。上の 2 行は、元の `imagen-app-2026` の記録 | 報告（2026-12-19。`gcloud secrets versions list`・`gcloud secrets get-iam-policy`）。生の出力は未受領 |
| Secret Manager（親トークン用） | Secret `r2-docunavi-hero-parent`。報告（2026-11-20 のホストの回答）では、版 1〜5 は disabled、版 6 だけが enabled。版 1〜4 をいつ・誰が無効化したか、中身が何かは未確認。2026-11-02 の記録は「版なし」だったが、報告では版 5 が 2026-11-01 16:27 UTC に作られており、食い違う（理由は未確認）。誰にも `secretAccessor` を付けない方針で、Secret 自体への IAM 付与は無かった（報告）。版 6 は、docunavi 専用の新しいトークン `docunavi-hero-parent` の鍵として入れた（手順と access_key_id の違いが根拠。Cloudflare 側のトークン ID の文字列の突き合わせは未。範囲の変更に鍵の動作が追従したことから、ホストは版 6 をこのトークンの鍵と見る。3.4）。このトークンの範囲は、2026-11-20 に `hoshiniwa-images` から `docunavi-hero` に変更した（鍵の値は変わらず、版 6 のまま。3.4）。版 5 の持ち主は**推定**（`hoshiniwa-images-rw`。未確認）。トークン `hoshiniwa-images-rw` は失効しないと、ユーザーが決めた（3.4） | 報告（2026-11-20。3.3・3.4）。生の出力は未受領 |
| Secret Manager（書き込み用の一時キー） | Secret `r2-docunavi-hero-write-temp`。報告（2026-11-20）では、版 3（当時の `latest`）は DESTROYED。版 4（2026-11-20 01:49 UTC に追加。バケット `docunavi-hero`・prefix `docunavi-hero/`・write・TTL 900 秒。版 6 の親から署名）を足した（足した理由は報告に無い）。版 1・2（2026-11-01 作成、期限切れ、`latest` ではない）は、ユーザーの承認のもと、ホストが 2026-11-20 に破棄した（破棄済み。報告）。いま enabled なのは版 4 だけ（報告）。版 4 は破棄していない（版 4 は TTL 900 秒の 15 分で期限切れ。3.2 手順 1 の `--ttl 1200` なら 20 分）。版 1・2 が enabled のままだった理由は、ホストの記録に無い。3.2 の手順 4 は、2026-11-20 の決定で「今回足した版を残し、その前の版を破棄する」に変えた（3.4） | 報告（2026-11-20。3.4）。生の出力は未受領 |
| 出力先・回収 | **Cloudflare R2**（バケット `docunavi-hero`、prefix `docunavi-hero/<資料 ID>/<plan ハッシュ先頭 16 文字>.png`。2026-11-20 に、星庭ジョブのバケット `hoshiniwa-images` から分離した（3.4）。名前は `.png` だが中身は JPEG の場合がある）。書き込みは `If-None-Match: *` で、既存は上書きしない。回収は、読み取り専用の一時キーで取り出す（3.2）。**3.1 の動作確認の実行の時点では、コンテナ内のファイルだけで、画像は失われた** | 3.2 の実行で、旧バケット `hoshiniwa-images` への保存と回収を確認。分離後（`docunavi-hero`）は、ジョブでの保存と回収は未実施（3.4）。生のログは未受領 |
| ジョブの現在の最新の版（generation） | 移した先（`genai-shared-2026`）は 1（2026-12-19 の `describe`。作り直したため 1 から）。以下は元の `imagen-app-2026` の記録: 13（2026-11-20 の報告。`R2_BUCKET` の変更で 12 → 13 になった直後の値。同じ日のホストの `describe` の確認（版 1・2 の破棄の前）でも 13。破棄の後も 13 のままと報告された（確認の方法・時刻は未記録）。その後の変更の有無と、generation 13 のイメージのダイジェストは未確認） | 報告（3.4） |
| 成功したイメージが Artifact Registry に残っているか | **未確認**。`imagen-app-2026` の Artifact Registry にあったが、2026-12-19 にプロジェクトごと削除した（`genai-shared-2026` へ写したのは `docunavi-hero-job` だけ）。2027-01-18 ごろまでにプロジェクトを戻せば、残っている可能性がある（7 節） | 掃除のルールで消えていないか（5 節の手順 5）。2026-12-19 からは、プロジェクトを戻さないと確かめられない |

### 2.1 モデルの 3 区分（混ぜない）

| # | 区分 | 値 | 状態 |
|---|---|---|---|
| 1 | 2026-10-29 に成功したモデル | `gemini-3.1-flash-lite-image` | 報告。イメージ内での確認は**未** |
| 2 | その後に、下書き用（安いモデル）として選んだモデル | **特定できていない** | 記録が見つかっていない。**モデルの確定は保留中** |
| 3 | 現在デプロイされているモデル | **未確認** | 現在のイメージのダイジェストの中身を、まだ読んでいない |

リポジトリのコミット・ファイルに現れるモデル名は、`gemini-nano-banana-2.1`（`frontend/scripts/generate-images/`。API キーの経路）と `gemini-3.1-flash-lite-image`（`jobs/image-gen/main.py`）の 2 つだけ。
名前に `fast` / `lite` が付くことだけでは、「安い下書き用」の根拠にしない。
2 と 3 は、`scripts/inspect-image-gen.sh` の「ジョブの現在の定義」と「リポジトリのイメージ一覧」で確かめる（読み取りのみ）。成功した実行より後に作られたイメージがあれば、その `/app/main.py` を `--read-source` で読む。

### 2.2 実行身分と費用の扱い（運用ルール）

- 成功した実行の実行身分は、既定の Compute Engine サービスアカウント（`roles/editor` を持つ）。**VM は起動しておらず、VM の費用は発生しない**（報告）。ただし `editor` は広く、ジョブのコードの誤りや取り込んだ入力の指示で、他のリソースを変更・削除できてしまう。
- 2026-11-02 に、専用のサービスアカウント `hero-image-job`（`roles/aiplatform.user` のみ）へ切り替えた。`aiplatform.user` だけで `generate_content`（`global`）が通るかは、実行するまで**未確認**。
- 出力先への書き込みは、IAM ではなく R2 の一時キー（`PutObject` / `HeadObject`、`docunavi-hero/`、15〜30 分）で行う。親トークンの Secret には、誰にも権限を付けない。
- **1 回の `execute` の生成呼び出しの上限は `taskCount × (1 + maxRetries)`**（現在は 5 × 1 = 5 回）。実行の前に、題材・枚数・費用の扱いを示して承認を得る。`scripts/inspect-image-gen.sh` が、ジョブの設定から計算して表示する。
- 実行の前に、出力の回収方法（保存先がコンテナ内だけではないこと）を確認する。確認できないうちは実行しない。失敗しても自動で再実行しない。
- 結果は「ジョブ成功」「画像生成 API の成功」「保存」を分けて報告する。ジョブ成功だけでは、画像生成の成功とみなさない（ログの API 応答と保存の行、出力先の新しいオブジェクトで確かめる）。

## 3. 成功した実行（記録）

実行 ID `image-generation-job-fjtcv`、成功日時 2026-10-29 13:41 UTC。すべて「報告」で、生の出力は未受領。

| 段階 | 結果 |
|---|---|
| デプロイした | 実行時のイメージは 2 節のダイジェスト。いつ・どのコマンドでデプロイしたかは**未確認** |
| 実行した | 実行一覧で 2/2 タスクが完了 |
| 画像生成に成功した | 両タスクのログに画像保存の行と `exit(0)` |
| 画像を保存・回収できた | **未確認**。ログに出たファイル名は `output_task0_0.png` と `output_task1_0.png` |
| 画面に表示できた | **未** |

### 3.1 動作確認の実行（2026-11-02、1 回）

ジョブ成功、画像生成 API は 2 回とも成功。保存先はコンテナ内のローカルファイルで、GCS へのアップロードは無く、**画像は回収できない**（終了後に失われる）。実行 ID と生のログは未受領。
この実行から分かったのは、「画像生成 API を呼べる」ことだけ。

「デプロイした」「実行した」「生成に成功した」「保存・回収できた」「画面に表示できた」は、別々に記録する。1 つが済んだことを、次が済んだことにしない。

### 3.2 R2 へ保存した実行（2026-11-02）

保存先は、旧バケット `hoshiniwa-images` の `docunavi-hero/`（1 回目は報告に明記。2 回目の 5 枚は、`R2_BUCKET` の旧値からの推定）。2026-11-20 に、バケットを `docunavi-hero` に分離し、旧バケットの `docunavi-hero/` にあった 8 件（画像 6 枚と、test という名前の 2 件。由来は不明。2 件が 8 件に含まれることは以前の報告による。ホストの回答の `test/` との位置の関係は未確認）を削除した。この 6 枚が 3.2 の 6 枚と同じかは、枚数と資料 ID の単位（旧 prefix の `1/`〜`6/`）が合うだけで、ファイル名の 1 枚ずつの照合は無い（3.4）。

| 回 | 内容 | 結果 |
|---|---|---|
| 1 回目（ヒーロー 1 枚） | docunavi の資料 4 の画像。実行 ID `image-generation-job-z6fgz`。R2 のオブジェクトは、旧バケット `hoshiniwa-images` の `docunavi-hero/4/1179505c52d20892.png`（旧バケットの 8 件の削除に含まれると推定。枚数と資料 ID の単位の一致のみ。docunavi の `docunavi-documents` の `hero/` に写しがあると報告されたが、大きさの一致だけで、このオブジェクトとの照合と内容の一致は未確認。3.4） | 保存に成功し、docunavi の DB に取り込んで承認し、本番に表示された |
| 2 回目（5 枚） | 資料 1・2・3・5・6。`max_images: 5`、モデル `gemini-3.1-flash-lite-image`、16:9。plan の SHA-256 先頭は `3200171cc78f8b84` | ジョブ成功、5 枚すべてが R2 に保存、エラーなし、生成呼び出しは 5 回。取り出したファイルの大きさはログと一致し、先頭バイトは 5 枚とも JPEG。目で確かめ、docunavi に取り込んで承認した。保存先は旧バケットと推定（`R2_BUCKET` の旧値から）。削除は上のとおり（3.4） |

**実行の手順（運用者がホストで行う）**

1. 親の鍵（Secret `r2-docunavi-hero-parent` の JSON）を標準入力に流し、`scripts/issue-r2-temp-credentials.py --kind write`（`--ttl 1200`）で、書き込み用の一時キーをローカルで署名する。
2. 一時キーを、Secret `r2-docunavi-hero-write-temp` の**新しい版**として追加する（ジョブは `latest` を参照する）。
3. `gcloud run jobs execute image-generation-job --wait --update-env-vars` で、`PLAN_JSON` と `PLAN_SHA256` を渡して実行する。
4. 終了時に、**今回足した版を残し、その前の版を破棄する**。今回足した版（`latest`）は破棄しない。破棄すると、Job が Ready=False になる（実測。報告）。「その前の版」は、足す前の `latest` と読める。足す前に enabled の版が複数あるとき、手順 2 で版を足せなかったとき、手順 3 の実行が失敗したときの扱いは、決定に無く、未決。残した版の鍵は、期限が来るまで、有効な write の鍵（`docunavi-hero/` 向け）として enabled のまま残る。決定文は「残した版は 15 分で期限切れ」。15 分は 2026-11-20 の版 4 の TTL（900 秒）の値で、手順 1 の `--ttl 1200` で署名すると、署名から 20 分になり、食い違う（標準の TTL をどちらにするかは、決定に無く、未決）。期限切れの鍵は使えないことは、ホストの説明で、実測は報告に無い。
   （2026-11-20 のユーザーの決定。以前の手順 4 は「終了時に、追加した版を破棄する（失敗しても破棄する）。」で、`latest` が DESTROYED になり、Ready=False になりえた。2026-11-20 の報告: `R2_BUCKET` の変更の直後に、Job は Ready=False だった。`latest`（版 3）が DESTROYED だったため。手順 2 で新しい版（版 4）を足すと、Ready=True に回復した。**この新しい手順での実行は、まだ無い。** Ready=False のままで `execute` が通るかは未確認。3.4）

取り出しは、`--kind read`（`--ttl 900`）で署名した一時キーを、使い捨てのコンテナに環境変数で渡して行う。保存済みの資料は、再実行しても生成を呼ばない（保存の有無を先に確かめる）。
**未確認:** 1 枚あたりの単価と請求額、一時キーの版が破棄されたことの確認出力、`taskCount` を 5 にした操作。この実行で使った親の鍵の版は、記録が無い（版 5 に当たると読めるが、未確認。版 6 の作成は 2026-11-20 で、この実行より後）。

### 3.3 親の鍵の版の切り替えと、実 R2 での確認（報告 2026-11-20）

この節の報告（バケット分離の前）には、ジョブの変更・実行は含まれない（同じ日の `R2_BUCKET` の変更は 3.4）。これは、親の鍵（Secret `r2-docunavi-hero-parent`）の版の整理と、R2 への直接の書き込み・読み取りの確認。デプロイ・実行・生成成功・保存と回収・画面表示の 5 段階は、どれも進めていない（直接の PutObject・GetObject は、ジョブの保存と回収の記録ではない）。値は出していない（運用者の報告）。この節の確認は、当時のトークンの範囲（`hoshiniwa-images` だけ）からの推定で、バケット分離の前の確認と読める（報告にバケット名の明記は無い）。分離後の確認は 3.4。

**版 6 の鍵:** docunavi 専用に新しく作った Account API token `docunavi-hero-parent`。作成日 2026-11-20、権限は Object Read & Write、作成時の範囲はバケット `hoshiniwa-images` だけ（同じ日のうちに `docunavi-hero` だけに変更した。3.4）、期限 2027-05-20（6 か月）、IP 制限なし。
報告では、作成画面に prefix の制限は無かった。当時（範囲が `hoshiniwa-images` のとき）は、設定上、親の鍵でバケット全体を読み書き・削除できると読めたが、試したのは、確認用の 1 件（`docunavi-hero/` 内）の DeleteObject（204）だけだった。その後、範囲を専用バケット `docunavi-hero` に変えたので、星庭ジョブの画像には及ばないと読める（根拠は、旧バケット内の存在しないオブジェクトへの HEAD〔バケット自体への HEAD ではない〕が親の鍵でも 403 だったこと。Put・Get・Delete・一覧は未試験。3.4）。
版 6 がこのトークンの鍵だとする根拠は、作成直後の画面から値を表示せずに版 6 として入れたことと、版 5 との access_key_id の違い（比較だけで、値は見ていない）。access_key_id が違うことだけでは、新トークンの鍵の証明にならない。Cloudflare 側のトークン ID との突き合わせは未（下の未確認）。

| 項目 | 結果 |
|---|---|
| 確認に使った鍵 | 版 6 の親（上の `docunavi-hero-parent`）から署名した一時キー。確認の対象は、分離前のバケット `hoshiniwa-images` と推定（報告に明記は無い） |
| write の一時キー | `docunavi-hero/` への PutObject → 200 |
| read の一時キー | GetObject → 200（内容一致）、HeadObject → 200 |
| 後片付け | 確認用に置いた 1 件だけを、親の鍵で DeleteObject（204）。HeadObject は 404 で、残っていない。確認用のスクリプトも削除した（リポジトリの `scripts/probe-r2-temp-credentials.py` と同じものかは、報告から分からない）。旧バケットにあった test 2 件との関係は、3.4 の未確認 |
| 版 5 | 2026-11-01 16:27 UTC に作られた。版 6 とは別の鍵で、R2 では有効だった。持ち主は**推定**で `hoshiniwa-images-rw`（Cloudflare 側の ID と未突合）。Secret 自体への IAM 付与は無かった（プロジェクト全体の権限による読み取りと、アクセスログは未確認）。2026-11-20 に、Secret Manager 上で無効化した（`gcloud secrets versions enable` で戻せる）。R2 側のトークンの失効ではなく、版 5 の鍵が今も R2 で有効かは未確認。Secret Manager 上で有効なのは版 6 だけ |

**未確認:**
- 版 6 の access_key_id と、Cloudflare 側のトークン ID の文字列の突き合わせ（ホストは、動作で、範囲の変更に鍵が追従したことを確認したと報告した。3.4）。版 5 の持ち主（`hoshiniwa-images-rw` は推定）。版 5 の鍵が今も R2 で有効か（午後は有効。いまは再確認していない。Secret の無効化だけで、トークンは失効していない）。版 1〜4 は disabled と報告されたが、いつ・誰が無効化したかは未確認（3.4）。
- 版 5 が `hoshiniwa-images-rw` の鍵なら、その写しが Secret Manager の版 5 に入っている。R2 側のトークンは失効しておらず、鍵が有効なままの可能性がある（未確認。`enable` で戻せる）。トークンの失効（再発行）は、しないと、ユーザーが 2026-11-20 に決めた（3.4）。版 5 の Secret Manager 上の破棄は、決定 1〜3 のどれにも含まれない（ホストの回答 f の「破棄」が何を指すかは未確認）。
- docunavi 側の画像ジョブ（3.2 手順 1 の署名）が、版 6 の親を使うこと。
- 分離後の新バケットでの、画像生成の通し実行（3.4）。
- 生の出力は未受領（8 節）。

### 3.4 バケットの分離と、Job の環境変数の変更（報告 2026-11-20）

ホストが実施・確認した内容の報告。生の出力は未受領（8 節）。値・鍵は書かない。**この変更の後の、画像生成の実行はしていない**（3.2 の実行は 2026-11-02 で、旧バケット向け）。保存先の変更なので（6 節）、5 段階を分けて書く。

| 段階 | 結果 |
|---|---|
| デプロイした | Job の設定変更だけ（イメージを変えた報告は無い）。Job `image-generation-job`（`imagen-app-2026`、`asia-northeast1`）の環境変数 `R2_BUCKET` を `hoshiniwa-images` → `docunavi-hero` に変更した（generation 12 → 13）。prefix `docunavi-hero/` は変えていない。2 節の「現在」のダイジェストは 2026-11-02 の報告のままで、generation 13 のダイジェストと、ソースコミットは未確認 |
| 実行した | この変更の後は、していない（実行 ID は無い） |
| 画像生成に成功した | この変更の後は、していない |
| 画像を保存・回収できた | ジョブでは未実施。下の PutObject・GetObject は、運用者の直接の呼び出しで、ジョブの保存と回収の記録ではない |
| 画面に表示できた | この変更の後は、未 |

**変更の内容（報告）:**

- Cloudflare R2 に、バケット `docunavi-hero` を作成した（Public Access 無効、Standard、Location は Automatic）。
- Account API token `docunavi-hero-parent` の範囲を、`hoshiniwa-images` から `docunavi-hero` に変更した（Object Read & Write、期限 2027-05-20、IP 制限なしのまま）。鍵の値は変わらないので、Secret `r2-docunavi-hero-parent` の版 6 はそのまま。
- 旧バケット `hoshiniwa-images` の `docunavi-hero/` にあった 8 件（画像 6 枚と、報告で確認用とされた test 2 件。由来は不明。2 件が 8 件に含まれることは以前の報告による。ホストの回答の `test/` との位置の関係は未確認）を、ユーザーの承認のもと、Cloudflare の画面で削除した。`images/` の 11 件は残っている。画像 6 枚は、docunavi が `docunavi-documents` の `hero/` に入れ直した写しと、大きさが一致した（内容の一致は未確認）。3.2 で保存した 6 枚（1 回目の 1 枚、2 回目の 5 枚）と数と資料 ID の単位（旧 prefix の `1/`〜`6/`）は合うが、ファイル名の 1 枚ずつの照合は報告に無い。

**ホストの依頼文の記述（報告の事実の一覧には無い）:** `hoshiniwa-images` と、トークン `hoshiniwa-images-rw` は、星庭ジョブ専用に戻ったものとして扱う。間接の根拠は、旧バケット内の存在しないオブジェクトへの、親の鍵での HEAD（バケット自体への HEAD ではない）が 403 だったこと。docunavi 側が `hoshiniwa-images-rw` を使わないことの実測は無い（下の未確認）。

**実 R2 の検証（版 6 から署名した一時キー。報告）:**

| 項目 | 結果 |
|---|---|
| 新バケット `docunavi-hero`、prefix `docunavi-hero/` の中 | PutObject 200（write の一時キー）、GetObject 200（内容一致）、HeadObject 200（どちらも read の一時キー。ホストの回答） |
| prefix の外（`other-prefix/verify-out.txt`）への Put | 403（write の一時キー。新バケット向けで、prefix は `docunavi-hero/`。同じ write の一時キーで、prefix の中の Put は 200。1 パス・1 回のみ。ホストの回答） |
| 旧バケット `hoshiniwa-images` への HEAD | 403（対象は、旧バケット内の存在しないオブジェクト `docunavi-hero/_nonexistent_probe`。バケット自体への HEAD ではない。親の鍵と、旧バケット向けの write の一時キーの 2 通りで、どちらも 403。ホストは「権限なし」と解釈する（404 なら認証は通っている）。Put・Get・Delete・一覧は未試験。ホストの回答） |
| 後片付け | 新バケットで、親の鍵による DeleteObject を 2 回（どちらも 204）。`docunavi-hero/verify/in-prefix.txt`（実在した 1 件）と、`other-prefix/verify-out.txt`（Put が 403 だったので実在しない。念のための DELETE で、S3 互換は存在しないキーにも 204 を返す）。削除後の HEAD は 404（in-prefix のみ）。ホストの回答（以前の「確認用の 2 件」を訂正） |

**Job の状態:** `R2_BUCKET` を変えた直後は、Ready=False（理由 `SecretsAccessCheckFailed`）だった。Secret `r2-docunavi-hero-write-temp` の `latest`（版 3）が DESTROYED だったため（当時、版 1・2 は enabled。その後、破棄済み）。新しい版（版 4）を足すと、Ready=True に自動で回復した。版 4 は、バケット `docunavi-hero`・prefix `docunavi-hero/`・write・TTL 900 秒の一時キー（2026-11-20 01:49 UTC に追加。版 6 の親から署名）。ホストの `describe` の確認（2026-11-20。版 1・2 の破棄の前。時刻は未記録）でも、generation 13 は Ready=True だった。版 1・2 の破棄の後も、generation 13 のまま Ready=True と報告された（確認の方法・時刻は未記録）。いずれも報告の時点の値で、現在の Ready は未確認。Secret の版の状態は、版 4 だけ enabled、版 3 は以前から destroyed、版 1・2 は破棄済み（報告）。
Ready=True は、`latest`（版 4）が破棄されていないことの表示で、実行できる状態ではない。版 4 の鍵は 15 分で期限切れ（3.2 手順 1 の `--ttl 1200` とは別の鍵）で、次の実行の前に、新しい版を足す必要がある。3.2 手順 4 は、2026-11-20 の決定で、「今回足した版を残し、その前の版を破棄する」に変えた（`latest` は破棄しない）。Ready=False のままで `execute` が通るかは未確認。

**ユーザーの決定（2026-11-20。ホストが依頼文で伝えた。この台帳の変更は文書だけ。画像生成の実行はしていない。項目 3 の破棄は、ホストが行ったと報告された操作）:**

1. トークン `hoshiniwa-images-rw` は、**失効しない。残す**。決定文の理由: 範囲は星庭ジョブ自身のバケット `hoshiniwa-images` だけ（分離済み）／版 5 は Secret 側で無効化済み・Secret の IAM は空／失効すると星庭ジョブの利用が止まる。版 5 の持ち主は未確認のまま（推定）。
   - 版 5 の鍵は、午後（日付・時刻は原文に無い。回答は 2026-11-20）の確認では R2 で有効だった。トークンを失効しないので、版 5 が `hoshiniwa-images-rw` の鍵なら、R2 では有効なまま残ると推定する（今の有効性は再確認していない。Secret 側の無効化は R2 側の鍵を失効させず、`enable` で戻せる）。版 5 の Secret Manager 上の破棄は、決定 1〜3 のどれにも含まれない（ホストの回答 f の「破棄」が何を指すかは未確認）。
   - Secret の IAM が空だったのは、午後の確認の時点（日付・時刻は原文に無い。回答は 2026-11-20。報告）。プロジェクト全体の権限による読み取りと、アクセスログは未確認。
   - 期限は、画面の表示が 2027-04-28、この台帳の記録が 2027-04-27（4 節）。時差の可能性があるが、理由は未確認。確かめるまで、台帳の値（2027-04-27）は変えない。
2. 3.2 の手順 4 を変えた（今回足した版を残し、その前の版を破棄する。`latest` は破棄しない）。「その前の版」の扱い（足す前に enabled の版が複数あるとき、手順 2 で版を足せなかったとき、手順 3 の実行が失敗したとき）は、決定に無く、未決。
3. Secret `r2-docunavi-hero-write-temp` の版 1・2 は、ユーザーの承認のもと、ホストが 2026-11-20 に破棄した（破棄済み。報告。生の出力は未受領）。

**未確認:**

- この変更の後の、画像生成の通し実行（ジョブによる生成・保存・回収・画面表示）。ジョブのコードの経路（`If-None-Match: *` の Put、期限が 5 分未満なら止まる検査）での、新バケットへの Put。
- docunavi 側の画像ジョブ（3.2 手順 1 の署名）が、版 6 の親を使うこと。版 6 から署名した一時キーが新バケットで通ったことは確認済みだが、docunavi の運用経路で版 6 を使う確認ではない。
- read の一時キーでの、prefix の外の読み取りの拒否（write の一時キーでの、prefix の外の Put の 403 は、上の表のとおり確認した）。
- 新バケットのバケットロックの有無。作成時に設定しておらず、画面でも確認していない（ホストの回答）。2026-11-02 の決定は「ロックなし」だが、新バケットでの確認は無い（Public Access 無効は報告にある）。
- 旧バケットの 8 件を削除する前に、その画像が `r2.dev` の公開 URL で読めたか。旧バケットは `r2.dev` が有効（`docs/image-storage.md`）なので、読めた可能性がある。削除前に確認しておらず、今は確かめられない。3.2 の「本番に表示された」が、旧バケットの URL に依存していたか: ホストの回答では、docunavi のコード（`app/hero_images` の `import_images`）は、承認した画像を `docunavi-documents` の `hero/` に入れ直し、`hoshiniwa-images` を参照しないので、依存していないはずという。ただし、コードを読んだ結果で、表示された URL を実際に見たわけではない。
- 写し（`docunavi-documents` の `hero/`）の内容が、削除した 6 枚と同じか（大きさの一致だけ。旧 prefix は `1/`〜`6/` で、資料 ID の単位では 3.2 と合うが、3.2 の画像との 1 枚ずつの照合〔ファイル名〕は、記録に無い）。旧バケットにあった test 2 件（報告では確認用。ホストの回答では `test/` と書かれ、8 件の中の位置〔`docunavi-hero/` の下か〕は未確認）: ホストが置いたものではなく（ホストは旧バケットへ何も置いていないと回答）、由来は不明。3.3 の確認で置いた 1 件は、削除して HEAD 404 と報告されている。3.3 の確認の時点のトークンの範囲は `hoshiniwa-images` だけだったので、3.3 の Put の対象は旧バケットだったと推定できるが、「ホストは旧バケットへ何も置いていない」とは食い違う可能性がある（この回答が、3.4 の検証だけを指すのか、全期間を指すのかは未確認。突き合わせは未）。
- 版 6 とトークン ID の文字列の突き合わせは未。ホストは、動作で確認したと報告した（生の出力は未受領）: トークンの範囲を変える前、版 6 の鍵は旧バケットで有効だった。変えた後は、新バケットで 200、旧バケットで 403 になった。ホストは、範囲の変更に鍵の動作が追従したので、版 6 はこのトークンの鍵と見てよいと判断した。
- 版 5 の持ち主（`hoshiniwa-images-rw` は推定）。版 5 の鍵が今も R2 で有効か（午後は有効。再確認していない）。決定 1 のとおり、トークンは失効しないので、版 5 が `hoshiniwa-images-rw` の鍵なら、R2 では有効なまま残ると推定する。版 5 の Secret Manager 上の破棄は、決定に含まれない（回答 f の「破棄」の指す対象は未確認）。親の Secret の版 1〜5 は disabled、版 6 だけ enabled（報告）。版 1〜4 の無効化の経緯は未確認。
- Secret `r2-docunavi-hero-write-temp` の版 1・2 の破棄の生の出力（未受領）。版 1・2 が enabled のままだった理由は、ホストの記録に無い。
- 生の出力: ホストの回答では、渡せるのは、HTTP 状態の行（検証スクリプトの出力）だけで、依頼文の事実の一覧にあるもので全部。分離後の画像生成の実行の出力は無い。`docs/image-gen-evidence/` に置けるものは無く、6 節の条件 7 は未了のまま。

**変更していないもの:** 星庭ジョブ自身の `hoshiniwa-images` の使用（`.env.example` の `STORAGE_S3_BUCKET` を確認した。実環境の `.env` は読まない）。

**6 節の完了条件の現状（完了とは判断しない）:** 条件 1: 2 節の該当行（出力先・環境変数・Secret・generation）を更新した。条件 2: 未了（generation 13 のダイジェストとソースコミットは未確認）。条件 3: 実行 ID は無い（この変更の後は実行していない）。条件 4: 上の表。条件 5: 上の未確認。条件 6: 7 節に案を追記した（実行していない）。条件 7: 未了（生の出力は未受領。`docs/image-gen-evidence/` には README.md だけがある）。

### 3.5 プロジェクトの移し替え（2026-12-19）

GCP のプロジェクトの組み替え（請求先の紐づけの上限 5 に空きを作るため）で、ジョブを `imagen-app-2026` から AI の共有のプロジェクト `genai-shared-2026` へ移した。ジョブのコードとイメージは変えていない（同じダイジェストを写した）。この節は、すべて「報告」（2026-12-19 に作業した担当 AI が `gcloud` で読んだ。生の出力は未受領）。値・鍵は書かない。

| 段階 | 結果 |
|---|---|
| デプロイした | `genai-shared-2026`（`asia-northeast1`）に、ジョブ `image-generation-job` を作り直した（generation 1。作成 2026-12-18 20:47 UTC）。イメージは 2 節の「現在」と同じダイジェスト（`imagen-app-2026` から写した）。`taskCount`・`maxRetries`・環境変数の名前・Secret の参照は元と同じで、`GOOGLE_CLOUD_PROJECT` の値だけ `genai-shared-2026`。実行のアカウント `hero-image-job` と Secret 3 つも、このプロジェクトに作り直した（2 節） |
| 実行した | 実行 `image-generation-job-mwnx4`（作成 2026-12-18 20:52 UTC。成功 1・失敗 0）。`--tasks=1` で 1 枚だけ（資料 ID 0、16:9、plan の SHA-256 先頭 `fa95d1e4301c5a6f`）。実行の前に、write-temp に新しい版（TTL 20 分）を足した |
| 画像生成に成功した | ログに、生成の行と `Saved 213737 bytes to docunavi-hero/0/fa95d1e4301c5a6f.png` |
| 画像を保存・回収できた | 保存は、上のログの行だけ。回収（読み取りの一時キーでの取り出し）と、目での確認はしていない |
| 画面に表示できた | 未 |

- 生成の呼び出しは 1 回（`--tasks=1`、`maxRetries: 0`）。費用の実額は未確認。
- 元の `imagen-app-2026` は、2026-12-19 に請求先の紐づけを外し、同じ日に削除した（削除の受付。2027-01-18 ごろまでは `gcloud projects undelete imagen-app-2026` で戻せる）。そこにあった関数 `budget-guard-disarm`（docunavi の予算の見張りを解除する試作。Secret に有効な版が無く、30 日呼ばれていなかった）は移さず、プロジェクトと一緒に消した。
- このリポジトリの既定値（`jobs/image-gen/main.py` の `GOOGLE_CLOUD_PROJECT` の既定、`scripts/inspect-image-gen.sh` の `IMAGEN_PROJECT` の既定）も、同じ日に `genai-shared-2026` に直した。コードに既定のプロジェクト ID を書くこと自体は、保留のまま（ルートの `CLAUDE.md` の「保留中」）。
- 6 節の完了条件の現状（完了とは判断しない）: 条件 1: 2 節を更新した。条件 2: ダイジェストは上のとおり、ソースコミットは未確認（4 節のまま）。条件 3: `image-generation-job-mwnx4`。条件 4: 上の表。条件 5: 回収・目での確認・画面表示・費用の実額。条件 6: 7 節を直した。条件 7: 未了（`docs/image-gen-evidence/` には置いていない）。

## 4. ソースとデプロイの関係（混ぜない）

| コミット | 日時 | 内容 | デプロイ |
|---|---|---|---|
| `71bb2c5` | 2026-10-31 | `jobs/image-gen/` の最初のコミット。モデル `gemini-3.1-flash-lite-image`、プロジェクトの既定 `imagen-app-2026`、場所の既定 `global`、縦横比 1:1、出力はコンテナ内のファイルだけ | **未確認**（成功した実行は 10-29 で、このコミットより前） |
| `6c01342` | 2026-11-01 | 承認済みの `plan.json`（GCS）を読み、PNG を GCS へ書く版 | していない |
| R2 版（現在の `jobs/image-gen/`） | 2026-11-02 | `6c01342` の GCS を、Cloudflare R2（S3 互換 API、`boto3`）に書き換えた版。偽の S3・偽の genai のテストが通る（実 API・実 R2・通信なし） | **デプロイ済みと読める（報告）**。現在のジョブ（`docunavi-hero-job`）は、この版だけが読む環境変数を使い、3.2 の実行で、旧バケット `hoshiniwa-images` への保存と回収を確認した（新バケット `docunavi-hero` では、ジョブでの保存と回収は未実施。3.4）。**ただし、ビルド元のコミットが無く**、デプロイしたイメージとこの版が同一かは、イメージ内の `/app/main.py` を読むまで未確認 |

**保存先の決定（2026-11-02。2026-11-20 に、バケットを分離した。下の「保存先の分離」）:** R2 が正規で、GCS は使わない。既存バケット `hoshiniwa-images`、prefix `docunavi-hero/`、バケットロックなし、r2.dev は使わない。
ジョブには親トークンを渡さず、親から署名した一時キー（書き込み用: `PutObject` + `HeadObject`、取得用: `GetObject` + `HeadObject`。どちらも `docunavi-hero/`、15〜30 分）だけを渡す。
（2026-11-02 の決定時点の記述）親は、既存の Account API token `hoshiniwa-images-rw`（`hoshiniwa-images` のみ、期限 2027-04-27。ユーザーの 2026-11-20 の決定では、画面の表示は 2027-04-28〔見た日は未記録〕。時差の可能性があるが、理由は未確認。確かめるまで、この記録の値は変えない）。**既存トークンなので、作業後に削除はできない**（同じキーを使う星庭ジョブの画像の保存が止まる）。漏えいの疑いがあるときは、このトークンを再発行（roll）し、`STORAGE_S3_*` も差し替える。2026-11-20 以降、親の鍵が漏れたときは、`docunavi-hero-parent` を再発行して Secret に新しい版を足す手順になる（手順は未整備。3.3）。
2026-11-20 の報告で、親の鍵は Secret の版 6（docunavi 専用の新しいトークン `docunavi-hero-parent`）に替わり、版 5 は無効化された（3.3）。上の「親は `hoshiniwa-images-rw`」は 2026-11-02 の決定時点の記述で、版 5 の持ち主は推定（未確認）。`hoshiniwa-images-rw` は、バケットの分離で星庭ジョブ専用に戻ったと、ホストは扱う（版 5 の件が未確認。3.4）。このトークンは、失効しないと、ユーザーが 2026-11-20 に決めた（3.4）。

**保存先の分離（2026-11-20。報告）:** 保存先のバケットを、専用の `docunavi-hero` に分けた（prefix `docunavi-hero/` は同じ）。2026-11-02 の決定（既存バケット `hoshiniwa-images`）は、この日までの記録として残す。親トークン `docunavi-hero-parent` の範囲も、`docunavi-hero` だけにした。ホストは、`hoshiniwa-images` と `hoshiniwa-images-rw` を、星庭ジョブ専用に戻ったものとして扱う（新バケットのバケットロックは未確認。作成時に設定せず、画面でも確認していない。詳細は 3.4）。

成功した実行（2026-10-29）は `71bb2c5` より前で、イメージ名（`imagen-fast-job`）もこのリポジトリのパスと一致しない。したがって、リポジトリのコードは**成功したイメージの元のコードとは限らない**。既存ジョブを `6c01342` で上書きしない。

## 5. 確認の手順（読み取り専用）

`scripts/inspect-image-gen.sh`。画像生成・デプロイ・IAM の変更・DB の変更は行わない（使う `gcloud` は `run jobs list/describe`、`run jobs executions list/describe`、`artifacts docker images describe`、`logging read` だけ。`--read-source` のときだけ `docker pull` と、`--entrypoint` を上書きした `docker run`）。
出力は秘密のパターンとプロンプトの本文を伏せるが、完全ではない。テストは `scripts/test-inspect-image-gen.sh`（偽の `gcloud` と `docker`。実際の `gcloud` に対する動作は**未確認**）。

```bash
scripts/inspect-image-gen.sh                  # ジョブ・実行・イメージ・ログ（直近の成功した実行）
scripts/inspect-image-gen.sh --read-source    # さらに、そのダイジェストのイメージから /app/main.py を読む（docker が要る）
IMAGEN_EXECUTION=image-generation-job-fjtcv scripts/inspect-image-gen.sh   # 実行を指定
```

必要な権限（読み取りだけ。付与は書き込みなので、権限を持つ人が行う）:

- Cloud Run: `run.jobs.get` `run.jobs.list` `run.executions.get` `run.executions.list`
- Logging: `logging.logEntries.list`
- Artifact Registry: `artifactregistry.dockerimages.get`（`--read-source` は、さらに `artifactregistry.repositories.downloadArtifacts`）

ジョブが Vertex AI を呼ぶ側の権限（実行サービスアカウントの `aiplatform.user` など）は**未確認**。

## 6. 変更したときの完了条件

画像生成のデプロイ、モデルの変更、保存先の変更を行ったら、次をこの台帳に書き終えるまで「完了」にしない。

1. 2 節の該当行（モデル ID、呼び出し方式、イメージのダイジェスト、サービスアカウント、タスク数・再試行、出力先）
2. デプロイしたイメージの**ダイジェスト**と、**ソースコミット**（確認できたものだけ。確認できなければ「未確認」）
3. 動作確認に使った**実行 ID**
4. 3 節の 5 段階（デプロイ・実行・生成成功・保存と回収・画面表示）を、それぞれ別に。成否と保存先
5. 未確認のまま残ったこと
6. 復旧方法（7 節）
7. 確認した出力を `docs/image-gen-evidence/` へ（秘密を除いたもの）

`latest` などのタグだけを、成功版の識別情報として残さない。

## 7. 復旧方法

成功した実行のイメージ（2 節のダイジェスト）へ戻す。**書き込みなので、権限を持つ人が実行する。**

2026-12-19 から、そのイメージがあった `imagen-app-2026` は削除済み（3.5）。戻すには、2027-01-18 ごろまでに `gcloud projects undelete imagen-app-2026` でプロジェクトを戻し、請求先を紐づけ直してから、イメージを `genai-shared-2026` の `image-repo` へ写す。そのあと次を流す（案。実行していない）。移し替え（3.5）そのものを戻して `imagen-app-2026` で動かすときも、同じ `undelete` と請求先の紐づけが要る。

```bash
gcloud run jobs update image-generation-job --region=asia-northeast1 --project=genai-shared-2026 \
  --image=asia-northeast1-docker.pkg.dev/genai-shared-2026/image-repo/imagen-fast-job@sha256:ae0fbf302a87d2c8bbdf2df0524a394cc7302db8282cba7b35e308988f64eeac
```

- 前提: そのダイジェストが Artifact Registry に残っていること（2 節の最後の行は**未確認**）。
- 保存先のバケットの変更（2026-11-20。`R2_BUCKET` を `docunavi-hero` に変更）を戻す場合は、`R2_BUCKET` を戻し、親トークン `docunavi-hero-parent` の範囲に `hoshiniwa-images` を足す必要がある（どちらも書き込み。権限を持つ人が行う）。**戻すと、docunavi との共用が復活し、親トークンの範囲が広がる**（access-separation.md の方針 1・5 の例外が復活する）。実行の前に、ユーザーの承認を得る。旧バケットの `docunavi-hero/` にあった 8 件は削除済みで、復元の手段は未確認（写し: `docunavi-documents` の `hero/`）。
  （案。実行していない。）
  ```bash
  gcloud run jobs update image-generation-job --region=asia-northeast1 --project=genai-shared-2026 --update-env-vars=R2_BUCKET=hoshiniwa-images
  ```
- 実行時の環境変数・サービスアカウント・タスク数は、上のイメージの復旧コマンドでは戻らない。2 節が埋まっていないうちは、戻した結果が成功した実行と同じになる保証は無い。

## 8. 証跡の保存

`docs/image-gen-evidence/` に、秘密とプロンプト本文を除いた確認の出力を、日付つきで置く。**2026-11-02 時点では空（2026-11-20 時点でも README.md だけ）**（ジョブの設定・成功した実行の生の出力・ログは、まだ受け取っていない。上の「報告」は要約で、生の出力ではない）。保存する前に、秘密が無いか目で確かめる。
