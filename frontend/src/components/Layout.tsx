import { NavLink, Outlet } from 'react-router-dom';
import { BarChart3, Map, Settings, ShieldCheck } from 'lucide-react';
import { LanguageToggle } from './LanguageToggle';
import { useI18n } from '../i18n/useI18n';

const navItems = [
  { to: '/', labelKey: 'nav.dashboard', icon: BarChart3 },
  { to: '/levels', labelKey: 'nav.levels', icon: Map },
  { to: '/admin', labelKey: 'nav.mockData', icon: Settings },
];

export function Layout() {
  const { t } = useI18n();

  return (
    <div className="min-h-screen bg-slate-100">
      <header className="border-b border-slate-200 bg-ink text-white">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-3 px-4 py-4 lg:px-6">
          <div className="flex items-center gap-3">
            <div className="grid h-10 w-10 place-items-center rounded bg-pine">
              <ShieldCheck size={22} />
            </div>
            <div>
              <div className="text-lg font-semibold">{t('app.title')}</div>
              <div className="text-xs text-slate-300">{t('app.subtitle')}</div>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <LanguageToggle />
            <nav className="flex items-center gap-2">
              {navItems.map((item) => {
                const Icon = item.icon;
                return (
                  <NavLink
                    key={item.to}
                    to={item.to}
                    className={({ isActive }) =>
                      `flex items-center gap-2 rounded px-3 py-2 text-sm transition ${
                        isActive ? 'bg-white text-ink' : 'text-slate-200 hover:bg-steel'
                      }`
                    }
                  >
                    <Icon size={16} />
                    <span className="hidden sm:inline">{t(item.labelKey)}</span>
                  </NavLink>
                );
              })}
            </nav>
          </div>
        </div>
      </header>
      <main className="mx-auto max-w-7xl px-4 py-6 lg:px-6">
        <Outlet />
      </main>
    </div>
  );
}
