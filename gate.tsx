// Post-login agreement gate.
//
// Answer's plugin frontend has no global render slot, so the gate mounts its
// own React root into a container appended to <body>. It polls the authenticated
// "pending" endpoint; whenever the logged-in user is behind on a *required*
// document, it renders a full-screen blocking overlay that cannot be dismissed
// until every pending document is accepted.

import React, { useCallback, useEffect, useMemo, useState } from 'react';
import ReactDOM from 'react-dom';
import { Button, Form } from 'react-bootstrap';

import { API, apiGet, apiPost, authToken } from './api';

interface PendingDoc {
  doc: string;
  title: string;
  version: number;
  markdown: string;
}

const backdropStyle: React.CSSProperties = {
  position: 'fixed',
  inset: 0,
  zIndex: 20000,
  background: 'rgba(0, 0, 0, 0.55)',
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'center',
  padding: '1rem',
};

const cardStyle: React.CSSProperties = {
  width: 'min(720px, 94vw)',
  maxHeight: '90vh',
  display: 'flex',
  flexDirection: 'column',
  borderRadius: 8,
  background: 'var(--bs-body-bg, #fff)',
  color: 'var(--bs-body-color, #212529)',
  boxShadow: '0 1rem 3rem rgba(0, 0, 0, 0.35)',
};

const docBoxStyle: React.CSSProperties = {
  border: '1px solid var(--bs-border-color, #dee2e6)',
  borderRadius: 6,
  padding: '0.75rem',
  maxHeight: 240,
  overflowY: 'auto',
  whiteSpace: 'pre-wrap',
  wordBreak: 'break-word',
  fontSize: '0.85rem',
  background: 'var(--bs-tertiary-bg, #f8f9fa)',
};

const Gate: React.FC = () => {
  const [docs, setDocs] = useState<PendingDoc[]>([]);
  const [checked, setChecked] = useState<Record<string, boolean>>({});
  const [submitting, setSubmitting] = useState(false);

  const check = useCallback(async () => {
    if (!authToken()) {
      setDocs([]);
      return;
    }
    try {
      const res = await apiGet(API.pending);
      if (!res.ok) {
        setDocs([]);
        return;
      }
      const data = await res.json();
      setDocs(Array.isArray(data?.documents) ? data.documents : []);
    } catch {
      // Network error: leave current state untouched.
    }
  }, []);

  useEffect(() => {
    check();
    const id = window.setInterval(check, 10000);
    const onVisible = () => check();
    window.addEventListener('focus', onVisible);
    document.addEventListener('visibilitychange', onVisible);
    return () => {
      window.clearInterval(id);
      window.removeEventListener('focus', onVisible);
      document.removeEventListener('visibilitychange', onVisible);
    };
  }, [check]);

  // Prevent the page behind the overlay from scrolling while the gate is shown.
  useEffect(() => {
    if (docs.length === 0) {
      return undefined;
    }
    const previous = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    return () => {
      document.body.style.overflow = previous;
    };
  }, [docs.length]);

  const allChecked = useMemo(
    () => docs.length > 0 && docs.every((d) => checked[d.doc]),
    [docs, checked],
  );

  if (docs.length === 0) {
    return null;
  }

  const accept = async () => {
    setSubmitting(true);
    try {
      const res = await apiPost(API.accept, { documents: docs.map((d) => d.doc) });
      if (res.ok) {
        setChecked({});
        await check();
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div style={backdropStyle} role="dialog" aria-modal="true">
      <div style={cardStyle}>
        <div
          style={{
            padding: '1rem 1.25rem',
            borderBottom: '1px solid var(--bs-border-color, rgba(0,0,0,0.1))',
          }}>
          <h5 style={{ margin: 0 }}>Please review and accept to continue</h5>
          <div style={{ fontSize: '0.85rem', opacity: 0.7, marginTop: 4 }}>
            Our policies have been updated. You must accept the latest version to
            keep using your account.
          </div>
        </div>

        <div style={{ padding: '1rem 1.25rem', overflowY: 'auto', flex: 1 }}>
          {docs.map((d) => (
            <div key={d.doc} style={{ marginBottom: '1.25rem' }}>
              <div style={{ fontWeight: 600, marginBottom: 6 }}>
                {d.title}{' '}
                <span style={{ fontSize: '0.75rem', opacity: 0.6 }}>v{d.version}</span>
              </div>
              <div style={docBoxStyle}>{d.markdown}</div>
              <Form.Check
                type="checkbox"
                id={`tandc-dpp-agree-${d.doc}`}
                className="mt-2"
                label={`I have read and agree to the ${d.title}`}
                checked={!!checked[d.doc]}
                onChange={(e) =>
                  setChecked((s) => ({ ...s, [d.doc]: e.target.checked }))
                }
              />
            </div>
          ))}
        </div>

        <div
          style={{
            padding: '0.75rem 1.25rem',
            borderTop: '1px solid var(--bs-border-color, rgba(0,0,0,0.1))',
            textAlign: 'right',
          }}>
          <Button variant="primary" disabled={!allChecked || submitting} onClick={accept}>
            {submitting ? 'Saving…' : 'Accept and continue'}
          </Button>
        </div>
      </div>
    </div>
  );
};

function mountGate() {
  const w = window as unknown as { __tandcDppGateMounted?: boolean };
  if (w.__tandcDppGateMounted) {
    return;
  }
  w.__tandcDppGateMounted = true;

  const container = document.createElement('div');
  container.id = 'tandc-dpp-gate-root';
  document.body.appendChild(container);

  const dom = ReactDOM as unknown as {
    createRoot?: (el: Element) => { render: (node: React.ReactNode) => void };
    render?: (node: React.ReactNode, el: Element) => void;
  };

  if (typeof dom.createRoot === 'function') {
    dom.createRoot(container).render(<Gate />);
  } else if (typeof dom.render === 'function') {
    dom.render(<Gate />, container);
  }
}

if (typeof window !== 'undefined' && typeof document !== 'undefined') {
  if (document.body) {
    mountGate();
  } else {
    window.addEventListener('DOMContentLoaded', mountGate);
  }
}

export default Gate;
