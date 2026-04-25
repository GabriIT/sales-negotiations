import { Languages } from 'lucide-react';
import type { Language } from '../i18n/types';
import { useI18n } from '../i18n/useI18n';

const languages: Language[] = ['en', 'zh-CN'];

export function LanguageToggle() {
  const { language, setLanguage, t } = useI18n();

  return (
    <div
      className="flex items-center gap-1 rounded border border-white/20 bg-white/10 p-1"
      aria-label={t('language.label')}
    >
      <Languages size={15} className="mx-1 hidden text-slate-300 sm:block" />
      {languages.map((option) => (
        <button
          key={option}
          type="button"
          onClick={() => setLanguage(option)}
          className={`rounded px-2 py-1 text-xs font-semibold transition ${
            language === option ? 'bg-white text-ink' : 'text-slate-200 hover:bg-steel'
          }`}
        >
          {option === 'en' ? t('language.english') : t('language.chinese')}
        </button>
      ))}
    </div>
  );
}
