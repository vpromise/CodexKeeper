// @vitest-environment happy-dom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { expect, it, vi } from 'vitest';
import { DashboardHeader } from '../DashboardHeader';

vi.mock('@/lib/viewer', () => ({ isViewer: true, viewerSites: ['https://second.example.org'] }));
vi.mock('react-i18next', () => ({ useTranslation: () => ({ t: (key: string) => key, i18n: { language: 'zh' } }) }));
vi.mock('@/i18n', () => ({ isSupportedLanguage: () => true, persistLanguage: vi.fn() }));
globalThis.IS_REACT_ACT_ENVIRONMENT = true;

it('shows only approved site navigation instead of administrative actions', async () => {
  const container = document.createElement('div');
  document.body.append(container);
  const root = createRoot(container);
  try {
    await act(async () => root.render(<DashboardHeader backToCPA="https://admin.example.org" onLogout={vi.fn()} onCheckUpdates={vi.fn()} />));
    expect(container.querySelector('a[href*="admin.example.org"]')).toBeNull();
    await act(async () => container.querySelector<HTMLButtonElement>('[aria-haspopup="menu"]')!.click());
    const choices = container.querySelectorAll('[role="menuitem"]');
    expect(choices).toHaveLength(1);
    expect(choices[0].textContent).toContain('second.example.org');
    expect(container.textContent).not.toContain('common.logout');
  } finally {
    await act(async () => root.unmount());
    container.remove();
  }
});
