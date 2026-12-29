#!/usr/bin/env bash
# ホストの端末から、秘密を渡して、開発コンテナの scripts/dev.sh を起動する（止めるときは Ctrl+C）。開発コンテナは、先に起動しておく。
#
#   scripts/dev-start.sh <Infisical のプロジェクト ID> [環境名。既定 dev]   # ホストの Infisical のログインで読む
#   scripts/dev-start.sh                                                    # ホストのシェルにある、同じ名前の環境変数を渡す
#   先頭に watch を付けると（scripts/dev-start.sh watch …）、Go も保存で入れ替わる（scripts/dev.sh watch）
#
# 開発コンテナの中では Infisical にログインしない（ログインした人の、ほかのプロジェクトの秘密まで読めてしまうため。docs/access-separation.md）。
# docker には名前だけを渡す。値は、引数にも出力にも出ない。無い名前は渡らず、dev.sh がその機能なしで起動する。
set -euo pipefail

mode=""
if [ "${1:-}" = watch ]; then
  mode=watch
  shift
fi
project="${1:-}"
env_name="${2:-dev}"

cmd=(docker exec)
if [ -t 0 ] && [ -t 1 ]; then
  cmd+=(-it) # Ctrl+C を、コンテナの中の dev.sh に届ける
fi
cmd+=(-u vscode -w /workspaces/jobnavi)
for name in GEMINI_API_KEY BETTER_AUTH_SECRET GOOGLE_CLIENT_ID GOOGLE_CLIENT_SECRET; do
  cmd+=(-e "$name")
done
cmd+=(jobnavi-devcontainer scripts/dev.sh)
[ -z "$mode" ] || cmd+=("$mode")

if [ -z "$project" ]; then
  exec "${cmd[@]}"
fi
command -v infisical >/dev/null || { echo "infisical コマンドが見つかりません（ホストの端末で実行してください）。" >&2; exit 2; }
exec infisical run --projectId "$project" --env "$env_name" -- "${cmd[@]}"
