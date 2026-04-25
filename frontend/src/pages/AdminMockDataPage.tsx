import { useQuery } from '@tanstack/react-query';
import { gameApi } from '../api/game';
import { useI18n } from '../i18n/useI18n';

export function AdminMockDataPage() {
  const { t } = useI18n();
  const { data } = useQuery({ queryKey: ['scenarios'], queryFn: gameApi.scenarios });

  return (
    <div className="space-y-4">
      <div>
        <div className="label">{t('admin.eyebrow')}</div>
        <h1 className="mt-1 text-2xl font-semibold text-ink">{t('admin.title')}</h1>
      </div>
      <div className="grid gap-4">
        {(data ?? []).map((scenario) => (
          <details key={scenario.id} className="panel p-4">
            <summary className="cursor-pointer font-semibold text-ink">
              {t('common.level')} {scenario.level} - {scenario.title}
            </summary>
            <pre className="mt-4 max-h-96 overflow-auto rounded bg-slate-950 p-4 text-xs text-slate-100">
              {JSON.stringify(scenario, null, 2)}
            </pre>
          </details>
        ))}
      </div>
    </div>
  );
}
