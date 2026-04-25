import { Navigate, Route, Routes } from 'react-router-dom';
import { Layout } from './components/Layout';
import { AdminMockDataPage } from './pages/AdminMockDataPage';
import { HomePage } from './pages/HomePage';
import { LevelMapPage } from './pages/LevelMapPage';
import { PreparationPage } from './pages/PreparationPage';
import { ResultPage } from './pages/ResultPage';
import { ScenarioPage } from './pages/ScenarioPage';
import { SessionPage } from './pages/SessionPage';

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<HomePage />} />
        <Route path="levels" element={<LevelMapPage />} />
        <Route path="scenarios/:id" element={<ScenarioPage />} />
        <Route path="sessions/:id/prepare" element={<PreparationPage />} />
        <Route path="sessions/:id" element={<SessionPage />} />
        <Route path="sessions/:id/result" element={<ResultPage />} />
        <Route path="admin" element={<AdminMockDataPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  );
}
