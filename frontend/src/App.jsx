import { useState } from 'react';
import LoginForm from './components/LoginForm.jsx';
import ServicePanel from './components/ServicePanel.jsx';
import { translateEndorsement, optimalRoute } from './api.js';
import { ENDORSE_EXAMPLE, ROUTE_EXAMPLE } from './examples.js';

const KEY = 'token';
const readToken = () => {
  try {
    return sessionStorage.getItem(KEY);
  } catch {
    return null;
  }
};
const writeToken = (t) => {
  try {
    if (t) sessionStorage.setItem(KEY, t);
    else sessionStorage.removeItem(KEY);
  } catch {
    /* almacenamiento no disponible */
  }
};

function RouteSummary(result) {
  return (
    <div className="summary">
      <div>
        <span className="muted">Base más cercana</span>
        <strong>{result.fromDepot}</strong>
      </div>
      <div>
        <span className="muted">Distancia</span>
        <strong>{result.distance}</strong>
      </div>
      <div className="path">
        {result.path.map((p, i) => (
          <span key={`${p}-${i}`} className="chip">
            {p}
          </span>
        ))}
      </div>
    </div>
  );
}

export default function App() {
  const [token, setToken] = useState(readToken);
  const [notice, setNotice] = useState('');
  const [tab, setTab] = useState('endorse');

  function handleLogin(t) {
    writeToken(t);
    setNotice('');
    setToken(t);
  }

  function logout(message = '') {
    writeToken(null);
    setNotice(message);
    setToken(null);
  }

  if (!token) return <LoginForm onLogin={handleLogin} notice={notice} />;

  const expired = () => logout('La sesión venció. Ingresa nuevamente.');

  return (
    <>
      <header className="topbar">
        <strong>Reto técnico Interseguro</strong>
        <nav>
          <button className={tab === 'endorse' ? 'tab active' : 'tab'} onClick={() => setTab('endorse')}>
            Endosos
          </button>
          <button className={tab === 'routes' ? 'tab active' : 'tab'} onClick={() => setTab('routes')}>
            Rutas de grúas
          </button>
        </nav>
        <button className="ghost" onClick={() => logout()}>
          Salir
        </button>
      </header>

      <main className="content">
        {tab === 'endorse' ? (
          <ServicePanel
            key="endorse"
            title="Traductor de endosos"
            description="Envía el JSON plano del endoso y obtén el JSON estructurado para el core."
            example={ENDORSE_EXAMPLE}
            submitLabel="Traducir"
            call={translateEndorsement}
            token={token}
            onUnauthorized={expired}
          />
        ) : (
          <ServicePanel
            key="routes"
            title="Ruta óptima de grúas"
            description="Indica el lugar del siniestro, las bases y el grafo de distritos para calcular la ruta más corta."
            example={ROUTE_EXAMPLE}
            submitLabel="Calcular ruta"
            call={optimalRoute}
            token={token}
            onUnauthorized={expired}
            renderSummary={RouteSummary}
          />
        )}
      </main>
    </>
  );
}
