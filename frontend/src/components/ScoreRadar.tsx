import {
  PolarAngleAxis,
  PolarGrid,
  Radar,
  RadarChart,
  ResponsiveContainer,
  Tooltip,
} from 'recharts';
import { useI18n } from '../i18n/useI18n';
import type { DimensionScore } from '../types/api';

export function ScoreRadar({ dimensions }: { dimensions: DimensionScore[] }) {
  const { translateDynamic } = useI18n();
  const data = dimensions.map((dimension) => ({
    subject: translateDynamic('dimensionLabels', dimension.key).replace(' and ', ' / '),
    score: dimension.score,
    max: dimension.maxScore,
  }));

  return (
    <div className="h-80 w-full">
      <ResponsiveContainer>
        <RadarChart data={data}>
          <PolarGrid />
          <PolarAngleAxis dataKey="subject" tick={{ fontSize: 10 }} />
          <Tooltip />
          <Radar dataKey="score" stroke="#0F5B4C" fill="#0F5B4C" fillOpacity={0.35} />
        </RadarChart>
      </ResponsiveContainer>
    </div>
  );
}
