import { useQuery } from '@tanstack/react-query';
import { gameApi } from '../api/game';

export function AdminMockDataPage() {
  const { data } = useQuery({ queryKey: ['scenarios'], queryFn: gameApi.scenarios });

  return (
    <div className="space-y-4">
      <div>
        <div className="label">Admin mock data</div>
        <h1 className="mt-1 text-2xl font-semibold text-ink">Seed Scenarios</h1>
      </div>
      <div className="grid gap-4">
        {(data ?? []).map((scenario) => (
          <details key={scenario.id} className="panel p-4">
            <summary className="cursor-pointer font-semibold text-ink">
              Level {scenario.level} - {scenario.title}
            </summary>
            <pre className="mt-4 max-h-96 overflow-auto rounded bg-slate-950 p-4 text-xs text-slate-100">
              {JSON.stringify(scenario, null, 2)}
            </pre>
          </details>
        ))}
      </div>
    </div>
  );
}
