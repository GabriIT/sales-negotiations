import { apiRequest } from './client';
import type {
  DashboardSummary,
  PreparationSubmission,
  Scenario,
  Scorecard,
  SessionStateResponse,
  TurnResponse,
} from '../types/api';

export const gameApi = {
  scenarios: () => apiRequest<Scenario[]>('/scenarios'),
  scenario: (id: string) => apiRequest<Scenario>(`/scenarios/${id}`),
  dashboard: () => apiRequest<DashboardSummary>('/dashboard/summary'),
  createSession: (scenarioId: string, userName = 'Demo KAM') =>
    apiRequest<SessionStateResponse>('/sessions', {
      method: 'POST',
      body: JSON.stringify({ scenarioId, userName }),
    }),
  session: (id: string) => apiRequest<SessionStateResponse>(`/sessions/${id}`),
  submitPreparation: (id: string, preparation: PreparationSubmission) =>
    apiRequest<SessionStateResponse>(`/sessions/${id}/preparation`, {
      method: 'POST',
      body: JSON.stringify(preparation),
    }),
  submitTurn: (id: string, choiceId: string) =>
    apiRequest<TurnResponse>(`/sessions/${id}/turns`, {
      method: 'POST',
      body: JSON.stringify({ decisionType: 'choice', choiceId, freeText: '' }),
    }),
  submitFreeText: (id: string, freeText: string) =>
    apiRequest<TurnResponse>(`/sessions/${id}/turns`, {
      method: 'POST',
      body: JSON.stringify({ decisionType: 'free_text', choiceId: '', freeText }),
    }),
  close: (id: string) =>
    apiRequest<Scorecard>(`/sessions/${id}/close`, {
      method: 'POST',
    }),
  scorecard: (id: string) => apiRequest<Scorecard>(`/sessions/${id}/scorecard`),
};
