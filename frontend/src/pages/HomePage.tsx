import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { ArrowRight, BarChart3, CheckCircle2, Target } from 'lucide-react';
import { Bar, BarChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { gameApi } from '../api/game';

export function HomePage() {
  const { data: dashboard } = useQuery({ queryKey: ['dashboard'], queryFn: gameApi.dashboard });

  return (
    <div className="space-y-6">
      <section className="grid gap-5 lg:grid-cols-[1.4fr_0.8fr]">
        <div className="rounded-lg bg-ink p-6 text-white">
          <div className="label text-slate-300">Business-game simulator</div>
          <h1 className="mt-3 max-w-3xl text-3xl font-semibold">
            Practice announced price increases under customer pressure.
          </h1>
          <p className="mt-4 max-w-3xl text-slate-300">
            Train value-first communication, target/minimum discipline, structured concessions,
            and KAM ownership in deterministic EMS-style negotiation scenarios.
          </p>
          <Link
            to="/levels"
            className="mt-6 inline-flex items-center gap-2 rounded bg-pine px-4 py-2 text-sm font-semibold text-white"
          >
            <Target size={16} />
            Start Training
            <ArrowRight size={16} />
          </Link>
        </div>
        <div className="panel p-5">
          <div className="mb-4 flex items-center gap-2 font-semibold text-ink">
            <BarChart3 size={18} />
            Local Training Summary
          </div>
          <div className="grid grid-cols-2 gap-3">
            <Metric label="Completed" value={String(dashboard?.completedSessions ?? 0)} />
            <Metric label="Average score" value={(dashboard?.averageScore ?? 0).toFixed(0)} />
          </div>
          <div className="mt-4 h-48">
            <ResponsiveContainer>
              <BarChart data={dashboard?.scoreByDimension ?? []}>
                <XAxis dataKey="label" hide />
                <YAxis hide domain={[0, 14]} />
                <Tooltip />
                <Bar dataKey="score" fill="#0F5B4C" radius={[3, 3, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>
      </section>
      <section className="grid gap-4 md:grid-cols-3">
        <Principle title="Value before price" text="Open with application impact and delivered value." />
        <Principle title="Concessions only against value" text="No unilateral discounts or relationship giveaways." />
        <Principle title="KAM owns the decision" text="Escalation aligns internally; it does not improve customer conditions." />
      </section>
      <section className="panel p-5">
        <div className="mb-4 flex items-center gap-2 font-semibold text-ink">
          <CheckCircle2 size={18} />
          Improvement Outcomes
        </div>
        {dashboard?.completedSessions ? (
          <ol className="grid gap-2 lg:grid-cols-2">
            {(dashboard.improvementOutcomes ?? []).map((item, index) => (
              <li key={item} className="rounded border border-slate-200 bg-slate-50 p-3 text-sm text-slate-700">
                <span className="mr-2 font-semibold text-ink">{index + 1}.</span>
                {item}
              </li>
            ))}
          </ol>
        ) : (
          <p className="text-sm text-slate-600">
            Complete a session to generate consolidated coaching outcomes from your scorecards.
          </p>
        )}
      </section>
    </div>
  );
}

function Metric({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded border border-slate-200 bg-slate-50 p-4">
      <div className="label">{label}</div>
      <div className="mt-1 text-2xl font-semibold text-ink">{value}</div>
    </div>
  );
}

function Principle({ title, text }: { title: string; text: string }) {
  return (
    <div className="panel p-5">
      <h2 className="font-semibold text-ink">{title}</h2>
      <p className="mt-2 text-sm text-slate-600">{text}</p>
    </div>
  );
}
