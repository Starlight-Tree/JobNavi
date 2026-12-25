'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useEffect, useId, useRef, useState } from 'react';
import type { KeyboardEvent } from 'react';
import { applyThemeChoice, themeChoice } from '../lib/theme';
import type { ThemeChoice } from '../lib/theme';
import { DisplayNameDialog } from './DisplayNameDialog';
import { PersonIcon } from './icons';
import { THEME_OPTIONS } from './themeOptions';

type Props = {
  /** ログイン中の表示名。渡さなければ、ログインしていない人のメニュー（テーマと、`loginHref` があればログインの入口）。 */
  name?: string;
  email?: string;
  logout?: () => Promise<void>;
  /** プロフィール画像の URL。https のときだけ表示し、読めなければ人型アイコンに戻す（DocuNavi と同じ）。 */
  image?: string | null;
  /** ログインしていない人のメニューに出す、ログイン（Google）の行き先。 */
  loginHref?: string;
  /** メニューの先頭に出す、画面への入口（DocuNavi の「ナレッジ」にあたる。求職者は「求人を探す」、園は「ダッシュボード」）。 */
  nav?: { href: string; label: string };
  /** 渡すと、「表示名を変更」を出す（表示名を変えられる人だけ。園は渡さない）。 */
  profile?: { displayName: string | null };
};

/**
 * サイドパネル下部のアカウント（DocuNavi と同じ形）。アバターのボタンを押すと、メニューが開く（細い帯では右へ、開いたパネルでは上へ）。パネルを開いているときは、ボタンにアバターと名前が並ぶ。
 * ログイン中は、メールアドレス（先頭）・テーマ（ライト / ダーク / システム）・ログアウト（名前は、パネルを開いているときのボタンに出る）。ログインしていなければ、テーマと、ログインの入口。
 * 開いたら先頭の項目にフォーカスを置く。↑↓ で移動、Esc で閉じてボタンへ戻る。メニューの外を押しても閉じる。
 * テーマを選ぶと localStorage に保存し、以後は OS より優先する（「システム」で OS に従う状態へ戻す）。保存値は、開いたときに読む（サーバーの出力とずれないよう、描画の最初には読まない）。
 */
export function AccountMenu({ name, email, logout, image, loginHref, nav, profile }: Props) {
  const pathname = usePathname();
  const [nameOpen, setNameOpen] = useState(false);
  const signedIn = name !== undefined && email !== undefined && logout !== undefined;
  // 読み込みに失敗した URL は覚えて、人型アイコンに戻す（URL が変わったら、また試す）
  const [failedImage, setFailedImage] = useState<string | null>(null);
  const avatarUrl = signedIn && image && image.startsWith('https://') && image !== failedImage ? image : null;
  const [open, setOpen] = useState(false);
  const [theme, setTheme] = useState<ThemeChoice>('system');
  const buttonRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const menuId = useId();

  useEffect(() => {
    if (!open) return;
    setTheme(themeChoice());
    menuRef.current?.querySelector<HTMLElement>('[role^="menuitem"]')?.focus();
    const onPointer = (event: MouseEvent) => {
      const node = event.target as Node;
      if (!menuRef.current?.contains(node) && !buttonRef.current?.contains(node)) setOpen(false);
    };
    document.addEventListener('mousedown', onPointer);
    return () => document.removeEventListener('mousedown', onPointer);
  }, [open]);

  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    const items = [...(menuRef.current?.querySelectorAll<HTMLElement>('[role^="menuitem"]') ?? [])];
    const index = items.findIndex((node) => node === document.activeElement);
    if (event.key === 'Escape') {
      event.preventDefault();
      setOpen(false);
      buttonRef.current?.focus();
    } else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      items[(index + (event.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length]?.focus();
    } else if (event.key === 'Tab') {
      setOpen(false);
    }
  };

  return (
    <div className="account">
      {open ? (
        <div ref={menuRef} id={menuId} role="menu" aria-label={signedIn ? 'アカウント' : 'メニュー'} className="account-menu" onKeyDown={handleKeyDown}>
          {signedIn ? (
            <p className="account-who">{email}</p>
          ) : null}
          {nav ? (
            <Link href={nav.href} role="menuitem" className="account-item" aria-current={pathname === nav.href ? 'page' : undefined} onClick={() => setOpen(false)}>
              {nav.label}
            </Link>
          ) : null}
          <div role="group" aria-label="テーマ" className="account-theme">
            <span className="account-theme-label" aria-hidden="true">
              テーマ
            </span>
            <span className="account-theme-options">
              {THEME_OPTIONS.map((option) => (
                <button
                  key={option.value}
                  type="button"
                  role="menuitemradio"
                  aria-checked={theme === option.value}
                  aria-label={option.label}
                  title={option.label}
                  className="account-theme-option"
                  onClick={() => {
                    applyThemeChoice(option.value);
                    setTheme(option.value);
                  }}
                >
                  {option.icon}
                </button>
              ))}
            </span>
          </div>
          {signedIn && profile ? (
            <button
              type="button"
              role="menuitem"
              className="account-item"
              onClick={() => {
                setOpen(false);
                setNameOpen(true);
              }}
            >
              表示名を変更
            </button>
          ) : null}
          {signedIn ? (
            <form action={logout}>
              <button type="submit" role="menuitem" className="account-item">
                ログアウト
              </button>
            </form>
          ) : loginHref ? (
            <Link href={loginHref} role="menuitem" className="account-item" onClick={() => setOpen(false)}>
              Google でログイン
            </Link>
          ) : null}
        </div>
      ) : null}
      <button
        ref={buttonRef}
        type="button"
        className="account-button"
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        aria-label={signedIn ? `${name}のアカウントメニュー` : 'メニュー'}
        data-tip={signedIn ? 'アカウントメニュー' : 'メニュー'}
        onClick={() => setOpen((v) => !v)}
      >
        <span className="account-avatar" aria-hidden="true">
          {avatarUrl ? (
            <img src={avatarUrl} alt="" referrerPolicy="no-referrer" onError={() => setFailedImage(avatarUrl)} />
          ) : signedIn ? (
            <PersonIcon />
          ) : (
            '≡'
          )}
        </span>
        {/* 名前と矢印は、サイドパネルを開いているときだけ CSS が見せる（閉じた帯では隠す） */}
        <span className="account-label" aria-hidden="true">
          {signedIn ? name : 'メニュー'}
        </span>
        <span className="account-caret" aria-hidden="true">
          ▴
        </span>
      </button>
      {nameOpen && profile ? <DisplayNameDialog displayName={profile.displayName} onClose={() => setNameOpen(false)} /> : null}
    </div>
  );
}
