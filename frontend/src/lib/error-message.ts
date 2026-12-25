import { ApiError } from './api';

/** API に届かない・5xx など、利用者には直せない失敗の文。 */
export const UNAVAILABLE = 'ただいま利用できません。しばらくしてから、もう一度お試しください';

// API の応答は、ここで固定の文に直す（API の本文や例外の文字列は画面に出さない）
export function messageFor(e: unknown): string {
  if (e instanceof ApiError) {
    if (e.status === 401) return 'メールアドレスまたはパスワードが違います';
    if (e.status === 409) return 'このメールアドレスは登録できません';
    if (e.status === 422) return '入力内容を確認してください';
    if (e.status === 429) return 'ログインの試行が多すぎます。しばらくしてからもう一度お試しください';
  }
  return UNAVAILABLE;
}
