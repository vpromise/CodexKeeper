import { isUnified, isViewer } from '@/lib/viewer';
import { useCallback, useEffect, useState, type ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import './index.css';
import './App.css';
import './embed/cpamcEmbed.css';
import { ApiError, appPath, clearEmbedSessionToken, getSession, login } from './lib/api';
import { AppFooter } from './components/AppFooter';
import { LoginPage } from './pages/LoginPage';
import { UsagePage } from './pages/UsagePage';
import { cpamcEmbedSearch, isCPAMCEmbed, notifyCPAMCEmbedReady } from './embed/cpamcEmbed';
import { getUsageTabPath, resolveUsageTabFromPath, stripAppBasePath } from './lib/usageNavigation';
import { useUsageStatsStore } from './stores/useUsageStatsStore';

const sessionChangeKey = 'keeper-session-changed';

function signalSessionChange() {
  if (!isUnified) return;
  try {
    window.localStorage.setItem(sessionChangeKey, String(Date.now()));
  } catch {
    // Another tab will recheck its session when it becomes visible.
  }
}

type AuthState = 'checking' | 'authenticated' | 'unauthenticated';

export const getAdminTargetPath = (currentPath: string): string => {
  const tab = resolveUsageTabFromPath(currentPath);
  return tab ? getUsageTabPath(tab) : '/';
};

function App() {
  const { t } = useTranslation();
  const [authState, setAuthState] = useState<AuthState>('checking');
  const [loginError, setLoginError] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const clearUsageStats = useUsageStatsStore((state) => state.clearUsageStats);
  const isEmbeddedInCPAMC = !isUnified && !isViewer && isCPAMCEmbed();

  const clearSession = useCallback(() => {
    clearEmbedSessionToken();
    clearUsageStats();
    setAuthState('unauthenticated');
  }, [clearUsageStats]);

  const loadSession = useCallback(async () => {
    const session = await getSession();
    if (isUnified && session.authenticated && session.role !== (isViewer ? 'viewer' : 'admin')) {
      clearSession();
      window.location.replace('/');
      return false;
    }
    if (!session.authenticated || (isViewer ? session.role !== 'viewer' : (session.role && session.role !== 'admin'))) {
      clearSession();
      return false;
    }
    setAuthState('authenticated');
    const currentPath = stripAppBasePath(window.location.pathname, window.__APP_BASE_PATH__);
    const targetPath = isViewer && currentPath === '/settings' ? '/overview' : getAdminTargetPath(currentPath ?? '/');
    if (currentPath !== targetPath) {
      window.history.replaceState(null, '', appPath(targetPath) + (isUnified ? '' : cpamcEmbedSearch()));
    }
    return true;
  }, [clearSession]);

  useEffect(() => {
    void loadSession().catch(clearSession);
  }, [clearSession, loadSession]);

  useEffect(() => {
    if (!isUnified) {
      notifyCPAMCEmbedReady();
      return;
    }
    const reset = () => {
      clearSession();
      window.location.replace('/');
    };
    const onStorage = (event: StorageEvent) => {
      if (event.key === sessionChangeKey) reset();
    };
    const onShow = (event: PageTransitionEvent) => {
      if (event.persisted) reset();
    };
    const recheck = () => {
      if (document.visibilityState !== 'visible' || authState !== 'authenticated') return;
      void getSession().then((s) => {
        if (!s.authenticated || s.role !== (isViewer ? 'viewer' : 'admin')) reset();
      }).catch(clearSession);
    };
    window.addEventListener('storage', onStorage);
    window.addEventListener('pageshow', onShow);
    document.addEventListener('visibilitychange', recheck);
    return () => {
      window.removeEventListener('storage', onStorage);
      window.removeEventListener('pageshow', onShow);
      document.removeEventListener('visibilitychange', recheck);
    };
  }, [authState, clearSession]);

  const endSession = useCallback(() => {
    clearSession();
    signalSessionChange();
    if (isUnified && !isViewer) window.location.replace('/');
  }, [clearSession]);

  const handlePasswordLogin = useCallback(async (password: string) => {
    setSubmitting(true);
    setLoginError('');
    try {
      await login(password);
      if (isUnified) {
        const session = await getSession();
        if (!session.authenticated || (session.role !== 'viewer' && session.role !== 'admin')) {
          setLoginError(t('auth.login_failed'));
          return;
        }
        signalSessionChange();
        // Load a fresh page and fresh stores whenever a role changes.
        if ((session.role === 'viewer') !== isViewer) {
          const path = session.role === 'viewer' && window.location.pathname === '/settings' ? '/overview' : window.location.pathname;
          window.location.replace(path);
          return;
        }
      }
      if (!await loadSession()) setLoginError(t('auth.login_failed'));
    } catch (error) {
      setLoginError(t(error instanceof ApiError && error.status === 401
        ? 'auth.invalid_password'
        : error instanceof ApiError && error.status === 429
          ? 'auth.login_rate_limited'
          : 'auth.login_failed'));
      clearSession();
    } finally {
      setSubmitting(false);
    }
  }, [clearSession, loadSession, t]);

  let page: ReactNode;
  if (authState === 'checking') {
    page = <div className="app-checking" aria-busy="true" />;
  } else if (authState === 'unauthenticated') {
    page = <LoginPage viewer={isUnified || isViewer} loading={submitting} adminError={loginError} onPasswordSubmit={handlePasswordLogin} />;
  } else {
    page = <UsagePage onAuthRequired={endSession} />;
  }

  return (
    <div className="app-frame" data-embed={isEmbeddedInCPAMC ? 'cpamc' : undefined}>
      <main className="app-main">{page}</main>
      <AppFooter loadVersion={authState === 'authenticated'} />
    </div>
  );
}

export default App;
