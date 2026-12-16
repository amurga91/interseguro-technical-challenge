import { useState } from 'react';

export default function JsonPanel({ title, data }) {
  const [copied, setCopied] = useState(false);
  const text = JSON.stringify(data, null, 2);

  async function copy() {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      /* el portapapeles puede no estar disponible */
    }
  }

  return (
    <section className="result">
      <div className="result-head">
        <h3>{title}</h3>
        <button type="button" className="ghost" onClick={copy}>
          {copied ? 'Copiado' : 'Copiar'}
        </button>
      </div>
      <pre>{text}</pre>
    </section>
  );
}
