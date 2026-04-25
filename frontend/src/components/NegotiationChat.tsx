import { AlertTriangle, MessageSquareText } from 'lucide-react';
import { useI18n } from '../i18n/useI18n';
import type { TurnHistoryRecord } from '../types/api';

type Props = {
  currentMessage: string;
  marketEvent: string;
  turns: TurnHistoryRecord[];
};

export function NegotiationChat({ currentMessage, marketEvent, turns }: Props) {
  const { t } = useI18n();

  return (
    <div className="panel p-5">
      <div className="mb-4 flex items-center gap-2 text-sm font-semibold text-ink">
        <MessageSquareText size={18} />
        {t('negotiation.room')}
      </div>
      <div className="space-y-4">
        {turns.map((turn) => (
          <div key={turn.id} className="rounded border border-slate-200 bg-slate-50 p-3">
            <div className="text-xs font-semibold text-slate-500">{t('negotiation.yourDecision')}</div>
            <div className="mt-1 text-sm text-slate-800">{turn.choiceId || turn.freeText}</div>
            <div className="mt-3 text-xs font-semibold text-slate-500">{t('negotiation.nextCustomerPressure')}</div>
            <div className="mt-1 text-sm text-slate-700">{turn.customerMessage}</div>
          </div>
        ))}
        <div className="rounded border border-slate-300 bg-white p-4">
          <div className="label">{t('negotiation.purchaser')}</div>
          <p className="mt-2 text-base font-medium text-ink">{currentMessage}</p>
        </div>
        {marketEvent && (
          <div className="flex gap-3 rounded border border-amber-200 bg-amber-50 p-3 text-sm text-amber-950">
            <AlertTriangle className="mt-0.5 shrink-0" size={18} />
            <span>{marketEvent}</span>
          </div>
        )}
      </div>
    </div>
  );
}
