import { useState } from 'react';
import { Keyboard, SendHorizonal } from 'lucide-react';
import { useI18n } from '../i18n/useI18n';
import type { DecisionChoice } from '../types/api';

type Props = {
  choices: DecisionChoice[];
  onChoice: (choiceId: string) => void;
  onFreeText: (text: string) => void;
  isPending: boolean;
};

export function DecisionOptions({ choices, onChoice, onFreeText, isPending }: Props) {
  const { t } = useI18n();
  const [freeText, setFreeText] = useState('');

  return (
    <div className="panel p-5">
      <div className="mb-4 text-sm font-semibold text-ink">{t('negotiation.decision')}</div>
      <div className="space-y-3">
        {choices.map((choice) => (
          <button
            key={choice.id}
            type="button"
            disabled={isPending}
            onClick={() => onChoice(choice.id)}
            className="w-full rounded border border-slate-200 bg-white p-4 text-left text-sm text-slate-800 hover:border-pine hover:bg-emerald-50 disabled:opacity-60"
          >
            {choice.label}
          </button>
        ))}
      </div>
      <div className="mt-5 border-t border-slate-200 pt-4">
        <label className="label flex items-center gap-2">
          <Keyboard size={14} />
          {t('negotiation.freeText')}
        </label>
        <textarea
          className="mt-2 min-h-24 w-full rounded border border-slate-300 p-3 text-sm"
          value={freeText}
          onChange={(event) => setFreeText(event.target.value)}
          placeholder={t('negotiation.freeTextPlaceholder')}
        />
        <button
          type="button"
          disabled={isPending || freeText.trim().length < 8}
          onClick={() => {
            onFreeText(freeText);
            setFreeText('');
          }}
          className="mt-3 inline-flex items-center gap-2 rounded bg-ink px-4 py-2 text-sm font-semibold text-white disabled:opacity-60"
        >
          <SendHorizonal size={16} />
          {t('negotiation.sendResponse')}
        </button>
      </div>
    </div>
  );
}
