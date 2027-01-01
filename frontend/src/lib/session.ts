import { cookies, headers } from 'next/headers';
import { cache } from 'react';
import { fetchGardenMe, fetchMe } from './api';
import { getAuth } from './auth';
import { isUnauthorized, logAuthError } from './auth-log';
import { sessionCookieSecure } from './cookie-secure';
import type { Garden, User } from './types';

// 求職者のログインの印は、Better Auth の Cookie（HttpOnly。画面のサーバーだけが読む。lib/auth.ts）。API へは、そこから取る短命の JWT を渡す。
// 園のログインは別の仕組み（API のセッション）で、Cookie も別の名前なので、同じブラウザーで両方にログインしても混ざらない。
export const GARDEN_SESSION_COOKIE = 'hj_garden_session';

const SESSION_SECONDS = 60 * 60 * 24 * 14; // API の sessionDays と同じ

async function setToken(name: string, token: string): Promise<void> {
  (await cookies()).set(name, token, {
    httpOnly: true,
    sameSite: 'lax',
    path: '/',
    maxAge: SESSION_SECONDS,
    // 本番（NODE_ENV=production）は既定で secure（付け忘れても http 用の Cookie にならない。lib/cookie-secure.ts）。
    // http で本番ビルドを動かす（next start をローカルで試す）ときだけ、SESSION_COOKIE_SECURE=false を渡す。開発（next dev）の既定は secure なし
    secure: sessionCookieSecure(),
  });
}

export const setGardenSessionCookie = (token: string) => setToken(GARDEN_SESSION_COOKIE, token);

/** ログイン中の求職者の JWT（API へ Bearer で渡す。15 分。ログインしていない・設定が無い・取れないときは null）。同じ描画の中では 1 回しか取らない。 */
export const userToken = cache(async (): Promise<string | null> => {
  const auth = getAuth();
  if (!auth) return null;
  try {
    return (await auth.api.getToken({ headers: await headers() }))?.token ?? null;
  } catch (error) {
    // ログインしていない（401）は普通の状態なので記録しない。それ以外は画面では「ログアウト」に見える。
    // 原因（migrate の前に使った・BETTER_AUTH_SECRET を変えた）は、ここにしか残らない
    if (!isUnauthorized(error)) logAuthError('userToken', error);
    return null;
  }
});

/** ログイン中の利用者。ログインしていない・期限切れ・API に届かないときは null。同じ描画の中では 1 回しか呼ばない。 */
export const currentUser = cache(async (): Promise<User | null> => {
  const token = await userToken();
  if (!token) return null;
  try {
    return await fetchMe(token);
  } catch {
    return null;
  }
});

/** 園のトークン（Cookie）。無ければ undefined。 */
export async function gardenToken(): Promise<string | undefined> {
  return (await cookies()).get(GARDEN_SESSION_COOKIE)?.value;
}

/** ログイン中の園。Cookie が無い・期限切れ・API に届かないときは null。同じ描画の中では 1 回しか呼ばない。 */
export const currentGarden = cache(async (): Promise<Garden | null> => {
  const token = await gardenToken();
  if (!token) return null;
  try {
    return await fetchGardenMe(token);
  } catch {
    return null;
  }
});

export function displayName(user: Pick<User, 'display_name' | 'email'>): string {
  return user.display_name || user.email;
}
