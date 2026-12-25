// 画像のファイルの、送る前の検査（形式と容量だけ）。選んだとき（ImageUploadForm）と、受け取ったとき（actions/garden-images.ts）の両方で使う。

/** 登録できる画像の形式。 */
export const IMAGE_TYPES = ['image/jpeg', 'image/png', 'image/webp'];

const MAX_BYTES = 5 * 1024 * 1024; // API の既定の上限と同じ（本当の検査は API）

/** 形式 → 容量の順に確かめる（寸法や実データの検査は API）。問題がなければ null。 */
export function checkImageFile(file: Pick<File, 'type' | 'size'>): string | null {
  if (!IMAGE_TYPES.includes(file.type)) return 'JPEG・PNG・WebP の画像だけ登録できます';
  if (file.size > MAX_BYTES) return '画像は 5MB 以下にしてください';
  return null;
}
