import { useMutation, useQuery } from '@tanstack/react-query';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { RotateCcw, StepForward } from 'lucide-react';
import { gameApi } from '../api/game';
import { ImprovementList } from '../components/ImprovementList';
import { ScoreRadar } from '../components/ScoreRadar';

export function ResultPage() {
  const { id = '' } = useParams();
  const navigate = useNavigate();
  const { data: sessionData } = useQuery({ queryKey: ['session', id], queryFn: () => gameApi.session(id), enabled: Boolean(id) });
  const { data: scorecard } = useQuery({ queryKey: ['scorecard', id], queryFn: () => gameApi.scorecard(id), enabled: Boolean(id) });
  const retry = useMutation({
    mutationFn: () => gameApi.createSession(sessionData?.scenario.id ?? ''),
    onSuccess: (data) => navigate(`/sessions/${data.session.id}/prepare`),
  });

  if (!scorecard || !sessionData) return <div className="panel p-5">Loading scorecard...</div>;

  return (
    <div className="space-y-5">
      <section className="panel grid gap-5 p-5 lg:grid-cols-[0.7fr_1fr]">
        <div>
          <div className="label">Final score</div>
          <div className="mt-2 flex items-end gap-4">
            <div className="text-6xl font-semibold text-ink">{scorecard.totalScore}</div>
            <div className="mb-2 rounded bg-pine px-3 py-1 text-lg font-semibold text-white">
              Grade {scorecard.grade}
            </div>
          </div>
          <p className="mt-4 text-sm text-slate-600">{scorecard.summary}</p>
          <div className="mt-5 grid grid-cols-2 gap-3 text-sm">
            <Metric label="Achieved increase" value={`${scorecard.achievedIncreasePct}%`} />
            <Metric label="Delta vs target" value={`${scorecard.deltaVsTargetPct}%`} />
            <Metric label="Value preserved" value={`EUR ${scorecard.annualValuePreservedEur.toLocaleString()}`} />
            <Metric label="Margin impact" value={`EUR ${scorecard.estimatedMarginImpactEur.toLocaleString()}`} />
          </div>
        </div>
        <ScoreRadar dimensions={scorecard.dimensions} />
      </section>
      <section className="grid gap-5 lg:grid-cols-[1fr_0.8fr]">
        <div className="panel p-5">
          <div className="label">10 improvement bullets</div>
          <div className="mt-4">
            <ImprovementList bullets={scorecard.improvementBullets} />
          </div>
        </div>
        <aside className="space-y-4">
          <div className="panel p-5">
            <div className="label">Suggested better answer</div>
            <p className="mt-3 text-sm text-slate-700">{scorecard.betterAnswer}</p>
          </div>
          <div className="flex flex-wrap gap-3">
            <button
              type="button"
              onClick={() => retry.mutate()}
              className="inline-flex items-center gap-2 rounded bg-ink px-4 py-2 text-sm font-semibold text-white"
            >
              <RotateCcw size={16} />
              Try Again
            </button>
            <Link
              to="/levels"
              className="inline-flex items-center gap-2 rounded bg-pine px-4 py-2 text-sm font-semibold text-white"
            >
              <StepForward size={16} />
              Next Level
            </Link>
          </div>
        </aside>
      </section>
    </div>
  );
}

function Metric({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded border border-slate-200 bg-slate-50 p-3">
      <div className="label">{label}</div>
      <div className="mt-1 font-semibold text-ink">{value}</div>
    </div>
  );
}
