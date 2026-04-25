import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useNavigate, useParams } from 'react-router-dom';
import { CheckCircle } from 'lucide-react';
import { gameApi } from '../api/game';
import { DecisionOptions } from '../components/DecisionOptions';
import { NegotiationChat } from '../components/NegotiationChat';
import { useI18n } from '../i18n/useI18n';

export function SessionPage() {
  const { t } = useI18n();
  const { id = '' } = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { data } = useQuery({ queryKey: ['session', id], queryFn: () => gameApi.session(id), enabled: Boolean(id) });
  const turn = useMutation({
    mutationFn: (choiceId: string) => gameApi.submitTurn(id, choiceId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['session', id] });
    },
  });
  const freeText = useMutation({
    mutationFn: (text: string) => gameApi.submitFreeText(id, text),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['session', id] });
    },
  });
  const close = useMutation({
    mutationFn: () => gameApi.close(id),
    onSuccess: () => navigate(`/sessions/${id}/result`),
  });

  if (!data) return <div className="panel p-5">{t('common.loadingNegotiation')}</div>;
  const canClose = data.session.state === 'ready_to_close' || data.session.state === 'closed';

  return (
    <div className="grid gap-5 lg:grid-cols-[1fr_0.8fr]">
      <NegotiationChat currentMessage={data.currentMessage} marketEvent={data.marketEvent} turns={data.turns} />
      <aside className="space-y-4">
        <div className="panel p-4">
          <div className="label">{t('negotiation.scenario')}</div>
          <div className="mt-1 font-semibold text-ink">{data.scenario.title}</div>
          <div className="mt-3 grid grid-cols-3 gap-2 text-center text-sm">
            <Mini label={t('negotiation.round')} value={`${data.session.currentRound + 1}/${data.scenario.rounds.length}`} />
            <Mini label={t('negotiation.target')} value={`${data.scenario.targetIncreasePct}%`} />
            <Mini label={t('negotiation.min')} value={`${data.scenario.minimumIncreasePct}%`} />
          </div>
        </div>
        {canClose ? (
          <div className="panel p-5">
            <div className="mb-3 flex items-center gap-2 font-semibold text-pine">
              <CheckCircle size={18} />
              {t('negotiation.readyToClose')}
            </div>
            <button
              type="button"
              onClick={() => close.mutate()}
              disabled={close.isPending}
              className="w-full rounded bg-pine px-4 py-2 text-sm font-semibold text-white disabled:opacity-60"
            >
              {t('negotiation.closeSession')}
            </button>
          </div>
        ) : (
          <DecisionOptions
            choices={data.choices}
            onChoice={turn.mutate}
            onFreeText={freeText.mutate}
            isPending={turn.isPending || freeText.isPending}
          />
        )}
      </aside>
    </div>
  );
}

function Mini({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded bg-slate-100 p-2">
      <div className="label">{label}</div>
      <div className="font-semibold text-ink">{value}</div>
    </div>
  );
}
