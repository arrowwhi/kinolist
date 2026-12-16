import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App } from './app/App'
import { ErrorBoundary } from './app/ErrorBoundary'
import { initTheme } from './shared/lib/themeController'
import '@fontsource/inter/400.css'
import '@fontsource/inter/500.css'
import '@fontsource/inter/600.css'
import '@fontsource/inter/700.css'
import './shared/styles/tokens.css'
import './shared/styles/global.css'
import './widgets/app-shell/shell.css'
import './shared/ui/controls.css'
import './features/collection/collection.css'
import './entities/movie/movie.css'
import './entities/director/director.css'
import './entities/person/person.css'
import './entities/actor/actor.css'
import './entities/tag/tag.css'
import './pages/genres/genres.css'
import './pages/home/home.css'
import './pages/filters/filters.css'
import './pages/tags/tags.css'
import './features/rating/rating.css'
import './features/add-movie/add-movie.css'
import './shared/ui/feedback.css'
import './features/theme/theme.css'

// До первого рендера, чтобы тема не мигала при запуске; здесь же подписки
// на смену темы Telegram и системы для режима «Как в Telegram».
initTheme()

const root = document.getElementById('root')
if (!root) throw new Error('root element is missing')
createRoot(root).render(
  <StrictMode>
    <ErrorBoundary>
      <App />
    </ErrorBoundary>
  </StrictMode>,
)
