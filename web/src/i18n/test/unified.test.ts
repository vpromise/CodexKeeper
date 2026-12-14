// @vitest-environment happy-dom
import { expect, it, vi } from 'vitest';

vi.mock('@/lib/viewer', () => ({ isUnified: true, isViewer: false }));

it('keeps the browser language when the shared login opens the admin dashboard', async () => {
  vi.spyOn(window.navigator, 'language', 'get').mockReturnValue('zh-CN');
  try {
    const { default: i18n } = await import('../index');
    expect(i18n.language).toBe('zh');
    expect(i18n.t('auth.unified_submit')).toBe('登录');
    expect(i18n.t('common.logout')).toBe('退出登录');
  } finally {
    vi.restoreAllMocks();
  }
});
