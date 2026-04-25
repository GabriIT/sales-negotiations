import { useQuery } from '@tanstack/react-query';
import { gameApi } from '../api/game';
import { LevelMap } from '../components/LevelMap';
import { useI18n } from '../i18n/useI18n';

export function LevelMapPage() {
  const { t } = useI18n();
  const { data, isLoading, error } = useQuery({ queryKey: ['scenarios'], queryFn: gameApi.scenarios });

  if (isLoading) return <div className="panel p-5">{t('common.loadingScenarios')}</div>;
  if (error) return <div className="panel p-5 text-danger">{String(error)}</div>;

  return (
    <div className="space-y-4">
      <div>
        <div className="label">{t('levels.eyebrow')}</div>
        <h1 className="mt-1 text-2xl font-semibold text-ink">{t('levels.title')}</h1>
      </div>
      <LevelMap scenarios={data ?? []} />
    </div>
  );
}
