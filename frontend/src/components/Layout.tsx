import { NavLink, Outlet } from 'react-router-dom';
import { BarChart3, Map, Settings, ShieldCheck } from 'lucide-react';

const navItems = [
  { to: '/', label: 'Dashboard', icon: BarChart3 },
  { to: '/levels', label: 'Levels', icon: Map },
  { to: '/admin', label: 'Mock Data', icon: Settings },
];

export function Layout() {
  return (
    <div className="min-h-screen bg-slate-100">
      <header className="border-b border-slate-200 bg-ink text-white">
        <div className="mx-auto flex max-w-7xl items-center justify-between px-4 py-4 lg:px-6">
          <div className="flex items-center gap-3">
            <div className="grid h-10 w-10 place-items-center rounded bg-pine">
              <ShieldCheck size={22} />
            </div>
            <div>
              <div className="text-lg font-semibold">Price Negotiation Training</div>
              <div className="text-xs text-slate-300">EMS commercial discipline simulator</div>
            </div>
          </div>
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
                  <span className="hidden sm:inline">{item.label}</span>
                </NavLink>
              );
            })}
          </nav>
        </div>
      </header>
      <main className="mx-auto max-w-7xl px-4 py-6 lg:px-6">
        <Outlet />
      </main>
    </div>
  );
}
