import type { Field, FieldErrors } from './validation';

// フォームの状態。パスワードは、エラーのあとも返さない（入力し直してもらう）
export type FormState = {
  error?: string;
  /** 保存できた（ダイアログを閉じてよい）。 */
  saved?: boolean;
  fieldErrors?: FieldErrors;
  values?: Partial<Record<Exclude<Field, 'password'>, string>>;
};

export type FormAction = (prev: FormState, formData: FormData) => Promise<FormState>;

export const initialFormState: FormState = {};

/** フォームの項目を文字列で取る。無ければ空文字。 */
export const text = (data: FormData, key: string): string => String(data.get(key) ?? '');
