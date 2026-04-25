import { useMutation, useQuery } from '@tanstack/react-query';
import { useNavigate, useParams } from 'react-router-dom';
import { Play } from 'lucide-react';
import { gameApi } from '../api/game';
import { useGameStore } from '../store/useGameStore';

export function ScenarioPage() {
  const { id = '' } = useParams();
  const navigate = useNavigate();
  const setSession = useGameStore((state) => state.setSession);
  const { data: scenario, isLoading } = useQuery({
    queryKey: ['scenario', id],
    queryFn: () => gameApi.scenario(id),
    enabled: Boolean(id),
  });
  const createSession = useMutation({
    mutationFn: () => gameApi.createSession(id),
    onSuccess: (data) => {
      setSession(data.session.id, data.scenario.id);
      const nextPath = `/sessions/${data.session.id}/prepare`;
      navigate(nextPath);
      window.location.assign(nextPath);
    },
  });

  if (isLoading || !scenario) return <div className="panel p-5">Loading scenario...</div>;

  return (
    <div className="grid gap-5 lg:grid-cols-[1.1fr_0.9fr]">
      <section className="panel p-5">
        <div className="label">Scenario briefing</div>
        <h1 className="mt-1 text-2xl font-semibold text-ink">{scenario.title}</h1>
        <p className="mt-2 text-slate-600">{scenario.focus}</p>
        <div className="mt-5 grid gap-3 md:grid-cols-2">
          <Brief label="Material" value={`${scenario.material.name} (${scenario.material.code})`} />
          <Brief label="Announced / target" value={`${scenario.announcedIncreasePct}% / ${scenario.targetIncreasePct}%`} />
          <Brief label="Minimum" value={`${scenario.minimumIncreasePct}%`} />
          <Brief label="Walk-away" value={scenario.walkAwayCondition} />
          <Brief label="Customer" value={`${scenario.customer.name} - ${scenario.customer.strategicTier}`} />
          <Brief label="Annual volume" value={`${scenario.customer.annualVolumeTons} tons`} />
          <Brief label="Alternative readiness" value={`${Math.round(scenario.customer.alternativeReadiness * 100)}%`} />
          <Brief label="Competitor execution" value={`${scenario.competitor.actualExecutionPct}% observed`} />
        </div>
        <button
          type="button"
          onClick={() => createSession.mutate()}
          disabled={createSession.isPending}
          className="mt-6 inline-flex items-center gap-2 rounded bg-pine px-4 py-2 text-sm font-semibold text-white disabled:opacity-60"
        >
          <Play size={16} />
          {createSession.isPending ? 'Creating Session...' : 'Start Preparation'}
        </button>
        {createSession.isError && (
          <div className="mt-3 rounded border border-red-200 bg-red-50 p-3 text-sm text-danger">
            {createSession.error instanceof Error
              ? createSession.error.message
              : 'Could not create the training session.'}
          </div>
        )}
      </section>
      <aside className="space-y-4">
        <Panel title="Value proof points" items={scenario.details.valueProofPoints} />
        <Panel title="Likely traps" items={[...scenario.details.customerTraps, ...scenario.details.competitorTraps]} />
        <div className="panel p-5">
          <div className="label">Recommended strategy</div>
          <p className="mt-2 text-sm text-slate-700">{scenario.details.recommendedStrategy}</p>
        </div>
      </aside>
    </div>
  );
}

function Brief({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded border border-slate-200 bg-slate-50 p-3">
      <div className="label">{label}</div>
      <div className="mt-1 text-sm font-semibold text-slate-800">{value}</div>
    </div>
  );
}

function Panel({ title, items }: { title: string; items: string[] }) {
  return (
    <div className="panel p-5">
      <div className="label">{title}</div>
      <ul className="mt-3 space-y-2">
        {items.map((item) => (
          <li key={item} className="text-sm text-slate-700">
            {item}
          </li>
        ))}
      </ul>
    </div>
  );
}
