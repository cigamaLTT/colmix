// Danh sách màu đã lưu, và tên có dấu của chúng. Tên gửi cho máy không có dấu nên nhận về "Xanh la", ở đây tìm lại "Xanh lá".
import { useCallback, useEffect, useState } from 'react';
import { api, type Recipe } from './api.ts';
import { sameName } from './mau.ts';

export const CUSTOM = 'Tự chọn'; // tên gửi cho máy khi màu chưa lưu

export function useRecipes() {
  const [recipes, setRecipes] = useState<Recipe[]>([]);
  const reload = useCallback(() => api<Recipe[]>('GET', 'recipes').then(setRecipes), []);
  useEffect(() => { reload().catch(() => {}); }, [reload]);

  const fullName = useCallback(
    (label: string) => [CUSTOM, ...recipes.map((r) => r.name)].find((name) => sameName(name, label)) ?? label,
    [recipes],
  );
  return { recipes, reload, fullName };
}
