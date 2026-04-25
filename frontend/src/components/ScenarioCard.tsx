import { ArrowRight, LockKeyholeOpen } from 'lucide-react';
import { Link } from 'react-router-dom';
import { useI18n } from '../i18n/useI18n';
import type { Scenario } from '../types/api';

export function ScenarioCard({ scenario }: { scenario: Scenario }) {
  const { t } = useI18n();

  return (
    <article className="panel flex h-full flex-col p-5">
      <div className="mb-4 flex items-start justify-between gap-4">
        <div>
          <div className="label">
            {t('common.level')} {scenario.level}
          </div>
          <h3 className="mt-1 text-lg font-semibold text-ink">{scenario.title}</h3>
        </div>
        <span className="rounded bg-emerald-50 px-2 py-1 text-xs font-semibold text-pine">
          {scenario.difficulty}
        </span>
      </div>
      <p className="min-h-12 text-sm text-slate-600">{scenario.focus}</p>
      <div className="mt-4 grid grid-cols-2 gap-3 text-sm">
        <Metric label={t('scenario.pfam')} value={scenario.material.code} />
        <Metric label={t('scenario.target')} value={`${scenario.targetIncreasePct}%`} />
        <Metric label={t('scenario.customer')} value={scenario.customer.strategicTier} />
        <Metric label={t('scenario.risk')} value={`${scenario.details.volumeAtRiskPct}% ${t('common.volumeShort')}`} />
      </div>
      <Link
        to={`/scenarios/${scenario.id}`}
        className="mt-5 inline-flex items-center justify-center gap-2 rounded bg-ink px-4 py-2 text-sm font-semibold text-white hover:bg-steel"
      >
        <LockKeyholeOpen size={16} />
        {t('scenario.startScenario')}
        <ArrowRight size={16} />
      </Link>
    </article>
  );
}

function Metric({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded border border-slate-200 bg-slate-50 p-3">
      <div className="label">{label}</div>
      <div className="mt-1 font-semibold text-slate-800">{value}</div>
    </div>
  );
}
