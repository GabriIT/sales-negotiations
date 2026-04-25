import { ArrowRight, LockKeyholeOpen } from 'lucide-react';
import { Link } from 'react-router-dom';
import type { Scenario } from '../types/api';

export function ScenarioCard({ scenario }: { scenario: Scenario }) {
  return (
    <article className="panel flex h-full flex-col p-5">
      <div className="mb-4 flex items-start justify-between gap-4">
        <div>
          <div className="label">Level {scenario.level}</div>
          <h3 className="mt-1 text-lg font-semibold text-ink">{scenario.title}</h3>
        </div>
        <span className="rounded bg-emerald-50 px-2 py-1 text-xs font-semibold text-pine">
          {scenario.difficulty}
        </span>
      </div>
      <p className="min-h-12 text-sm text-slate-600">{scenario.focus}</p>
      <div className="mt-4 grid grid-cols-2 gap-3 text-sm">
        <Metric label="PFAM" value={scenario.material.code} />
        <Metric label="Target" value={`${scenario.targetIncreasePct}%`} />
        <Metric label="Customer" value={scenario.customer.strategicTier} />
        <Metric label="Risk" value={`${scenario.details.volumeAtRiskPct}% vol`} />
      </div>
      <Link
        to={`/scenarios/${scenario.id}`}
        className="mt-5 inline-flex items-center justify-center gap-2 rounded bg-ink px-4 py-2 text-sm font-semibold text-white hover:bg-steel"
      >
        <LockKeyholeOpen size={16} />
        Start Scenario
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
