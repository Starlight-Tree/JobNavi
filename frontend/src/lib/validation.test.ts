import { describe, expect, it } from 'vitest';
import { validateLogin, validateName } from './validation';

describe('validateLogin', () => {
  it('パスワードの長さの決まりは見せない（空と上限だけ）', () => {
    expect(validateLogin({ email: 'a@example.com', password: 'short' })).toEqual({});
    expect(validateLogin({ email: 'a@example.com', password: '' }).password).toBe('パスワードを入力してください');
  });

  it('メールの形式を見る', () => {
    expect(validateLogin({ email: 'nope', password: 'x' }).email).toContain('形式が正しくありません');
  });
});

describe('validateName（表示名）', () => {
  it('1〜30 文字なら、エラーが無い。空と 31 文字は、表示名の欄のエラー', () => {
    expect(validateName({ display_name: 'ひかり' })).toEqual({});
    expect(validateName({ display_name: '' })).toEqual({ display_name: '表示名を入力してください' });
    expect(validateName({ display_name: 'x'.repeat(31) })).toEqual({ display_name: '表示名は 30 文字以内で入力してください' });
  });

  it('文字数はコードポイントで数える（絵文字も 1 文字）', () => {
    expect(validateName({ display_name: '😀'.repeat(30) })).toEqual({});
    expect(validateName({ display_name: '😀'.repeat(31) }).display_name).toBeDefined();
  });

  it('全角スペースは使える（API が半角に直して保存する）。半角スペース・記号・1 文字の絵文字も使える', () => {
    for (const name of ['ひかり　太郎', 'Ann Lee', '山田（仮）★', '🌱1️⃣👍🏽🇯🇵', 'か\u3099']) {
      expect(validateName({ display_name: name }), name).toEqual({});
    }
  });

  it('API が断る文字（改行・タブ・ほかの空白・見えない文字・絵文字の結合文字）は、送る前に知らせる', () => {
    for (const name of ['a\nb', 'a\tb', 'a\u00a0b', 'a\u200bb', 'a\u2028b', '👨\u200d👩\u200d👧', 'a\ue000b', 'a\ud800b']) {
      expect(validateName({ display_name: name }), JSON.stringify(name)).toEqual({ display_name: '使えない文字があります（改行・一部の絵文字など）' });
    }
  });
});
