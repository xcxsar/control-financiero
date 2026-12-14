import '@fontsource-variable/inter'
import './index.css'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import App from './App'
import { FinanceProvider } from './store/finance'
import { SessionProvider } from './store/session'
import { ThemeProvider } from './store/theme'
import { ToastProvider } from './store/toast'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ThemeProvider>
      <ToastProvider>
        <SessionProvider>
          <FinanceProvider>
            <App />
          </FinanceProvider>
        </SessionProvider>
      </ToastProvider>
    </ThemeProvider>
  </StrictMode>,
)
