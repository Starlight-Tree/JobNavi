import type { ReactNode } from 'react';
import type { ThemeChoice } from '../lib/theme';
import { Line } from './icons';

/** ライト / ダーク / システム（OS に従う）。上のヘッダーの切り替え（ThemeSwitch）と、アカウントのメニュー（AccountMenu）が共有する。アイコンの名前は、ボタンの `aria-label` と `title`。 */
export const THEME_OPTIONS: ReadonlyArray<{ value: ThemeChoice; label: string; icon: ReactNode }> = [
  {
    value: 'light',
    label: 'ライト',
    icon: (
      <Line size={16}>
        <circle cx="10" cy="10" r="3.2" />
        <path d="M10 2.5v2M10 15.5v2M2.5 10h2M15.5 10h2M4.7 4.7l1.4 1.4M13.9 13.9l1.4 1.4M4.7 15.3l1.4-1.4M13.9 6.1l1.4-1.4" />
      </Line>
    ),
  },
  {
    value: 'dark',
    label: 'ダーク',
    icon: (
      <Line size={16}>
        <path d="M16.5 11.6A6.8 6.8 0 0 1 8.4 3.5a6.8 6.8 0 1 0 8.1 8.1z" />
      </Line>
    ),
  },
  {
    value: 'system',
    label: 'システム',
    icon: (
      <Line size={16}>
        <rect x="2.5" y="3.5" width="15" height="10" rx="1.5" />
        <path d="M7 17h6M10 13.5V17" />
      </Line>
    ),
  },
];
