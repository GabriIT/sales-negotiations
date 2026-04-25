import { useMutation, useQuery } from '@tanstack/react-query';
import { useNavigate, useParams } from 'react-router-dom';
import { gameApi } from '../api/game';
import { PreparationPanel } from '../components/PreparationPanel';
import { useI18n } from '../i18n/useI18n';
import type { PreparationSubmission } from '../types/api';

export function PreparationPage() {
  const { t } = useI18n();
  const { id = '' } = useParams();
  const navigate = useNavigate();
  const { data } = useQuery({ queryKey: ['session', id], queryFn: () => gameApi.session(id), enabled: Boolean(id) });
  const submit = useMutation({
    mutationFn: (value: PreparationSubmission) => gameApi.submitPreparation(id, value),
    onSuccess: () => navigate(`/sessions/${id}`),
  });

  if (!data) return <div className="panel p-5">{t('common.loadingPreparation')}</div>;

  return (
    <div className="grid gap-5 lg:grid-cols-[0.8fr_1.2fr]">
      <section className="panel p-5">
        <div className="label">{t('preparation.phase')}</div>
        <h1 className="mt-1 text-2xl font-semibold text-ink">{data.scenario.title}</h1>
        <p className="mt-3 text-sm text-slate-600">{data.scenario.details.recommendedStrategy}</p>
        <div className="mt-5 rounded border border-amber-200 bg-amber-50 p-4 text-sm text-amber-950">
          {t('preparation.internalPressure')}: {data.scenario.details.internalPressure || t('common.none')}
        </div>
      </section>
      <PreparationPanel scenario={data.scenario} onSubmit={submit.mutate} isPending={submit.isPending} />
    </div>
  );
}
