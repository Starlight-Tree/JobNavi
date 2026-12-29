#!/usr/bin/env bash
# 手元で API と画面を動かす。開発コンテナの中で実行する: scripts/dev.sh → http://localhost:3200（API は 8200。止めるときは Ctrl+C）
# 秘密（GEMINI_API_KEY と、Google ログインの 3 つ）は、環境変数で渡されたときだけ使う。ホストの scripts/dev-start.sh が、渡して起動する。
# 無ければ、ハイブリッド検索と Google ログインなしで起動する（ほかの画面と、園のログインは動く）。
# マイグレーションは毎回流す（適用済みなら何もしない）。ダミーデータは入れない（空の DB の手順は docs/development.md の「起動」）。
# 画面は、保存すると反映される（next dev）。Go は、scripts/dev.sh watch なら、保存すると Air がビルドして API を入れ替える。
# 引数なしは、Go を変えたら起動し直す。マイグレーションを足したときは、どちらも起動し直す。
set -euo pipefail
cd "$(dirname "$0")/.."
mode="${1:-}"
case "$mode" in
  "" | watch) ;;
  *)
    echo "使い方: scripts/dev.sh [watch]" >&2
    exit 2
    ;;
esac

# node_modules が専用のボリュームでない場所（ホストなど）では、下の npm ci がそこの物を消すので、動かさない
if ! mountpoint -q frontend/node_modules 2>/dev/null; then
  echo "開発コンテナの中で実行してください（frontend/node_modules が専用のボリュームではありません）。" >&2
  exit 1
fi

# 秘密は、使うプロセスにだけ渡す。ビルド・migrate・npm ci に引き継がせないよう、先に環境変数から外す。値は表示しない
secret_names=(GEMINI_API_KEY BETTER_AUTH_SECRET GOOGLE_CLIENT_ID GOOGLE_CLIENT_SECRET)
missing=()
for name in "${secret_names[@]}"; do
  if [ -n "${!name:-}" ]; then
    echo "$name: あり"
  else
    echo "$name: なし"
    missing+=("$name")
  fi
done
gemini_key="${GEMINI_API_KEY:-}"
auth_secret="${BETTER_AUTH_SECRET:-}"
google_id="${GOOGLE_CLIENT_ID:-}"
google_secret="${GOOGLE_CLIENT_SECRET:-}"
unset "${secret_names[@]}"
if [ "${#missing[@]}" -gt 0 ]; then
  echo "足りない名前: ${missing[*]}（その機能なしで起動します。渡すときは、ホストで scripts/dev-start.sh を使う）"
fi

work="$(mktemp -d)"
api=""
web=""
cleanup() {
  trap - EXIT
  # Air や npm の子（API・next）も残さないよう、プロセスグループごと止める
  [ -z "$api" ] || kill -- "-$api" 2>/dev/null || true
  [ -z "$web" ] || kill -- "-$web" 2>/dev/null || true
  wait 2>/dev/null || true
  rm -rf "$work"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# watch が使う Air。版を固定する。入っていれば取得しない（取得は、開発コンテナを作り直したあとの 1 回だけ。2 回目からは、回線が無くても起動できる）
air="$(go env GOPATH)/bin/air"
if [ "$mode" = watch ] && ! grep -qF 'github.com/air-verse/air	v1.67.5' <<< "$(go version -m "$air" 2> /dev/null)"; then
  GOBIN="${air%/*}" go install github.com/air-verse/air@v1.67.5
fi

# 画像の保存先が空のときだけ、ルートの Compose のボリューム（読み取り専用）から写す。
# API のコンテナが足した画像は、その利用者（uid 10001）しか読めないので、sudo で写して、持ち主を替える。
# 途中で失敗したら、欠けたまま使わないよう、空に戻して止まる（次の起動で写し直す）
if [ -z "$(ls -A /data/media)" ]; then
  if ! sudo cp -R /data/media-compose/. /data/media/ || ! sudo chown -R "$(id -u):$(id -g)" /data/media; then
    sudo find /data/media -mindepth 1 -delete
    echo "画像を写せませんでした。" >&2
    exit 1
  fi
fi

# 依存は、package.json と package-lock.json が前に入れたときと同じなら、入れ直さない（ルートの docker-compose.yml の frontend と同じ印）
stamp=frontend/node_modules/.deps-sha256
want="$(cat frontend/package.json frontend/package-lock.json | sha256sum | cut -d' ' -f1)"
if [ "$(cat "$stamp" 2>/dev/null || true)" != "$want" ]; then
  (cd frontend && npm ci --no-audit --no-fund)
  echo "$want" > "$stamp"
fi

(cd backend && go build -tags nodynamic -o "$work/api" .)
"$work/api" migrate

# Gemini のキーは API にだけ渡す。あればハイブリッド検索、無ければルートの Compose の既定と同じ postgres（docs/development.md）
(
  export PORT=8200 CORS_ORIGINS=http://localhost:3200
  export AUTH_BASE_URL=http://localhost:3200 AUTH_JWKS_URL=http://localhost:3200/api/auth/jwks AUTH_AUDIENCE=jobnavi
  export STORAGE_BACKEND=local STORAGE_LOCAL_DIR=/data/media IMAGE_PUBLIC_BASE_URL=/media
  export SEARCH_ENGINE=postgres
  if [ -n "$gemini_key" ]; then
    export SEARCH_ENGINE=hybrid GEMINI_API_KEY="$gemini_key"
  fi
  if [ "$mode" = watch ]; then
    # Air が backend/ の .go を見張り、ビルドして API を入れ替える（設定は scripts/air.toml）。ビルドには、Gemini のキーを渡さない
    cd backend
    exec setsid "$air" -c ../scripts/air.toml --tmp_dir "$work/air" \
      --build.cmd "env -u GEMINI_API_KEY go build -tags nodynamic -buildvcs=false -ldflags=-w -o $work/api ." --build.entrypoint "$work/api"
  fi
  exec setsid "$work/api"
) &
api=$!

# ログインの 3 つは画面にだけ渡す
(
  cd frontend
  export API_BASE_URL=http://localhost:8200 IMAGE_PUBLIC_BASE_URL=/media BETTER_AUTH_URL=http://localhost:3200
  export BETTER_AUTH_SECRET="$auth_secret" GOOGLE_CLIENT_ID="$google_id" GOOGLE_CLIENT_SECRET="$google_secret"
  exec setsid npm run dev -- --hostname 0.0.0.0 --port 3200
) &
web=$!
unset gemini_key auth_secret google_id google_secret

echo "http://localhost:3200 を開いてください（API: http://localhost:8200/health）。止めるときは Ctrl+C。"
[ "$mode" != watch ] || echo "Go と画面は、保存すると入れ替わります。マイグレーションを足したときは、起動し直してください。"
wait -n "$api" "$web" || true
echo "API か画面が止まったので、両方を止めます。" >&2
exit 1
