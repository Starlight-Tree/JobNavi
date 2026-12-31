// 入力の検査。最終の判断は API（backend/body.go）がする。ここは、送る前に分かる誤りを、画面で先に知らせるためのもの。

/** 正の整数か（求人の ID・条件の番号）。 */
export const isPositiveInt = (n: number): boolean => Number.isInteger(n) && n > 0;

export type Field = 'display_name' | 'email' | 'password';
export type FieldErrors = Partial<Record<Field, string>>;

const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

/** 文字数。API は「文字」で数える。String.length は UTF-16 の単位なので、コードポイントで数える */
export const count = (s: string) => [...s].length;

function email(value: string): string | undefined {
  if (value === '') return 'メールアドレスを入力してください';
  if (!EMAIL.test(value)) return 'メールアドレスの形式が正しくありません（例: name@example.com）';
  return undefined;
}

/** 表示名の上限（文字数）。API（backend/body.go）と同じ。 */
export const DISPLAY_NAME_MAX = 30;

// API（backend/jwt.go の isPrintable）が断る文字。使えるのは、文字・結合記号・数字・句読点・記号と半角スペース。
// 全角スペース（U+3000）は、API が半角に直して保存するので通す
const UNUSABLE = /[^\p{L}\p{M}\p{N}\p{P}\p{S} \u3000]/u;

function displayName(value: string): string | undefined {
  if (value === '') return '表示名を入力してください';
  if (UNUSABLE.test(value)) return '使えない文字があります（改行・一部の絵文字など）';
  if (count(value) > DISPLAY_NAME_MAX) return `表示名は ${DISPLAY_NAME_MAX} 文字以内で入力してください`;
  return undefined;
}

function compact(errors: FieldErrors): FieldErrors {
  return Object.fromEntries(Object.entries(errors).filter(([, v]) => v !== undefined)) as FieldErrors;
}

/** 表示名（ニックネーム）の変更。前後の空白を除いた 1〜30 文字で、API が断る文字を含まない。 */
export function validateName(input: { display_name: string }): FieldErrors {
  return compact({ display_name: displayName(input.display_name) });
}

export function validateLogin(input: { email: string; password: string }): FieldErrors {
  return compact({
    email: email(input.email),
    // ログインでは、パスワードの長さの決まりは見せない（空と上限だけ）
    password:
      input.password === ''
        ? 'パスワードを入力してください'
        : count(input.password) > 128
          ? 'パスワードは 128 文字以内で入力してください'
          : undefined,
  });
}
