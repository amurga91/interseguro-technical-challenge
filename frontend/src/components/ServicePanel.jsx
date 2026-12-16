import { useState } from 'react';
import JsonPanel from './JsonPanel.jsx';

// Panel genérico: editor de JSON de entrada, botón de envío y vista del resultado.
export default function ServicePanel({ title, description, example, submitLabel, call, token, onUnauthorized, renderSummary }) {
  const [input, setInput] = useState(JSON.stringify(example, null, 2));
  const [result, setResult] = useState(null);
  const [error, setError] = useState(null);
  const [loading, setLoading] = useState(false);

  async function submit() {
    setError(null);
    setResult(null);

    let payload;
    try {
      payload = JSON.parse(input);
    } catch (e) {
      setError({ message: `JSON inválido: ${e.message}` });
      return;
    }

    setLoading(true);
    try {
      setResult(await call(token, payload));
    } catch (err) {
      if (err.status === 401) {
        onUnauthorized();
        return;
      }
      setError({ status: err.status, message: err.message, data: err.data });
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="panel">
      <h2>{title}</h2>
      <p className="muted">{description}</p>
      <div className="grid">
        <section>
          <div className="result-head">
            <h3>Datos de entrada</h3>
            <button type="button" className="ghost" onClick={() => setInput(JSON.stringify(example, null, 2))}>
              Cargar ejemplo
            </button>
          </div>
          <textarea value={input} onChange={(e) => setInput(e.target.value)} spellCheck={false} rows={22} />
          <button type="button" onClick={submit} disabled={loading}>
            {loading ? 'Procesando…' : submitLabel}
          </button>
        </section>

        <section>
          {error && (
            <div className="alert error">
              <strong>{error.status ? `Error ${error.status}` : 'Error'}:</strong> {error.message}
              {error.data && typeof error.data === 'object' && <pre>{JSON.stringify(error.data, null, 2)}</pre>}
            </div>
          )}
          {result && (
            <>
              {renderSummary && renderSummary(result)}
              <JsonPanel title="Datos de salida" data={result} />
            </>
          )}
          {!error && !result && <p className="muted placeholder">El resultado aparecerá aquí.</p>}
        </section>
      </div>
    </div>
  );
}
