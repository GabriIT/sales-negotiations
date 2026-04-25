import { useQuery } from '@tanstack/react-query';
import { gameApi } from '../api/game';
import { LevelMap } from '../components/LevelMap';

export function LevelMapPage() {
  const { data, isLoading, error } = useQuery({ queryKey: ['scenarios'], queryFn: gameApi.scenarios });

  if (isLoading) return <div className="panel p-5">Loading scenarios...</div>;
  if (error) return <div className="panel p-5 text-danger">{String(error)}</div>;

  return (
    <div className="space-y-4">
      <div>
        <div className="label">Scenario levels</div>
        <h1 className="mt-1 text-2xl font-semibold text-ink">Level Map</h1>
      </div>
      <LevelMap scenarios={data ?? []} />
    </div>
  );
}
